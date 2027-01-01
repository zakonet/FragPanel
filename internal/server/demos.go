package server

import (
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
var demoFailureMarkers = []string{
	"unknown command",
	"not enabled",
	"not recording",
	"already recording",
	"no demo",
	"failed",
	"error",
	"cannot",
	"can't",
	"invalid",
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
	commands := demoStartCommands(name)
	var output string
	for _, command := range commands {
		var ok bool
		output, ok = s.execRCON(w, item.ID, command)
		if !ok {
			return
		}
		if err := demoOutputError(command, output); err != nil {
			writeError(w, http.StatusConflict, err.Error())
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok": true, "name": name + ".dem", "output": output, "commands": commands,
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
