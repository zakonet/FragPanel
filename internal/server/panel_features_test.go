package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func decodeBody(t *testing.T, recorder *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode body %q: %v", recorder.Body.String(), err)
	}
	return out
}

func createTestInstance(t *testing.T, handler http.Handler, cookie *http.Cookie, body string) map[string]any {
	t.Helper()
	recorder := apiRequest(handler, cookie, http.MethodPost, "/api/instances", body)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("create instance: %d %s", recorder.Code, recorder.Body.String())
	}
	return decodeBody(t, recorder)
}

func TestCronParseAndNext(t *testing.T) {
	for _, expr := range []string{"* * * * *", "*/15 2-4 * * 1,3,5", "0 0 29 2 *", "0 0 * * 7", "30 3 1-5/2 6 *"} {
		if _, err := parseCron(expr); err != nil {
			t.Errorf("parseCron(%q): %v", expr, err)
		}
	}
	for _, expr := range []string{"61 * * * *", "* * * *", "*/0 * * * *", "5-2 * * * *", "a b c d e", "0 24 * * *", "0 0 0 * *", "0 0 * 13 *", "0 0 * * 8", ""} {
		if _, err := parseCron(expr); err == nil {
			t.Errorf("parseCron(%q) unexpectedly succeeded", expr)
		}
	}
	loc := time.Local
	spec, _ := parseCron("30 3 * * *")
	next := spec.next(time.Date(2027, 1, 1, 3, 30, 0, 0, loc))
	if want := time.Date(2027, 1, 2, 3, 30, 0, 0, loc); !next.Equal(want) {
		t.Errorf("daily next = %v, want %v", next, want)
	}
	spec, _ = parseCron("*/15 * * * *")
	next = spec.next(time.Date(2027, 1, 1, 10, 7, 30, 0, loc))
	if want := time.Date(2027, 1, 1, 10, 15, 0, 0, loc); !next.Equal(want) {
		t.Errorf("step next = %v, want %v", next, want)
	}
	spec, _ = parseCron("0 0 29 2 *")
	next = spec.next(time.Date(2027, 3, 1, 0, 0, 0, 0, loc))
	if want := time.Date(2028, 2, 29, 0, 0, 0, 0, loc); !next.Equal(want) {
		t.Errorf("leap next = %v, want %v", next, want)
	}
	// dom/dow OR semantics: 13th OR Friday.
	spec, _ = parseCron("0 0 13 * 5")
	friday12 := time.Date(2027, 2, 12, 0, 0, 0, 0, loc) // Friday
	monday13 := time.Date(2027, 9, 13, 0, 0, 0, 0, loc) // Monday
	if friday12.Weekday() != time.Friday || monday13.Weekday() != time.Monday {
		t.Fatalf("test dates wrong: %v %v", friday12.Weekday(), monday13.Weekday())
	}
	if !spec.matches(friday12) || !spec.matches(monday13) {
		t.Errorf("OR semantics failed: fri12=%v mon13=%v", spec.matches(friday12), spec.matches(monday13))
	}
	if spec.matches(time.Date(2027, 2, 11, 0, 0, 0, 0, loc)) {
		t.Errorf("Thursday 11th should not match")
	}
	// dow 7 == Sunday.
	spec, _ = parseCron("0 0 * * 7")
	if !spec.matches(time.Date(2027, 1, 3, 0, 0, 0, 0, loc)) { // Sunday
		t.Errorf("dow 7 should match Sunday")
	}
}

