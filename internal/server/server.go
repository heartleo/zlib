// Package server owns web sessions, the HTTP boundary and embedded UI.
package server

import (
	"crypto/hmac"
	"crypto/sha256"
	"embed"
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"strings"
	"sync"
	"time"
)

//go:embed static
var assets embed.FS

// A source-only build includes just the placeholder. Startup and the SPA
// fallback must agree on whether there is an index to serve.
var ui, _ = fs.Sub(assets, "static/embedded")
var uiIndex, _ = fs.ReadFile(ui, "index.html")

func HasUI() bool { return len(uiIndex) > 0 }

func JSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func Fail(w http.ResponseWriter, status int, code string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	JSON(w, map[string]string{"error": code})
}

func Read(w http.ResponseWriter, r *http.Request, v any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
	d.DisallowUnknownFields()
	if d.Decode(v) != nil || d.Decode(new(any)) != io.EOF {
		Fail(w, 400, "invalid_input")
		return false
	}
	return true
}

type Catalog struct {
	User     string
	Password Password
	Handler  http.Handler
}

type catalogCache struct {
	sync.Mutex
	tag      []byte
	verifier Password
	until    time.Time
}

func (a *auth) catalog(get func() Catalog) http.HandlerFunc {
	var cache catalogCache
	// Cache only a keyed tag of a previously verified Basic header. The key
	// lives for this handler's lifetime and never leaves memory.
	key := []byte(random())
	return func(w http.ResponseWriter, r *http.Request) {
		c := get()
		if c.Handler == nil || c.User == "" || c.Password.Hash == "" {
			http.NotFound(w, r)
			return
		}
		user, pass, ok := r.BasicAuth()
		if ok {
			mac := hmac.New(sha256.New, key)
			mac.Write([]byte(r.Header.Get("Authorization")))
			tag := mac.Sum(nil)
			cache.Lock()
			hit := hmac.Equal(cache.tag, tag) && cache.verifier == c.Password && time.Now().Before(cache.until)
			cache.Unlock()
			if hit && equal(user, c.User) {
				c.Handler.ServeHTTP(w, r)
				return
			}
			if !a.allow(r, "opds") {
				Fail(w, 429, "rate_limited")
				return
			}
			select {
			case a.work <- struct{}{}:
			default:
				Fail(w, 429, "rate_limited")
				return
			}
			good := c.Password.Match(pass) && equal(user, c.User)
			<-a.work
			if good {
				cache.Lock()
				cache.tag = tag
				cache.verifier = c.Password
				cache.until = time.Now().Add(10 * time.Minute)
				cache.Unlock()
				c.Handler.ServeHTTP(w, r)
				return
			}
		}
		w.Header().Set("WWW-Authenticate", `Basic realm="zlib OPDS", charset="UTF-8"`)
		http.Error(w, "authentication required", 401)
	}
}

func New(out io.Writer, api http.Handler, get func() Catalog) (http.Handler, error) {
	a, err := newAuth(out)
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { JSON(w, map[string]bool{"ok": true}) })
	mux.Handle("/opds/", http.StripPrefix("/opds", a.catalog(get)))
	mux.HandleFunc("GET /api/v1/session", a.status)
	mux.HandleFunc("POST /api/v1/session", a.login)
	mux.Handle("POST /api/v1/session/{action}", a.protect(http.HandlerFunc(a.manage)))
	mux.Handle("/api/v1/", a.protect(http.StripPrefix("/api/v1", api)))
	apiNotFound := func(w http.ResponseWriter, _ *http.Request) { Fail(w, http.StatusNotFound, "not_found") }
	mux.HandleFunc("/api", apiNotFound)
	mux.HandleFunc("/api/", apiNotFound)
	// Only cache fingerprinted assets. The license file keeps a stable name.
	mux.HandleFunc("GET /assets/{name}", func(w http.ResponseWriter, r *http.Request) {
		name := "assets/" + r.PathValue("name")
		if !fs.ValidPath(name) || strings.Count(name, "/") != 1 {
			http.NotFound(w, r)
			return
		}
		info, err := fs.Stat(ui, name)
		if err != nil || !info.Mode().IsRegular() {
			http.NotFound(w, r)
			return
		}
		if name != "assets/licenses.txt" {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		http.ServeFileFS(w, r, ui, name)
	})
	mux.Handle("GET /assets/", http.NotFoundHandler())
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" && r.Method != "HEAD" {
			http.NotFound(w, r)
			return
		}
		if !HasUI() {
			http.Error(w, "Web UI is missing. Build web before compiling zlib.", 503)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(uiIndex)
	})
	safe := http.NewCrossOriginProtection().Handler(mux)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Cache-Control", "no-store")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", "default-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:")
		if strings.HasPrefix(r.URL.Path, "/api/") && r.Method != "GET" && r.Method != "HEAD" && r.Header.Get("X-Zlib-Web") != "1" {
			Fail(w, 403, "csrf")
			return
		}
		safe.ServeHTTP(w, r)
	}), nil
}
