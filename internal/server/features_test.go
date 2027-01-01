package server

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zakonet/FragPanel/internal/instance"
)

func loginCookie(t *testing.T, handler http.Handler, password string) *http.Cookie {
	t.Helper()
	recorder := httptest.NewRecorder()
	body := fmt.Sprintf(`{"password":%q}`, password)
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(body)))
	if recorder.Code != http.StatusOK {
		t.Fatalf("login status %d: %s", recorder.Code, recorder.Body.String())
	}
	return recorder.Result().Cookies()[0]
}

func apiRequest(handler http.Handler, cookie *http.Cookie, method, path, body string) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	if cookie != nil {
		request.AddCookie(cookie)
	}
	handler.ServeHTTP(recorder, request)
	return recorder
}

func TestSettingsPersistenceAndPasswordChange(t *testing.T) {
	dataDir := t.TempDir()
	app, _, err := New(dataDir, "old-password")
	if err != nil {
		t.Fatal(err)
	}
	handler := app.Handler()
	current := loginCookie(t, handler, "old-password")
	other := loginCookie(t, handler, "old-password")

	updated := apiRequest(handler, current, http.MethodPut, "/api/settings", `{"panelName":"Arena Panel","sessionTtlHours":12}`)
	if updated.Code != http.StatusOK || !strings.Contains(updated.Body.String(), `"panelName":"Arena Panel"`) {
		t.Fatalf("settings update: %d %s", updated.Code, updated.Body.String())
	}
	newLogin := loginCookie(t, handler, "old-password")
	if newLogin.MaxAge != 12*60*60 {
		t.Fatalf("new login cookie MaxAge = %d, want 12 hours", newLogin.MaxAge)
	}
	system := apiRequest(handler, current, http.MethodGet, "/api/system", "")
	if system.Code != http.StatusOK || !strings.Contains(system.Body.String(), `"panelName":"Arena Panel"`) {
		t.Fatalf("system panelName: %d %s", system.Code, system.Body.String())
	}
	wrong := apiRequest(handler, current, http.MethodPost, "/api/settings/password", `{"current":"incorrect","new":"new-password"}`)
	if wrong.Code != http.StatusUnauthorized {
		t.Fatalf("wrong current password status = %d", wrong.Code)
	}
	short := apiRequest(handler, current, http.MethodPost, "/api/settings/password", `{"current":"old-password","new":"short"}`)
	if short.Code != http.StatusBadRequest {
		t.Fatalf("short new password status = %d", short.Code)
	}
	changed := apiRequest(handler, current, http.MethodPost, "/api/settings/password", `{"current":"old-password","new":"new-password"}`)
	if changed.Code != http.StatusOK {
		t.Fatalf("password change: %d %s", changed.Code, changed.Body.String())
	}
	if got := apiRequest(handler, other, http.MethodGet, "/api/me", ""); got.Code != http.StatusUnauthorized {
		t.Fatalf("other session status after password change = %d", got.Code)
	}
	if got := apiRequest(handler, current, http.MethodGet, "/api/me", ""); got.Code != http.StatusOK {
		t.Fatalf("current session was invalidated: %d", got.Code)
	}

	restarted, _, err := New(dataDir, "ignored-environment-password")
	if err != nil {
		t.Fatal(err)
	}
	restartedHandler := restarted.Handler()
	if got := apiRequest(restartedHandler, nil, http.MethodPost, "/api/login", `{"password":"new-password"}`); got.Code != http.StatusOK {
		t.Fatalf("new password after restart: %d %s", got.Code, got.Body.String())
	}
	if got := apiRequest(restartedHandler, nil, http.MethodPost, "/api/login", `{"password":"old-password"}`); got.Code != http.StatusUnauthorized {
		t.Fatalf("old password after restart status = %d", got.Code)
	}
	settings := apiRequest(restartedHandler, loginCookie(t, restartedHandler, "new-password"), http.MethodGet, "/api/settings", "")
	if settings.Code != http.StatusOK || !strings.Contains(settings.Body.String(), `"panelName":"Arena Panel"`) || !strings.Contains(settings.Body.String(), `"sessionTtlHours":12`) {
		t.Fatalf("persisted settings: %d %s", settings.Code, settings.Body.String())
	}
}

