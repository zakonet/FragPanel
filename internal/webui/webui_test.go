package webui

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func get(t *testing.T, handler http.Handler, target string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, target, nil)
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

// hashedAssetPath returns the largest JS asset that has a gzipped
// variant. Picking an arbitrary map entry is flaky: small chunks below
// the compression threshold are served plain even to gzip clients, so
// they legitimately share the plain ETag and have no Content-Encoding.
func hashedAssetPath(t *testing.T) string {
	t.Helper()
	best := ""
	bestSize := -1
	for name, a := range loadAssets() {
		if !strings.HasPrefix(name, "assets/") || !strings.HasSuffix(name, ".js") || a.gzipped == nil {
			continue
		}
		if len(a.body) > bestSize || (len(a.body) == bestSize && name < best) {
			best, bestSize = name, len(a.body)
		}
	}
	if best == "" {
		t.Fatal("no gzipped hashed JS asset in embedded dist")
	}
	return "/" + best
}

func TestIndexNoCacheAndSPAFallback(t *testing.T) {
	handler := Handler()
	for _, target := range []string{"/", "/index.html", "/instances/abc"} {
		rec := get(t, handler, target, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s = %d, want 200", target, rec.Code)
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-cache" {
			t.Errorf("GET %s Cache-Control = %q, want no-cache", target, got)
		}
		if rec.Header().Get("ETag") == "" {
			t.Errorf("GET %s missing ETag", target)
		}
	}
}

func TestHashedAssetImmutableAndGzip(t *testing.T) {
	handler := Handler()
	target := hashedAssetPath(t)

	plain := get(t, handler, target, nil)
	if plain.Code != http.StatusOK {
		t.Fatalf("GET %s = %d", target, plain.Code)
	}
	if got := plain.Header().Get("Cache-Control"); got != "public, max-age=31536000, immutable" {
		t.Errorf("Cache-Control = %q, want immutable year-long cache", got)
	}
	if plain.Header().Get("Content-Encoding") != "" {
		t.Errorf("plain request got Content-Encoding %q", plain.Header().Get("Content-Encoding"))
	}

	zipped := get(t, handler, target, map[string]string{"Accept-Encoding": "gzip"})
	if zipped.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("gzip request Content-Encoding = %q", zipped.Header().Get("Content-Encoding"))
	}
	if zipped.Body.Len() >= plain.Body.Len() {
		t.Errorf("gzipped body %d bytes not smaller than plain %d", zipped.Body.Len(), plain.Body.Len())
	}
	reader, err := gzip.NewReader(zipped.Body)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	if string(decoded) != plain.Body.String() {
		t.Error("gzipped body does not decode to the plain body")
	}

	// q=0 must be honoured.
	refused := get(t, handler, target, map[string]string{"Accept-Encoding": "gzip;q=0"})
	if refused.Header().Get("Content-Encoding") != "" {
		t.Error("gzip;q=0 request still received gzip")
	}
}

func TestETagRevalidationAndMissingAsset(t *testing.T) {
	handler := Handler()
	first := get(t, handler, "/", nil)
	etag := first.Header().Get("ETag")
	second := get(t, handler, "/", map[string]string{"If-None-Match": etag})
	if second.Code != http.StatusNotModified {
		t.Errorf("If-None-Match revalidation = %d, want 304", second.Code)
	}
	if rec := get(t, handler, "/assets/index-deadbeef.js", nil); rec.Code != http.StatusNotFound {
		t.Errorf("missing hashed asset = %d, want 404 (not SPA HTML)", rec.Code)
	}
}

