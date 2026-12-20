package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/heartleo/zlib/internal/zlib"
)

func TestWebBoundary(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ZLIB_DATA_DIR", dir)
	for _, k := range settingEnvNames() {
		t.Setenv(k, "")
	}
	var log bytes.Buffer
	h, err := newWeb(dir, &log)
	if err != nil {
		t.Fatal(err)
	}
	token := strings.TrimSpace(strings.TrimPrefix(log.String(), "One-time setup token: "))
	var cookie *http.Cookie
	csrf := ""
	call := func(method, path string, in any, want int, auth ...string) string {
		t.Helper()
		b, _ := json.Marshal(in)
		r := httptest.NewRequest(method, "http://localhost"+path, bytes.NewReader(b))
		r.Header.Set("X-Zlib-Web", "1")
		r.Header.Set("X-CSRF-Token", csrf)
		if cookie != nil {
			r.AddCookie(cookie)
		}
		if len(auth) > 0 {
			r.SetBasicAuth("reader", auth[0])
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s got %d, want %d", method, path, w.Code, want)
		}
		if c := w.Result().Cookies(); len(c) > 0 {
			cookie = c[0]
			if !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode {
				t.Fatal("unsafe session cookie")
			}
		}
		return w.Body.String()
	}
	const session = "/api/v1/session"
	const settings = "/api/v1/settings"
	call("GET", "/healthz", nil, 200)
	call("GET", settings, nil, 401)
	call("GET", "/opds/", nil, 404)
	call("POST", session, map[string]string{"Token": "fixture", "Password": "fixture-admin"}, 401)
	call("POST", session, map[string]string{"Token": token, "Password": "fixture-admin"}, 200)
	call("PUT", settings, nil, 403)
	var info struct{ CSRF string }
	if err := json.Unmarshal([]byte(call("GET", session, nil, 200)), &info); err != nil {
		t.Fatal(err)
	}
	csrf = info.CSRF
	o := webOptions{Theme: "dark", View: "grid", Locale: "zh", User: "reader", OPDS: true, Origin: "https://books.example"}
	call("PUT", settings, map[string]any{"Options": o, "Reader": "fixture-reader", "SMTP": "fixture-smtp"}, 200)
	got := call("GET", settings, nil, 200)
	if strings.Contains(got, "fixture-") || !strings.Contains(got, "dark") {
		t.Fatal("secret leaked or preferences not applied")
	}
	o.Folder = "../outside"
	call("PUT", settings, map[string]any{"Options": o}, 400)
	call("GET", "/opds/", nil, 401)
	call("GET", "/opds/", nil, 401, "fixture-admin")
	feed := call("GET", "/opds/", nil, 200, "fixture-reader")
	if !strings.Contains(feed, "https://books.example/opds/popular") {
		t.Fatal("catalog links escaped mount")
	}
	if !strings.Contains(call("GET", "/opds/opensearch.xml", nil, 200, "fixture-reader"), "/opds/search?q=") {
		t.Fatal("invalid OpenSearch link")
	}
	call("GET", "/opds/popular", nil, 503, "fixture-reader")
	call("GET", "/api/v1/books/search", nil, 409)
	call("GET", "/api/v1/book/bad", nil, 400)
	call("POST", session+"/logout", nil, 200)
	call("GET", settings, nil, 401, "fixture-reader")
	log.Reset()
	h, err = newWeb(dir, &log)
	if err != nil || log.Len() != 0 {
		t.Fatal("setup reopened")
	}
	call("GET", "/opds/", nil, 200, "fixture-reader")
	call("POST", session, map[string]string{"Password": "fixture-admin"}, 200)
	first := cookie
	call("POST", session, map[string]string{"Password": "fixture-admin"}, 200)
	second := cookie
	if err := json.Unmarshal([]byte(call("GET", session, nil, 200)), &info); err != nil {
		t.Fatal(err)
	}
	csrf = info.CSRF
	call("POST", session+"/revoke", nil, 200)
	cookie = first
	call("GET", settings, nil, 401)
	cookie = second
	call("POST", session+"/password", map[string]string{"Current": "fixture-admin", "Password": "fixture-new-admin"}, 200)
	call("POST", session, map[string]string{"Password": "fixture-admin"}, 401)
	call("POST", session, map[string]string{"Password": "fixture-new-admin"}, 200)
	raw, err := os.ReadFile(filepath.Join(dir, "web-admin.json"))
	if err != nil || bytes.Contains(raw, []byte("fixture-admin")) {
		t.Fatal("invalid password storage")
	}
}

