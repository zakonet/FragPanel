package server

import (
	"encoding/binary"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	runtimepkg "runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zakonet/FragPanel/internal/instance"
	"github.com/zakonet/FragPanel/internal/rcon"
)

func TestValidDemoFileName(t *testing.T) {
	for _, good := range []string{"match.dem", "demo-20270101-120000.dem", "a.b-c_d.dem"} {
		if !validDemoFileName(good) {
			t.Fatalf("validDemoFileName(%q) = false", good)
		}
	}
	for _, bad := range []string{
		"", ".dem", "match.txt", "../match.dem", "sub/match.dem", `sub\match.dem`,
		"..dem", "a..dem", ".hidden.dem", "match.dem ", "match .dem", "/etc/passwd.dem",
	} {
		if validDemoFileName(bad) {
			t.Fatalf("validDemoFileName(%q) = true", bad)
		}
	}
}

func TestNormalizeDemoRecordName(t *testing.T) {
	if name, err := normalizeDemoRecordName("finals"); err != nil || name != "finals" {
		t.Fatalf("name = %q, %v", name, err)
	}
	if name, err := normalizeDemoRecordName("finals.dem"); err != nil || name != "finals" {
		t.Fatalf("name = %q, %v", name, err)
	}
	for _, bad := range []string{"", "a;quit", `a"b`, "../evil", "a/b", "a b", strings.Repeat("a", 65)} {
		if _, err := normalizeDemoRecordName(bad); err == nil {
			t.Fatalf("normalizeDemoRecordName(%q) succeeded", bad)
		}
	}
	if got := autoDemoName(time.Date(2027, 1, 1, 12, 30, 45, 0, time.UTC)); got != "demo-20270101-123045" {
		t.Fatalf("autoDemoName = %q", got)
	}
}

