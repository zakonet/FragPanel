package process

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Shared game files: only the first instance downloads CS2 (~60 GB).
// Later instances get a symlink farm into that install instead of a
// second copy, so creating a server is instant and one SteamCMD
// update of the shared install applies to every instance.
//
// The farm mirrors the shared tree with real directories only where
// per-instance state lives, and symlinks everywhere else:
//
//	<instance>/                     real (demos, backups land here)
//	  game/                         real
//	    bin/  core/  ...            symlink -> shared
//	    csgo/                       real
//	      pak01.vpk  maps/  ...     symlink -> shared
//	      cfg/                      real, copied once (per-instance config)
//	      addons/                   real, empty (per-instance plugins)
//	      logs/                     real, empty (per-instance logs)
//	      gameinfo.gi               real copy (MetaMod patch is per-instance)
//	  content/  steamapps/  ...     symlink -> shared (workshop shared)
//
// Whole-directory symlinks keep farm creation O(entries in three
// directories), not O(files in the install). Refreshing the farm
// (before start and after a shared update) links entries the update
// added and drops links whose shared target vanished; real files
// (cfg, gameinfo.gi, demos) are never overwritten or removed.

// sharedRealDirs are the farm directories that must be real so
// per-instance writes stay isolated.
var sharedRealDirs = map[string]bool{
	"":                 true,
	"game":             true,
	"game/csgo":        true,
	"game/csgo/cfg":    true,
	"game/csgo/addons": true,
	"game/csgo/logs":   true,
}

// sharedPrivateEntry reports whether a game/csgo entry is
// per-instance runtime state that must not be linked from the
// shared install (demos, round backups, logs).
func sharedPrivateEntry(name string) bool {
	lower := strings.ToLower(name)
	return strings.HasSuffix(lower, ".dem") ||
		strings.HasSuffix(lower, ".log") ||
		strings.HasPrefix(lower, "backup")
}

// syncSharedFarm creates or refreshes the symlink farm at dir
// pointing into sharedDir. It is idempotent and never touches real
// files already present in dir.
func syncSharedFarm(sharedDir, dir string) error {
	sharedAbs, err := filepath.Abs(sharedDir)
	if err != nil {
		return err
	}
	dirAbs, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	if sharedAbs == dirAbs {
		return fmt.Errorf("shared directory and instance directory are the same: %s", dir)
	}
	if info, err := os.Stat(filepath.Join(sharedAbs, "game")); err != nil || !info.IsDir() {
		return fmt.Errorf("shared install %q has no game directory", sharedDir)
	}
	for rel := range sharedRealDirs {
		if err := os.MkdirAll(filepath.Join(dirAbs, filepath.FromSlash(rel)), 0750); err != nil {
			return err
		}
	}
	// Link every entry of the three real parent directories.
	for _, parent := range []string{"", "game", "game/csgo"} {
		if err := syncSharedLevel(sharedAbs, dirAbs, parent); err != nil {
			return err
		}
	}
	// cfg is copied once (defaults present, edits stay private);
	// refresh never overwrites an existing cfg file.
	if err := copyTreeIfAbsent(
		filepath.Join(sharedAbs, "game", "csgo", "cfg"),
		filepath.Join(dirAbs, "game", "csgo", "cfg"),
	); err != nil {
		return err
	}
	// gameinfo.gi is a real copy: installing MetaMod patches it, and
	// that choice is per-instance.
	if err := copyFileIfAbsent(
		filepath.Join(sharedAbs, "game", "csgo", "gameinfo.gi"),
		filepath.Join(dirAbs, "game", "csgo", "gameinfo.gi"),
	); err != nil {
		return err
	}
	return nil
}

