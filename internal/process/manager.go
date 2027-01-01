package process

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/zakonet/FragPanel/internal/instance"
	"github.com/zakonet/FragPanel/internal/rcon"
	"github.com/zakonet/FragPanel/internal/store"
	"github.com/zakonet/FragPanel/internal/syscheck"
)

var (
	ErrNotFound = errors.New("instance not found")
	ErrConflict = errors.New("instance is not in a compatible state")
	freeBytes   = syscheck.FreeBytes
)

const firstInstallMinFreeBytes uint64 = 20 << 30

// statusRefreshTTL bounds how often list/get requests may trigger an
// async RCON status refresh per instance. Refreshes run in the
// background; requests always serve the last-known values, so a
// slow or dead RCON never blocks the instance list.
const statusRefreshTTL = 10 * time.Second

// statusRefreshTimeout bounds one background/explicit status query.
const statusRefreshTimeout = 3 * time.Second

type LogLine struct {
	TS   int64  `json:"ts"`
	Line string `json:"line"`
}

type runtime struct {
	instance instance.Instance
	cmd      *exec.Cmd
	done     chan struct{}
	logs     []LogLine
	subs     map[chan LogLine]struct{}
	// statusRefreshing marks an in-flight async status refresh so
	// list polling cannot stack up RCON calls; lastStatusAttempt
	// drives the refresh TTL. Both guarded by Manager.mu.
	statusRefreshing  bool
	lastStatusAttempt time.Time
	// logEnsured marks that server file logging (sv_logfile +
	// "log on") was enabled for the current run, so match
	// score/phase events land in game/csgo/logs/*.log.
	logEnsured bool
	// workshopApplied marks that the remembered workshop map was
	// loaded over RCON for the current run.
	workshopApplied bool
}

type Manager struct {
	mu              sync.Mutex
	items           map[string]*runtime
	store           *store.Store
	maxLogs         int
	managedSteamCMD string
}

func NewManager(s *store.Store) (*Manager, error) {
	loaded, err := s.LoadInstances()
	if err != nil {
		return nil, err
	}
	m := &Manager{items: make(map[string]*runtime), store: s, maxLogs: 1000}
	for i := range loaded {
		item := loaded[i]
		instance.Normalize(&item)
		item.Status, item.PID, item.StartedAt = "stopped", 0, nil
		// Players/map/etc. persisted by a previous panel run are
		// stale the moment the panel restarts (the processes it
		// managed are gone), so never resurrect them.
		item.ClearRuntimeStatus()
		m.items[item.ID] = &runtime{instance: item, subs: make(map[chan LogLine]struct{})}
	}
	if err := m.persistLocked(); err != nil {
		return nil, err
	}
	return m, nil
}

// SetManagedSteamCMD configures the binary used when an instance keeps the
// default SteamCMD command name.
func (m *Manager) SetManagedSteamCMD(path string) {
	m.mu.Lock()
	m.managedSteamCMD = path
	m.mu.Unlock()
}

func (m *Manager) snapshotLocked(rt *runtime) instance.Instance {
	i := rt.instance
	i.Args = append([]string{}, i.Args...)
	copyInt := func(v *int) *int {
		if v == nil {
			return nil
		}
		n := *v
		return &n
	}
	copyString := func(v *string) *string {
		if v == nil {
			return nil
		}
		str := *v
		return &str
	}
	if i.StartedAt != nil {
		startedAt := *i.StartedAt
		i.StartedAt = &startedAt
	}
	if i.StatusUpdatedAt != nil {
		updatedAt := *i.StatusUpdatedAt
		i.StatusUpdatedAt = &updatedAt
	}
	i.Players, i.Humans, i.Bots, i.MaxPlayers = copyInt(i.Players), copyInt(i.Humans), copyInt(i.Bots), copyInt(i.MaxPlayers)
	i.GameType, i.GameMode = copyInt(i.GameType), copyInt(i.GameMode)
	i.ScoreCT, i.ScoreT, i.Round, i.MaxRounds = copyInt(i.ScoreCT), copyInt(i.ScoreT), copyInt(i.Round), copyInt(i.MaxRounds)
	if i.ServerFPS != nil {
		fps := *i.ServerFPS
		i.ServerFPS = &fps
	}
	i.Map, i.Hostname, i.ServerVersion = copyString(i.Map), copyString(i.Hostname), copyString(i.ServerVersion)
	if i.VACActive != nil {
		vacActive := *i.VACActive
		i.VACActive = &vacActive
	}
	return i
}