func TestPublicBookRedactsLinks(t *testing.T) {
	a := new(webApp)
	b := a.public(zlib.Book{Name: "Test", Cover: "https://example.com/image", URL: "https://example.com/book", DownloadURL: "https://example.com/file"})
	data, _ := json.Marshal(b)
	if bytes.Contains(data, []byte("example.com")) || !strings.HasPrefix(b.Cover, "/api/v1/cover/") {
		t.Fatal("unexpected upstream link")
	}
}

func TestPublicBookDecodesLabelsOnceWithoutChangingStoredBook(t *testing.T) {
	a := new(webApp)
	b := zlib.Book{
		Name:        "Reader&#039;s Atlas &amp; Guide&#27;",
		Authors:     []string{"A &amp; B", "O&#x27;Brien"},
		Publisher:   "A &amp; B",
		Categories:  "Arts &amp; Crafts",
		Description: "<p>Use &lt; and &gt;</p>",
	}
	for _, got := range []zlib.Book{a.publicFeedBook("popular", b), a.public(b)} {
		if got.Name != "Reader's Atlas & Guide" || strings.Join(got.Authors, ",") != "A & B,O'Brien" ||
			got.Publisher != "A & B" || got.Categories != "Arts & Crafts" {
			t.Errorf("book labels were not decoded as text: %+v", got)
		}
		if got.Description != b.Description || b.Authors[0] != "A &amp; B" {
			t.Error("decoding display labels changed the stored authors or the rich description")
		}
	}
}

