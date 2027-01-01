package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/zakonet/FragPanel/internal/configfiles"
	"github.com/zakonet/FragPanel/internal/instance"
	"github.com/zakonet/FragPanel/internal/process"
)

// decodeOptionalJSON decodes a JSON body that may be empty.
func decodeOptionalJSON(r *http.Request, dest any) error {
	defer r.Body.Close()
	err := json.NewDecoder(io.LimitReader(r.Body, 2<<20)).Decode(dest)
	if errors.Is(err, io.EOF) {
		return nil
	}
	return err
}

// decodeJSONLarge is decodeJSON with a much larger cap, for backup payloads
// that embed config file contents.
func decodeJSONLarge(r *http.Request, dest any) error {
	defer r.Body.Close()
	return json.NewDecoder(io.LimitReader(r.Body, 128<<20)).Decode(dest)
}

// portInUse reports whether any instance other than excludeID is
// configured on port.
func (s *Server) portInUse(port int, excludeID string) bool {
	for _, item := range s.manager.List() {
		if item.ID != excludeID && item.Port == port {
			return true
		}
	}
	return false
}

// freePort returns the first port >= start not used by any instance other
// than excludeID.
func (s *Server) freePort(start int, excludeID string) (int, bool) {
	used := make(map[int]bool)
	for _, item := range s.manager.List() {
		if item.ID != excludeID {
			used[item.Port] = true
		}
	}
	for port := start; port <= 65535; port++ {
		if port >= 1 && !used[port] {
			return port, true
		}
	}
	return 0, false
}

// removeArgPair drops every occurrence of flag and its following value.
func removeArgPair(args []string, flag string) []string {
	out := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		if args[i] == flag {
			i++ // also skip the value, if any
			continue
		}
		out = append(out, args[i])
	}
	return out
}

// setArgPair replaces the value of the first flag occurrence, or appends
// flag+value when the flag is absent and appendIfMissing is true.
func setArgPair(args []string, flag, value string, appendIfMissing bool) []string {
	out := append([]string(nil), args...)
	for i := 0; i < len(out); i++ {
		if out[i] == flag {
			if i+1 < len(out) {
				out[i+1] = value
			} else {
				out = append(out, value)
			}
			return out
		}
	}
	if appendIfMissing {
		out = append(out, flag, value)
	}
	return out
}

// dirState reports whether path exists, whether it is a non-empty directory,
// and whether it exists as something other than a directory.
func dirState(path string) (exists, nonEmpty, notDir bool, err error) {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, false, false, nil
	}
	if err != nil {
		return false, false, false, err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return true, false, true, nil
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return true, false, false, err
	}
	return true, len(entries) > 0, false, nil
}

// uniqueSiblingDir returns base+suffix, or base+suffix2, suffix3, ... — the
// first candidate that does not exist as a non-empty directory or a file.
func uniqueSiblingDir(base, suffix string) (string, error) {
	for n := 1; ; n++ {
		candidate := base + suffix
		if n > 1 {
			candidate = fmt.Sprintf("%s%s%d", base, suffix, n)
		}
		_, nonEmpty, notDir, err := dirState(candidate)
		if err != nil {
			return "", err
		}
		if !nonEmpty && !notDir {
			return candidate, nil
		}
	}
}