func (m *Manager) persistLocked() error {
	items := make([]instance.Instance, 0, len(m.items))
	for _, rt := range m.items {
		items = append(items, m.snapshotLocked(rt))
	}
	return m.store.SaveInstances(items)
}

// List returns every instance with its last-known status fields.
// Active (starting/running) instances whose status is older than
// statusRefreshTTL get a background refresh kicked off; the list
// itself never waits on RCON.
func (m *Manager) List() []instance.Instance {
	m.mu.Lock()
	defer m.mu.Unlock()
	items := make([]instance.Instance, 0, len(m.items))
	for _, rt := range m.items {
		m.maybeRefreshStatusLocked(rt)
		items = append(items, m.snapshotLocked(rt))
	}
	return items
}

// maybeRefreshStatusLocked starts one async status refresh for an
// active instance when the TTL has passed and none is in flight.
// The caller holds m.mu; the refresh itself runs unlocked.
func (m *Manager) maybeRefreshStatusLocked(rt *runtime) {
	if !rt.instance.Active() || rt.statusRefreshing {
		return
	}
	if time.Since(rt.lastStatusAttempt) < statusRefreshTTL {
		return
	}
	rt.statusRefreshing = true
	rt.lastStatusAttempt = time.Now()
	id := rt.instance.ID
	go func() {
		_, _ = m.RefreshStatus(id)
		m.mu.Lock()
		if current := m.items[id]; current != nil {
			current.statusRefreshing = false
		}
		m.mu.Unlock()
	}()
}

func (m *Manager) Get(id string) (instance.Instance, error) {
	return m.get(id, true)
}

// get is Get with optional async-refresh triggering; internal
// callers that are about to talk RCON themselves (RefreshStatus,
// RCON) pass false so they do not spawn a duplicate refresh.
func (m *Manager) get(id string, triggerRefresh bool) (instance.Instance, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rt := m.items[id]
	if rt == nil {
		return instance.Instance{}, ErrNotFound
	}
	if triggerRefresh {
		m.maybeRefreshStatusLocked(rt)
	}
	return m.snapshotLocked(rt), nil
}

func makeID() (string, error) {
	var buf [6]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf[:]), nil
}

func (m *Manager) Create(item instance.Instance) (instance.Instance, error) {
	if strings.TrimSpace(item.Name) == "" || strings.TrimSpace(item.Dir) == "" {
		return instance.Instance{}, errors.New("name and dir are required")
	}
	if item.Port < 0 || item.Port > 65535 {
		return instance.Instance{}, errors.New("port must be between 1 and 65535")
	}
	instance.Normalize(&item)
	// A redaction placeholder on create has no stored secret to
	// restore; never persist it as a real GSLT/password/arg value.
	if item.GSLT == instance.RedactedPlaceholder {
		item.GSLT = ""
	}
	if item.RCONPassword == instance.RedactedPlaceholder {
		item.RCONPassword = ""
	}
	item.Args = instance.RestoreRedactedArgs(item.Args, nil)
	item.ClearRuntimeStatus()
	id, err := makeID()
	if err != nil {
		return instance.Instance{}, err
	}
	item.ID, item.Status = id, "stopped"
	m.mu.Lock()
	defer m.mu.Unlock()
	for m.items[id] != nil {
		id, err = makeID()
		if err != nil {
			return instance.Instance{}, err
		}
		item.ID = id
	}
	m.items[id] = &runtime{instance: item, subs: make(map[chan LogLine]struct{})}
	if err := m.persistLocked(); err != nil {
		delete(m.items, id)
		return instance.Instance{}, err
	}
	return m.snapshotLocked(m.items[id]), nil
}

func (m *Manager) Update(id string, item instance.Instance) (instance.Instance, error) {
	return m.updateConfig(id, item, true)
}