func TestCacheControlClassification(t *testing.T) {
	cases := map[string]string{
		"index.html":               "no-cache",
		"assets/index-AbC12345.js": "public, max-age=31536000, immutable",
		"assets/plain.js":          "public, max-age=3600",
		"favicon.ico":              "public, max-age=3600",
	}
	for name, want := range cases {
		if got := cacheControl(name); got != want {
			t.Errorf("cacheControl(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestGzipAndPlainETagsDiffer(t *testing.T) {
	handler := Handler()
	target := hashedAssetPath(t)

	plain := get(t, handler, target, nil)
	zipped := get(t, handler, target, map[string]string{"Accept-Encoding": "gzip"})
	if zipped.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("gzip request Content-Encoding = %q, want gzip (asset must have a gzipped variant)", zipped.Header().Get("Content-Encoding"))
	}
	if plain.Header().Get("ETag") == "" || plain.Header().Get("ETag") == zipped.Header().Get("ETag") {
		t.Fatalf("plain ETag %q and gzip ETag %q must differ", plain.Header().Get("ETag"), zipped.Header().Get("ETag"))
	}
	// Revalidating the gzip variant with its own ETag is a 304; with
	// the plain variant's ETag it must re-serve the gzipped body.
	if rec := get(t, handler, target, map[string]string{
		"Accept-Encoding": "gzip", "If-None-Match": zipped.Header().Get("ETag"),
	}); rec.Code != http.StatusNotModified {
		t.Errorf("gzip revalidation = %d, want 304", rec.Code)
	}
	if rec := get(t, handler, target, map[string]string{
		"Accept-Encoding": "gzip", "If-None-Match": plain.Header().Get("ETag"),
	}); rec.Code != http.StatusOK || rec.Header().Get("Content-Encoding") != "gzip" {
		t.Errorf("plain ETag on gzip request = %d/%q, want 200 gzip", rec.Code, rec.Header().Get("Content-Encoding"))
	}
	if got := zipped.Header().Get("Vary"); !strings.Contains(got, "Accept-Encoding") {
		t.Errorf("Vary = %q, want Accept-Encoding", got)
	}
}

func TestAcceptsGzip(t *testing.T) {
	cases := map[string]bool{
		"":                    false,
		"gzip":                true,
		"br, gzip":            true,
		"br":                  false,
		"gzip;q=0":            false,
		"gzip;q=0.0":          false,
		"gzip;q=0.5":          true,
		"*":                   true,
		"*;q=0":               false,
		"gzip;q=0, *;q=1":     false, // explicit refusal beats the wildcard
		"GZIP":                true,
		"deflate, gzip;q=1.0": true,
	}
	for header, want := range cases {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Accept-Encoding", header)
		if got := acceptsGzip(req); got != want {
			t.Errorf("acceptsGzip(%q) = %v, want %v", header, got, want)
		}
	}
}

func TestCompressibleSkipsAlreadyCompressed(t *testing.T) {
	for _, typ := range []string{"text/html; charset=utf-8", "text/css", "text/javascript", "image/svg+xml", "application/json"} {
		if !compressible(typ) {
			t.Errorf("compressible(%q) = false, want true", typ)
		}
	}
	for _, typ := range []string{"image/png", "image/jpeg", "image/webp", "font/woff2", "application/zip", "application/gzip", "application/octet-stream"} {
		if compressible(typ) {
			t.Errorf("compressible(%q) = true, want false (already compressed)", typ)
		}
	}
}

func TestInlineScriptHashes(t *testing.T) {
	hashes := InlineScriptHashes()
	if len(hashes) == 0 {
		t.Fatal("no inline script hashes for index.html; CSP would block the theme script")
	}
	pattern := regexp.MustCompile(`^sha256-[A-Za-z0-9+/]{43}=$`)
	for _, hash := range hashes {
		if !pattern.MatchString(hash) {
			t.Errorf("hash %q is not a sha256 CSP source", hash)
		}
	}
}

func TestHeadHashedAsset(t *testing.T) {
	handler := Handler()
	target := hashedAssetPath(t)
	plain := get(t, handler, target, nil)

	req := httptest.NewRequest(http.MethodHead, target, nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Body.Len() != 0 {
		t.Errorf("HEAD = %d with %d body bytes, want 200 empty", rec.Code, rec.Body.Len())
	}
	if rec.Header().Get("Content-Length") != plain.Header().Get("Content-Length") {
		t.Errorf("HEAD Content-Length %q != GET %q", rec.Header().Get("Content-Length"), plain.Header().Get("Content-Length"))
	}
}
