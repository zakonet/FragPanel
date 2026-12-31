package server

import (
	"encoding/json"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zakonet/FragPanel/internal/instance"
)

func TestChecklistContentsAndInstanceConfiguration(t *testing.T) {
	app, _, err := New(t.TempDir(), "test-password")
	if err != nil {
		t.Fatal(err)
	}
	handler := app.Handler()
	cookie := loginCookie(t, handler, "test-password")
	checklist := func() map[string]checklistItem {
		t.Helper()
		response := apiRequest(handler, cookie, http.MethodGet, "/api/checklist", "")
		if response.Code != http.StatusOK {
			t.Fatalf("checklist status = %d: %s", response.Code, response.Body.String())
		}
		var body struct {
			Items []checklistItem `json:"items"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		var raw struct {
			Items []map[string]json.RawMessage `json:"items"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &raw); err != nil {
			t.Fatal(err)
		}
		wantIDs := []string{"os_arch", "libs32", "steamcmd", "disk", "instances", "gslt", "rcon", "ports", "firewall"}
		if len(body.Items) != len(wantIDs) {
			t.Fatalf("checklist has %d items, want %d", len(body.Items), len(wantIDs))
		}
		byID := make(map[string]checklistItem, len(body.Items))
		for index, item := range body.Items {
			if _, ok := raw.Items[index]["hint"]; !ok {
				t.Errorf("item %q is missing the hint field", item.ID)
			}
			if item.Label == "" || item.Detail == "" {
				t.Errorf("item %q has an empty label or detail: %+v", item.ID, item)
			}
			if item.Status != "ok" && item.Status != "warn" && item.Status != "fail" {
				t.Errorf("item %q has invalid status %q", item.ID, item.Status)
			}
			byID[item.ID] = item
		}
		for _, id := range wantIDs {
			if _, ok := byID[id]; !ok {
				t.Errorf("checklist is missing item %q", id)
			}
		}
		return byID
	}

	items := checklist()
	for _, id := range []string{"instances", "gslt", "rcon"} {
		if items[id].Status != "warn" {
			t.Errorf("empty-instance %s status = %q, want warn", id, items[id].Status)
		}
	}
	created, err := app.manager.Create(instance.Instance{
		Name: "ready", Dir: filepath.Join(t.TempDir(), "ready"), Port: 27111,
		GSLT: "test-token", RCONPassword: "test-rcon",
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.ID == "" {
		t.Fatal("manager did not assign an instance id")
	}
	items = checklist()
	for _, id := range []string{"instances", "gslt", "rcon"} {
		if items[id].Status != "ok" {
			t.Errorf("configured %s status = %q, want ok", id, items[id].Status)
		}
	}
}

func TestDiskChecklistStatusThresholds(t *testing.T) {
	const gb = uint64(1024 * 1024 * 1024)
	cases := []struct {
		name   string
		bytes  uint64
		known  bool
		status string
	}{
		{name: "unknown", known: false, status: "warn"},
		{name: "below 20 GB", bytes: 19 * gb, known: true, status: "fail"},
		{name: "below 80 GB", bytes: 79 * gb, known: true, status: "warn"},
		{name: "80 GB and above", bytes: 80 * gb, known: true, status: "ok"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			status, detail := diskChecklistStatus(test.bytes, test.known)
			if status != test.status || detail == "" {
				t.Fatalf("diskChecklistStatus = (%q, %q), want status %q and detail", status, detail, test.status)
			}
		})
	}
	if _, detail := diskChecklistStatus(0, false); detail == "" {
		t.Fatal("unknown disk status has no detail")
	}
}

func TestCheckInstancePorts(t *testing.T) {
	listener, err := net.ListenPacket("udp", ":0")
	if err != nil {
		t.Fatal(err)
	}
	occupiedPort := listener.LocalAddr().(*net.UDPAddr).Port
	occupiedInstance := instance.Instance{Name: "occupied", Port: occupiedPort, Status: "stopped"}
	status, detail := checkInstancePorts([]instance.Instance{occupiedInstance, occupiedInstance})
	if status != "fail" || !strings.Contains(detail, "端口重复") {
		t.Fatalf("duplicate ports = (%q, %q), want fail with duplicate detail", status, detail)
	}
	status, detail = checkInstancePorts([]instance.Instance{{Name: "occupied", Port: occupiedPort, Status: "stopped"}})
	if status != "fail" || !strings.Contains(detail, "被其它程序占用") {
		t.Fatalf("occupied stopped port = (%q, %q), want fail", status, detail)
	}
	status, detail = checkInstancePorts([]instance.Instance{{Name: "running", Port: occupiedPort, Status: "running"}})
	if status != "ok" || !strings.Contains(detail, "预期") {
		t.Fatalf("occupied running port = (%q, %q), want ok", status, detail)
	}
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	status, detail = checkInstancePorts([]instance.Instance{{Name: "not-listening", Port: occupiedPort, Status: "running"}})
	if status != "warn" || !strings.Contains(detail, "可能未监听") {
		t.Fatalf("bindable running port = (%q, %q), want warn", status, detail)
	}
	if status, _ := checkInstancePorts(nil); status != "warn" {
		t.Fatalf("no-instance port status = %q, want warn", status)
	}
}
