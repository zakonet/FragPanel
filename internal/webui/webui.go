package webui

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"embed"
	"encoding/base64"
	"encoding/hex"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed dist
var assets embed.FS

// Static assets are embedded and immutable for the life of the process, so
// they are loaded (and gzip-compressed, for text types) once at first use
// and then served from memory with strong ETags. Vite emits content-hashed
// filenames under assets/, which makes them safe to cache for a year;
// index.html must always revalidate so a panel upgrade takes effect on the
// next page load.

type asset struct {
	body        []byte
	gzipped     []byte // nil when compression does not pay off
	contentType string
	etag        string
	modTime     time.Time
	cacheable   string // Cache-Control value
}

var (
	loadOnce sync.Once
	loaded   map[string]*asset
)

// hashedAsset matches Vite-style content hashes: name-<hash>.ext where the
// hash is at least 8 base64url-ish characters.
var hashedAsset = regexp.MustCompile(`-[A-Za-z0-9_-]{8,}\.[A-Za-z0-9]+$`)

func loadAssets() map[string]*asset {
	loadOnce.Do(func() {
		loaded = make(map[string]*asset)
		dist, err := fs.Sub(assets, "dist")
		if err != nil {
			panic(err)
		}
		_ = fs.WalkDir(dist, ".", func(name string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			body, err := fs.ReadFile(dist, name)
			if err != nil {
				return err
			}
			info, err := entry.Info()
			if err != nil {
				return err
			}
			sum := sha256.Sum256(body)
			a := &asset{
				body:        body,
				contentType: contentType(name),
				etag:        `"` + hex.EncodeToString(sum[:16]) + `"`,
				modTime:     info.ModTime(),
				cacheable:   cacheControl(name),
			}
			if compressible(a.contentType) && len(body) >= 512 {
				var buf bytes.Buffer
				zw, _ := gzip.NewWriterLevel(&buf, gzip.BestCompression)
				_, _ = zw.Write(body)
				_ = zw.Close()
				if buf.Len() < len(body) {
					a.gzipped = buf.Bytes()
				}
			}
			loaded[name] = a
			return nil
		})
	})
	return loaded
}

func cacheControl(name string) string {
	switch {
	case name == "index.html":
		return "no-cache"
	case strings.HasPrefix(name, "assets/") && hashedAsset.MatchString(path.Base(name)):
		return "public, max-age=31536000, immutable"
	default:
		return "public, max-age=3600"
	}
}

// compressible reports whether a content type is worth gzipping. Types
// that are already compressed (images, fonts in woff2, archives) are
// served as-is.
func compressible(contentType string) bool {
	base, _, _ := strings.Cut(contentType, ";")
	switch strings.TrimSpace(base) {
	case "text/html", "text/css", "text/javascript", "application/javascript",
		"application/json", "image/svg+xml", "text/plain", "text/xml",
		"application/xml", "application/wasm":
		return true
	}
	return false
}

var inlineScript = regexp.MustCompile(`(?is)<script([^>]*)>(.*?)</script\s*>`)

// InlineScriptHashes returns CSP hash sources ("sha256-<base64>") for the
// inline <script> blocks in the embedded index.html (currently the
// pre-paint theme script). Computing them from the embedded file keeps
// the server's Content-Security-Policy correct across frontend rebuilds
// without allowing 'unsafe-inline' scripts.
func InlineScriptHashes() []string {
	index, ok := loadAssets()["index.html"]
	if !ok {
		return nil
	}
	var hashes []string
	for _, match := range inlineScript.FindAllSubmatch(index.body, -1) {
		if strings.Contains(strings.ToLower(string(match[1])), "src=") {
			continue
		}
		sum := sha256.Sum256(match[2])
		hashes = append(hashes, "sha256-"+base64.StdEncoding.EncodeToString(sum[:]))
	}
	return hashes
}

func contentType(name string) string {
	switch {
	case strings.HasSuffix(name, ".html"):
		return "text/html; charset=utf-8"
	case strings.HasSuffix(name, ".js"):
		return "text/javascript; charset=utf-8"
	case strings.HasSuffix(name, ".css"):
		return "text/css; charset=utf-8"
	case strings.HasSuffix(name, ".svg"):
		return "image/svg+xml"
	case strings.HasSuffix(name, ".json"):
		return "application/json; charset=utf-8"
	}
	if typ := mime.TypeByExtension(path.Ext(name)); typ != "" {
		return typ
	}
	return "application/octet-stream"
}

// acceptsGzip reports whether the client accepts gzip encoding. An
// explicit gzip entry wins over "*", and q=0 is a refusal while any
// positive q (e.g. 0.5) is acceptance.
func acceptsGzip(r *http.Request) bool {
	star := false
	for _, part := range strings.Split(r.Header.Get("Accept-Encoding"), ",") {
		encoding, params, _ := strings.Cut(strings.TrimSpace(part), ";")
		encoding = strings.ToLower(strings.TrimSpace(encoding))
		if encoding != "gzip" && encoding != "*" {
			continue
		}
		accepted := true
		for _, param := range strings.Split(params, ";") {
			key, value, found := strings.Cut(strings.TrimSpace(param), "=")
			if found && strings.EqualFold(key, "q") {
				if q, err := strconv.ParseFloat(strings.TrimSpace(value), 64); err == nil {
					accepted = q > 0
				}
			}
		}
		if encoding == "gzip" {
			return accepted
		}
		star = accepted
	}
	return star
}

func Handler() http.Handler {
	files := loadAssets()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if name == "." || name == "" {
			name = "index.html"
		}
		a, ok := files[name]
		if !ok {
			// SPA fallback for extensionless client-side routes only;
			// a missing hashed asset must 404 so stale caches surface
			// instead of silently receiving HTML.
			if path.Ext(name) != "" || strings.HasPrefix(name, "assets/") {
				http.NotFound(w, r)
				return
			}
			a, ok = files["index.html"]
			if !ok {
				http.NotFound(w, r)
				return
			}
		}
		// The gzipped and plain bodies are different representations,
		// so they get different strong ETags; a cache must not answer
		// a gzip request with the plain variant (or vice versa).
		body := a.body
		etag := a.etag
		gzipped := a.gzipped != nil && acceptsGzip(r)
		if gzipped {
			body = a.gzipped
			etag = strings.TrimSuffix(a.etag, `"`) + `-gzip"`
		}
		header := w.Header()
		header.Set("Content-Type", a.contentType)
		header.Set("Cache-Control", a.cacheable)
		header.Set("ETag", etag)
		header.Add("Vary", "Accept-Encoding")
		if gzipped {
			header.Set("Content-Encoding", "gzip")
		}
		if !a.modTime.IsZero() {
			header.Set("Last-Modified", a.modTime.UTC().Format(http.TimeFormat))
		}
		if match := r.Header.Get("If-None-Match"); match != "" {
			for _, candidate := range strings.Split(match, ",") {
				candidate = strings.TrimSpace(candidate)
				candidate = strings.TrimPrefix(candidate, "W/")
				if candidate == etag || candidate == "*" {
					w.WriteHeader(http.StatusNotModified)
					return
				}
			}
		}
		header.Set("Content-Length", strconv.Itoa(len(body)))
		if r.Method == http.MethodHead {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(body)
	})
}
