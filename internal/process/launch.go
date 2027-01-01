package process

import (
	"os"
	"path/filepath"
	runtimepkg "runtime"
	"strings"

	"github.com/zakonet/FragPanel/internal/instance"
)

// The CS2 dedicated server binary does not find its own shared libraries
// (libv8.so and friends live in game/bin/linuxsteamrt64) unless
// LD_LIBRARY_PATH points there. Valve's game/cs2.sh wrapper exports that
// before exec'ing the binary; the panel launches the binary directly, so it
// must set up the same environment or startup dies with:
//
//	FATAL ERROR: CAppSystemDict:Unable to load module server
//	... libserver.so: libv8.so: cannot open shared object file
//
// The server also dlopen's ~/.steam/sdk64/steamclient.so, which SteamCMD
// ships as <steamcmd>/linux64/steamclient.so but never links into place.

// serverEnv returns base with the instance's library directories prepended
// to LD_LIBRARY_PATH. Directories that do not exist are skipped, and an
// existing LD_LIBRARY_PATH is preserved after the instance directories.
func serverEnv(dir string, base []string) []string {
	var libDirs []string
	for _, rel := range []string{
		filepath.Join("game", "bin", "linuxsteamrt64"),
		filepath.Join("game", "csgo", "bin", "linuxsteamrt64"),
	} {
		candidate := filepath.Join(dir, rel)
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			libDirs = append(libDirs, candidate)
		}
	}
	if len(libDirs) == 0 {
		return base
	}
	env := make([]string, 0, len(base)+1)
	existing := ""
	for _, entry := range base {
		if strings.HasPrefix(entry, "LD_LIBRARY_PATH=") {
			existing = strings.TrimPrefix(entry, "LD_LIBRARY_PATH=")
			continue
		}
		env = append(env, entry)
	}
	parts := append([]string{}, libDirs...)
	for _, part := range filepath.SplitList(existing) {
		if part == "" {
			continue
		}
		duplicate := false
		for _, libDir := range libDirs {
			if part == libDir {
				duplicate = true
				break
			}
		}
		if !duplicate {
			parts = append(parts, part)
		}
	}
	return append(env, "LD_LIBRARY_PATH="+strings.Join(parts, string(os.PathListSeparator)))
}

// applyVACArg enforces the instance VAC switch on the launch arguments:
// insecure instances get exactly one -insecure (VAC off), secured
// instances have any hand-written -insecure stripped so the switch in
// the panel is the single source of truth. The input slice is not
// modified.
func applyVACArg(args []string, insecure bool) []string {
	out := make([]string, 0, len(args)+1)
	for _, arg := range args {
		if arg == "-insecure" {
			continue
		}
		out = append(out, arg)
	}
	if insecure {
		out = append(out, "-insecure")
	}
	return out
}

// allowRoundBackupFilesArg permits mp_backup_restore_load_file to
// load per-round backup files (referee round redo). CS2 refuses the
// restore without it, so it is part of the default launch arguments.
const allowRoundBackupFilesArg = "-allow_round_backup_files"

// ensureAllowRoundBackupFilesArg normalizes launch arguments to carry
// exactly one -allow_round_backup_files, so instances created before
// it became a default (or with hand-written args) still get working
// round-backup restore. The input slice is not modified.
func ensureAllowRoundBackupFilesArg(args []string) []string {
	out := make([]string, 0, len(args)+1)
	for _, arg := range args {
		if arg == allowRoundBackupFilesArg {
			continue
		}
		out = append(out, arg)
	}
	return append(out, allowRoundBackupFilesArg)
}

// steamCMDDir resolves the directory that contains the SteamCMD install
// (with its linux32/linux64 subdirectories) for an instance, preferring an
// explicitly configured path over the panel-managed install.
func steamCMDDir(i instance.Instance, managed string) string {
	if i.SteamCMDPath != "" && i.SteamCMDPath != "steamcmd" && strings.ContainsRune(i.SteamCMDPath, os.PathSeparator) {
		return filepath.Dir(i.SteamCMDPath)
	}
	if managed != "" {
		return filepath.Dir(managed)
	}
	return ""
}

// ensureSteamClientLinks links SteamCMD's steamclient.so into
// ~/.steam/sdk64 (and sdk32), where the CS2 server looks for it. Missing
// sources are skipped; an existing regular file is left alone so a manually
// installed client is never clobbered.
func ensureSteamClientLinks(home, steamcmdDir string) error {
	if runtimepkg.GOOS != "linux" || home == "" || steamcmdDir == "" {
		return nil
	}
	for _, pair := range [][2]string{{"sdk64", "linux64"}, {"sdk32", "linux32"}} {
		source := filepath.Join(steamcmdDir, pair[1], "steamclient.so")
		if info, err := os.Stat(source); err != nil || !info.Mode().IsRegular() {
			continue
		}
		destDir := filepath.Join(home, ".steam", pair[0])
		if err := os.MkdirAll(destDir, 0o755); err != nil {
			return err
		}
		dest := filepath.Join(destDir, "steamclient.so")
		if info, err := os.Lstat(dest); err == nil {
			if info.Mode()&os.ModeSymlink == 0 {
				continue
			}
			if target, err := os.Readlink(dest); err == nil && target == source {
				continue
			}
			if err := os.Remove(dest); err != nil {
				return err
			}
		}
		if err := os.Symlink(source, dest); err != nil {
			return err
		}
	}
	return nil
}