// UpdateSetup stores the auto-setup fields exactly, including clearing a
// previously configured RCON password.
func (m *Manager) UpdateSetup(id string, item instance.Instance) (instance.Instance, error) {
	return m.updateConfig(id, item, false)
}

func (m *Manager) updateConfig(id string, item instance.Instance, keepEmptyRCON bool) (instance.Instance, error) {
	if strings.TrimSpace(item.Name) == "" || strings.TrimSpace(item.Dir) == "" {
		return instance.Instance{}, errors.New("name and dir are required")
	}
	if item.Port < 0 || item.Port > 65535 {
		return instance.Instance{}, errors.New("port must be between 1 and 65535")
	}
	instance.Normalize(&item)
	m.mu.Lock()
	defer m.mu.Unlock()
	rt := m.items[id]
	if rt == nil {
		return instance.Instance{}, ErrNotFound
	}
	if rt.instance.Status != "stopped" {
		return instance.Instance{}, ErrConflict
	}
	if keepEmptyRCON && item.RCONPassword == "" {
		item.RCONPassword = rt.instance.RCONPassword
	}
	// The edit form is prefilled from the redacted API response, so
	// "***" means "unchanged": restore the stored secret instead of
	// overwriting it. A different value (including "") is a real
	// change and passes through. This applies to the GSLT field,
	// the RCON password, and secret values inside args alike.
	if item.GSLT == instance.RedactedPlaceholder {
		item.GSLT = rt.instance.GSLT
	}
	if item.RCONPassword == instance.RedactedPlaceholder {
		item.RCONPassword = rt.instance.RCONPassword
	}
	item.Args = instance.RestoreRedactedArgs(item.Args, rt.instance.Args)
	if item.SharedDir == "" {
		item.SharedDir = rt.instance.SharedDir
	}
	if item.WorkshopMapID == "" {
		item.WorkshopMapID, item.WorkshopMapName, item.WorkshopMapKind = rt.instance.WorkshopMapID, rt.instance.WorkshopMapName, rt.instance.WorkshopMapKind
	}
	item.ID, item.Status = id, "stopped"
	item.PID, item.StartedAt = 0, nil
	// Runtime status belongs to the previous run/configuration and
	// is never taken from an edit payload (a form prefilled before
	// the server stopped must not resurrect stale players/map).
	// Only the setup flow seeds maxPlayers/map, via UpdateSetup
	// (keepEmptyRCON=false).
	maxPlayers, currentMap := item.MaxPlayers, item.Map
	item.ClearRuntimeStatus()
	if !keepEmptyRCON {
		item.MaxPlayers, item.Map = maxPlayers, currentMap
	}
	old := m.snapshotLocked(rt)
	rt.instance = item
	if err := m.persistLocked(); err != nil {
		rt.instance = old
		return instance.Instance{}, err
	}
	return m.snapshotLocked(rt), nil
}

func (m *Manager) Delete(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	rt := m.items[id]
	if rt == nil {
		return ErrNotFound
	}
	if rt.instance.Status != "stopped" {
		return ErrConflict
	}
	delete(m.items, id)
	if err := m.persistLocked(); err != nil {
		m.items[id] = rt
		return err
	}
	return nil
}

func defaultArgs(i instance.Instance) []string {
	args := []string{"-dedicated", allowRoundBackupFilesArg, "-port", fmt.Sprint(i.Port), "+map", "de_dust2"}
	if i.GSLT != "" {
		args = append(args, "+sv_setsteamaccount", i.GSLT)
	}
	if i.RCONPassword != "" {
		args = append(args, "-usercon", "+rcon_password", i.RCONPassword)
	}
	return args
}

func executable(i instance.Instance) (string, error) {
	if i.Executable != "" {
		candidate := i.Executable
		if !filepath.IsAbs(candidate) {
			candidate = filepath.Join(i.Dir, candidate)
		}
		info, err := os.Stat(candidate)
		if err != nil {
			return "", err
		}
		if info.IsDir() {
			return "", errors.New("configured executable is a directory")
		}
		return candidate, nil
	}
	for _, rel := range []string{"game/bin/linuxsteamrt64/cs2", "game/cs2.sh", "cs2"} {
		candidate := filepath.Join(i.Dir, rel)
		info, err := os.Stat(candidate)
		if err == nil && !info.IsDir() {
			return candidate, nil
		}
	}
	return "", errors.New("no CS2 executable found in instance directory")
}

