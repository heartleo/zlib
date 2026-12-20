package cli

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/heartleo/zlib/internal/zlib"
)

func TestWebBookCoverRetriesUnavailableDetail(t *testing.T) {
	t.Setenv(zlib.EnvProxy, "")
	var calls atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cover := ""
		if calls.Add(1) == 2 {
			cover = "http://covers.example/invalid.jpg"
		}
		fmt.Fprintf(w, `{"success":1,"book":{"id":101,"hash":"aaa","title":"Test","cover":%q}}`, cover)
	}))
	defer upstream.Close()

	a := &webApp{client: func() (*zlib.Client, string, error) {
		c := zlib.NewClient(zlib.WithDomain(upstream.URL))
		c.SetCookies(map[string]string{"remix_userid": "1", "remix_userkey": "fixture"})
		return c, "1", nil
	}}
	a.cacheBookCover("101:aaa", "http://covers.example/expired.jpg")
	for i := range 3 {
		req := httptest.NewRequest("GET", "/", nil)
		req.SetPathValue("ref", "101:aaa")
		rec := httptest.NewRecorder()
		a.bookCover(rec, req)
		if rec.Code != 404 || strings.Contains(rec.Body.String(), "covers.example") {
			t.Fatalf("unexpected cover response: %d %s", rec.Code, rec.Body.String())
		}
		if got := calls.Load(); got != int32(i+1) {
			t.Fatalf("request %d: got %d detail calls", i+1, got)
		}
	}
}

func TestWebFeedPreservesDirectCovers(t *testing.T) {
	a := &webApp{}
	b := zlib.Book{ID: "101", Hash: "aaa", Cover: "https://covers.example/direct.jpg"}
	for _, feed := range []string{"favorites", "search", "history"} {
		if feed == "history" {
			b.Hash = ""
		}
		got := a.publicFeedBook(feed, b)
		id, ok := strings.CutPrefix(got.Cover, "/api/v1/cover/")
		if !ok || a.covers[id] != b.Cover {
			t.Errorf("%s: expected a local cover ID, got %q", feed, got.Cover)
		}
	}
}