func TestQuickCreateWritesSafeServerConfig(t *testing.T) {
	app, _, err := New(t.TempDir(), "test-password")
	if err != nil {
		t.Fatal(err)
	}
	handler := app.Handler()
	cookie := loginCookie(t, handler, "test-password")
	dir := filepath.Join(t.TempDir(), "server")
	body := fmt.Sprintf(`{"name":"quick","dir":%q,"port":27020,"hostname":"Arena \"North\"\nInjected","map":"de_dust2","maxPlayers":10,"rconPassword":"rcon\"secret\nnext","serverPassword":"play\"safe","gslt":"token-1","gameType":0,"gameMode":1,"install":false}`, dir)
	created := apiRequest(handler, cookie, http.MethodPost, "/api/instances/quick-create", body)
	if created.Code != http.StatusCreated {
		t.Fatalf("quick-create: %d %s", created.Code, created.Body.String())
	}
	serverCfg, err := os.ReadFile(filepath.Join(dir, "game", "csgo", "cfg", "server.cfg"))
	if err != nil {
		t.Fatal(err)
	}
	content := string(serverCfg)
	for _, expected := range []string{
		`hostname "Arena NorthInjected"`, `rcon_password "rconsecretnext"`, `sv_password "playsafe"`,
		"sv_logfile 1", "sv_logflush 1", "sv_cheats 0", "mp_autoteambalance 1", "mp_limitteams 0", "bot_quota 0", "log on", "sv_lan 0",
	} {
		if !strings.Contains(content, expected) {
			t.Errorf("server.cfg missing %q: %s", expected, content)
		}
	}
	autoexec, err := os.ReadFile(filepath.Join(dir, "game", "csgo", "cfg", "autoexec.cfg"))
	if err != nil || !strings.Contains(string(autoexec), "tv_enable 1") || strings.Contains(string(autoexec), "tv_enable 0") {
		t.Fatalf("autoexec.cfg = %q, err=%v, want GOTV enabled for tv_record", autoexec, err)
	}
	if !strings.Contains(created.Body.String(), `"-allow_round_backup_files"`) {
		t.Fatalf("quick-create args missing -allow_round_backup_files: %s", created.Body.String())
	}
	// The response must redact the GSLT in args (viewer-visible),
	// while the stored instance keeps the real token for launch.
	if strings.Contains(content, "\"\nInjected") || strings.Contains(created.Body.String(), "token-1") ||
		!strings.Contains(created.Body.String(), `"+sv_setsteamaccount","***"`) ||
		!strings.Contains(created.Body.String(), `"hasGslt":true`) {
		t.Fatalf("unsafe config or unredacted launch args: %s / %s", content, created.Body.String())
	}
	stored := app.manager.List()
	if len(stored) != 1 || stored[0].GSLT != "token-1" {
		t.Fatalf("stored instances = %#v, want real GSLT kept", stored)
	}
	badDir := filepath.Join(t.TempDir(), "bad")
	bad := apiRequest(handler, cookie, http.MethodPost, "/api/instances/quick-create", fmt.Sprintf(`{"name":"bad","dir":%q,"hostname":"host","map":"../bad","maxPlayers":100}`, badDir))
	if bad.Code != http.StatusBadRequest {
		t.Fatalf("invalid setup status = %d: %s", bad.Code, bad.Body.String())
	}
}

func TestPatchGameInfo(t *testing.T) {
	base := "GameInfo\n{\n\tFileSystem\n\t{\n\t\tSearchPaths\n\t\t{\n\t\t\tGame_LowViolence csgo_lv\n\t\t\tGame csgo\n\t\t}\n\t}\n}\n"
	patched, err := patchGameInfo(base)
	if err != nil {
		t.Fatal(err)
	}
	low := strings.Index(patched, "Game_LowViolence")
	metamod := strings.Index(patched, "Game\tcsgo/addons/metamod")
	csgo := strings.Index(patched, "Game csgo\n")
	if !(low < metamod && metamod < csgo) {
		t.Fatalf("MetaMod line not placed after Game_LowViolence: %s", patched)
	}
	fallback, err := patchGameInfo("SearchPaths\n{\n\tGame csgo\n}\n")
	if err != nil || strings.Index(fallback, "Game csgo") > strings.Index(fallback, "Game\tcsgo/addons/metamod") {
		t.Fatalf("fallback patch = %q, err=%v", fallback, err)
	}
	already := "SearchPaths {\n\tGame csgo\n\tGame csgo/addons/metamod\n}\n"
	unchanged, err := patchGameInfo(already)
	if err != nil || unchanged != already {
		t.Fatalf("already patched content changed: %q, err=%v", unchanged, err)
	}
}

