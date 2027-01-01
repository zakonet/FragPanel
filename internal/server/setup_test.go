package server

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zakonet/FragPanel/internal/instance"
)

func TestApplySetupUnwritableDirectoryErrorIncludesGuidance(t *testing.T) {
	parent := filepath.Join(t.TempDir(), "parent-file")
	if err := os.WriteFile(parent, []byte("file"), 0600); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(parent, "match-1")

	_, err := (&Server{}).applySetup(instance.Instance{Dir: dir}, setupInput{
		Hostname: "Arena", Map: "de_dust2", MaxPlayers: 10,
	})
	if err == nil {
		t.Fatal("applySetup() error = nil, want directory creation failure")
	}
	var pathErr *os.PathError
	if !errors.As(err, &pathErr) {
		t.Fatalf("applySetup() error does not wrap an os.PathError: %v", err)
	}
	message := err.Error()
	for _, expected := range []string{dir, "面板进程没有写入权限", "/var/lib/fragpanel/<名称>", "chown 给面板服务用户", "ReadWritePaths", "systemctl edit fragpanel", "重启面板"} {
		if !strings.Contains(message, expected) {
			t.Errorf("applySetup() error missing %q: %s", expected, message)
		}
	}
}

func TestSetupArgsIncludeRoundBackupFiles(t *testing.T) {
	args := setupArgs(instance.Instance{Port: 27015}, setupInput{Map: "de_dust2", MaxPlayers: 10})
	found := 0
	for _, arg := range args {
		if arg == "-allow_round_backup_files" {
			found++
		}
	}
	if found != 1 {
		t.Fatalf("setupArgs = %v, want exactly one -allow_round_backup_files", args)
	}
}