func TestCloneDefaultsAndCopy(t *testing.T) {
	app, _, err := New(t.TempDir(), "test-password")
	if err != nil {
		t.Fatal(err)
	}
	handler := app.Handler()
	cookie := loginCookie(t, handler, "test-password")
	root := t.TempDir()
	srcDir := filepath.Join(root, "src")
	cfgDir := filepath.Join(srcDir, "game", "csgo", "cfg")
	if err := os.MkdirAll(filepath.Join(cfgDir, "sub"), 0750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfgDir, "server.cfg"), []byte("hostname x\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfgDir, "sub", "extra.txt"), []byte("hi"), 0600); err != nil {
		t.Fatal(err)
	}
	_ = os.Symlink(filepath.Join(cfgDir, "server.cfg"), filepath.Join(cfgDir, "link.cfg"))
	pluginDir := filepath.Join(srcDir, "game", "csgo", "addons", "counterstrikesharp", "plugins")
	if err := os.MkdirAll(filepath.Join(pluginDir, "PlugA"), 0750); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(pluginDir, "disabled", "PlugB"), 0750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pluginDir, "PlugA", "a.dll"), []byte("dll"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pluginDir, "disabled", "PlugB", "b.dll"), []byte("dll"), 0644); err != nil {
		t.Fatal(err)
	}
	body := fmt.Sprintf(`{"name":"src","dir":%q,"port":27015,"gslt":"TOKEN","rconPassword":"secret","args":["-dedicated","-port","27015","+sv_setsteamaccount","TOKEN","+map","de_dust2"]}`, srcDir)
	source := createTestInstance(t, handler, cookie, body)
	srcID := source["id"].(string)

	if got := apiRequest(handler, nil, http.MethodPost, "/api/instances/"+srcID+"/clone", ""); got.Code != http.StatusUnauthorized {
		t.Fatalf("clone without auth = %d", got.Code)
	}
	cloned := apiRequest(handler, cookie, http.MethodPost, "/api/instances/"+srcID+"/clone", "")
	if cloned.Code != http.StatusCreated {
		t.Fatalf("clone: %d %s", cloned.Code, cloned.Body.String())
	}
	clone := decodeBody(t, cloned)
	if clone["name"] != "src 副本" || clone["dir"] != srcDir+"-copy" || clone["port"] != float64(27016) {
		t.Fatalf("clone defaults: %v", clone)
	}
	if clone["gslt"] != "" {
		t.Fatalf("clone gslt not cleared: %v", clone["gslt"])
	}
	argsJSON, _ := json.Marshal(clone["args"])
	if strings.Contains(string(argsJSON), "sv_setsteamaccount") || strings.Contains(string(argsJSON), "TOKEN") {
		t.Fatalf("clone args still contain GSLT: %s", argsJSON)
	}
	if !strings.Contains(string(argsJSON), `"27016"`) {
		t.Fatalf("clone args -port not updated: %s", argsJSON)
	}
	if _, err := os.Stat(filepath.Join(srcDir+"-copy", "game", "csgo", "cfg", "server.cfg")); err != nil {
		t.Fatalf("cfg not copied: %v", err)
	}
	if _, err := os.Stat(filepath.Join(srcDir+"-copy", "game", "csgo", "cfg", "sub", "extra.txt")); err != nil {
		t.Fatalf("nested cfg not copied: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(srcDir+"-copy", "game", "csgo", "cfg", "link.cfg")); !os.IsNotExist(err) {
		t.Fatalf("symlink should be skipped, err=%v", err)
	}
	if _, err := os.Stat(filepath.Join(srcDir+"-copy", "game", "csgo", "addons")); !os.IsNotExist(err) {
		t.Fatalf("plugins copied despite default false")
	}

	second := apiRequest(handler, cookie, http.MethodPost, "/api/instances/"+srcID+"/clone", `{"copyPlugins":true,"copyConfigFiles":false}`)
	if second.Code != http.StatusCreated {
		t.Fatalf("second clone: %d %s", second.Code, second.Body.String())
	}
	clone2 := decodeBody(t, second)
	if clone2["dir"] != srcDir+"-copy2" || clone2["port"] != float64(27017) {
		t.Fatalf("second clone defaults: %v", clone2)
	}
	if _, err := os.Stat(filepath.Join(srcDir+"-copy2", "game", "csgo", "addons", "counterstrikesharp", "plugins", "disabled", "PlugB", "b.dll")); err != nil {
		t.Fatalf("disabled plugin not copied: %v", err)
	}
	if _, err := os.Stat(filepath.Join(srcDir+"-copy2", "game", "csgo", "cfg", "server.cfg")); !os.IsNotExist(err) {
		t.Fatalf("cfg copied despite copyConfigFiles=false")
	}

	conflict := apiRequest(handler, cookie, http.MethodPost, "/api/instances/"+srcID+"/clone", fmt.Sprintf(`{"dir":%q}`, srcDir))
	if conflict.Code != http.StatusConflict {
		t.Fatalf("clone into non-empty dir = %d %s", conflict.Code, conflict.Body.String())
	}
	badPort := apiRequest(handler, cookie, http.MethodPost, "/api/instances/"+srcID+"/clone", `{"port":70000}`)
	if badPort.Code != http.StatusBadRequest {
		t.Fatalf("clone bad port = %d", badPort.Code)
	}
}