func syncSharedLevel(sharedAbs, dirAbs, parent string) error {
	sharedParent := filepath.Join(sharedAbs, filepath.FromSlash(parent))
	dirParent := filepath.Join(dirAbs, filepath.FromSlash(parent))
	entries, err := os.ReadDir(sharedParent)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	seen := make(map[string]bool, len(entries))
	for _, entry := range entries {
		rel := entry.Name()
		if parent != "" {
			rel = parent + "/" + entry.Name()
		}
		seen[entry.Name()] = true
		if sharedRealDirs[rel] {
			continue
		}
		if parent == "game/csgo" && (entry.Name() == "gameinfo.gi" || sharedPrivateEntry(entry.Name())) {
			continue
		}
		target := filepath.Join(sharedParent, entry.Name())
		link := filepath.Join(dirParent, entry.Name())
		if info, err := os.Lstat(link); err == nil {
			if info.Mode()&os.ModeSymlink == 0 {
				// A real file/dir the user or server created;
				// never clobber it.
				continue
			}
			if current, err := os.Readlink(link); err == nil && current == target {
				continue
			}
			if err := os.Remove(link); err != nil {
				return err
			}
		} else if !os.IsNotExist(err) {
			return err
		}
		if err := os.Symlink(target, link); err != nil {
			return fmt.Errorf("link shared game file %s: %w", rel, err)
		}
	}
	// Drop farm links whose shared entry disappeared in an update.
	existing, err := os.ReadDir(dirParent)
	if err != nil {
		return err
	}
	for _, entry := range existing {
		if seen[entry.Name()] || entry.Type()&os.ModeSymlink == 0 {
			continue
		}
		link := filepath.Join(dirParent, entry.Name())
		target, err := os.Readlink(link)
		if err != nil {
			continue
		}
		if target == filepath.Join(sharedParent, entry.Name()) {
			if err := os.Remove(link); err != nil {
				return err
			}
		}
	}
	return nil
}

func copyTreeIfAbsent(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if !info.IsDir() {
		return nil
	}
	return filepath.WalkDir(src, func(current string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(src, current)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if entry.IsDir() {
			return os.MkdirAll(target, 0750)
		}
		if entry.Type()&os.ModeSymlink != 0 || !entry.Type().IsRegular() {
			return nil
		}
		return copyFileIfAbsent(current, target)
	})
}

func copyFileIfAbsent(src, dst string) error {
	if _, err := os.Lstat(dst); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer in.Close()
	info, err := in.Stat()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0750); err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, info.Mode().Perm())
	if err != nil {
		if os.IsExist(err) {
			return nil
		}
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		_ = os.Remove(dst)
		return err
	}
	return out.Close()
}

// sharedBaseDirLocked finds an installed CS2 tree other instances
// can link to: a base instance's own directory, or the shared
// directory a farm instance already points at. The caller holds
// m.mu. excludeID is the instance looking for a base.
func (m *Manager) sharedBaseDirLocked(excludeID string) string {
	for _, rt := range m.items {
		other := rt.instance
		if other.ID == excludeID {
			continue
		}
		base := other.Dir
		if other.SharedDir != "" {
			base = other.SharedDir
		}
		if base == "" {
			continue
		}
		probe := other
		probe.Dir = base
		probe.Executable = ""
		if _, err := executable(probe); err == nil {
			return base
		}
	}
	return ""
}

// ensureSharedFarmLocked links instance rt to a shared install when
// it has no CS2 files of its own. It reports whether the instance
// is usable afterwards. The caller holds m.mu; farm creation is a
// handful of symlinks, so holding the lock is fine.
func (m *Manager) ensureSharedFarmLocked(rt *runtime) bool {
	i := rt.instance
	if _, err := executable(i); err == nil {
		if i.SharedDir != "" {
			// Refresh so files a shared update added appear.
			if err := syncSharedFarm(i.SharedDir, i.Dir); err != nil {
				m.appendLocked(rt, "warning: refresh shared game files: "+err.Error())
			}
		}
		return true
	}
	base := i.SharedDir
	if base == "" {
		base = m.sharedBaseDirLocked(i.ID)
	}
	if base == "" {
		return false
	}
	if err := syncSharedFarm(base, i.Dir); err != nil {
		m.appendLocked(rt, "link shared game files failed: "+err.Error())
		return false
	}
	if rt.instance.SharedDir != base {
		rt.instance.SharedDir = base
		_ = m.persistLocked()
	}
	m.appendLocked(rt, "using shared game files from "+base+" (no download needed)")
	_, err := executable(rt.instance)
	return err == nil
}
