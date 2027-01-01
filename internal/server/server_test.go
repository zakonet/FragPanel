package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAuthLoginAndMiddleware(t *testing.T) {
	app, _, err := New(t.TempDir(), "test-password")
	if err != nil {
		t.Fatal(err)
	}
	handler := app.Handler()

	unauth := httptest.NewRecorder()
	handler.ServeHTTP(unauth, httptest.NewRequest(http.MethodGet, "/api/instances", nil))
	if unauth.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated request status = %d", unauth.Code)
	}

	bad := httptest.NewRecorder()
	handler.ServeHTTP(bad, httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(`{"password":"wrong"}`)))
	if bad.Code != http.StatusUnauthorized {
		t.Fatalf("bad login status = %d", bad.Code)
	}

	login := httptest.NewRecorder()
	handler.ServeHTTP(login, httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(`{"password":"test-password"}`)))
	if login.Code != http.StatusOK {
		t.Fatalf("login status = %d", login.Code)
	}
	cookie := login.Result().Cookies()[0]
	if cookie.Name != "fragpanel_session" || !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode {
		t.Fatalf("unexpected cookie: %#v", cookie)
	}

	meRequest := httptest.NewRequest(http.MethodGet, "/api/me", nil)
	meRequest.AddCookie(cookie)
	me := httptest.NewRecorder()
	handler.ServeHTTP(me, meRequest)
	if me.Code != http.StatusOK || !bytes.Contains(me.Body.Bytes(), []byte(`"authenticated":true`)) {
		t.Fatalf("me response: %d %s", me.Code, me.Body.String())
	}

	createRequest := httptest.NewRequest(http.MethodPost, "/api/instances", strings.NewReader(`{"name":"one","dir":"/tmp/one","rconPassword":"secret"}`))
	createRequest.AddCookie(cookie)
	created := httptest.NewRecorder()
	handler.ServeHTTP(created, createRequest)
	if created.Code != http.StatusCreated {
		t.Fatalf("create status = %d: %s", created.Code, created.Body.String())
	}
	var response map[string]any
	if err := json.Unmarshal(created.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response["rconPassword"] != "" || response["hasRconPassword"] != true {
		t.Fatalf("password response was not masked: %#v", response)
	}
}

