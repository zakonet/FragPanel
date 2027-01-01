package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/zakonet/FragPanel/internal/configfiles"
	"github.com/zakonet/FragPanel/internal/instance"
	"github.com/zakonet/FragPanel/internal/process"
	"github.com/zakonet/FragPanel/internal/rcon"
)

// demoEntry is one .dem file found in an instance directory.
type demoEntry struct {
	Name       string    `json:"name"`
	Size       int64     `json:"size"`
	ModifiedAt time.Time `json:"modifiedAt"`
}

var demoNamePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// validDemoFileName reports whether name is a plain .dem file name with no
// directory components, so it can never escape the demo directories.
func validDemoFileName(name string) bool {
	if len(name) < len("a.dem") || len(name) > 128 {
		return false
	}
	if !strings.HasSuffix(strings.ToLower(name), ".dem") {
		return false
	}
	if strings.Contains(name, "..") || strings.ContainsAny(name, `/\`) {
		return false
	}
	return demoNamePattern.MatchString(name)
}

// normalizeDemoRecordName validates a recording name for "tv_record <name>":
// an optional .dem suffix is stripped and only safe characters are allowed,
// so the name cannot inject extra RCON commands.
func normalizeDemoRecordName(name string) (string, error) {
	name = strings.TrimSpace(name)
	name = strings.TrimSuffix(name, ".dem")
	name = strings.TrimSuffix(name, ".DEM")
	if name == "" || len(name) > 64 || strings.Contains(name, "..") || !demoNamePattern.MatchString(name) {
		return "", errors.New("name is invalid")
	}
	return name, nil
}

// autoDemoName builds the timestamped recording name used when the caller
// does not supply one.
func autoDemoName(now time.Time) string {
	return "demo-" + now.Format("20060102-150405")
}

// demoDirs returns the directories scanned for demos, most specific first:
// CS2 writes recordings into game/csgo, but operators sometimes drop .dem
// files in the instance root.
func demoDirs(item instance.Instance) []string {
	return []string{
		filepath.Join(item.Dir, "game", "csgo"),
		item.Dir,
	}
}

// scanDemos lists .dem files in the demo directories, newest first.
// Symlinks and non-regular files are skipped.
func scanDemos(item instance.Instance) []demoEntry {
	seen := make(map[string]bool)
	demos := make([]demoEntry, 0)
	for _, dir := range demoDirs(item) {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			name := entry.Name()
			if seen[name] || !validDemoFileName(name) || entry.Type()&os.ModeSymlink != 0 {
				continue
			}
			info, err := entry.Info()
			if err != nil || !info.Mode().IsRegular() {
				continue
			}
			seen[name] = true
			demos = append(demos, demoEntry{Name: name, Size: info.Size(), ModifiedAt: info.ModTime()})
		}
	}
	sort.Slice(demos, func(i, j int) bool { return demos[i].ModifiedAt.After(demos[j].ModifiedAt) })
	return demos
}

// resolveDemoPath finds an existing demo file by name inside the instance
// directory, rejecting traversal and symlinks. It returns os.ErrNotExist
// when no such demo exists.
func resolveDemoPath(item instance.Instance, name string) (string, error) {
	if !validDemoFileName(name) {
		return "", errors.New("name is invalid")
	}
	for _, relative := range []string{"game/csgo/" + name, name} {
		full, err := configfiles.Resolve(item.Dir, relative)
		if err != nil {
			continue
		}
		info, err := os.Lstat(full)
		if err != nil {
			continue
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			continue
		}
		return full, nil
	}
	return "", os.ErrNotExist
}

// demoAutoPath is the JSON file holding the per-instance auto-record flag.
func (s *Server) demoAutoPath() string {
	return filepath.Join(s.dataDir, "demo-auto.json")
}

// demoAutoRecord reads the persisted auto-record flag for an instance.
func (s *Server) demoAutoRecord(id string) bool {
	s.featuresMu.Lock()
	defer s.featuresMu.Unlock()
	raw, err := os.ReadFile(s.demoAutoPath())
	if err != nil {
		return false
	}
	all := make(map[string]bool)
	if err := json.Unmarshal(raw, &all); err != nil {
		return false
	}
	return all[id]
}

func (s *Server) listDemos(w http.ResponseWriter, r *http.Request) {
	item, err := s.manager.Get(r.PathValue("id"))
	if err != nil {
		mapManagerError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"demos":      scanDemos(item),
		"autoRecord": s.demoAutoRecord(item.ID),
	})
}

// demoStartCommands is the RCON sequence that starts a GOTV demo
// recording. CS2 has no client-style "record"/"stop" commands on a
// dedicated server (verified on a real server: they answer "unknown
// command"); GOTV recording is tv_record/tv_stoprecord and needs GOTV
// enabled. sv_hibernate_when_empty 0 wakes a hibernating empty server
// first so the recording actually starts instead of queuing behind
// hibernation, then tv_enable 1 makes sure GOTV is on even when the
// instance was configured before autoexec started enabling it.
func demoStartCommands(name string) []string {
	return []string{
		"sv_hibernate_when_empty 0",
		"tv_enable 1",
		"tv_record " + name,
	}
}

const demoStopCommand = "tv_stoprecord"

// demoFailureMarkers are substrings (lowercase) that mark a GOTV
// command as rejected in its RCON output. RCON itself succeeds even
// when the console command does not exist or GOTV is off, so without
// this check the panel reported ok for recordings that never started.
// "only tv master" and "not active" are the real-device answers when
// GOTV was enabled with tv_enable but no map change has activated it
// yet: tv_record says "TV[0]: Only TV Master can record demos
// instantly." and tv_stoprecord says "GOTV[0] not active.".
var demoFailureMarkers = []string{
	"unknown command",
	"not enabled",
	"not recording",
	"already recording",
	"only tv master",
	"not active",
	"no demo",
	"no such map",
	"failed",
	"error",
	"cannot",
	"can't",
	"invalid",
}

// demoGOTVInactiveMarkers are the rejection substrings that mean GOTV
// itself is not running yet (as opposed to e.g. already recording).
// tv_enable only takes effect on the next map load, so the fix is a
// changelevel, after which tv_record works (verified on a real
// server: manual changelevel, then tv_record recorded a file).
var demoGOTVInactiveMarkers = []string{
	"only tv master",
	"not active",
}

// demoGOTVInactive reports whether output shows GOTV is not active.
func demoGOTVInactive(output string) bool {
	lower := strings.ToLower(output)
	for _, marker := range demoGOTVInactiveMarkers {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}

// demoGOTVActive reports whether tv_status output shows a running
// GOTV master. Empty output proves nothing, and an unknown-command
// answer means this build has no tv_status to poll.
func demoGOTVActive(output string) bool {
	if strings.TrimSpace(output) == "" || demoGOTVInactive(output) {
		return false
	}
	return !strings.Contains(strings.ToLower(output), "unknown command")
}

var demoMapPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_/.-]*$`)

// validDemoMapName reports whether name is safe to interpolate into a
// changelevel command (no spaces or command separators).
func validDemoMapName(name string) bool {
	return len(name) <= 128 && !strings.Contains(name, "..") && demoMapPattern.MatchString(name)
}

// demoCurrentMap resolves the map to reload so GOTV activates: the
// live map from RCON status first, then the +map launch argument.
// It returns "" when neither is known or usable.
func demoCurrentMap(item instance.Instance) string {
	if item.Map != nil {
		if gameMap := strings.TrimSpace(*item.Map); validDemoMapName(gameMap) {
			return gameMap
		}
	}
	for i, arg := range item.Args {
		var gameMap string
		switch {
		case arg == "+map" && i+1 < len(item.Args):
			gameMap = item.Args[i+1]
		case strings.HasPrefix(arg, "+map="):
			gameMap = strings.TrimPrefix(arg, "+map=")
		default:
			continue
		}
		if gameMap = strings.TrimSpace(gameMap); validDemoMapName(gameMap) {
			return gameMap
		}
	}
	return ""
}

// demoStatusShowsMap reports whether RCON status output names the
// given map, i.e. that map has finished loading.
func demoStatusShowsMap(output, gameMap string) bool {
	return gameMap != "" && strings.Contains(strings.ToLower(output), strings.ToLower(gameMap))
}

// demoOutputError returns an error when a demo command's RCON output
// shows the server rejected it; empty or unremarkable output is
// success (CS2 often answers cvar sets and tv_record with little or
// nothing).
func demoOutputError(command, output string) error {
	lower := strings.ToLower(output)
	for _, marker := range demoFailureMarkers {
		if strings.Contains(lower, marker) {
			detail := strings.TrimSpace(output)
			if detail == "" {
				detail = marker
			}
			return fmt.Errorf("%s failed: %s", command, detail)
		}
	}
	return nil
}

// demoRCONFunc runs one RCON command. It is injected so the start
// sequence (including the changelevel retry) is unit-testable
// without a server.
type demoRCONFunc func(command string) (string, error)

// demoRCONError wraps a transport-level RCON failure so the handler
// can map it like execRCON does, distinct from a command the server
// answered but rejected.
type demoRCONError struct{ err error }

func (e *demoRCONError) Error() string { return e.err.Error() }
func (e *demoRCONError) Unwrap() error { return e.err }

// demoPollOptions bounds the wait for a map load after changelevel.
type demoPollOptions struct {
	interval time.Duration
	timeout  time.Duration
}

var defaultDemoPoll = demoPollOptions{interval: time.Second, timeout: 30 * time.Second}

// runDemoStart executes the GOTV start sequence. When tv_record is
// rejected because GOTV is not active yet (tv_enable only applies on
// the next map load), it reloads the current map with changelevel,
// waits for GOTV to come up, and retries tv_record once. Poll
// commands are not included in the returned command list.
func runDemoStart(ctx context.Context, exec demoRCONFunc, item instance.Instance, name string, poll demoPollOptions) (output string, commands []string, mapChanged bool, err error) {
	run := func(command string) (string, error) {
		commands = append(commands, command)
		out, execErr := exec(command)
		if execErr != nil {
			return "", &demoRCONError{err: execErr}
		}
		if outErr := demoOutputError(command, out); outErr != nil {
			return out, outErr
		}
		return out, nil
	}
	for _, command := range demoStartCommands(name)[:2] {
		if _, err := run(command); err != nil {
			return "", commands, false, err
		}
	}
	recordCommand := "tv_record " + name
	output, err = run(recordCommand)
	if err == nil {
		return output, commands, false, nil
	}
	var transportErr *demoRCONError
	if errors.As(err, &transportErr) || !demoGOTVInactive(output) {
		return "", commands, false, err
	}
	// GOTV was enabled but never activated: it needs a map load.
	gameMap := demoCurrentMap(item)
	if gameMap == "" {
		return "", commands, false, fmt.Errorf(
			"%s failed: %s — GOTV is not active yet (tv_enable takes effect after a map change) and the current map is unknown; change the map manually (changelevel <map>) and retry",
			recordCommand, strings.TrimSpace(output))
	}
	changeCommand := "changelevel " + gameMap
	commands = append(commands, changeCommand)
	if changeOutput, changeErr := exec(changeCommand); changeErr == nil {
		if outErr := demoOutputError(changeCommand, changeOutput); outErr != nil {
			return "", commands, false, outErr
		}
	}
	// A transport error here usually just means the map is already
	// unloading; the poll below decides whether GOTV came up.
	waitForDemoGOTV(ctx, exec, gameMap, poll)
	// Re-assert tv_enable in case a config executed on map load
	// turned it back off, then retry the recording once.
	if _, err := run("tv_enable 1"); err != nil {
		return "", commands, true, err
	}
	output, err = run(recordCommand)
	if err != nil {
		if !errors.As(err, &transportErr) && demoGOTVInactive(output) {
			return "", commands, true, fmt.Errorf(
				"%s failed: %s — GOTV is still not active after changelevel %s; check tv_enable and change the map manually, then retry",
				recordCommand, strings.TrimSpace(output), gameMap)
		}
		return "", commands, true, err
	}
	return output, commands, true, nil
}

// waitForDemoGOTV polls tv_status until GOTV reports active or the
// timeout passes. RCON errors while the map loads are expected and
// ignored. Builds without tv_status fall back to polling status for
// the reloaded map. Returning on timeout is not fatal: the caller
// still retries tv_record once and reports its answer.
func waitForDemoGOTV(ctx context.Context, exec demoRCONFunc, gameMap string, poll demoPollOptions) {
	if poll.interval <= 0 {
		poll.interval = time.Second
	}
	deadline := time.Now().Add(poll.timeout)
	for {
		if output, err := exec("tv_status"); err == nil {
			if demoGOTVActive(output) {
				return
			}
			if strings.Contains(strings.ToLower(output), "unknown command") {
				if status, statusErr := exec("status"); statusErr == nil && demoStatusShowsMap(status, gameMap) {
					return
				}
			}
		}
		remaining := time.Until(deadline)
		if remaining <= 0 || ctx.Err() != nil {
			return
		}
		wait := poll.interval
		if wait > remaining {
			wait = remaining
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

func (s *Server) startDemo(w http.ResponseWriter, r *http.Request) {
	item, err := s.manager.Get(r.PathValue("id"))
	if err != nil {
		mapManagerError(w, err)
		return
	}
	var input struct {
		Name string `json:"name"`
	}
	if err := decodeOptionalJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	name := autoDemoName(time.Now())
	if strings.TrimSpace(input.Name) != "" {
		normalized, err := normalizeDemoRecordName(input.Name)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		name = normalized
	}
	if !item.Active() {
		writeError(w, http.StatusConflict, "instance is not running")
		return
	}
	exec := func(command string) (string, error) {
		_, out, execErr := s.manager.RCON(item.ID, command)
		return out, execErr
	}
	output, commands, mapChanged, err := runDemoStart(r.Context(), exec, item, name, defaultDemoPoll)
	if err != nil {
		var transportErr *demoRCONError
		if errors.As(err, &transportErr) {
			switch {
			case errors.Is(err, rcon.ErrCommandTooLong):
				writeError(w, http.StatusBadRequest, transportErr.err.Error())
			case errors.Is(err, process.ErrConflict):
				writeError(w, http.StatusConflict, "instance is not running")
			case errors.Is(err, process.ErrNotFound):
				writeError(w, http.StatusNotFound, "instance not found")
			default:
				writeError(w, http.StatusBadGateway, "RCON is unreachable")
			}
			return
		}
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok": true, "name": name + ".dem", "output": output, "commands": commands,
		"mapChanged": mapChanged,
	})
}

func (s *Server) stopDemo(w http.ResponseWriter, r *http.Request) {
	item, err := s.manager.Get(r.PathValue("id"))
	if err != nil {
		mapManagerError(w, err)
		return
	}
	if !item.Active() {
		writeError(w, http.StatusConflict, "instance is not running")
		return
	}
	output, ok := s.execRCON(w, item.ID, demoStopCommand)
	if !ok {
		return
	}
	if err := demoOutputError(demoStopCommand, output); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "output": output})
}

func (s *Server) downloadDemo(w http.ResponseWriter, r *http.Request) {
	item, err := s.manager.Get(r.PathValue("id"))
	if err != nil {
		mapManagerError(w, err)
		return
	}
	name := r.PathValue("name")
	full, err := resolveDemoPath(item, name)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			writeError(w, http.StatusNotFound, "demo not found")
		} else {
			writeError(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	file, err := os.Open(full)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		writeError(w, http.StatusNotFound, "demo not found")
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	http.ServeContent(w, r, name, info.ModTime(), file)
}

func (s *Server) deleteDemo(w http.ResponseWriter, r *http.Request) {
	item, err := s.manager.Get(r.PathValue("id"))
	if err != nil {
		mapManagerError(w, err)
		return
	}
	full, err := resolveDemoPath(item, r.PathValue("name"))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			writeError(w, http.StatusNotFound, "demo not found")
		} else {
			writeError(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	if err := os.Remove(full); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// setDemoAutoRecord persists the auto-record flag for an instance so the
// frontend can display the state. It does not start or stop a recording.
func (s *Server) setDemoAutoRecord(w http.ResponseWriter, r *http.Request) {
	item, err := s.manager.Get(r.PathValue("id"))
	if err != nil {
		mapManagerError(w, err)
		return
	}
	var input struct {
		Enabled bool `json:"enabled"`
	}
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	s.featuresMu.Lock()
	all := make(map[string]bool)
	if raw, err := os.ReadFile(s.demoAutoPath()); err == nil {
		_ = json.Unmarshal(raw, &all)
	}
	all[item.ID] = input.Enabled
	raw, err := json.MarshalIndent(all, "", "  ")
	if err == nil {
		err = os.MkdirAll(s.dataDir, 0750)
	}
	if err == nil {
		tmp := s.demoAutoPath() + ".tmp"
		if err = os.WriteFile(tmp, append(raw, '\n'), 0600); err == nil {
			err = os.Rename(tmp, s.demoAutoPath())
		}
	}
	s.featuresMu.Unlock()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "autoRecord": input.Enabled})
}