func TestScheduleCRUDAndRunDue(t *testing.T) {
	dataDir := t.TempDir()
	app, _, err := New(dataDir, "test-password")
	if err != nil {
		t.Fatal(err)
	}
	handler := app.Handler()
	cookie := loginCookie(t, handler, "test-password")
	item := createTestInstance(t, handler, cookie, fmt.Sprintf(`{"name":"sched","dir":%q,"port":27015}`, filepath.Join(t.TempDir(), "srv")))
	id := item["id"].(string)

	if got := apiRequest(handler, nil, http.MethodGet, "/api/schedules", ""); got.Code != http.StatusUnauthorized {
		t.Fatalf("schedules without auth = %d", got.Code)
	}
	for name, body := range map[string]string{
		"bad cron":       fmt.Sprintf(`{"instanceId":%q,"name":"x","cron":"61 * * * *","action":"restart","enabled":true}`, id),
		"rcon no cmd":    fmt.Sprintf(`{"instanceId":%q,"name":"x","cron":"* * * * *","action":"rcon","enabled":true}`, id),
		"rcon semicolon": fmt.Sprintf(`{"instanceId":%q,"name":"x","cron":"* * * * *","action":"rcon","command":"say hi; quit","enabled":true}`, id),
		"bad instance":   `{"instanceId":"nope","name":"x","cron":"* * * * *","action":"restart","enabled":true}`,
		"bad action":     fmt.Sprintf(`{"instanceId":%q,"name":"x","cron":"* * * * *","action":"explode","enabled":true}`, id),
	} {
		if got := apiRequest(handler, cookie, http.MethodPost, "/api/schedules", body); got.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d %s", name, got.Code, got.Body.String())
		}
	}
	created := apiRequest(handler, cookie, http.MethodPost, "/api/schedules",
		fmt.Sprintf(`{"instanceId":%q,"name":"nightly","cron":"37 4 9 6 *","action":"rcon","command":"say hi","enabled":true}`, id))
	if created.Code != http.StatusCreated {
		t.Fatalf("create schedule: %d %s", created.Code, created.Body.String())
	}
	schedule := decodeBody(t, created)
	scheduleID := schedule["id"].(string)
	if schedule["nextRunAt"] == nil || schedule["lastRunAt"] != nil {
		t.Fatalf("schedule times: %v", schedule)
	}

	list := decodeBody(t, apiRequest(handler, cookie, http.MethodGet, "/api/schedules", ""))
	if schedules := list["schedules"].([]any); len(schedules) != 1 {
		t.Fatalf("list schedules = %v", list)
	}
	updated := apiRequest(handler, cookie, http.MethodPut, "/api/schedules/"+scheduleID,
		fmt.Sprintf(`{"instanceId":%q,"name":"renamed","cron":"37 4 9 6 *","action":"stop","enabled":true}`, id))
	if updated.Code != http.StatusOK || decodeBody(t, updated)["name"] != "renamed" {
		t.Fatalf("update schedule: %d %s", updated.Code, updated.Body.String())
	}
	if got := apiRequest(handler, cookie, http.MethodPut, "/api/schedules/unknown",
		fmt.Sprintf(`{"instanceId":%q,"name":"x","cron":"* * * * *","action":"stop","enabled":true}`, id)); got.Code != http.StatusNotFound {
		t.Fatalf("update unknown schedule = %d", got.Code)
	}

	// Fire at the matching minute; a second call in the same minute must not
	// re-fire (lastRunAt stays at the first instant).
	fireAt := time.Date(2027, 6, 9, 4, 37, 10, 0, time.Local)
	app.runDueSchedules(fireAt)
	app.runDueSchedules(fireAt.Add(20 * time.Second))
	list = decodeBody(t, apiRequest(handler, cookie, http.MethodGet, "/api/schedules", ""))
	entry := list["schedules"].([]any)[0].(map[string]any)
	if entry["lastResult"] != "ok" {
		t.Fatalf("lastResult = %v", entry["lastResult"])
	}
	lastRun, err := time.Parse(time.RFC3339, entry["lastRunAt"].(string))
	if err != nil || !lastRun.Equal(fireAt) {
		t.Fatalf("lastRunAt = %v err=%v, want %v", entry["lastRunAt"], err, fireAt)
	}

	// Persistence across restart.
	restarted, _, err := New(dataDir, "ignored")
	if err != nil {
		t.Fatal(err)
	}
	rHandler := restarted.Handler()
	rCookie := loginCookie(t, rHandler, "test-password")
	list = decodeBody(t, apiRequest(rHandler, rCookie, http.MethodGet, "/api/schedules", ""))
	if schedules := list["schedules"].([]any); len(schedules) != 1 {
		t.Fatalf("persisted schedules = %v", list)
	}

	deleted := apiRequest(handler, cookie, http.MethodDelete, "/api/schedules/"+scheduleID, "")
	if deleted.Code != http.StatusOK {
		t.Fatalf("delete schedule: %d", deleted.Code)
	}
	if got := apiRequest(handler, cookie, http.MethodDelete, "/api/schedules/"+scheduleID, ""); got.Code != http.StatusNotFound {
		t.Fatalf("delete again = %d", got.Code)
	}
}