func TestWebLibrary(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ZLIB_DATA_DIR", dir)
	t.Setenv("ZLIB_DEMO_FAST", "1")
	t.Setenv(zlib.EnvProxy, "")
	upstream := newDemoServer()
	defer upstream.Close()
	a := &webApp{root: dir, client: func() (*zlib.Client, string, error) {
		c := zlib.NewClient(zlib.WithDomain(upstream.URL))
		c.SetCookies(map[string]string{"remix_userid": "1", "remix_userkey": "fixture"})
		return c, "1", nil
	}}
	book := demoCatalogue[0]
	ref := book.id + ":" + book.hash
	call := func(handler http.HandlerFunc, feed, body string) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest("POST", "/?q=book&format=epub", strings.NewReader(body))
		r.SetPathValue("feed", feed)
		r.SetPathValue("ref", ref)
		w := httptest.NewRecorder()
		handler(w, r)
		if w.Code != 200 {
			t.Fatalf("feed %s: %d %s", feed, w.Code, w.Body.String())
		}
		return w
	}
	if w := call(a.books, "search", ""); w.Code != 200 {
		t.Fatal("search failed")
	}
	for _, feed := range []string{"search", "popular", "recommended", "history", "favorites"} {
		w := call(a.books, feed, "")
		var result zlib.SearchResult
		if json.Unmarshal(w.Body.Bytes(), &result) != nil || len(result.Books) == 0 || strings.Contains(w.Body.String(), "download_url") {
			t.Fatal(feed)
		}
	}
	// Search count & multi-filter query support
	{
		r := httptest.NewRequest("GET", "/?q=book&format=epub,pdf&language=english,chinese&count=12&order=popular", nil)
		r.SetPathValue("feed", "search")
		w := httptest.NewRecorder()
		a.books(w, r)
		if w.Code != 200 {
			t.Fatalf("filtered search failed: %d %s", w.Code, w.Body.String())
		}

		bad := httptest.NewRequest("GET", "/?q=book&count=99", nil)
		bad.SetPathValue("feed", "search")
		bw := httptest.NewRecorder()
		a.books(bw, bad)
		if bw.Code != 400 {
			t.Fatalf("expected 400 for count=99, got %d", bw.Code)
		}
	}
	call(a.profile, "", "")
	a.prefs.OPDS = true
	a.prefs.Origin = "https://books.example"
	reader := http.StripPrefix("/opds", a.catalog().Handler)
	for _, path := range []string{"/opds/search?q=book", "/opds/popular", "/opds/recommended", "/opds/history", "/opds/favorites"} {
		w := httptest.NewRecorder()
		reader.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 || !strings.Contains(w.Body.String(), "https://books.example/opds/download/") {
			t.Fatalf("invalid acquisition links on %s: %d", path, w.Code)
		}
	}
	call(a.book, "", "")
	call(a.favorite, "", `{"add":false}`)
	if strings.Contains(call(a.books, "favorites", "").Body.String(), ref) {
		t.Fatal("removed favorite visible")
	}
	if ids := call(a.favoriteIDs, "", "").Body.String(); !strings.Contains(ids, ref) {
		t.Fatalf("expected hidden ref in favoriteIDs: %s", ids)
	}
	call(a.favorite, "", `{"add":true}`)
	if !strings.Contains(call(a.books, "favorites", "").Body.String(), ref) {
		t.Fatal("added favorite missing")
	}
	if ids := call(a.favoriteIDs, "", "").Body.String(); !strings.Contains(ids, ref) {
		t.Fatalf("expected added ref in favoriteIDs: %s", ids)
	}
	call(a.deleteHistory, "", "")
	{
		badHist := httptest.NewRequest("DELETE", "/", nil)
		badHist.SetPathValue("ref", "not-numeric")
		bw := httptest.NewRecorder()
		a.deleteHistory(bw, badHist)
		if bw.Code != 400 {
			t.Fatalf("expected 400 on bad history ref, got %d", bw.Code)
		}
	}
	if call(a.download, "", `{"target":"browser"}`).Body.Len() == 0 {
		t.Fatal("empty download")
	}
	w := call(a.download, "", `{"target":"server"}`)
	var saved struct{ Path string }
	if json.Unmarshal(w.Body.Bytes(), &saved) != nil || saved.Path == "" {
		t.Fatal("missing download path")
	}
	if info, err := os.Stat(filepath.Join(dir, saved.Path)); err != nil || info.Size() == 0 {
		t.Fatal("missing server download")
	}
	listed := call(a.files, "", "").Body.String()
	if !strings.Contains(listed, filepath.ToSlash(saved.Path)) {
		t.Fatalf("saved file missing from files endpoint: %s", listed)
	}
	{
		dl := httptest.NewRequest("GET", "/?path="+url.QueryEscape(filepath.ToSlash(saved.Path)), nil)
		dw := httptest.NewRecorder()
		a.downloadFile(dw, dl)
		if dw.Code != 200 || dw.Body.Len() == 0 {
			t.Fatalf("files/download failed: %d", dw.Code)
		}
		dl.Header.Set("Range", "bytes=1-")
		resumed := httptest.NewRecorder()
		a.downloadFile(resumed, dl)
		if resumed.Code != http.StatusPartialContent || resumed.Body.String() != dw.Body.String()[1:] {
			t.Fatalf("saved copy did not resume at the selected byte, status %d", resumed.Code)
		}
		badDl := httptest.NewRequest("GET", "/?path=../escape.epub", nil)
		bdw := httptest.NewRecorder()
		a.downloadFile(bdw, badDl)
		if bdw.Code != 400 {
			t.Fatalf("expected 400 on traversal download, got %d", bdw.Code)
		}
	}
	call(a.deleteFile, "", fmt.Sprintf(`{"path":%q}`, filepath.ToSlash(saved.Path)))
	if strings.Contains(call(a.files, "", "").Body.String(), filepath.ToSlash(saved.Path)) {
		t.Fatal("deleted file still listed")
	}
	// A local favorite survives an upstream outage. Mark the incomplete
	// collection so the dashboard cannot present it as an account total.
	upstream.Close()
	var fallback webFeed
	if err := json.Unmarshal(call(a.books, "favorites", "").Body.Bytes(), &fallback); err != nil || !fallback.Partial || len(fallback.Books) != 1 {
		t.Fatal("missing local-only favorites indicator")
	}
}