func demoTestServer(t *testing.T) (*Server, instance.Instance, string) {
	t.Helper()
	app, _, err := New(t.TempDir(), "test-password")
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "instance")
	csgo := filepath.Join(dir, "game", "csgo")
	if err := os.MkdirAll(csgo, 0750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(csgo, "match1.dem"), []byte("demo-one"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "root.dem"), []byte("demo-root"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(csgo, "notes.txt"), []byte("nope"), 0644); err != nil {
		t.Fatal(err)
	}
	item, err := app.manager.Create(instance.Instance{Name: "demos", Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	return app, item, dir
}

func demoRequest(id, name, body string) *http.Request {
	request := httptest.NewRequest(http.MethodPost, "/api/instances/"+id+"/demos", strings.NewReader(body))
	request.SetPathValue("id", id)
	if name != "" {
		request.SetPathValue("name", name)
	}
	return request
}

func TestListDownloadDeleteDemo(t *testing.T) {
	app, item, dir := demoTestServer(t)

	list := httptest.NewRecorder()
	app.listDemos(list, demoRequest(item.ID, "", ""))
	if list.Code != http.StatusOK {
		t.Fatalf("list status = %d: %s", list.Code, list.Body.String())
	}
	var listBody struct {
		Demos      []demoEntry `json:"demos"`
		AutoRecord bool        `json:"autoRecord"`
	}
	if err := json.Unmarshal(list.Body.Bytes(), &listBody); err != nil {
		t.Fatal(err)
	}
	if len(listBody.Demos) != 2 || listBody.AutoRecord {
		t.Fatalf("list body = %#v", listBody)
	}
	sizes := map[string]int64{}
	for _, demo := range listBody.Demos {
		sizes[demo.Name] = demo.Size
	}
	if sizes["match1.dem"] != 8 || sizes["root.dem"] != 9 {
		t.Fatalf("demo sizes = %#v", sizes)
	}

	download := httptest.NewRecorder()
	app.downloadDemo(download, demoRequest(item.ID, "match1.dem", ""))
	if download.Code != http.StatusOK || download.Body.String() != "demo-one" {
		t.Fatalf("download = %d %q", download.Code, download.Body.String())
	}
	if disposition := download.Header().Get("Content-Disposition"); !strings.Contains(disposition, `filename="match1.dem"`) {
		t.Fatalf("Content-Disposition = %q", disposition)
	}

	for _, bad := range []string{"../root.dem", "..%2froot.dem", "notes.txt", "missing.dem"} {
		recorder := httptest.NewRecorder()
		app.downloadDemo(recorder, demoRequest(item.ID, bad, ""))
		if recorder.Code == http.StatusOK {
			t.Fatalf("download %q succeeded", bad)
		}
	}

	// A symlink pointing outside the instance must not be served or listed.
	outside := filepath.Join(t.TempDir(), "outside.dem")
	if err := os.WriteFile(outside, []byte("secret"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "game", "csgo", "linked.dem")); err == nil {
		recorder := httptest.NewRecorder()
		app.downloadDemo(recorder, demoRequest(item.ID, "linked.dem", ""))
		if recorder.Code == http.StatusOK {
			t.Fatal("symlinked demo was served")
		}
		for _, demo := range scanDemos(item) {
			if demo.Name == "linked.dem" {
				t.Fatal("symlinked demo was listed")
			}
		}
	}

	deleted := httptest.NewRecorder()
	app.deleteDemo(deleted, demoRequest(item.ID, "root.dem", ""))
	if deleted.Code != http.StatusOK {
		t.Fatalf("delete status = %d: %s", deleted.Code, deleted.Body.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "root.dem")); !os.IsNotExist(err) {
		t.Fatalf("root.dem still exists: %v", err)
	}
	again := httptest.NewRecorder()
	app.deleteDemo(again, demoRequest(item.ID, "root.dem", ""))
	if again.Code != http.StatusNotFound {
		t.Fatalf("second delete status = %d", again.Code)
	}
}

func TestDemoAutoRecordToggle(t *testing.T) {
	app, item, _ := demoTestServer(t)
	recorder := httptest.NewRecorder()
	app.setDemoAutoRecord(recorder, demoRequest(item.ID, "", `{"enabled":true}`))
	if recorder.Code != http.StatusOK {
		t.Fatalf("auto status = %d: %s", recorder.Code, recorder.Body.String())
	}
	if !app.demoAutoRecord(item.ID) {
		t.Fatal("autoRecord flag was not persisted")
	}
	list := httptest.NewRecorder()
	app.listDemos(list, demoRequest(item.ID, "", ""))
	if !strings.Contains(list.Body.String(), `"autoRecord":true`) {
		t.Fatalf("list body missing autoRecord: %s", list.Body.String())
	}
}

func TestStartStopDemoValidation(t *testing.T) {
	app, item, _ := demoTestServer(t)
	bad := httptest.NewRecorder()
	app.startDemo(bad, demoRequest(item.ID, "", `{"name":"x;quit"}`))
	if bad.Code != http.StatusBadRequest {
		t.Fatalf("injected start status = %d", bad.Code)
	}
	stopped := httptest.NewRecorder()
	app.startDemo(stopped, demoRequest(item.ID, "", `{}`))
	if stopped.Code != http.StatusConflict {
		t.Fatalf("start while stopped status = %d", stopped.Code)
	}
	stop := httptest.NewRecorder()
	app.stopDemo(stop, demoRequest(item.ID, "", ""))
	if stop.Code != http.StatusConflict {
		t.Fatalf("stop while stopped status = %d", stop.Code)
	}
}

func TestDemoCommandsAndOutputCheck(t *testing.T) {
	want := []string{"sv_hibernate_when_empty 0", "tv_enable 1", "tv_record finals"}
	got := demoStartCommands("finals")
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("demoStartCommands = %v, want %v", got, want)
	}
	if demoStopCommand != "tv_stoprecord" {
		t.Fatalf("demoStopCommand = %q", demoStopCommand)
	}
	for _, okOutput := range []string{"", "tv_enable = 1", "Recording to finals.dem", "Completed demo, recording time 12.3"} {
		if err := demoOutputError("tv_record finals", okOutput); err != nil {
			t.Errorf("output %q: unexpected error %v", okOutput, err)
		}
	}
	for _, badOutput := range []string{
		"Unknown command 'record'",
		"TV demo recording is not enabled",
		"Not recording a demo.",
		"Already recording a demo",
	} {
		if err := demoOutputError("tv_record finals", badOutput); err == nil {
			t.Errorf("output %q: expected error", badOutput)
		}
	}
}

// fakeDemoRCON answers Source RCON like CS2 (output under the
// sentinel ID) and records every exec command. replies maps a
// command prefix to its output; status refreshes get a status reply.
type fakeDemoRCON struct {
	mu       sync.Mutex
	commands []string
	replies  map[string]string
}

func (f *fakeDemoRCON) setReply(prefix, output string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.replies[prefix] = output
}

func (f *fakeDemoRCON) recorded() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.commands...)
}

func readDemoRCONPacket(conn net.Conn) (rcon.Packet, error) {
	var header [4]byte
	if _, err := io.ReadFull(conn, header[:]); err != nil {
		return rcon.Packet{}, err
	}
	n := int(binary.LittleEndian.Uint32(header[:]))
	data := make([]byte, 4+n)
	copy(data[:4], header[:])
	if _, err := io.ReadFull(conn, data[4:]); err != nil {
		return rcon.Packet{}, err
	}
	return rcon.DecodePacket(data)
}