func nearestExistingPath(path string) (string, bool) {
	candidate, err := filepath.Abs(path)
	if err != nil {
		return "", false
	}
	for {
		if _, err := os.Stat(candidate); err == nil {
			return candidate, true
		}
		parent := filepath.Dir(candidate)
		if parent == candidate {
			return "", false
		}
		candidate = parent
	}
}

func (m *Manager) Start(id string) (instance.Instance, error) {
	m.mu.Lock()
	rt := m.items[id]
	if rt == nil {
		m.mu.Unlock()
		return instance.Instance{}, ErrNotFound
	}
	if rt.instance.Status != "stopped" {
		m.mu.Unlock()
		return instance.Instance{}, ErrConflict
	}
	// An instance without its own install links to a shared one
	// here, so a second server starts instantly instead of
	// downloading CS2 again.
	m.ensureSharedFarmLocked(rt)
	i := m.snapshotLocked(rt)
	exe, err := executable(i)
	if err != nil {
		m.appendLocked(rt, "start failed: "+err.Error())
		m.mu.Unlock()
		return instance.Instance{}, err
	}
	args := i.Args
	if len(args) == 0 {
		args = defaultArgs(i)
	}
	args = ensureAllowRoundBackupFilesArg(applyVACArg(args, i.Insecure))
	if home, err := os.UserHomeDir(); err == nil {
		if err := ensureSteamClientLinks(home, steamCMDDir(i, m.managedSteamCMD)); err != nil {
			m.appendLocked(rt, "warning: could not link steamclient.so into ~/.steam: "+err.Error())
		}
	}
	cmd := exec.Command(exe, args...)
	cmd.Dir = i.Dir
	cmd.Env = serverEnv(i.Dir, os.Environ())
	writer := &lineWriter{emit: func(line string) { m.append(id, line) }}
	cmd.Stdout, cmd.Stderr = writer, writer
	if err := cmd.Start(); err != nil {
		m.appendLocked(rt, "start failed: "+err.Error())
		m.mu.Unlock()
		return instance.Instance{}, err
	}
	now := time.Now()
	completed := make(chan struct{})
	rt.cmd, rt.done = cmd, completed
	// "starting" until the first RCON status succeeds (see
	// RefreshStatus); the background refresher kicked off below
	// and list polling drive that transition.
	rt.instance.Status, rt.instance.PID = "starting", cmd.Process.Pid
	rt.instance.StartedAt = &now
	rt.instance.ClearRuntimeStatus()
	rt.logEnsured = false
	rt.workshopApplied = false
	rt.lastStatusAttempt = time.Time{}
	if err := m.persistLocked(); err != nil {
		_ = cmd.Process.Kill()
		rt.cmd, rt.done = nil, nil
		rt.instance.Status, rt.instance.PID, rt.instance.StartedAt = "stopped", 0, nil
		m.mu.Unlock()
		_ = cmd.Wait()
		writer.Close()
		return instance.Instance{}, err
	}
	m.maybeRefreshStatusLocked(rt)
	out := m.snapshotLocked(rt)
	m.mu.Unlock()
	go m.reap(rt, cmd, completed, writer)
	return out, nil
}

func (m *Manager) reap(rt *runtime, cmd *exec.Cmd, done chan struct{}, writer *lineWriter) {
	_ = cmd.Wait()
	writer.Close()
	m.mu.Lock()
	if rt.cmd == cmd {
		rt.cmd, rt.done = nil, nil
		rt.instance.Status, rt.instance.PID, rt.instance.StartedAt = "stopped", 0, nil
		rt.instance.ClearRuntimeStatus()
		_ = m.persistLocked()
	}
	close(done)
	m.mu.Unlock()
}

