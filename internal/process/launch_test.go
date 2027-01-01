package process

import (
	"os"
	"path/filepath"
	runtimepkg "runtime"
	"strings"
	"testing"

	"github.com/zakonet/FragPanel/internal/instance"
)

func TestServerEnvPrependsLibraryDirs(t *testing.T) {
	dir := t.TempDir()
	binDir := filepath.Join(dir, "game", "bin", "linuxsteamrt64")
	csgoBinDir := filepath.Join(dir, "game", "csgo", "bin", "linuxsteamrt64")
	for _, d := range []string{binDir, csgoBinDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	base := []string{"PATH=/usr/bin", "LD_LIBRARY_PATH=/opt/lib:" + binDir}
	env := serverEnv(dir, base)
	var got string
	for _, entry := range env {
		if strings.HasPrefix(entry, "LD_LIBRARY_PATH=") {
			got = strings.TrimPrefix(entry, "LD_LIBRARY_PATH=")
		}
	}
	want := strings.Join([]string{binDir, csgoBinDir, "/opt/lib"}, string(os.PathListSeparator))
	if got != want {
		t.Fatalf("LD_LIBRARY_PATH = %q, want %q", got, want)
	}
}

func TestServerEnvWithoutLibraryDirsKeepsBase(t *testing.T) {
	base := []string{"PATH=/usr/bin"}
	env := serverEnv(t.TempDir(), base)
	if len(env) != 1 || env[0] != base[0] {
		t.Fatalf("env = %v, want unchanged %v", env, base)
	}
}

func TestEnsureSteamClientLinks(t *testing.T) {
	if runtimepkg.GOOS != "linux" {
		t.Skip("steamclient links are Linux-only")
	}
	root := t.TempDir()
	home := filepath.Join(root, "home")
	steamcmdDir := filepath.Join(root, "steamcmd")
	for _, sub := range []string{"linux64", "linux32"} {
		if err := os.MkdirAll(filepath.Join(steamcmdDir, sub), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(steamcmdDir, sub, "steamclient.so"), []byte("client"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := ensureSteamClientLinks(home, steamcmdDir); err != nil {
		t.Fatal(err)
	}
	for sdk, sub := range map[string]string{"sdk64": "linux64", "sdk32": "linux32"} {
		dest := filepath.Join(home, ".steam", sdk, "steamclient.so")
		target, err := os.Readlink(dest)
		if err != nil {
			t.Fatalf("%s: %v", dest, err)
		}
		if want := filepath.Join(steamcmdDir, sub, "steamclient.so"); target != want {
			t.Fatalf("%s -> %q, want %q", dest, target, want)
		}
	}
	// Idempotent, and a manually placed regular file is not clobbered.
	if err := ensureSteamClientLinks(home, steamcmdDir); err != nil {
		t.Fatal(err)
	}
	manual := filepath.Join(home, ".steam", "sdk64", "steamclient.so")
	if err := os.Remove(manual); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manual, []byte("manual"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := ensureSteamClientLinks(home, steamcmdDir); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(manual); err != nil || string(data) != "manual" {
		t.Fatalf("manual steamclient.so was clobbered: %q, %v", data, err)
	}
}

func TestSteamCMDDir(t *testing.T) {
	managed := filepath.Join("/data", "steamcmd", "steamcmd.sh")
	if got := steamCMDDir(instance.Instance{SteamCMDPath: "steamcmd"}, managed); got != filepath.Join("/data", "steamcmd") {
		t.Fatalf("managed dir = %q", got)
	}
	custom := filepath.Join("/opt", "steamcmd", "steamcmd.sh")
	if got := steamCMDDir(instance.Instance{SteamCMDPath: custom}, managed); got != filepath.Join("/opt", "steamcmd") {
		t.Fatalf("custom dir = %q", got)
	}
	if got := steamCMDDir(instance.Instance{SteamCMDPath: "steamcmd"}, ""); got != "" {
		t.Fatalf("empty dir = %q", got)
	}
}

func TestEnsureAllowRoundBackupFilesArg(t *testing.T) {
	got := ensureAllowRoundBackupFilesArg([]string{"-dedicated", "-port", "27015"})
	if strings.Join(got, " ") != "-dedicated -port 27015 -allow_round_backup_files" {
		t.Fatalf("got %v", got)
	}
	// Duplicates collapse to one and the input is not modified.
	in := []string{"-allow_round_backup_files", "-dedicated", "-allow_round_backup_files"}
	got = ensureAllowRoundBackupFilesArg(in)
	count := 0
	for _, arg := range got {
		if arg == "-allow_round_backup_files" {
			count++
		}
	}
	if count != 1 || len(in) != 3 || in[0] != "-allow_round_backup_files" {
		t.Fatalf("got %v, input %v", got, in)
	}
	if args := defaultArgs(instance.Instance{Port: 27015}); !strings.Contains(strings.Join(args, " "), "-allow_round_backup_files") {
		t.Fatalf("defaultArgs = %v, want -allow_round_backup_files", args)
	}
}