func startFakeDemoRCON(t *testing.T, fake *fakeDemoRCON) (int, func()) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go func(conn net.Conn) {
				defer conn.Close()
				for {
					packet, err := readDemoRCONPacket(conn)
					if err != nil {
						return
					}
					switch packet.Type {
					case 3: // auth
						_, _ = conn.Write(rcon.EncodePacket(rcon.Packet{ID: packet.ID, Type: 0}))
						_, _ = conn.Write(rcon.EncodePacket(rcon.Packet{ID: packet.ID, Type: 2}))
					case 2: // exec; sentinel follows
						sentinel, err := readDemoRCONPacket(conn)
						if err != nil {
							return
						}
						fake.mu.Lock()
						fake.commands = append(fake.commands, packet.Payload)
						output := ""
						if packet.Payload == "status" {
							output = "hostname: Arena\nmap     : de_dust2\nplayers : 0 humans, 0 bots (10 max)\n"
						}
						for prefix, reply := range fake.replies {
							if strings.HasPrefix(packet.Payload, prefix) {
								output = reply
							}
						}
						fake.mu.Unlock()
						_, _ = conn.Write(rcon.EncodePacket(rcon.Packet{ID: sentinel.ID, Type: 0, Payload: output}))
						_, _ = conn.Write(rcon.EncodePacket(rcon.Packet{ID: sentinel.ID, Type: 0}))
						_, _ = conn.Write(rcon.EncodePacket(rcon.Packet{ID: sentinel.ID, Type: 0, Payload: "\x00\x01"}))
					}
				}
			}(conn)
		}
	}()
	return listener.Addr().(*net.TCPAddr).Port, func() { _ = listener.Close() }
}

func TestStartStopDemoViaGOTV(t *testing.T) {
	if runtimepkg.GOOS == "windows" {
		t.Skip("uses a POSIX shell executable")
	}
	app, _, err := New(t.TempDir(), "test-password")
	if err != nil {
		t.Fatal(err)
	}
	fake := &fakeDemoRCON{replies: map[string]string{
		"tv_record":     "Recording to finals.dem",
		"tv_stoprecord": "Completed demo, recording time 1.0",
	}}
	port, closeFake := startFakeDemoRCON(t, fake)
	defer closeFake()
	defer rcon.CloseAll()
	dir := t.TempDir()
	exe := filepath.Join(dir, "server.sh")
	if err := os.WriteFile(exe, []byte("#!/bin/sh\nwhile :; do sleep 0.1; done\n"), 0700); err != nil {
		t.Fatal(err)
	}
	item, err := app.manager.Create(instance.Instance{
		Name: "demo-live", Dir: dir, Executable: exe, Port: port, RCONPassword: "pw",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.manager.Start(item.ID); err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = app.manager.Stop(item.ID) }()

	start := httptest.NewRecorder()
	app.startDemo(start, demoRequest(item.ID, "", `{"name":"finals"}`))
	if start.Code != http.StatusOK || !strings.Contains(start.Body.String(), `"name":"finals.dem"`) {
		t.Fatalf("start demo = %d %s", start.Code, start.Body.String())
	}
	// Background status refresh also queries cvars over the same
	// RCON; only the demo sequence is asserted, in order.
	var demoCommands []string
	for _, command := range fake.recorded() {
		if strings.HasPrefix(command, "sv_hibernate") || strings.HasPrefix(command, "tv_") {
			demoCommands = append(demoCommands, command)
		}
	}
	want := []string{"sv_hibernate_when_empty 0", "tv_enable 1", "tv_record finals"}
	if strings.Join(demoCommands, "\n") != strings.Join(want, "\n") {
		t.Fatalf("RCON commands = %v, want %v", demoCommands, want)
	}

	stop := httptest.NewRecorder()
	app.stopDemo(stop, demoRequest(item.ID, "", ""))
	if stop.Code != http.StatusOK {
		t.Fatalf("stop demo = %d %s", stop.Code, stop.Body.String())
	}

	// A rejected tv_record (GOTV off / unknown command) must not be
	// reported as ok.
	fake.setReply("tv_record", "Unknown command 'tv_record'")
	rejected := httptest.NewRecorder()
	app.startDemo(rejected, demoRequest(item.ID, "", `{"name":"finals"}`))
	if rejected.Code != http.StatusConflict || strings.Contains(rejected.Body.String(), `"ok":true`) {
		t.Fatalf("rejected start = %d %s, want 409 without ok", rejected.Code, rejected.Body.String())
	}
	fake.setReply("tv_stoprecord", "Not recording a demo.")
	rejectedStop := httptest.NewRecorder()
	app.stopDemo(rejectedStop, demoRequest(item.ID, "", ""))
	if rejectedStop.Code != http.StatusConflict || strings.Contains(rejectedStop.Body.String(), `"ok":true`) {
		t.Fatalf("rejected stop = %d %s, want 409 without ok", rejectedStop.Code, rejectedStop.Body.String())
	}
}