func (m *Manager) Stop(id string) (instance.Instance, error) {
	m.mu.Lock()
	rt := m.items[id]
	if rt == nil {
		m.mu.Unlock()
		return instance.Instance{}, ErrNotFound
	}
	if rt.instance.Status == "stopped" {
		out := m.snapshotLocked(rt)
		m.mu.Unlock()
		return out, nil
	}
	if rt.instance.Status == "updating" || rt.cmd == nil {
		m.mu.Unlock()
		return instance.Instance{}, ErrConflict
	}
	rt.instance.Status = "stopping"
	cmd, done := rt.cmd, rt.done
	i := m.snapshotLocked(rt)
	_ = m.persistLocked()
	m.mu.Unlock()

	if i.RCONPassword != "" {
		_, _ = rcon.Execute(fmt.Sprintf("127.0.0.1:%d", i.Port), i.RCONPassword, "quit", 1200*time.Millisecond)
	}
	if cmd.Process != nil {
		_ = cmd.Process.Signal(syscall.SIGTERM)
	}
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		<-done
	}
	return m.Get(id)
}

func (m *Manager) Restart(id string) (instance.Instance, error) {
	if _, err := m.Stop(id); err != nil {
		return instance.Instance{}, err
	}
	return m.Start(id)
}

// steamCMDUpdateArgs builds the SteamCMD command line for installing or
// updating CS2 (app 730) into dir. +force_install_dir must come before
// +login: SteamCMD ignores an install directory set after login and would
// install into its default library instead of the instance directory.
func steamCMDUpdateArgs(dir string) []string {
	return []string{"+force_install_dir", dir, "+login", "anonymous", "+app_update", "730", "validate", "+quit"}
}

func (m *Manager) UpdateFiles(id string) (instance.Instance, error) {
	m.mu.Lock()
	rt := m.items[id]
	if rt == nil {
		m.mu.Unlock()
		return instance.Instance{}, ErrNotFound
	}
	if rt.instance.Status != "stopped" {
		m.mu.Unlock()
		return instance.Instance{}, ErrConflict
	}
	// No install of its own but a shared one exists: link instead
	// of downloading another ~60 GB.
	if _, err := executable(m.snapshotLocked(rt)); err != nil && m.ensureSharedFarmLocked(rt) {
		out := m.snapshotLocked(rt)
		m.mu.Unlock()
		return out, nil
	}
	i := m.snapshotLocked(rt)
	// Updating a farm instance updates the shared install once for
	// every instance; that is only safe while all of them are
	// stopped.
	updateDir := i.Dir
	if i.SharedDir != "" {
		updateDir = i.SharedDir
	}
	for _, other := range m.items {
		if other.instance.ID == id {
			continue
		}
		usesShared := other.instance.SharedDir == updateDir
		if usesShared && other.instance.Status != "stopped" {
			m.mu.Unlock()
			return instance.Instance{}, ErrConflict
		}
	}
	if _, err := executable(i); err != nil {
		if path, ok := nearestExistingPath(i.Dir); ok {
			available, known := freeBytes(path)
			if known && available < firstInstallMinFreeBytes {
				freeGB := float64(available) / float64(uint64(1)<<30)
				err := fmt.Errorf("only %.1f GB free on disk; at least 20 GB free is required for a first install. Clean the disk or move the instance directory", freeGB)
				m.appendLocked(rt, "update failed: "+err.Error())
				m.mu.Unlock()
				return instance.Instance{}, err
			}
		}
	}
	if err := os.MkdirAll(updateDir, 0750); err != nil {
		err := fmt.Errorf("cannot prepare instance directory %q: the panel process cannot write there. Use a directory under the panel data directory (e.g. /var/lib/fragpanel/<name> for the systemd install), or for a directory elsewhere, chown it to the service user and add a systemd ReadWritePaths drop-in (systemctl edit fragpanel), then restart: %w", i.Dir, err)
		m.appendLocked(rt, "update failed: "+err.Error())
		m.mu.Unlock()
		return instance.Instance{}, err
	}
	if syscheck.Missing32BitLoader() {
		err := errors.New(syscheck.Hint32BitLibs)
		m.appendLocked(rt, "update failed: "+err.Error())
		m.mu.Unlock()
		return instance.Instance{}, err
	}
	steamcmd := i.SteamCMDPath
	if steamcmd == "" || steamcmd == "steamcmd" {
		if info, err := os.Stat(m.managedSteamCMD); m.managedSteamCMD != "" && err == nil && info.Mode().IsRegular() {
			steamcmd = m.managedSteamCMD
		}
	}
	cmd := exec.Command(steamcmd, steamCMDUpdateArgs(updateDir)...)
	cmd.Dir = updateDir
	writer := &lineWriter{emit: func(line string) { m.append(id, line) }}
	cmd.Stdout, cmd.Stderr = writer, writer
	if err := cmd.Start(); err != nil {
		m.appendLocked(rt, "update failed: "+err.Error())
		m.mu.Unlock()
		return instance.Instance{}, err
	}
	rt.cmd, rt.done = cmd, make(chan struct{})
	rt.instance.Status, rt.instance.PID = "updating", cmd.Process.Pid
	rt.instance.StartedAt = nil
	completed := rt.done
	if err := m.persistLocked(); err != nil {
		_ = cmd.Process.Kill()
		rt.cmd, rt.done = nil, nil
		rt.instance.Status, rt.instance.PID = "stopped", 0
		m.mu.Unlock()
		_ = cmd.Wait()
		writer.Close()
		return instance.Instance{}, err
	}
	out := m.snapshotLocked(rt)
	m.mu.Unlock()
	go m.finishUpdate(rt, cmd, completed, writer)
	return out, nil
}

