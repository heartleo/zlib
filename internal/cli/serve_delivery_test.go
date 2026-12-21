package cli

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/heartleo/zlib/internal/config"
	"github.com/heartleo/zlib/internal/weread"
	"github.com/heartleo/zlib/internal/zlib"
)

func TestWebWeReadVerificationResumesSameLogin(t *testing.T) {
	t.Setenv("ZLIB_DATA_DIR", t.TempDir())
	fakeWeReadAPI(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/auth/getLoginUid":
			fmt.Fprint(w, `{"uid":"ticket"}`)
		case "/api/auth/getLoginInfo":
			if r.URL.Query().Get("uid") != "ticket" {
				t.Error("ticket changed")
			}
			if r.URL.Query().Get("otp") != "123456" {
				fmt.Fprint(w, `{"logicCode":"NEED_OTP"}`)
				return
			}
			http.SetCookie(w, &http.Cookie{Name: "wr_skey", Value: "fixture", Path: "/"})
			http.SetCookie(w, &http.Cookie{Name: "wr_vid", Value: "42", Path: "/"})
			fmt.Fprint(w, `{"succeed":true}`)
		case "/web/user":
			fmt.Fprint(w, `{"name":"Reader"}`)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	})
	c := newWeReadClient()
	qr, err := c.RequestQRCode(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	a := &webApp{qr: &webQR{c, qr}}
	confirm := func(body string) string {
		r := httptest.NewRequest("POST", "/weread/confirm", strings.NewReader(body))
		r.SetPathValue("action", "confirm")
		w := httptest.NewRecorder()
		a.weRead(w, r)
		if w.Code != 200 {
			t.Fatalf("confirm status %d", w.Code)
		}
		return strings.TrimSpace(w.Body.String())
	}
	if confirm("{}") != `{"needsCode":true}` || a.qr == nil {
		t.Fatal("lost pending session")
	}
	if _, err := config.LoadWeRead(); err == nil {
		t.Fatal("saved before verification")
	}
	if confirm(`{"otp":"123456"}`) != "true" || a.qr != nil {
		t.Fatal("confirmation did not consume the ticket")
	}
	if got, err := config.LoadWeRead(); err != nil || got.Name != "Reader" {
		t.Fatal("login was not saved")
	}
}

func TestWebSettingsDeliveryFormats(t *testing.T) {
	t.Setenv("ZLIB_DATA_DIR", t.TempDir())
	w := httptest.NewRecorder()
	new(webApp).settings(w, httptest.NewRequest("GET", "/settings", nil))
	var settings struct {
		Formats map[string][]string `json:"deliveryFormats"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &settings); err != nil {
		t.Fatal(err)
	}
	for target, extensions := range map[string][]string{"kindle": kindleAllowedTypes, "weread": weread.ImportFormats} {
		got := settings.Formats[target]
		if len(got) != len(extensions) {
			t.Errorf("%s formats = %v, want %d extensions", target, got, len(extensions))
			continue
		}
		for _, ext := range extensions {
			if !slices.Contains(got, strings.TrimPrefix(ext, ".")) {
				t.Errorf("%s formats = %v, missing %s", target, got, ext)
			}
		}
	}
}

func webDeliveryApp(t *testing.T) *webApp {
	t.Helper()
	t.Setenv("ZLIB_DATA_DIR", t.TempDir())
	t.Setenv(zlib.EnvProxy, "")
	if err := config.SaveWeRead(weread.Credentials{VID: "fixture", SessionKey: "fixture"}); err != nil {
		t.Fatal(err)
	}
	a := &webApp{root: t.TempDir()}
	a.prefs.Kindle = zlib.KindleConfig{To: "reader@kindle.com", From: "user@example.com", SMTPHost: "127.0.0.1", SMTPPort: 587}
	a.prefs.SMTP = "fixture"
	return a
}

func TestWebDeliveryFormatsBeforeDownload(t *testing.T) {
	a := webDeliveryApp(t)
	for _, tt := range []struct {
		target, extension string
		fileRequests      int32
		status            int
	}{
		{"kindle", "DJVU", 0, 400},
		{"weread", " .DjVu ", 0, 400},
		{"kindle", "mobi", 0, 400},
		{"weread", "docx", 0, 400},
		// An absent or supported extension allows the file request. Check the
		// actual filename too, since the returned file may differ.
		{"kindle", "", 1, 400},
		{"kindle", " .DoCx ", 1, 400},
		{"weread", "MOBI", 1, 400},
		{"browser", "DJVU", 1, 200},
		{"server", "DJVU", 1, 200},
	} {
		t.Run(tt.target+"/"+tt.extension, func(t *testing.T) {
			var details, files atomic.Int32
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/eapi/book/1/abc":
					details.Add(1)
					fmt.Fprintf(w, `{"success":1,"book":{"id":1,"hash":"abc","extension":%q}}`, tt.extension)
				case "/eapi/book/1/abc/file":
					files.Add(1)
					fmt.Fprintf(w, `{"success":1,"file":{"downloadLink":%q}}`, "http://"+r.Host+"/file")
				case "/file":
					w.Header().Set("Content-Disposition", `attachment; filename="book.djvu"`)
					fmt.Fprint(w, "book")
				default:
					http.NotFound(w, r)
				}
			}))
			defer upstream.Close()
			a.client = func() (*zlib.Client, string, error) {
				c := zlib.NewClient(zlib.WithDomain(upstream.URL))
				c.SetCookies(map[string]string{"remix_userid": "1", "remix_userkey": "fixture"})
				return c, "1", nil
			}
			r := httptest.NewRequest("POST", "/", strings.NewReader(`{"target":"`+tt.target+`"}`))
			r.SetPathValue("ref", "1:abc")
			w := httptest.NewRecorder()
			a.download(w, r)
			if details.Load() != 1 || files.Load() != tt.fileRequests {
				t.Errorf("detail/file requests = %d/%d, want 1/%d", details.Load(), files.Load(), tt.fileRequests)
			}
			if w.Code != tt.status || (tt.status == 400 && !strings.Contains(w.Body.String(), "unsupported_format")) {
				t.Errorf("download returned %d %s", w.Code, w.Body.String())
			}
		})
	}
}

func TestWebSavedDeliveryFormats(t *testing.T) {
	a := webDeliveryApp(t)
	if err := os.WriteFile(filepath.Join(a.root, "book.DjVu"), []byte("book"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{"kindle", "weread"} {
		r := httptest.NewRequest("POST", "/", strings.NewReader(`{"path":"book.DjVu","target":"`+target+`"}`))
		w := httptest.NewRecorder()
		a.deliverFile(w, r)
		if w.Code != 400 || !strings.Contains(w.Body.String(), "unsupported_format") {
			t.Errorf("%s returned %d %s", target, w.Code, w.Body.String())
		}
	}
}
