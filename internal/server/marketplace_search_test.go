package server

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func makePluginZip(t *testing.T, names ...string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, n := range names {
		w, err := zw.Create(n)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte("dll")); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestExtractPluginZipLayouts(t *testing.T) {
	cases := []struct {
		name  string
		files []string
		want  string
	}{
		{"addons", []string{"addons/counterstrikesharp/plugins/MatchZy/MatchZy.dll"}, "addons/counterstrikesharp/plugins/MatchZy/MatchZy.dll"},
		{"counterstrikesharp", []string{"counterstrikesharp/plugins/CS2-SimpleAdmin/CS2-SimpleAdmin.dll"}, "addons/counterstrikesharp/plugins/CS2-SimpleAdmin/CS2-SimpleAdmin.dll"},
		{"wrapped", []string{"K4-System/plugins/K4-System/K4-System.dll"}, "addons/counterstrikesharp/plugins/K4-System/K4-System.dll"},
		{"pluginfolder", []string{"MyPlugin/MyPlugin.dll"}, "addons/counterstrikesharp/plugins/MyPlugin/MyPlugin.dll"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			names, err := extractPluginZip(makePluginZip(t, tc.files...), dir)
			if err != nil {
				t.Fatal(err)
			}
			if len(names) != 1 {
				t.Fatalf("plugin names = %v", names)
			}
			if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(tc.want))); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestPickPluginAsset(t *testing.T) {
	assets := []releaseAsset{
		{Name: "MatchZy-0.9.3-with-cssharp-linux.zip", Size: 70 << 20},
		{Name: "MatchZy-0.9.3-with-cssharp-windows.zip", Size: 69 << 20},
		{Name: "MatchZy-0.9.3.zip", Size: 17 << 20},
	}
	got := pickPluginAsset(assets)
	if got == nil || got.Name != "MatchZy-0.9.3.zip" {
		t.Fatalf("picked %+v", got)
	}
	if pickPluginAsset([]releaseAsset{{Name: "WeaponPaints-Website.zip"}}) != nil {
		t.Fatal("website asset should be skipped")
	}
}

func TestEnsureMatchZyMusicDefaults(t *testing.T) {
	dir := t.TempDir()
	if err := ensureMatchZyMusicDefaults(dir); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "cfg", "MatchZy", "live_override.cfg")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range matchZyMusicDefaults {
		if !bytes.Contains(data, []byte(want)) {
			t.Fatalf("missing %q in %q", want, data)
		}
	}
	// Idempotent and preserves user values.
	if err := os.WriteFile(path, []byte("mp_round_restart_delay 7\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := ensureMatchZyMusicDefaults(dir); err != nil {
		t.Fatal(err)
	}
	data, _ = os.ReadFile(path)
	if bytes.Contains(data, []byte("mp_round_restart_delay 10")) {
		t.Fatalf("user value overwritten: %q", data)
	}
	if !bytes.Contains(data, []byte("mp_win_panel_display_time 5")) {
		t.Fatalf("missing win panel default: %q", data)
	}
}