func (m *Manager) finishUpdate(rt *runtime, cmd *exec.Cmd, done chan struct{}, writer *lineWriter) {
	id := rt.instance.ID
	err := cmd.Wait()
	writer.Close()
	if err != nil {
		m.append(id, "update failed: "+err.Error())
	}
	m.mu.Lock()
	if rt.cmd == cmd {
		rt.cmd, rt.done = nil, nil
		rt.instance.Status, rt.instance.PID, rt.instance.StartedAt = "stopped", 0, nil
		rt.instance.ClearRuntimeStatus()
		_ = m.persistLocked()
	}
	// A shared update may have added/removed files; re-link every
	// farm so all instances see the new install.
	sharedDir := rt.instance.SharedDir
	if sharedDir == "" {
		sharedDir = rt.instance.Dir
	}
	for _, other := range m.items {
		if other.instance.SharedDir == sharedDir && other.instance.Dir != sharedDir {
			if err := syncSharedFarm(sharedDir, other.instance.Dir); err != nil {
				m.appendLocked(other, "warning: refresh shared game files: "+err.Error())
			}
		}
	}
	close(done)
	m.mu.Unlock()
}

func (m *Manager) RCON(id, command string) (instance.Instance, string, error) {
	i, err := m.get(id, false)
	if err != nil {
		return instance.Instance{}, "", err
	}
	if !i.Active() {
		return i, "", ErrConflict
	}
	if err := rcon.CheckCommandLength(command); err != nil {
		return i, "", err
	}
	output, err := rcon.Execute(fmt.Sprintf("127.0.0.1:%d", i.Port), i.RCONPassword, command, 4*time.Second)
	return i, output, err
}

