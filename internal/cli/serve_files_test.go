package cli

import (
	"fmt"
	"mime"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heartleo/zlib/internal/zlib"
)

func TestWebInvalidSaveFolderBeforeDownload(t *testing.T) {
	a := &webApp{root: t.TempDir(), client: func() (*zlib.Client, string, error) {
		t.Fatal("invalid server directory must fail before starting a download")
		return nil, "", nil
	}}
	a.prefs.Folder = ".books"
	r := httptest.NewRequest("POST", "/", strings.NewReader(`{"target":"server"}`))
	r.SetPathValue("ref", "1:abc")
	w := httptest.NewRecorder()
	a.download(w, r)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "invalid_settings") {
		t.Fatalf("unexpected save response: %d %s", w.Code, w.Body.String())
	}
}

func TestWebDotPrefixedDownload(t *testing.T) {
	t.Setenv(zlib.EnvProxy, "")
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/eapi/book/1/abc":
			fmt.Fprint(w, `{"success":1,"book":{"id":1,"hash":"abc","title":".NET Guide","extension":"epub"}}`)
		case "/eapi/book/1/abc/file":
			fmt.Fprintf(w, `{"success":1,"file":{"downloadLink":%q}}`, "http://"+r.Host+"/file")
		case "/file":
			w.Header().Set("Content-Disposition", `attachment; filename=".NET Guide.epub"`)
			fmt.Fprint(w, "book")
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
	call := func(target string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "/", strings.NewReader(`{"target":"`+target+`"}`))
		r.SetPathValue("ref", "1:abc")
		w := httptest.NewRecorder()
		a.download(w, r)
		return w
	}
	// Browser and delivery targets must ignore a stale server folder.
	a.prefs.Folder = ".books"
	browser := call("browser")
	_, params, err := mime.ParseMediaType(browser.Header().Get("Content-Disposition"))
	if err != nil || params["filename"] != ".NET Guide.epub" || browser.Body.String() != "book" {
		t.Errorf("browser download: %d %v %s", browser.Code, params, browser.Body.String())
	}
	// The local SMTP stub closes immediately. A delivery failure instead of
	// a save failure proves the temporary file reached the mail sender.
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	go func() {
		if conn, err := listener.Accept(); err == nil {
			_ = conn.Close()
		}
	}()
	a.prefs.Kindle = zlib.KindleConfig{To: "reader@kindle.com", From: "user@example.com", SMTPHost: "127.0.0.1", SMTPPort: listener.Addr().(*net.TCPAddr).Port}
	a.prefs.SMTP = "fixture"
	if w := call("kindle"); w.Code != http.StatusBadGateway || !strings.Contains(w.Body.String(), "delivery_failed") {
		t.Errorf("temporary delivery: %d %s", w.Code, w.Body.String())
	}
	if entries, err := os.ReadDir(a.root); err != nil || len(entries) != 0 {
		t.Errorf("temporary files left: %v, %v", entries, err)
	}
	a.prefs.Folder = "Books"
	if w := call("server"); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "Books/_.NET Guide.epub") {
		t.Fatalf("server save: %d %s", w.Code, w.Body.String())
	}
	if b, err := os.ReadFile(filepath.Join(a.root, "Books", "_.NET Guide.epub")); err != nil || string(b) != "book" {
		t.Errorf("saved book = %q, %v", b, err)
	}
}

func TestWebDeliveryPreflight(t *testing.T) {
	t.Setenv("ZLIB_DATA_DIR", t.TempDir())
	a := &webApp{root: t.TempDir(), client: func() (*zlib.Client, string, error) {
		t.Fatal("started a download before validating delivery settings")
		return nil, "", nil
	}}
	for target, want := range map[string]string{
		"kindle": "kindle_settings",
		"weread": "weread_settings",
		"other":  "invalid_input",
	} {
		for _, handler := range []http.HandlerFunc{a.download, a.deliverFile} {
			r := httptest.NewRequest("POST", "/", strings.NewReader(`{"target":"`+target+`"}`))
			r.SetPathValue("ref", "1:abc")
			w := httptest.NewRecorder()
			handler(w, r)
			if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), want) {
				t.Errorf("%s: got %d %s, want 400 %s", target, w.Code, w.Body.String(), want)
			}
		}
	}
}