func makeZip(t *testing.T, entries map[string]string) []byte {
	t.Helper()
	var data bytes.Buffer
	writer := zip.NewWriter(&data)
	for name, content := range entries {
		file, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(file, content); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return data.Bytes()
}

func makeTarGzip(t *testing.T, entries map[string]string) []byte {
	t.Helper()
	var data bytes.Buffer
	gz := gzip.NewWriter(&data)
	tarWriter := tar.NewWriter(gz)
	for name, content := range entries {
		if err := tarWriter.WriteHeader(&tar.Header{Name: name, Typeflag: tar.TypeReg, Mode: 0644, Size: int64(len(content))}); err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(tarWriter, content); err != nil {
			t.Fatal(err)
		}
	}
	if err := tarWriter.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return data.Bytes()
}

func TestArchiveExtractionRejectsZipAndTarSlip(t *testing.T) {
	root := t.TempDir()
	zipData := makeZip(t, map[string]string{"../escape.txt": "bad"})
	if err := extractZip(zipData, root, 1024); err == nil {
		t.Fatal("zip slip was accepted")
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(root), "escape.txt")); !os.IsNotExist(err) {
		t.Fatalf("zip wrote outside extraction root: %v", err)
	}
	tarData := makeTarGzip(t, map[string]string{"../../escape-tar.txt": "bad"})
	if err := extractTarGzip(tarData, root, 1024); err == nil {
		t.Fatal("tar slip was accepted")
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(root), "escape-tar.txt")); !os.IsNotExist(err) {
		t.Fatalf("tar wrote outside extraction root: %v", err)
	}
}

func TestPluginUploadEnableDisableDelete(t *testing.T) {
	app, _, err := New(t.TempDir(), "test-password")
	if err != nil {
		t.Fatal(err)
	}
	handler := app.Handler()
	cookie := loginCookie(t, handler, "test-password")
	item, err := app.manager.Create(instance.Instance{Name: "plugins", Dir: filepath.Join(t.TempDir(), "instance")})
	if err != nil {
		t.Fatal(err)
	}
	list := apiRequest(handler, cookie, http.MethodGet, "/api/instances/"+item.ID+"/plugins", "")
	if list.Code != http.StatusOK || !strings.Contains(list.Body.String(), `"plugins":[]`) || !strings.Contains(list.Body.String(), `"state":"idle"`) {
		t.Fatalf("empty plugin list: %d %s", list.Code, list.Body.String())
	}

	var body bytes.Buffer
	multipartWriter := multipart.NewWriter(&body)
	part, err := multipartWriter.CreateFormFile("file", "demo.zip")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(makeZip(t, map[string]string{"DemoPlugin/plugin.txt": "hello"})); err != nil {
		t.Fatal(err)
	}
	if err := multipartWriter.Close(); err != nil {
		t.Fatal(err)
	}
	upload := httptest.NewRequest(http.MethodPost, "/api/instances/"+item.ID+"/plugins/upload", &body)
	upload.Header.Set("Content-Type", multipartWriter.FormDataContentType())
	upload.AddCookie(cookie)
	result := httptest.NewRecorder()
	handler.ServeHTTP(result, upload)
	if result.Code != http.StatusOK || !strings.Contains(result.Body.String(), `"name":"DemoPlugin","enabled":true,"size":5`) {
		t.Fatalf("plugin upload: %d %s", result.Code, result.Body.String())
	}
	disabled := apiRequest(handler, cookie, http.MethodPost, "/api/instances/"+item.ID+"/plugins/DemoPlugin/disable", "")
	if disabled.Code != http.StatusOK || !strings.Contains(disabled.Body.String(), `"name":"DemoPlugin","enabled":false`) {
		t.Fatalf("disable: %d %s", disabled.Code, disabled.Body.String())
	}
	enabled := apiRequest(handler, cookie, http.MethodPost, "/api/instances/"+item.ID+"/plugins/DemoPlugin/enable", "")
	if enabled.Code != http.StatusOK || !strings.Contains(enabled.Body.String(), `"name":"DemoPlugin","enabled":true`) {
		t.Fatalf("enable: %d %s", enabled.Code, enabled.Body.String())
	}
	deleted := apiRequest(handler, cookie, http.MethodDelete, "/api/instances/"+item.ID+"/plugins/DemoPlugin", "")
	if deleted.Code != http.StatusOK || !strings.Contains(deleted.Body.String(), `"plugins":[]`) {
		t.Fatalf("delete: %d %s", deleted.Code, deleted.Body.String())
	}
}

