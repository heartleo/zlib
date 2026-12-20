package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLoginGuard(t *testing.T) {
	t.Setenv("ZLIB_DATA_DIR", t.TempDir())
	h, err := New(io.Discard, http.NotFoundHandler(), func() Catalog { return Catalog{} })
	if err != nil {
		t.Fatal(err)
	}
	for i := range 11 {
		r := httptest.NewRequest("POST", "http://localhost/api/v1/session", strings.NewReader("{}"))
		want := 401
		if i > 0 {
			r.Header.Set("X-Zlib-Web", "1")
		}
		switch i {
		case 0:
			want = 403
		case 1:
			r.Header.Set("Origin", "https://other.example")
			want = 403
		case 10:
			want = 429
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("attempt %d = %d, want %d", i, w.Code, want)
		}
	}
}

func TestSessionCookieOnLogout(t *testing.T) {
	for _, tc := range []struct {
		name, target, origin string
		secure               bool
	}{
		{"local", "http://127.0.0.1/", "http://127.0.0.1", false},
		{"tls", "https://books.example/", "", true},
		{"proxy", "http://books.example/", "https://books.example", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := &auth{sessions: make(map[string]session)}
			r := httptest.NewRequest("POST", tc.target, nil)
			r.Header.Set("Origin", tc.origin)
			login := httptest.NewRecorder()
			a.issue(login, r)
			issued := login.Result().Cookies()[0]
			r.AddCookie(issued)
			r.SetPathValue("action", "logout")
			logout := httptest.NewRecorder()
			a.manage(logout, r)
			if logout.Code != 200 || len(a.sessions) != 0 || len(logout.Result().Cookies()) != 1 {
				t.Fatal("logout did not revoke the session and expire its cookie")
			}
			expired := logout.Result().Cookies()[0]
			if expired.Value != "" || expired.MaxAge >= 0 || issued.MaxAge <= 0 {
				t.Fatal("unexpected session cookie lifetime")
			}
			for _, c := range []*http.Cookie{issued, expired} {
				if c.Name != cookieName || c.Path != "/" || !c.HttpOnly || c.Secure != tc.secure || c.SameSite != http.SameSiteStrictMode {
					t.Fatalf("unexpected session cookie flags (max-age %d, secure %v)", c.MaxAge, c.Secure)
				}
			}
		})
	}
}

func TestCatalogAuthCache(t *testing.T) {
	t.Setenv("ZLIB_DATA_DIR", t.TempDir())
	a, err := newAuth(io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	const pass = "fixture-reader"
	p, err := NewPassword(pass)
	if err != nil {
		t.Fatal(err)
	}
	c := Catalog{User: "reader", Password: p, Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})}
	h := a.catalog(func() Catalog { return c })
	check := func(user, password string, want int) {
		t.Helper()
		r := httptest.NewRequest("GET", "/opds/", nil)
		r.SetBasicAuth(user, password)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("catalog returned %d, want %d", w.Code, want)
		}
	}
	// A working reader must not exhaust the authentication limit while browsing.
	for range 12 {
		check("reader", pass, 204)
	}
	check("reader", "fixture-invalid", 401)
	check("other", pass, 401)
	c.User = "other"
	check("reader", pass, 401)
	c.User = "reader"
	c.Password.Salt = "fixture-different"
	check("reader", pass, 401)
	c.Password = p
	c.Password.Hash = "fixture-different"
	check("reader", pass, 401)
}