func TestWebHistoryCovers(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ZLIB_DATA_DIR", dir)
	t.Setenv(zlib.EnvProxy, "")

	const directCover = "https://covers.example/direct.jpg"
	const lazyCover = "https://covers.example/lazy.jpg"
	coverCache := t.TempDir()
	var imgBuf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.Set(0, 0, color.RGBA{R: 34, G: 211, B: 238, A: 255})
	if err := jpeg.Encode(&imgBuf, img, nil); err != nil {
		t.Fatal(err)
	}
	for _, raw := range []string{directCover, lazyCover} {
		name := fmt.Sprintf("%x.img", sha256.Sum256([]byte(raw)))
		if err := os.WriteFile(filepath.Join(coverCache, name), imgBuf.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	var detailCalls atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/eapi/user/book/downloaded":
			fmt.Fprintf(w, `{"success":1,"books":[`+
				`{"id":101,"hash":"aaa","title":"With Cover","cover":%q,"year":"2024","date":"2026-12-01"},`+
				`{"id":102,"hash":"bbb","title":"Without Cover","date":"2026-12-02"}`+
				`],"pagination":{"current":1,"total_pages":1}}`, directCover)
		case "/eapi/book/101/aaa":
			detailCalls.Add(1)
			fmt.Fprintf(w, `{"success":1,"book":{"id":101,"hash":"aaa","title":"With Cover","cover":%q}}`, lazyCover)
		case "/eapi/book/102/bbb":
			detailCalls.Add(1)
			fmt.Fprintf(w, `{"success":1,"book":{"id":102,"hash":"bbb","title":"Without Cover","cover":%q}}`, lazyCover)
		case "/eapi/book/103/ccc":
			fmt.Fprint(w, `{"success":1,"book":{"id":103,"hash":"ccc","title":"No Cover Anywhere"}}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()

	a := &webApp{root: dir, client: func() (*zlib.Client, string, error) {
		c := zlib.NewClient(zlib.WithDomain(upstream.URL))
		c.SetCoverCacheDir(coverCache)
		c.SetCookies(map[string]string{"remix_userid": "1", "remix_userkey": "fixture"})
		return c, "1", nil
	}}

	req := httptest.NewRequest("GET", "/?page=1", nil)
	req.SetPathValue("feed", "history")
	rec := httptest.NewRecorder()
	a.books(rec, req)
	if rec.Code != 200 {
		t.Fatalf("history feed status = %d: %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "covers.example") {
		t.Fatalf("upstream cover host leaked in history response: %s", rec.Body.String())
	}
	var feed struct {
		Books []struct {
			ID    string `json:"id"`
			Cover string `json:"cover"`
			Year  string `json:"year"`
			Date  string `json:"date"`
		} `json:"books"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &feed); err != nil || len(feed.Books) != 2 {
		t.Fatalf("unexpected history JSON: %v %s", err, rec.Body.String())
	}
	if feed.Books[0].Cover != "/api/v1/book/101:aaa/cover" || feed.Books[0].Year != "2024" || feed.Books[0].Date != "2026-12-01" {
		t.Fatalf("unexpected first history book: %+v", feed.Books[0])
	}
	if feed.Books[1].Cover != "/api/v1/book/102:bbb/cover" || feed.Books[1].Date != "2026-12-02" {
		t.Fatalf("unexpected lazy history cover path: %+v", feed.Books[1])
	}

	if detailCalls.Load() != 0 {
		t.Fatal("history feed eagerly fetched book details")
	}

	// Both history entries resolve through details and reuse the successful URL.
	for _, ref := range []string{"101:aaa", "102:bbb", "101:aaa", "102:bbb"} {
		cr := httptest.NewRequest("GET", "/", nil)
		cr.SetPathValue("ref", ref)
		cw := httptest.NewRecorder()
		a.bookCover(cw, cr)
		if cw.Code != 200 || cw.Header().Get("Content-Type") != "image/jpeg" || cw.Body.Len() == 0 {
			t.Fatalf("bookCover status=%d type=%q len=%d", cw.Code, cw.Header().Get("Content-Type"), cw.Body.Len())
		}
	}
	if detailCalls.Load() != 2 {
		t.Fatalf("expected 1 upstream detail call per book, got %d total", detailCalls.Load())
	}

	// Book without a cover returns 404.
	nr := httptest.NewRequest("GET", "/", nil)
	nr.SetPathValue("ref", "103:ccc")
	nw := httptest.NewRecorder()
	a.bookCover(nw, nr)
	if nw.Code != 404 {
		t.Fatalf("expected 404 for book without cover, got %d", nw.Code)
	}

	// Invalid ref returns 400.
	br := httptest.NewRequest("GET", "/", nil)
	br.SetPathValue("ref", "bad")
	bw := httptest.NewRecorder()
	a.bookCover(bw, br)
	if bw.Code != 400 {
		t.Fatalf("expected 400 for invalid ref, got %d", bw.Code)
	}
}
