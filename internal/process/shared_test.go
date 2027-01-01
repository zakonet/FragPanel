package process

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/zakonet/FragPanel/internal/instance"
	"github.com/zakonet/FragPanel/internal/store"
)

func fakeInstall(t *testing.T, dir string) {
	t.Helper()
	files := map[string]string{
		"game/bin/linuxsteamrt64/cs2":            "binary",
		"game/csgo/pak01.vpk":                    "pak",
		"game/csgo/gameinfo.gi":                  "gameinfo",
		"game/csgo/cfg/server.cfg":               "hostname shared",
		"game/csgo/cfg/gamemode_competitive.cfg": "cfg",
		"game/csgo/addons/metamod/plugin.so":     "plugin",
		"game/csgo/logs/server.log":              "log",
		"game/csgo/match.dem":                    "demo",
		"content/core/pak01.vpk":                 "core",
		"steamapps/appmanifest_730.acf":          "manifest",
	}
	for rel, content := range files {
		full := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSyncSharedFarm(t *testing.T) {
	shared := t.TempDir()
	fakeInstall(t, shared)
	dir := filepath.Join(t.TempDir(), "match-2")
	if err := syncSharedFarm(shared, dir); err != nil {
		t.Fatal(err)
	}
	// Bulk content is linked, not copied.
	for _, rel := range []string{"game/bin", "game/csgo/pak01.vpk", "content", "steamapps"} {
		info, err := os.Lstat(filepath.Join(dir, filepath.FromSlash(rel)))
		if err != nil || info.Mode()&os.ModeSymlink == 0 {
			t.Fatalf("%s should be a symlink: %v %v", rel, info, err)
		}
	}
	// cfg and gameinfo.gi are real copies; addons/logs start empty.
	for _, rel := range []string{"game/csgo/cfg/server.cfg", "game/csgo/gameinfo.gi"} {
		info, err := os.Lstat(filepath.Join(dir, filepath.FromSlash(rel)))
		if err != nil || info.Mode()&os.ModeSymlink != 0 {
			t.Fatalf("%s should be a real copy: %v %v", rel, info, err)
		}
	}
	for _, rel := range []string{"game/csgo/addons", "game/csgo/logs"} {
		entries, err := os.ReadDir(filepath.Join(dir, filepath.FromSlash(rel)))
		if err != nil || len(entries) != 0 {
			t.Fatalf("%s should exist empty: %v %v", rel, entries, err)
		}
	}
	if _, err := os.Lstat(filepath.Join(dir, "game/csgo/match.dem")); !os.IsNotExist(err) {
		t.Fatal("shared demos must not be linked")
	}
	// Editing the farm cfg does not touch the shared install, and a
	// refresh preserves the edit while linking newly added files.
	cfg := filepath.Join(dir, "game/csgo/cfg/server.cfg")
	if err := os.WriteFile(cfg, []byte("hostname mine"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(shared, "game/csgo/newmap.vpk"), []byte("new"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(shared, "game/csgo/pak01.vpk")); err != nil {
		t.Fatal(err)
	}
	if err := syncSharedFarm(shared, dir); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(cfg); string(data) != "hostname mine" {
		t.Fatalf("cfg edit lost on refresh: %s", data)
	}
	if data, _ := os.ReadFile(filepath.Join(shared, "game/csgo/cfg/server.cfg")); string(data) != "hostname shared" {
		t.Fatalf("shared cfg modified: %s", data)
	}
	if _, err := os.Lstat(filepath.Join(dir, "game/csgo/newmap.vpk")); err != nil {
		t.Fatal("new shared file not linked on refresh")
	}
	if _, err := os.Lstat(filepath.Join(dir, "game/csgo/pak01.vpk")); !os.IsNotExist(err) {
		t.Fatal("stale link not dropped on refresh")
	}
}

func TestSecondInstanceLinksSharedInsteadOfDownloading(t *testing.T) {
	dataDir := t.TempDir()
	s, err := store.New(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	m, err := NewManager(s)
	if err != nil {
		t.Fatal(err)
	}
	baseDir := filepath.Join(t.TempDir(), "match-1")
	fakeInstall(t, baseDir)
	if _, err := m.Create(instance.Instance{Name: "match-1", Dir: baseDir, Port: 27015}); err != nil {
		t.Fatal(err)
	}
	secondDir := filepath.Join(t.TempDir(), "match-2")
	second, err := m.Create(instance.Instance{Name: "match-2", Dir: secondDir, Port: 27016})
	if err != nil {
		t.Fatal(err)
	}
	// UpdateFiles is what quick-create install=true calls; with a
	// shared install present it must link, not run SteamCMD.
	updated, err := m.UpdateFiles(second.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.SharedDir != baseDir || updated.Status != "stopped" {
		t.Fatalf("expected linked shared instance, got %+v", updated)
	}
	if _, err := executable(updated); err != nil {
		t.Fatalf("linked instance has no executable: %v", err)
	}
}