func copyRegularFile(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// copyConfigFiles copies allowed config files from srcDir/game/csgo/cfg to
// the same relative location under dstDir. Symlinks and files over 1 MiB are
// skipped; at most 1000 files are copied.
func copyConfigFiles(srcDir, dstDir string) error {
	srcRoot := filepath.Join(srcDir, "game", "csgo", "cfg")
	if info, err := os.Lstat(srcRoot); err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return nil // nothing to copy
	}
	dstRoot, err := safeInstanceDir(dstDir, "game/csgo/cfg", true)
	if err != nil {
		return err
	}
	copied := 0
	return filepath.WalkDir(srcRoot, func(current string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		if entry.Type()&os.ModeSymlink != 0 {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(srcRoot, current)
		if err != nil || rel == "." {
			return nil
		}
		if entry.IsDir() {
			return os.MkdirAll(filepath.Join(dstRoot, rel), 0750)
		}
		if copied >= 1000 || !configfiles.Allowed(entry.Name()) {
			return nil
		}
		info, err := entry.Info()
		if err != nil || !info.Mode().IsRegular() || info.Size() > configfiles.MaxFileSize {
			return nil
		}
		target := filepath.Join(dstRoot, rel)
		if err := os.MkdirAll(filepath.Dir(target), 0750); err != nil {
			return err
		}
		if err := copyRegularFile(current, target, 0600); err != nil {
			return err
		}
		copied++
		return nil
	})
}

const pluginCopyLimit int64 = 500 << 20

// copyPluginTree copies the CounterStrikeSharp plugins tree (including
// disabled/) from srcDir to dstDir, skipping symlinks and enforcing a total
// size cap.
func copyPluginTree(srcDir, dstDir string) error {
	rel := "game/csgo/addons/counterstrikesharp/plugins"
	srcRoot := filepath.Join(srcDir, filepath.FromSlash(rel))
	if info, err := os.Lstat(srcRoot); err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return nil // nothing to copy
	}
	dstRoot, err := safeInstanceDir(dstDir, rel, true)
	if err != nil {
		return err
	}
	var total int64
	return filepath.WalkDir(srcRoot, func(current string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		if entry.Type()&os.ModeSymlink != 0 {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		relPath, err := filepath.Rel(srcRoot, current)
		if err != nil || relPath == "." {
			return nil
		}
		if entry.IsDir() {
			return os.MkdirAll(filepath.Join(dstRoot, relPath), 0750)
		}
		info, err := entry.Info()
		if err != nil || !info.Mode().IsRegular() {
			return nil
		}
		total += info.Size()
		if total > pluginCopyLimit {
			return fmt.Errorf("plugin tree exceeds %d bytes", pluginCopyLimit)
		}
		target := filepath.Join(dstRoot, relPath)
		if err := os.MkdirAll(filepath.Dir(target), 0750); err != nil {
			return err
		}
		return copyRegularFile(current, target, info.Mode().Perm())
	})
}

func (s *Server) cloneInstance(w http.ResponseWriter, r *http.Request) {
	source, err := s.manager.Get(r.PathValue("id"))
	if err != nil {
		mapManagerError(w, err)
		return
	}
	var input struct {
		Name            string `json:"name"`
		Dir             string `json:"dir"`
		Port            int    `json:"port"`
		CopyConfigFiles *bool  `json:"copyConfigFiles"`
		CopyPlugins     *bool  `json:"copyPlugins"`
	}
	if err := decodeOptionalJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	copyConfig := input.CopyConfigFiles == nil || *input.CopyConfigFiles
	copyPlugins := input.CopyPlugins != nil && *input.CopyPlugins

	name := strings.TrimSpace(input.Name)
	if name == "" {
		name = source.Name + " 副本"
	}
	dir := strings.TrimSpace(input.Dir)
	if dir == "" {
		dir, err = uniqueSiblingDir(source.Dir, "-copy")
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
	} else {
		_, nonEmpty, notDir, err := dirState(dir)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if nonEmpty || notDir {
			writeError(w, http.StatusConflict, "target directory already exists and is not empty")
			return
		}
	}
	port := input.Port
	if port == 0 {
		var ok bool
		port, ok = s.freePort(source.Port+1, "")
		if !ok {
			writeError(w, http.StatusBadRequest, "no free port available")
			return
		}
	} else if port < 1 || port > 65535 {
		writeError(w, http.StatusBadRequest, "port must be between 1 and 65535")
		return
	}

	args := removeArgPair(source.Args, "+sv_setsteamaccount")
	args = setArgPair(args, "-port", strconv.Itoa(port), false)
	created, err := s.manager.Create(instance.Instance{
		Name: name, Dir: dir, Executable: source.Executable, Args: args,
		Port: port, RCONPassword: source.RCONPassword, GSLT: "",
		SteamCMDPath: source.SteamCMDPath, Insecure: source.Insecure,
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	rollback := func(err error) {
		_ = s.manager.Delete(created.ID)
		_ = os.RemoveAll(dir)
		writeError(w, http.StatusInternalServerError, err.Error())
	}
	if err := os.MkdirAll(dir, 0750); err != nil {
		rollback(err)
		return
	}
	if copyConfig {
		if err := copyConfigFiles(source.Dir, dir); err != nil {
			rollback(err)
			return
		}
	}
	if copyPlugins {
		if err := copyPluginTree(source.Dir, dir); err != nil {
			rollback(err)
			return
		}
	}
	writeJSON(w, http.StatusCreated, created.Public())
}

func (s *Server) searchLogs(w http.ResponseWriter, r *http.Request) {
	lines, err := s.manager.Logs(r.PathValue("id"))
	if err != nil {
		mapManagerError(w, err)
		return
	}
	limit := 200
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			limit = parsed
		}
	}
	if limit > 1000 {
		limit = 1000
	}
	query := strings.ToLower(r.URL.Query().Get("q"))
	matched := make([]process.LogLine, 0, len(lines))
	for _, line := range lines {
		if query == "" || strings.Contains(strings.ToLower(line.Line), query) {
			matched = append(matched, line)
		}
	}
	total := len(matched)
	if total > limit {
		matched = matched[total-limit:]
	}
	writeJSON(w, http.StatusOK, map[string]any{"lines": matched, "total": total})
}