func TestLogSearch(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a POSIX shell executable")
	}
	app, _, err := New(t.TempDir(), "test-password")
	if err != nil {
		t.Fatal(err)
	}
	handler := app.Handler()
	cookie := loginCookie(t, handler, "test-password")
	dir := t.TempDir()
	exe := filepath.Join(dir, "server.sh")
	script := "#!/bin/sh\necho Hello World\necho 'error: boom'\necho HELLO again\nwhile :; do sleep 0.1; done\n"
	if err := os.WriteFile(exe, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	item := createTestInstance(t, handler, cookie, fmt.Sprintf(`{"name":"logs","dir":%q,"executable":%q,"port":27015}`, dir, exe))
	id := item["id"].(string)
	if got := apiRequest(handler, cookie, http.MethodPost, "/api/instances/"+id+"/start", ""); got.Code != http.StatusOK {
		t.Fatalf("start: %d %s", got.Code, got.Body.String())
	}
	defer apiRequest(handler, cookie, http.MethodPost, "/api/instances/"+id+"/stop", "")

	var result map[string]any
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		result = decodeBody(t, apiRequest(handler, cookie, http.MethodGet, "/api/instances/"+id+"/logs/search?q=hello", ""))
		if result["total"] == float64(2) {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if result["total"] != float64(2) || len(result["lines"].([]any)) != 2 {
		t.Fatalf("q=hello: %v", result)
	}
	boom := decodeBody(t, apiRequest(handler, cookie, http.MethodGet, "/api/instances/"+id+"/logs/search?q=BOOM", ""))
	if boom["total"] != float64(1) {
		t.Fatalf("q=BOOM: %v", boom)
	}
	all := decodeBody(t, apiRequest(handler, cookie, http.MethodGet, "/api/instances/"+id+"/logs/search", ""))
	if all["total"].(float64) < 3 {
		t.Fatalf("q empty: %v", all)
	}
	limited := decodeBody(t, apiRequest(handler, cookie, http.MethodGet, "/api/instances/"+id+"/logs/search?q=hello&limit=1", ""))
	if limited["total"] != float64(2) || len(limited["lines"].([]any)) != 1 {
		t.Fatalf("limit=1: %v", limited)
	}
	if got := apiRequest(handler, cookie, http.MethodGet, "/api/instances/unknown/logs/search", ""); got.Code != http.StatusNotFound {
		t.Fatalf("unknown instance search = %d", got.Code)
	}
}

func TestWorkshopApplyArgs(t *testing.T) {
	dataDir := t.TempDir()
	app, _, err := New(dataDir, "test-password")
	if err != nil {
		t.Fatal(err)
	}
	handler := app.Handler()
	cookie := loginCookie(t, handler, "test-password")
	item := createTestInstance(t, handler, cookie, fmt.Sprintf(`{"name":"ws","dir":%q,"port":27015,"args":["-dedicated"]}`, filepath.Join(t.TempDir(), "srv")))
	id := item["id"].(string)

	if got := apiRequest(handler, cookie, http.MethodPost, "/api/instances/"+id+"/workshop", `{"workshopId":"12a3"}`); got.Code != http.StatusBadRequest {
		t.Fatalf("bad workshop id = %d", got.Code)
	}
	if got := apiRequest(handler, cookie, http.MethodPost, "/api/instances/"+id+"/workshop", `{"workshopId":"123","kind":"banana"}`); got.Code != http.StatusBadRequest {
		t.Fatalf("bad kind = %d", got.Code)
	}
	added := apiRequest(handler, cookie, http.MethodPost, "/api/instances/"+id+"/workshop", `{"workshopId":"12345","name":"Mirage"}`)
	if added.Code != http.StatusOK {
		t.Fatalf("add workshop: %d %s", added.Code, added.Body.String())
	}
	result := decodeBody(t, added)
	if result["applied"] != true {
		t.Fatalf("applied = %v (%v)", result["applied"], result["message"])
	}
	// The workshop map is remembered on the instance, not in launch
	// args (a +host_workshop_map launch arg hangs CS2); a stock
	// +map is ensured for boot.
	got := decodeBody(t, apiRequest(handler, cookie, http.MethodGet, "/api/instances/"+id, ""))
	argsJSON, _ := json.Marshal(got["args"])
	if strings.Contains(string(argsJSON), "host_workshop") || !strings.Contains(string(argsJSON), `"+map","de_dust2"`) {
		t.Fatalf("args after apply: %s", argsJSON)
	}
	if got["workshopMapId"] != "12345" || got["workshopMapName"] != "Mirage" {
		t.Fatalf("workshop fields = %v %v", got["workshopMapId"], got["workshopMapName"])
	}
	// Replacing with another map updates the remembered map.
	apiRequest(handler, cookie, http.MethodPost, "/api/instances/"+id+"/workshop", `{"workshopId":"999"}`)
	got = decodeBody(t, apiRequest(handler, cookie, http.MethodGet, "/api/instances/"+id, ""))
	if got["workshopMapId"] != "999" {
		t.Fatalf("workshopMapId after replace = %v", got["workshopMapId"])
	}
	apiRequest(handler, cookie, http.MethodPost, "/api/instances/"+id+"/workshop", `{"workshopId":"555","kind":"collection","apply":false}`)
	list := decodeBody(t, apiRequest(handler, cookie, http.MethodGet, "/api/instances/"+id+"/workshop", ""))
	if items := list["items"].([]any); len(items) != 3 {
		t.Fatalf("workshop items = %v", list)
	}
	deleted := decodeBody(t, apiRequest(handler, cookie, http.MethodDelete, "/api/instances/"+id+"/workshop/999", ""))
	if items := deleted["items"].([]any); len(items) != 2 {
		t.Fatalf("after delete = %v", deleted)
	}
	// Deleting the applied map must also remove +host_workshop_map
	// from the launch args, or the next start hosts it again.
	if deleted["argsCleaned"] != true {
		t.Fatalf("argsCleaned = %v, want true", deleted["argsCleaned"])
	}
	got = decodeBody(t, apiRequest(handler, cookie, http.MethodGet, "/api/instances/"+id, ""))
	argsJSON, _ = json.Marshal(got["args"])
	if strings.Contains(string(argsJSON), "host_workshop_map") || strings.Contains(string(argsJSON), `"999"`) {
		t.Fatalf("args after workshop delete still reference deleted map: %s", argsJSON)
	}

	restarted, _, err := New(dataDir, "ignored")
	if err != nil {
		t.Fatal(err)
	}
	rHandler := restarted.Handler()
	rCookie := loginCookie(t, rHandler, "test-password")
	list = decodeBody(t, apiRequest(rHandler, rCookie, http.MethodGet, "/api/instances/"+id+"/workshop", ""))
	if items := list["items"].([]any); len(items) != 2 {
		t.Fatalf("persisted workshop = %v", list)
	}
}

func TestSharePublicStatus(t *testing.T) {
	dataDir := t.TempDir()
	app, _, err := New(dataDir, "test-password")
	if err != nil {
		t.Fatal(err)
	}
	handler := app.Handler()
	cookie := loginCookie(t, handler, "test-password")
	dir := filepath.Join(t.TempDir(), "srv")
	item := createTestInstance(t, handler, cookie, fmt.Sprintf(`{"name":"shared","dir":%q,"port":27099,"gslt":"TOKEN","rconPassword":"secret"}`, dir))
	id := item["id"].(string)

	state := decodeBody(t, apiRequest(handler, cookie, http.MethodGet, "/api/instances/"+id+"/share", ""))
	if state["enabled"] != false {
		t.Fatalf("initial share state = %v", state)
	}
	created := decodeBody(t, apiRequest(handler, cookie, http.MethodPost, "/api/instances/"+id+"/share", ""))
	token := created["token"].(string)
	if created["path"] != "/status/"+token {
		t.Fatalf("share path = %v", created["path"])
	}
	raw, err := os.ReadFile(filepath.Join(dataDir, "shares.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), token) {
		t.Fatalf("shares.json contains raw token")
	}
	public := apiRequest(handler, nil, http.MethodGet, "/api/public/status/"+token, "")
	if public.Code != http.StatusOK {
		t.Fatalf("public status: %d %s", public.Code, public.Body.String())
	}
	body := decodeBody(t, public)
	if body["name"] != "shared" || body["status"] != "stopped" || body["port"] != float64(27099) {
		t.Fatalf("public body = %v", body)
	}
	for _, key := range []string{"dir", "gslt", "rconPassword", "args", "id", "executable", "steamcmdPath"} {
		if _, present := body[key]; present {
			t.Fatalf("public body leaks %q: %v", key, body)
		}
	}
	if got := apiRequest(handler, nil, http.MethodGet, "/api/public/status/wrong-token", ""); got.Code != http.StatusNotFound {
		t.Fatalf("wrong token = %d", got.Code)
	}
	// Regenerating invalidates the old token.
	second := decodeBody(t, apiRequest(handler, cookie, http.MethodPost, "/api/instances/"+id+"/share", ""))
	if got := apiRequest(handler, nil, http.MethodGet, "/api/public/status/"+token, ""); got.Code != http.StatusNotFound {
		t.Fatalf("old token after regenerate = %d", got.Code)
	}
	token2 := second["token"].(string)
	if got := apiRequest(handler, nil, http.MethodGet, "/api/public/status/"+token2, ""); got.Code != http.StatusOK {
		t.Fatalf("new token = %d", got.Code)
	}
	if got := apiRequest(handler, cookie, http.MethodDelete, "/api/instances/"+id+"/share", ""); got.Code != http.StatusOK {
		t.Fatalf("delete share = %d", got.Code)
	}
	if got := apiRequest(handler, nil, http.MethodGet, "/api/public/status/"+token2, ""); got.Code != http.StatusNotFound {
		t.Fatalf("token after delete = %d", got.Code)
	}
	state = decodeBody(t, apiRequest(handler, cookie, http.MethodGet, "/api/instances/"+id+"/share", ""))
	if state["enabled"] != false {
		t.Fatalf("share state after delete = %v", state)
	}
}

func TestBackupImportRestore(t *testing.T) {
	app, _, err := New(t.TempDir(), "test-password")
	if err != nil {
		t.Fatal(err)
	}
	handler := app.Handler()
	cookie := loginCookie(t, handler, "test-password")
	root := t.TempDir()
	srcDir := filepath.Join(root, "src")
	cfgDir := filepath.Join(srcDir, "game", "csgo", "cfg")
	if err := os.MkdirAll(cfgDir, 0750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfgDir, "server.cfg"), []byte("hostname arena\n"), 0600); err != nil {
		t.Fatal(err)
	}
	item := createTestInstance(t, handler, cookie, fmt.Sprintf(
		`{"name":"arena","dir":%q,"port":27015,"gslt":"TOKEN","rconPassword":"secret","args":["-dedicated","-port","27015"]}`, srcDir))
	id := item["id"].(string)
	apiRequest(handler, cookie, http.MethodPost, "/api/schedules",
		fmt.Sprintf(`{"instanceId":%q,"name":"nightly","cron":"30 3 * * *","action":"restart","enabled":false}`, id))
	apiRequest(handler, cookie, http.MethodPost, "/api/instances/"+id+"/workshop", `{"workshopId":"12345","apply":false}`)

	backupResp := apiRequest(handler, cookie, http.MethodGet, "/api/instances/"+id+"/backup", "")
	if backupResp.Code != http.StatusOK {
		t.Fatalf("backup: %d %s", backupResp.Code, backupResp.Body.String())
	}
	if disposition := backupResp.Header().Get("Content-Disposition"); !strings.Contains(disposition, "attachment") {
		t.Fatalf("Content-Disposition = %q", disposition)
	}
	backup := decodeBody(t, backupResp)
	if backup["version"] != float64(1) {
		t.Fatalf("backup version = %v", backup["version"])
	}
	backupInstance := backup["instance"].(map[string]any)
	if backupInstance["rconPassword"] != "secret" || backupInstance["gslt"] != "TOKEN" {
		t.Fatalf("backup secrets missing: %v", backupInstance)
	}
	if files := backup["configFiles"].([]any); len(files) != 1 {
		t.Fatalf("backup configFiles = %v", backup["configFiles"])
	}
	if schedules := backup["schedules"].([]any); len(schedules) != 1 {
		t.Fatalf("backup schedules = %v", backup["schedules"])
	}
	if workshop := backup["workshop"].([]any); len(workshop) != 1 {
		t.Fatalf("backup workshop = %v", backup["workshop"])
	}

	// Import creates a restored copy.
	importBody, _ := json.Marshal(map[string]any{"backup": backup})
	imported := apiRequest(handler, cookie, http.MethodPost, "/api/instances/import-backup", string(importBody))
	if imported.Code != http.StatusCreated {
		t.Fatalf("import: %d %s", imported.Code, imported.Body.String())
	}
	restored := decodeBody(t, imported)
	if restored["id"] == id || restored["dir"] != srcDir+"-restored" || restored["port"] != float64(27016) {
		t.Fatalf("imported instance = %v", restored)
	}
	content, err := os.ReadFile(filepath.Join(srcDir+"-restored", "game", "csgo", "cfg", "server.cfg"))
	if err != nil || string(content) != "hostname arena\n" {
		t.Fatalf("restored cfg = %q err=%v", content, err)
	}
	newID := restored["id"].(string)
	list := decodeBody(t, apiRequest(handler, cookie, http.MethodGet, "/api/schedules", ""))
	found := false
	for _, entry := range list["schedules"].([]any) {
		if entry.(map[string]any)["instanceId"] == newID {
			found = true
		}
	}
	if !found {
		t.Fatalf("imported schedule missing: %v", list)
	}
	workshop := decodeBody(t, apiRequest(handler, cookie, http.MethodGet, "/api/instances/"+newID+"/workshop", ""))
	if items := workshop["items"].([]any); len(items) != 1 {
		t.Fatalf("imported workshop = %v", workshop)
	}

	// Path traversal in configFiles is rejected.
	evil := decodeBody(t, backupResp)
	evil["configFiles"] = []any{map[string]any{"path": "game/csgo/cfg/../../evil.cfg", "content": "x"}}
	evilBody, _ := json.Marshal(map[string]any{"backup": evil})
	if got := apiRequest(handler, cookie, http.MethodPost, "/api/instances/import-backup", string(evilBody)); got.Code != http.StatusBadRequest {
		t.Fatalf("traversal import = %d %s", got.Code, got.Body.String())
	}

	// Restore onto another stopped instance keeps its dir.
	otherDir := filepath.Join(root, "other")
	other := createTestInstance(t, handler, cookie, fmt.Sprintf(`{"name":"other","dir":%q,"port":27100}`, otherDir))
	otherID := other["id"].(string)
	// The backup carries port 27015, still used by the original
	// instance: restore must reject the conflict, not silently leave
	// two instances on one port.
	restoreBody, _ := json.Marshal(map[string]any{"backup": backup})
	if conflict := apiRequest(handler, cookie, http.MethodPost, "/api/instances/"+otherID+"/restore", string(restoreBody)); conflict.Code != http.StatusConflict {
		t.Fatalf("restore with conflicting port = %d %s, want 409", conflict.Code, conflict.Body.String())
	}
	unchanged := decodeBody(t, apiRequest(handler, cookie, http.MethodGet, "/api/instances/"+otherID, ""))
	if unchanged["name"] != "other" || unchanged["port"] != float64(27100) {
		t.Fatalf("conflicting restore modified instance: %v", unchanged)
	}
	backup["instance"].(map[string]any)["port"] = float64(27101)
	restoreBody, _ = json.Marshal(map[string]any{"backup": backup})
	restoredResp := apiRequest(handler, cookie, http.MethodPost, "/api/instances/"+otherID+"/restore", string(restoreBody))
	if restoredResp.Code != http.StatusOK {
		t.Fatalf("restore: %d %s", restoredResp.Code, restoredResp.Body.String())
	}
	restoredOther := decodeBody(t, restoredResp)
	if restoredOther["name"] != "arena" || restoredOther["dir"] != otherDir || restoredOther["port"] != float64(27101) {
		t.Fatalf("restored other = %v", restoredOther)
	}
	content, err = os.ReadFile(filepath.Join(otherDir, "game", "csgo", "cfg", "server.cfg"))
	if err != nil || string(content) != "hostname arena\n" {
		t.Fatalf("restore cfg = %q err=%v", content, err)
	}
}

func TestRestoreRunningConflict(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a POSIX shell executable")
	}
	app, _, err := New(t.TempDir(), "test-password")
	if err != nil {
		t.Fatal(err)
	}
	handler := app.Handler()
	cookie := loginCookie(t, handler, "test-password")
	dir := t.TempDir()
	exe := filepath.Join(dir, "server.sh")
	if err := os.WriteFile(exe, []byte("#!/bin/sh\nwhile :; do sleep 0.1; done\n"), 0700); err != nil {
		t.Fatal(err)
	}
	item := createTestInstance(t, handler, cookie, fmt.Sprintf(`{"name":"run","dir":%q,"executable":%q,"port":27015}`, dir, exe))
	id := item["id"].(string)
	if got := apiRequest(handler, cookie, http.MethodPost, "/api/instances/"+id+"/start", ""); got.Code != http.StatusOK {
		t.Fatalf("start: %d %s", got.Code, got.Body.String())
	}
	defer apiRequest(handler, cookie, http.MethodPost, "/api/instances/"+id+"/stop", "")
	body := `{"backup":{"version":1,"instance":{"name":"x","dir":"/tmp/x","port":27015},"configFiles":[],"schedules":[],"workshop":[]}}`
	if got := apiRequest(handler, cookie, http.MethodPost, "/api/instances/"+id+"/restore", body); got.Code != http.StatusConflict {
		t.Fatalf("restore while running = %d %s", got.Code, got.Body.String())
	}
}