// RefreshStatus queries RCON "status" now and folds the result into
// the instance. On success a "starting" instance becomes "running"
// and statusUpdatedAt/rconOk are set. On failure the last-known
// players/map/etc. are kept (rconOk=false) instead of being blanked,
// so a transient RCON hiccup does not make a populated server look
// empty; a still-starting instance stays "starting".
func (m *Manager) RefreshStatus(id string) (instance.Instance, error) {
	i, err := m.get(id, false)
	if err != nil {
		return instance.Instance{}, err
	}
	if !i.Active() {
		return i, nil
	}
	address := fmt.Sprintf("127.0.0.1:%d", i.Port)
	output, callErr := rcon.Execute(address, i.RCONPassword, "status", statusRefreshTimeout)
	parsed := rcon.ParseStatus(output)
	// Mode, round cap and server FPS ride along on the same pooled
	// connection; failures leave the last-known values in place.
	var gameType, gameMode, maxRounds *int
	var serverFPS *float64
	if callErr == nil {
		if out, err := rcon.Execute(address, i.RCONPassword, "game_type", statusRefreshTimeout); err == nil {
			gameType = rcon.ParseCvarInt(out, "game_type")
		}
		if out, err := rcon.Execute(address, i.RCONPassword, "game_mode", statusRefreshTimeout); err == nil {
			gameMode = rcon.ParseCvarInt(out, "game_mode")
		}
		if out, err := rcon.Execute(address, i.RCONPassword, "mp_maxrounds", statusRefreshTimeout); err == nil {
			maxRounds = rcon.ParseCvarInt(out, "mp_maxrounds")
		}
		if out, err := rcon.Execute(address, i.RCONPassword, "stats", statusRefreshTimeout); err == nil {
			serverFPS = rcon.ParseStatsFPS(out)
		}
		m.ensureServerLogging(id, i)
		m.ensureWorkshopMap(id, i)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	rt := m.items[id]
	if rt == nil {
		return instance.Instance{}, ErrNotFound
	}
	if rt.instance.Active() {
		rt.lastStatusAttempt = time.Now()
		if callErr != nil {
			rt.instance.RCONOK = false
		} else {
			rt.instance.Players, rt.instance.Humans, rt.instance.Bots = parsed.Players, parsed.Humans, parsed.Bots
			// "(0 max)" parses to nil; keep the setup-seeded cap
			// instead of blanking it (never render players 2/0).
			if parsed.MaxPlayers != nil {
				rt.instance.MaxPlayers = parsed.MaxPlayers
			} else if rt.instance.MaxPlayers != nil && *rt.instance.MaxPlayers <= 0 {
				rt.instance.MaxPlayers = nil
			}
			rt.instance.Map = parsed.Map
			rt.instance.Hostname, rt.instance.ServerVersion = parsed.Hostname, parsed.Version
			rt.instance.VACActive = parsed.VACActive
			rt.instance.Hibernating = parsed.Hibernating
			if rt.instance.MaxPlayers == nil {
				rt.instance.MaxPlayers = argIntValue(rt.instance.Args, "-maxplayers_override")
			}
			if gameType != nil {
				rt.instance.GameType = gameType
			} else if rt.instance.GameType == nil {
				rt.instance.GameType = argIntValue(rt.instance.Args, "+game_type")
			}
			if gameMode != nil {
				rt.instance.GameMode = gameMode
			} else if rt.instance.GameMode == nil {
				rt.instance.GameMode = argIntValue(rt.instance.Args, "+game_mode")
			}
			if maxRounds != nil {
				rt.instance.MaxRounds = maxRounds
			}
			if serverFPS != nil {
				rt.instance.ServerFPS = serverFPS
			}
			foldMatchLog(&rt.instance)
			if rt.instance.Hibernating && rt.instance.MatchPhase != "ended" {
				rt.instance.MatchPhase = "hibernating"
			} else if rt.instance.MatchPhase == "hibernating" {
				rt.instance.MatchPhase = ""
			}
			now := time.Now()
			rt.instance.StatusUpdatedAt = &now
			rt.instance.RCONOK = true
			if rt.instance.Status == "starting" {
				rt.instance.Status = "running"
			}
		}
		_ = m.persistLocked()
	}
	return m.snapshotLocked(rt), nil
}

// ensureServerLogging turns on CS2 file logging once per run so
// match events (score, round, phase) are recorded for
// foldMatchLog. Best effort: failures only mean no match state.
func (m *Manager) ensureServerLogging(id string, i instance.Instance) {
	m.mu.Lock()
	rt := m.items[id]
	if rt == nil || rt.logEnsured || !rt.instance.Active() {
		m.mu.Unlock()
		return
	}
	rt.logEnsured = true
	m.mu.Unlock()
	address := fmt.Sprintf("127.0.0.1:%d", i.Port)
	for _, command := range []string{"sv_logfile true", "sv_logflush true", "log on"} {
		_, _ = rcon.Execute(address, i.RCONPassword, command, statusRefreshTimeout)
	}
}

func (m *Manager) Subscribe(id string, replay int) ([]LogLine, chan LogLine, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rt := m.items[id]
	if rt == nil {
		return nil, nil, ErrNotFound
	}
	if replay > len(rt.logs) {
		replay = len(rt.logs)
	}
	lines := append([]LogLine(nil), rt.logs[len(rt.logs)-replay:]...)
	ch := make(chan LogLine, 256)
	rt.subs[ch] = struct{}{}
	return lines, ch, nil
}

func (m *Manager) Unsubscribe(id string, ch chan LogLine) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if rt := m.items[id]; rt != nil {
		delete(rt.subs, ch)
	}
}