func waitForPluginJob(t *testing.T, app *Server, id, expected string) PluginJob {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		job := app.jobFor(id)
		if job.State == expected || job.State == "error" {
			return job
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("plugin job did not reach %s: %#v", expected, app.jobFor(id))
	return PluginJob{}
}

func waitForSteamJob(t *testing.T, app *Server, expected string) SteamCMDStatus {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		status := app.steamStatus()
		if status.State == expected || status.State == "error" {
			return status
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("SteamCMD job did not reach %s: %#v", expected, app.steamStatus())
	return SteamCMDStatus{}
}

func TestSteamCMDStatusInstallAndPersistenceWithMockDownload(t *testing.T) {
	dataDir := t.TempDir()
	app, _, err := New(dataDir, "test-password")
	if err != nil {
		t.Fatal(err)
	}
	if status := app.steamStatus(); status.Installed || status.Path != "" || status.State != "idle" {
		t.Fatalf("initial SteamCMD status: %#v", status)
	}
	archive := makeTarGzip(t, map[string]string{"steamcmd.sh": "#!/bin/sh\nexit 0\n", "linux32/steamcmd": "binary"})
	downloadServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("SteamCMD download did not send a User-Agent")
		}
		_, _ = w.Write(archive)
	}))
	defer downloadServer.Close()
	oldURL := steamCMDLinuxURL
	steamCMDLinuxURL = downloadServer.URL + "/steamcmd.tar.gz"
	defer func() { steamCMDLinuxURL = oldURL }()

	handler := app.Handler()
	cookie := loginCookie(t, handler, "test-password")
	response := apiRequest(handler, cookie, http.MethodPost, "/api/steamcmd/install", `{"dir":""}`)
	if response.Code != http.StatusAccepted {
		t.Fatalf("SteamCMD install: %d %s", response.Code, response.Body.String())
	}
	status := waitForSteamJob(t, app, "done")
	if !status.Installed || status.Path == "" {
		t.Fatalf("installed SteamCMD status: %#v", status)
	}
	info, err := os.Stat(status.Path)
	if err != nil || info.Mode().Perm()&0111 == 0 {
		t.Fatalf("steamcmd.sh executable mode = %v, err=%v", info, err)
	}
	restarted, _, err := New(dataDir, "test-password")
	if err != nil {
		t.Fatal(err)
	}
	if persisted := restarted.steamStatus(); !persisted.Installed || persisted.Path != status.Path {
		t.Fatalf("SteamCMD path did not persist: %#v", persisted)
	}
}