func TestMarketplace(t *testing.T) {
	app, _, err := New(t.TempDir(), "test-password")
	if err != nil {
		t.Fatal(err)
	}
	handler := app.Handler()
	cookie := loginCookie(t, handler, "test-password")
	dir := t.TempDir()
	for _, rel := range []string{
		"game/csgo/addons/metamod",
		"game/csgo/addons/counterstrikesharp/api",
		"game/csgo/addons/counterstrikesharp/plugins/MyPlugin",
	} {
		if err := os.MkdirAll(filepath.Join(dir, filepath.FromSlash(rel)), 0750); err != nil {
			t.Fatal(err)
		}
	}
	item := createTestInstance(t, handler, cookie, fmt.Sprintf(`{"name":"market","dir":%q,"port":27015}`, dir))
	id := item["id"].(string)

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/latest-"):
			fmt.Fprint(w, "mmsource-2.0.0-git9999-linux.tar.gz")
		case r.URL.Path == "/css":
			fmt.Fprint(w, `{"tag_name":"v1.2.3","assets":[]}`)
		case r.URL.Path == "/repos/owner/repo/releases/latest":
			fmt.Fprint(w, `{"tag_name":"v2.0.0"}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()
	oldLatest, oldDrop, oldCSS, oldBase := metaModLatestEndpoint, metaModDropBaseURL, cssReleaseAPIURL, githubReleaseAPIBase
	metaModLatestEndpoint = upstream.URL + "/latest-"
	metaModDropBaseURL = upstream.URL
	cssReleaseAPIURL = upstream.URL + "/css"
	githubReleaseAPIBase = upstream.URL + "/repos"
	defer func() {
		metaModLatestEndpoint, metaModDropBaseURL, cssReleaseAPIURL, githubReleaseAPIBase = oldLatest, oldDrop, oldCSS, oldBase
	}()

	put := apiRequest(handler, cookie, http.MethodPut, "/api/instances/"+id+"/plugins/MyPlugin/update-source",
		`{"githubRepo":"owner/repo","version":"v1.0.0"}`)
	if put.Code != http.StatusOK {
		t.Fatalf("update-source: %d %s", put.Code, put.Body.String())
	}
	if got := apiRequest(handler, cookie, http.MethodPut, "/api/instances/"+id+"/plugins/MyPlugin/update-source",
		`{"githubRepo":"not-a-repo","version":"v1"}`); got.Code != http.StatusBadRequest {
		t.Fatalf("bad repo = %d", got.Code)
	}
	if got := apiRequest(handler, cookie, http.MethodPut, "/api/instances/"+id+"/plugins/Ghost/update-source",
		`{"githubRepo":"owner/repo","version":"v1"}`); got.Code != http.StatusNotFound {
		t.Fatalf("ghost plugin = %d", got.Code)
	}

	market := decodeBody(t, apiRequest(handler, cookie, http.MethodGet, "/api/instances/"+id+"/plugins/marketplace", ""))
	items := market["items"].([]any)
	if len(items) != 3 {
		t.Fatalf("marketplace items = %v", market)
	}
	byKey := map[string]map[string]any{}
	for _, entry := range items {
		entryMap := entry.(map[string]any)
		byKey[entryMap["key"].(string)] = entryMap
	}
	if byKey["metamod"]["latestVersion"] != "2.0.0-git9999" || byKey["metamod"]["installed"] != true {
		t.Fatalf("metamod item = %v", byKey["metamod"])
	}
	if byKey["counterstrikesharp"]["latestVersion"] != "v1.2.3" || byKey["counterstrikesharp"]["installed"] != true {
		t.Fatalf("css item = %v", byKey["counterstrikesharp"])
	}
	custom := byKey["plugin:MyPlugin"]
	if custom == nil || custom["latestVersion"] != "v2.0.0" || custom["installedVersion"] != "v1.0.0" || custom["updateAvailable"] != true {
		t.Fatalf("custom item = %v", custom)
	}
	if custom["homepage"] != "https://github.com/owner/repo" {
		t.Fatalf("custom homepage = %v", custom["homepage"])
	}

	// Marketplace install records the latest version (archive fetch 404s in
	// the background job, which is fine).
	install := apiRequest(handler, cookie, http.MethodPost, "/api/instances/"+id+"/plugins/marketplace/metamod/install", "")
	if install.Code != http.StatusAccepted {
		t.Fatalf("marketplace install: %d %s", install.Code, install.Body.String())
	}
	market = decodeBody(t, apiRequest(handler, cookie, http.MethodGet, "/api/instances/"+id+"/plugins/marketplace", ""))
	for _, entry := range market["items"].([]any) {
		entryMap := entry.(map[string]any)
		if entryMap["key"] == "metamod" {
			if entryMap["installedVersion"] != "2.0.0-git9999" || entryMap["updateAvailable"] != false {
				t.Fatalf("metamod after install = %v", entryMap)
			}
		}
	}
	if got := apiRequest(handler, cookie, http.MethodPost, "/api/instances/"+id+"/plugins/marketplace/banana/install", ""); got.Code != http.StatusBadRequest {
		t.Fatalf("unknown marketplace key = %d", got.Code)
	}
}

func TestMarketplaceUpstreamFailure(t *testing.T) {
	app, _, err := New(t.TempDir(), "test-password")
	if err != nil {
		t.Fatal(err)
	}
	handler := app.Handler()
	cookie := loginCookie(t, handler, "test-password")
	item := createTestInstance(t, handler, cookie, fmt.Sprintf(`{"name":"market","dir":%q,"port":27015}`, t.TempDir()))
	id := item["id"].(string)

	failing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer failing.Close()
	oldLatest, oldCSS, oldBase := metaModLatestEndpoint, cssReleaseAPIURL, githubReleaseAPIBase
	metaModLatestEndpoint = failing.URL + "/latest-"
	cssReleaseAPIURL = failing.URL + "/css"
	githubReleaseAPIBase = failing.URL + "/repos"
	defer func() { metaModLatestEndpoint, cssReleaseAPIURL, githubReleaseAPIBase = oldLatest, oldCSS, oldBase }()

	resp := apiRequest(handler, cookie, http.MethodGet, "/api/instances/"+id+"/plugins/marketplace", "")
	if resp.Code != http.StatusOK {
		t.Fatalf("marketplace with failing upstream: %d %s", resp.Code, resp.Body.String())
	}
	market := decodeBody(t, resp)
	items := market["items"].([]any)
	if len(items) != 2 {
		t.Fatalf("items = %v", market)
	}
	for _, entry := range items {
		entryMap := entry.(map[string]any)
		if entryMap["error"] == nil || entryMap["error"] == "" {
			t.Fatalf("expected error field: %v", entryMap)
		}
		if entryMap["updateAvailable"] != false || entryMap["latestVersion"] != "" {
			t.Fatalf("unexpected versions: %v", entryMap)
		}
	}
}
