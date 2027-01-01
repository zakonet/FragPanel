package process

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/zakonet/FragPanel/internal/instance"
	"github.com/zakonet/FragPanel/internal/store"
)

func TestRemoveArgPairValue(t *testing.T) {
	st, err := store.New(filepath.Join(t.TempDir(), "data"))
	if err != nil {
		t.Fatal(err)
	}
	manager, err := NewManager(st)
	if err != nil {
		t.Fatal(err)
	}
	item, err := manager.Create(instance.Instance{
		Name: "ws", Dir: t.TempDir(),
		Args: []string{"-dedicated", "+host_workshop_map", "999", "+host_workshop_collection=555", "+map", "de_dust2"},
	})
	if err != nil {
		t.Fatal(err)
	}
	// A non-matching value leaves the args untouched.
	removed, err := manager.RemoveArgPairValue(item.ID, "+host_workshop_map", "12345")
	if err != nil || removed {
		t.Fatalf("non-matching remove = %v, %v", removed, err)
	}
	removed, err = manager.RemoveArgPairValue(item.ID, "+host_workshop_map", "999")
	if err != nil || !removed {
		t.Fatalf("remove map = %v, %v", removed, err)
	}
	removed, err = manager.RemoveArgPairValue(item.ID, "+host_workshop_collection", "555")
	if err != nil || !removed {
		t.Fatalf("remove collection (= form) = %v, %v", removed, err)
	}
	got, err := manager.Get(item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(got.Args, " ") != "-dedicated +map de_dust2" {
		t.Fatalf("args = %v", got.Args)
	}
	if _, err := manager.RemoveArgPairValue("missing", "+host_workshop_map", "999"); err != ErrNotFound {
		t.Fatalf("missing instance error = %v, want ErrNotFound", err)
	}
}
