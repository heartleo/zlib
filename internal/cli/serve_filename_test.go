package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heartleo/zlib/internal/zlib"
)

func TestWebBrowserRejectsInterruptedBook(t *testing.T) {
	t.Setenv(zlib.EnvProxy, "")
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/eapi/book/1/abc":
			fmt.Fprint(w, `{"success":1,"book":{"id":1,"hash":"abc","extension":"epub"}}`)
		case "/eapi/book/1/abc/file":
			fmt.Fprintf(w, `{"success":1,"file":{"downloadLink":%q}}`, "http://"+r.Host+"/file")
		case "/file":
			w.Header().Set("Content-Disposition", "attachment; filename=book.epub")
			// A chunked response has no Content-Length to signal a short read.
			fmt.Fprint(w, strings.Repeat("partial", 8192))
			w.(http.Flusher).Flush()
			panic(http.ErrAbortHandler)
		default:
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()
	app := &webApp{root: t.TempDir(), client: func() (*zlib.Client, string, error) {
		c := zlib.NewClient(zlib.WithDomain(upstream.URL))
		c.SetCookies(map[string]string{"remix_userid": "1", "remix_userkey": "fixture"})
		return c, "1", nil
	}}
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.SetPathValue("ref", "1:abc")
		app.download(w, r)
	}))
	defer backend.Close()
	resp, err := backend.Client().Post(backend.URL, "application/json", strings.NewReader(`{"target":"browser"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected a started download, got %d", resp.StatusCode)
	}
	if n, err := io.Copy(io.Discard, resp.Body); err == nil || n == 0 {
		t.Fatalf("expected an interrupted transfer after some data, got %d bytes and %v", n, err)
	}
}

func TestWebDownloadUsesCLIFilename(t *testing.T) {
	t.Setenv("ZLIB_DATA_DIR", t.TempDir())
	for _, k := range settingEnvNames() {
		t.Setenv(k, "")
	}
	t.Setenv(nameLayoutEnv, "author-title")
	for _, tt := range []struct {
		disposition, name string
	}{
		{`attachment; filename="Original Title (z-lib.example).epub"`, "Original Title.epub"},
		{`attachment; filename="Part A; C++ 100% (z-lib.example).epub"`, "Part A; C++ 100%.epub"},
		{`attachment; filename="fallback.epub"; filename*=UTF-8''` + url.PathEscape("书名 第一卷 (z-lib.example).epub"), "书名 第一卷.epub"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/eapi/book/1/abc":
					fmt.Fprint(w, `{"success":1,"book":{"id":1,"hash":"abc","title":"Garden Atlas","author":"Writer","extension":"epub"}}`)
				case "/eapi/book/1/abc/file":
					fmt.Fprintf(w, `{"success":1,"file":{"downloadLink":%q}}`, "http://"+r.Host+"/file")
				case "/file":
					w.Header().Set("Content-Disposition", tt.disposition)
					fmt.Fprint(w, "book")
					w.(http.Flusher).Flush()
					fmt.Fprint(w, " bytes")
				default:
					http.NotFound(w, r)
				}
			}))
			defer upstream.Close()
			a := &webApp{root: t.TempDir(), client: func() (*zlib.Client, string, error) {
				c := zlib.NewClient(zlib.WithDomain(upstream.URL))
				c.SetCookies(map[string]string{"remix_userid": "1", "remix_userkey": "fixture"})
				return c, "1", nil
			}}
			if err := a.load(); err != nil {
				t.Fatal(err)
			}
			client, _, _ := a.client()
			defer client.CloseIdleConnections()
			m := newDownloadModel("1:abc", t.TempDir(), client)
			m.noEmbed = true
			m, err := m.runPlain(io.Discard)
			if err != nil {
				t.Fatal(err)
			}
			canonical := filepath.Base(m.savedPath)
			if canonical != tt.name {
				t.Errorf("CLI name = %q, want %q", canonical, tt.name)
			}
			data, err := os.ReadFile(m.savedPath)
			if err != nil || string(data) != "book bytes" {
				t.Fatalf("CLI file = %q, %v", data, err)
			}
			call := func(target string) *httptest.ResponseRecorder {
				t.Helper()
				r := httptest.NewRequest("POST", "/", strings.NewReader(`{"target":"`+target+`"}`))
				r.SetPathValue("ref", "1:abc")
				w := httptest.NewRecorder()
				a.download(w, r)
				if w.Code != http.StatusOK {
					t.Fatalf("%s returned %d %s", target, w.Code, w.Body.String())
				}
				return w
			}
			for _, layout := range []string{a.prefs.Layout, "Copy {title}"} {
				a.prefs.Layout = layout
				w := call("browser")
				_, params, err := mime.ParseMediaType(w.Header().Get("Content-Disposition"))
				if err != nil || params["filename"] != canonical || w.Header().Get("X-Zlib-Filename") != url.PathEscape(canonical) || w.Body.String() != string(data) {
					t.Errorf("browser layout %q: headers %v, body %q, want CLI name %q and bytes", layout, w.Header(), w.Body.String(), canonical)
				}
			}
			a.prefs.Folder = "Books"
			for _, want := range []string{"Books/Copy Garden Atlas.epub", "Books/Copy Garden Atlas (1).epub"} {
				w := call("server")
				var saved struct{ Path, Filename string }
				if err := json.Unmarshal(w.Body.Bytes(), &saved); err != nil || saved.Path != want || saved.Filename != canonical {
					t.Errorf("server copy = %s, want path %q and filename %q", w.Body.String(), want, canonical)
				}
				if b, err := os.ReadFile(filepath.Join(a.root, want)); err != nil || string(b) != string(data) {
					t.Errorf("server file = %q, %v", b, err)
				}
			}
		})
	}
}