func TestPluginInstallDownloadsUseMockServers(t *testing.T) {
	metaArchive := makeTarGzip(t, map[string]string{"addons/metamod/metamod.vdf": "metamod"})
	cssArchive := makeZip(t, map[string]string{"addons/counterstrikesharp/api/CounterStrikeSharp.API.dll": "api", "addons/counterstrikesharp/plugins/TestPlugin/plugin.txt": "css"})
	var downloadServer *httptest.Server
	downloadServer = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest-linux":
			_, _ = io.WriteString(w, "mmsource-2.0.0-git1313-linux.tar.gz\n")
		case "/mmsdrop/2.0/mmsource-2.0.0-git1313-linux.tar.gz":
			_, _ = w.Write(metaArchive)
		case "/release":
			_ = json.NewEncoder(w).Encode(map[string]any{"assets": []any{map[string]string{
				"name": "counterstrikesharp-with-runtime-linux.zip", "browser_download_url": downloadServer.URL + "/css.zip",
			}}})
		case "/css.zip":
			_, _ = w.Write(cssArchive)
		default:
			http.NotFound(w, r)
		}
	}))
	defer downloadServer.Close()
	oldLatest, oldDrop, oldRelease := metaModLatestEndpoint, metaModDropBaseURL, cssReleaseAPIURL
	metaModLatestEndpoint = downloadServer.URL + "/latest-"
	metaModDropBaseURL = downloadServer.URL + "/mmsdrop"
	cssReleaseAPIURL = downloadServer.URL + "/release"
	defer func() {
		metaModLatestEndpoint, metaModDropBaseURL, cssReleaseAPIURL = oldLatest, oldDrop, oldRelease
	}()

	app, _, err := New(t.TempDir(), "test-password")
	if err != nil {
		t.Fatal(err)
	}
	handler := app.Handler()
	cookie := loginCookie(t, handler, "test-password")
	item, err := app.manager.Create(instance.Instance{Name: "plugins", Dir: filepath.Join(t.TempDir(), "instance")})
	if err != nil {
		t.Fatal(err)
	}
	missingCSS := apiRequest(handler, cookie, http.MethodPost, "/api/instances/"+item.ID+"/plugins/counterstrikesharp/install", "")
	if missingCSS.Code != http.StatusConflict {
		t.Fatalf("CSS without MetaMod status = %d", missingCSS.Code)
	}
	gameinfo := filepath.Join(item.Dir, "game", "csgo", "gameinfo.gi")
	if err := os.MkdirAll(filepath.Dir(gameinfo), 0750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(gameinfo, []byte("SearchPaths {\n\tGame_LowViolence csgo_lv\n\tGame csgo\n}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	meta := apiRequest(handler, cookie, http.MethodPost, "/api/instances/"+item.ID+"/plugins/metamod/install", "")
	if meta.Code != http.StatusAccepted {
		t.Fatalf("MetaMod install response: %d %s", meta.Code, meta.Body.String())
	}
	if job := waitForPluginJob(t, app, item.ID, "done"); job.State != "done" {
		t.Fatalf("MetaMod job: %#v", job)
	}
	patched, err := os.ReadFile(gameinfo)
	if err != nil || !strings.Contains(string(patched), "Game\tcsgo/addons/metamod") {
		t.Fatalf("gameinfo was not patched: %q, err=%v", patched, err)
	}
	css := apiRequest(handler, cookie, http.MethodPost, "/api/instances/"+item.ID+"/plugins/counterstrikesharp/install", "")
	if css.Code != http.StatusAccepted {
		t.Fatalf("CounterStrikeSharp install response: %d %s", css.Code, css.Body.String())
	}
	if job := waitForPluginJob(t, app, item.ID, "done"); job.State != "done" || job.Target != "counterstrikesharp" {
		t.Fatalf("CounterStrikeSharp job: %#v", job)
	}
	plugins := app.pluginsFor(item)
	if !plugins.MetaMod.Installed || !plugins.CounterStrikeSharp.Installed {
		t.Fatalf("installed plugin state: %#v", plugins)
	}

	withoutGameInfo, err := app.manager.Create(instance.Instance{Name: "no-gameinfo", Dir: filepath.Join(t.TempDir(), "no-gameinfo")})
	if err != nil {
		t.Fatal(err)
	}
	noGameinfoInstall := apiRequest(handler, cookie, http.MethodPost, "/api/instances/"+withoutGameInfo.ID+"/plugins/metamod/install", "")
	if noGameinfoInstall.Code != http.StatusAccepted {
		t.Fatalf("MetaMod install without gameinfo response: %d %s", noGameinfoInstall.Code, noGameinfoInstall.Body.String())
	}
	missingJob := waitForPluginJob(t, app, withoutGameInfo.ID, "done")
	if !strings.Contains(missingJob.Message, "gameinfo.gi is missing") {
		t.Fatalf("missing gameinfo note not reported: %#v", missingJob)
	}
	if !directoryExists(filepath.Join(withoutGameInfo.Dir, "game", "csgo", "addons")) {
		t.Fatal("MetaMod install without gameinfo did not create addons directory")
	}
}

func TestMetaModEndpointFailureMessage(t *testing.T) {
	downloadServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "source endpoint unavailable", http.StatusServiceUnavailable)
	}))
	defer downloadServer.Close()
	old := metaModLatestEndpoint
	metaModLatestEndpoint = downloadServer.URL + "/latest-"
	defer func() { metaModLatestEndpoint = old }()
	app, _, err := New(t.TempDir(), "password-123")
	if err != nil {
		t.Fatal(err)
	}
	item, err := app.manager.Create(instance.Instance{Name: "metamod", Dir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	if !app.startPluginJob(item.ID, "metamod") {
		t.Fatal("could not start MetaMod job")
	}
	go app.runMetaModInstall(item)
	job := waitForPluginJob(t, app, item.ID, "error")
	if job.State != "error" || !strings.Contains(job.Message, "HTTP 503") || !strings.Contains(job.Message, "source endpoint unavailable") {
		t.Fatalf("MetaMod failure lost endpoint detail: %#v", job)
	}
}
