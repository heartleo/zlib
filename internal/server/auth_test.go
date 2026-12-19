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