func (m *Manager) append(id, line string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if rt := m.items[id]; rt != nil {
		m.appendLocked(rt, line)
	}
}

func (m *Manager) appendLocked(rt *runtime, line string) {
	line = cleanConsoleLine(line)
	if strings.TrimSpace(line) == "" {
		// Blank lines (often just an ANSI reset from SteamCMD) carry no
		// information and only push real output out of the buffer.
		return
	}
	entry := LogLine{TS: time.Now().UnixMilli(), Line: line}
	rt.logs = append(rt.logs, entry)
	if len(rt.logs) > m.maxLogs {
		rt.logs = append([]LogLine(nil), rt.logs[len(rt.logs)-m.maxLogs:]...)
	}
	for ch := range rt.subs {
		select {
		case ch <- entry:
		default:
			select {
			case <-ch:
			default:
			}
			select {
			case ch <- entry:
			default:
			}
		}
	}
}

type lineWriter struct {
	mu     sync.Mutex
	buffer strings.Builder
	emit   func(string)
	// skipLF swallows the '\n' half of a "\r\n" pair after '\r' already
	// terminated the line.
	skipLF bool
}

func (w *lineWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	for _, b := range p {
		switch b {
		case '\r':
			// Progress reporters (SteamCMD) rewrite the current line
			// with '\r' instead of ending it with '\n'. Emit each
			// rewrite as its own line so the web console can merge
			// the progress series into one progress bar instead of
			// buffering everything until the next newline.
			if w.buffer.Len() > 0 {
				w.emit(w.buffer.String())
				w.buffer.Reset()
			}
			w.skipLF = true
		case '\n':
			if w.skipLF {
				w.skipLF = false
				continue
			}
			w.emit(w.buffer.String())
			w.buffer.Reset()
		default:
			w.skipLF = false
			w.buffer.WriteByte(b)
		}
	}
	return len(p), nil
}

func (w *lineWriter) Close() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.buffer.Len() > 0 {
		w.emit(w.buffer.String())
		w.buffer.Reset()
	}
}

var _ io.Writer = (*lineWriter)(nil)

// ensureWorkshopMap loads the remembered workshop map/collection
// once per run, after RCON first answers. The startup +map loads
// first (a +host_workshop_map launch arg hangs CS2 before RCON
// opens), then this switches to the workshop map, downloading it
// on first use. Failures retry on the next status refresh.
func (m *Manager) ensureWorkshopMap(id string, i instance.Instance) {
	if i.WorkshopMapID == "" {
		return
	}
	m.mu.Lock()
	rt := m.items[id]
	if rt == nil || rt.workshopApplied || !rt.instance.Active() {
		m.mu.Unlock()
		return
	}
	rt.workshopApplied = true
	m.mu.Unlock()
	command := "host_workshop_map " + i.WorkshopMapID
	if i.WorkshopMapKind == "collection" {
		command = "host_workshop_collection " + i.WorkshopMapID
	}
	address := fmt.Sprintf("127.0.0.1:%d", i.Port)
	if _, err := rcon.Execute(address, i.RCONPassword, command, 30*time.Second); err != nil {
		m.mu.Lock()
		if rt := m.items[id]; rt != nil {
			rt.workshopApplied = false
		}
		m.mu.Unlock()
		m.append(id, "workshop map load failed: "+err.Error())
		return
	}
	m.append(id, "loading workshop map "+i.WorkshopMapID+" ("+i.WorkshopMapName+")")
}
