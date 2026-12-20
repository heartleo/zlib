package cli

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/heartleo/zlib/internal/server"
)

func TestServeAddr(t *testing.T) {
	t.Setenv("ZLIB_PORT", "18765") // Compose host port does not configure the binary.
	for _, tc := range []struct {
		name string
		env  string
		args []string
		want string
	}{
		{"default", "", nil, "127.0.0.1:18766"},
		{"environment", " 18767 ", nil, "127.0.0.1:18767"},
		{"explicit port", "invalid", []string{"--port", "65535"}, "127.0.0.1:65535"},
		{"automatic", "18767", []string{"--port", "0"}, "127.0.0.1:0"},
		{"container", "invalid", []string{"--addr", "0.0.0.0:18765"}, "0.0.0.0:18765"},
		{"IPv6", "", []string{"--addr", "[::1]:0"}, "[::1]:0"},
		{"conflicting flags", "", []string{"--port", "18766", "--addr", "127.0.0.1:0"}, ""},
		{"invalid environment", "0.0.0.0:18767", nil, ""},
		{"negative", "", []string{"--port", "-1"}, ""},
		{"overflow", "", []string{"--port", "65536"}, ""},
		{"empty port", "", []string{"--port="}, ""},
		{"empty address", "", []string{"--addr="}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ZLIB_SERVE_PORT", tc.env)
			cmd := newServeCommand()
			if err := cmd.ParseFlags(tc.args); err != nil {
				t.Fatal(err)
			}
			got, err := serveAddr(cmd)
			if tc.want == "" {
				if exitCode(err) != exitUsage {
					t.Fatalf("expected usage error, got %q, %v", got, err)
				}
			} else if err != nil || got != tc.want {
				t.Fatalf("got %q, %v, want %q", got, err, tc.want)
			}
		})
	}
}

func TestWebRuntimeRoutes(t *testing.T) {
	t.Setenv("ZLIB_DATA_DIR", t.TempDir())
	for _, k := range settingEnvNames() {
		t.Setenv(k, "")
	}
	h, err := newWeb(t.TempDir(), io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		return w
	}
	for _, tc := range []struct {
		path string
		code int
		mime string
	}{
		{"/healthz", 200, "application/json"},
		{"/api/v1/session", 200, "application/json"},
		{"/api/v1/settings", 401, "application/json"},
		{"/api", 404, "application/json"},
		{"/api/v2/session", 404, "application/json"},
		{"/opds/", 404, "text/plain"},
		{"/assets/", 404, "text/plain"},
		{"/assets/missing.js", 404, "text/plain"},
		{"/assets/old/chunk.js", 404, "text/plain"},
	} {
		w := get(tc.path)
		mime := w.Header().Get("Content-Type")
		if w.Code != tc.code || !strings.HasPrefix(mime, tc.mime) || w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("GET %s = %d %q, cache %q", tc.path, w.Code, mime, w.Header().Get("Cache-Control"))
		}
	}

	// A source-only build can still exercise the API, but serve must refuse
	// to start whenever the embedded index is missing or empty.
	index := get("/")
	if !server.HasUI() {
		if index.Code != http.StatusServiceUnavailable {
			t.Errorf("unavailable UI returned %d", index.Code)
		}
		return
	}
	if index.Code != http.StatusOK || !bytes.Contains(index.Body.Bytes(), []byte(`id="root"`)) {
		t.Fatalf("serve would start without a usable index (GET / = %d)", index.Code)
	}
	for _, path := range []string{"/settings/security", "/search?q=fixture"} {
		w := get(path)
		if w.Code != http.StatusOK || !bytes.Equal(index.Body.Bytes(), w.Body.Bytes()) || w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("GET %s did not return the uncached index", path)
		}
	}
}