func TestHealthzIsPublicAndReportsVersion(t *testing.T) {
	app, _, err := New(t.TempDir(), "test-password")
	if err != nil {
		t.Fatal(err)
	}
	handler := app.Handler()

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("health status = %d, want %d", response.Code, http.StatusOK)
	}
	if got := response.Header().Get("Content-Type"); !strings.HasPrefix(got, "application/json") {
		t.Fatalf("health Content-Type = %q, want application/json", got)
	}
	var body struct {
		Status  string `json:"status"`
		Version string `json:"version"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode health response: %v", err)
	}
	if body.Status != "ok" || body.Version != version {
		t.Fatalf("health response = %#v, want status ok and version %q", body, version)
	}

	protected := httptest.NewRecorder()
	handler.ServeHTTP(protected, httptest.NewRequest(http.MethodGet, "/api/instances", nil))
	if protected.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated API status = %d, want %d", protected.Code, http.StatusUnauthorized)
	}

	for _, method := range []string{http.MethodPost, http.MethodHead} {
		methodNotAllowed := httptest.NewRecorder()
		handler.ServeHTTP(methodNotAllowed, httptest.NewRequest(method, "/healthz", nil))
		if methodNotAllowed.Code != http.StatusMethodNotAllowed {
			t.Fatalf("%s /healthz status = %d, want %d", method, methodNotAllowed.Code, http.StatusMethodNotAllowed)
		}
		if got := methodNotAllowed.Header().Get("Allow"); got != http.MethodGet {
			t.Fatalf("%s /healthz Allow header = %q, want %q", method, got, http.MethodGet)
		}
	}

	for _, path := range []string{"/", "/spa-route"} {
		spa := httptest.NewRecorder()
		handler.ServeHTTP(spa, httptest.NewRequest(http.MethodGet, path, nil))
		if spa.Code != http.StatusOK || !strings.HasPrefix(spa.Header().Get("Content-Type"), "text/html") {
			t.Fatalf("GET %s SPA response = status %d, Content-Type %q", path, spa.Code, spa.Header().Get("Content-Type"))
		}
	}
}

func TestSecurityHeadersOnEveryResponse(t *testing.T) {
	app, _, err := New(t.TempDir(), "test-password")
	if err != nil {
		t.Fatal(err)
	}
	handler := app.Handler()

	// SPA document, API (including the unauthenticated error), health
	// check and a missing hashed asset all carry the headers.
	for _, target := range []string{"/", "/spa-route", "/healthz", "/api/instances", "/assets/index-deadbeef.js"} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
		header := rec.Header()
		if got := header.Get("X-Content-Type-Options"); got != "nosniff" {
			t.Errorf("GET %s X-Content-Type-Options = %q, want nosniff", target, got)
		}
		if got := header.Get("X-Frame-Options"); got != "DENY" {
			t.Errorf("GET %s X-Frame-Options = %q, want DENY", target, got)
		}
		if got := header.Get("Referrer-Policy"); got != "no-referrer" {
			t.Errorf("GET %s Referrer-Policy = %q, want no-referrer", target, got)
		}
		csp := header.Get("Content-Security-Policy")
		for _, want := range []string{
			"default-src 'self'", "connect-src 'self'", "object-src 'none'",
			"frame-ancestors 'none'", "base-uri 'self'", "form-action 'self'",
			"style-src 'self' 'unsafe-inline'", // Naive UI css-render injects styles
		} {
			if !strings.Contains(csp, want) {
				t.Errorf("GET %s CSP %q missing %q", target, csp, want)
			}
		}
		// Scripts: same-origin plus the hashed inline theme script —
		// no 'unsafe-inline'/'unsafe-eval', and no
		// upgrade-insecure-requests (LAN panels run over plain HTTP).
		scriptSrc := ""
		for _, directive := range strings.Split(csp, "; ") {
			if strings.HasPrefix(directive, "script-src ") {
				scriptSrc = directive
			}
		}
		if !strings.Contains(scriptSrc, "'self'") || !strings.Contains(scriptSrc, "'sha256-") {
			t.Errorf("GET %s script-src = %q, want 'self' plus an inline-script hash", target, scriptSrc)
		}
		if strings.Contains(scriptSrc, "unsafe") {
			t.Errorf("GET %s script-src = %q, must not allow unsafe scripts", target, scriptSrc)
		}
		if strings.Contains(csp, "upgrade-insecure-requests") {
			t.Errorf("GET %s CSP must not force HTTPS: %q", target, csp)
		}
	}
}

func TestStaticGzipButAPINotCompressed(t *testing.T) {
	app, _, err := New(t.TempDir(), "test-password")
	if err != nil {
		t.Fatal(err)
	}
	handler := app.Handler()

	// index.html is a static asset: gzipped on request, never cached
	// beyond revalidation.
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	spa := httptest.NewRecorder()
	handler.ServeHTTP(spa, req)
	if spa.Code != http.StatusOK || spa.Header().Get("Content-Encoding") != "gzip" {
		t.Errorf("GET / with gzip = %d/%q, want 200 gzip", spa.Code, spa.Header().Get("Content-Encoding"))
	}
	if got := spa.Header().Get("Cache-Control"); got != "no-cache" {
		t.Errorf("GET / Cache-Control = %q, want no-cache", got)
	}

	// API JSON is not compressed (and neither is the SSE log stream,
	// which shares this path): gzip applies to static assets only.
	req = httptest.NewRequest(http.MethodGet, "/healthz", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	api := httptest.NewRecorder()
	handler.ServeHTTP(api, req)
	if got := api.Header().Get("Content-Encoding"); got != "" {
		t.Errorf("GET /healthz Content-Encoding = %q, want none", got)
	}
}
