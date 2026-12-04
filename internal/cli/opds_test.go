package cli

import (
	"context"
	"encoding/xml"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	zlib "github.com/heartleo/zlib/internal/zlib"
)

// parsedFeed reads only what the tests check; unmarshalling through the
// Atom, OPDS and Dublin Core namespaces also proves the feed is namespaced
// correctly, not just well-formed.
type parsedFeed struct {
	Title string `xml:"http://www.w3.org/2005/Atom title"`
	// Authors are the feed's own atom:author elements, not its entries'.
	Authors []struct {
		Name string `xml:"name"`
	} `xml:"http://www.w3.org/2005/Atom author"`
	Links []struct {
		Rel  string `xml:"rel,attr"`
		Href string `xml:"href,attr"`
		Type string `xml:"type,attr"`
	} `xml:"http://www.w3.org/2005/Atom link"`
	Entries []struct {
		Title    string `xml:"http://www.w3.org/2005/Atom title"`
		ID       string `xml:"http://www.w3.org/2005/Atom id"`
		Language string `xml:"http://purl.org/dc/terms/ language"`
		Authors  []struct {
			Name string `xml:"name"`
		} `xml:"http://www.w3.org/2005/Atom author"`
		Links []struct {
			Rel  string `xml:"rel,attr"`
			Href string `xml:"href,attr"`
			Type string `xml:"type,attr"`
		} `xml:"http://www.w3.org/2005/Atom link"`
	} `xml:"http://www.w3.org/2005/Atom entry"`
}

func (f parsedFeed) link(rel string) string {
	for _, l := range f.Links {
		if l.Rel == rel {
			return l.Href
		}
	}
	return ""
}

// opdsFixture serves the OPDS handler over a fake mirror. upstream counts the
// mirror requests that ask for a book or its file, i.e. the ones that spend quota.
func opdsFixture(t *testing.T, cfg opdsConfig) (origin string, upstream *atomic.Int32) {
	t.Helper()
	withDemoMCPFixtures(t)
	t.Setenv(searchExtensionsEnv, "")

	demo := newDemoServer()
	t.Cleanup(demo.Close)
	target, _ := url.Parse(demo.URL)
	upstream = new(atomic.Int32)
	proxy := httputil.NewSingleHostReverseProxy(target)
	mirror := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/eapi/book/") && r.URL.Path != "/eapi/book/search" {
			upstream.Add(1)
		}
		proxy.ServeHTTP(w, r)
	}))
	t.Cleanup(mirror.Close)
	loadClient = func() (*zlib.Client, error) {
		c := zlib.NewClient(zlib.WithDomain(mirror.URL))
		c.SetCookies(map[string]string{"remix_userid": "1", "remix_userkey": "demo"})
		return c, nil
	}

	transport := zlib.NewClient()
	t.Cleanup(transport.CloseIdleConnections)
	srv := httptest.NewServer(newOPDSHandler(cfg, slog.New(slog.DiscardHandler), transport))
	t.Cleanup(srv.Close)
	return srv.URL, upstream
}

func loopbackConfig(t *testing.T) opdsConfig {
	t.Helper()
	cfg, err := newOPDSConfig("127.0.0.1:0", "zlib", "", "")
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func getFeed(t *testing.T, rawURL string) (parsedFeed, *http.Response) {
	t.Helper()
	resp, err := http.Get(rawURL)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET %s = %d: %s", rawURL, resp.StatusCode, body)
	}
	var feed parsedFeed
	if err := xml.Unmarshal(body, &feed); err != nil {
		t.Fatalf("GET %s: not a valid feed: %v\n%s", rawURL, err, body)
	}
	return feed, resp
}

func TestOPDSRootFeedLinksTheCatalogs(t *testing.T) {
	origin, _ := opdsFixture(t, loopbackConfig(t))

	feed, resp := getFeed(t, origin+"/")
	if got := resp.Header.Get("Content-Type"); !strings.HasPrefix(got, opdsNavigationType) {
		t.Errorf("Content-Type = %q, want the OPDS navigation type", got)
	}
	if len(feed.Entries) != len(opdsCatalogs) {
		t.Fatalf("entries = %d, want %d", len(feed.Entries), len(opdsCatalogs))
	}
	// The navigation entries have no author, so RFC 4287 needs one on the feed.
	if len(feed.Authors) != 1 || feed.Authors[0].Name == "" {
		t.Errorf("root feed authors = %+v, want one feed-level author", feed.Authors)
	}
	if books, _ := getFeed(t, origin+"/recommended"); len(books.Authors) != 1 {
		t.Errorf("book feed authors = %+v, want one feed-level author", books.Authors)
	}
	if got := feed.link("search"); got != origin+"/opensearch.xml" {
		t.Errorf("search link = %q, want an absolute opensearch.xml URL", got)
	}
	for _, e := range feed.Entries {
		if len(e.Links) != 1 || !strings.HasPrefix(e.Links[0].Href, origin+"/") || e.Links[0].Type != opdsAcquisitionType {
			t.Errorf("entry %q links = %+v", e.Title, e.Links)
		}
	}

	resp, err := http.Get(origin + "/opensearch.xml")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if !strings.HasPrefix(resp.Header.Get("Content-Type"), opdsSearchType) || !strings.Contains(string(body), "/search?q={searchTerms}") {
		t.Errorf("opensearch.xml = %q (%s)", body, resp.Header.Get("Content-Type"))
	}
}

func TestOPDSSearchPaginatesAndLinksAcquisitions(t *testing.T) {
	origin, _ := opdsFixture(t, loopbackConfig(t))

	first, resp := getFeed(t, origin+"/search?q=dune")
	if got := resp.Header.Get("Content-Type"); !strings.HasPrefix(got, opdsAcquisitionType) {
		t.Errorf("Content-Type = %q, want the OPDS acquisition type", got)
	}
	if len(first.Entries) != demoPageSize {
		t.Fatalf("entries = %d, want %d", len(first.Entries), demoPageSize)
	}
	if first.link("previous") != "" {
		t.Errorf("first page has a previous link %q", first.link("previous"))
	}
	if got, want := first.link("next"), origin+"/search?page=2&q=dune"; got != want {
		t.Errorf("next = %q, want %q", got, want)
	}

	e := first.Entries[0]
	if e.Title != "Dune" || len(e.Authors) != 1 || e.Authors[0].Name != "Frank Herbert" || e.Language != "English" {
		t.Errorf("first entry = %+v", e)
	}
	var acq, image string
	for _, l := range e.Links {
		switch l.Rel {
		case relAcquisition:
			acq = l.Href
			if l.Type != "application/epub+zip" {
				t.Errorf("acquisition type = %q, want epub", l.Type)
			}
		case relImage:
			image = l.Href
		}
	}
	if want := origin + "/download/115066162/e9f13b.epub"; acq != want {
		t.Errorf("acquisition = %q, want %q", acq, want)
	}
	if image != "https://covers.example/115066162.jpg" {
		t.Errorf("image = %q", image)
	}

	second, _ := getFeed(t, first.link("next"))
	if got, want := second.link("previous"), origin+"/search?q=dune"; got != want {
		t.Errorf("previous = %q, want %q", got, want)
	}
	if second.link("next") != "" {
		t.Errorf("last page has a next link %q", second.link("next"))
	}
}

func TestOPDSListFeeds(t *testing.T) {
	origin, _ := opdsFixture(t, loopbackConfig(t))
	for path, want := range map[string]int{"/recommended": 8, "/popular": 8, "/favorites": 4, "/history": 4} {
		feed, _ := getFeed(t, origin+path)
		if len(feed.Entries) != want {
			t.Errorf("%s entries = %d, want %d", path, len(feed.Entries), want)
		}
		if feed.link("up") != origin+"/" || feed.link("start") != origin+"/" {
			t.Errorf("%s up/start = %q/%q", path, feed.link("up"), feed.link("start"))
		}
	}
}

func TestOPDSSearchRequiresTerms(t *testing.T) {
	origin, _ := opdsFixture(t, loopbackConfig(t))
	resp, err := http.Get(origin + "/search?q=%20")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", resp.StatusCode)
	}
}

func TestOPDSDownloadStreamsTheFileAndHeadStaysLocal(t *testing.T) {
	origin, upstream := opdsFixture(t, loopbackConfig(t))
	link := origin + "/download/27462851/4c0a7d.epub"

	head, err := http.Head(link)
	if err != nil {
		t.Fatal(err)
	}
	head.Body.Close()
	if head.StatusCode != http.StatusOK || head.Header.Get("Content-Type") != "application/epub+zip" {
		t.Errorf("HEAD = %d %q", head.StatusCode, head.Header.Get("Content-Type"))
	}
	if n := upstream.Load(); n != 0 {
		t.Fatalf("HEAD reached the mirror %d times, want 0", n)
	}

	resp, err := http.Get(link)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("GET = %d, %v", resp.StatusCode, err)
	}
	mb := 1.4 // "1.4 MB" in the fixture catalogue
	if want := int(mb * (1 << 20)); len(body) != want || resp.ContentLength != int64(want) {
		t.Errorf("body = %d bytes, Content-Length = %d, want %d", len(body), resp.ContentLength, want)
	}
	if cd := resp.Header.Get("Content-Disposition"); !strings.HasPrefix(cd, "attachment;") || !strings.Contains(cd, "Dune Messiah") {
		t.Errorf("Content-Disposition = %q", cd)
	}
	if got := resp.Header.Get("Content-Type"); got != "application/epub+zip" {
		t.Errorf("Content-Type = %q", got)
	}
	if upstream.Load() == 0 {
		t.Error("GET never reached the mirror")
	}
}

func TestOPDSDownloadRefusesRequestsFromWebPages(t *testing.T) {
	origin, upstream := opdsFixture(t, loopbackConfig(t))
	link := origin + "/download/27462851/4c0a7d.epub"
	for site, want := range map[string]int{
		"cross-site":  http.StatusForbidden,
		"same-site":   http.StatusForbidden,
		"same-origin": http.StatusOK,
		"none":        http.StatusOK,
		"":            http.StatusOK,
	} {
		before := upstream.Load()
		req, _ := http.NewRequest(http.MethodGet, link, nil)
		if site != "" {
			req.Header.Set("Sec-Fetch-Site", site)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if resp.StatusCode != want {
			t.Errorf("Sec-Fetch-Site %q = %d, want %d", site, resp.StatusCode, want)
		}
		if want == http.StatusForbidden && upstream.Load() != before {
			t.Errorf("Sec-Fetch-Site %q reached the mirror", site)
		}
	}
}

func TestOPDSRejectsMalformedDownloadLinks(t *testing.T) {
	origin, upstream := opdsFixture(t, loopbackConfig(t))
	for _, path := range []string{"/download/1/a.b.c", "/download/1/!!.epub", "/download/%20/a.epub", "/download/1/.epub"} {
		resp, err := http.Get(origin + path)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("GET %s = %d, want 400", path, resp.StatusCode)
		}
	}
	if n := upstream.Load(); n != 0 {
		t.Errorf("malformed links reached the mirror %d times", n)
	}
}

func TestOPDSLoopbackRejectsForeignHost(t *testing.T) {
	origin, _ := opdsFixture(t, loopbackConfig(t))
	for host, want := range map[string]int{
		"evil.example":      http.StatusForbidden,
		"evil.example:80":   http.StatusForbidden,
		"localhost:8080":    http.StatusOK,
		"127.0.0.1":         http.StatusOK,
		"[::1]:8080":        http.StatusOK,
		"127.0.0.1.evil.io": http.StatusForbidden,
	} {
		req, _ := http.NewRequest(http.MethodGet, origin+"/", nil)
		req.Host = host
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != want {
			t.Errorf("Host %q = %d, want %d", host, resp.StatusCode, want)
		}
	}
}

func TestOPDSBasicAuth(t *testing.T) {
	cfg, err := newOPDSConfig("0.0.0.0:8080", "reader", "s3cret", "")
	if err != nil {
		t.Fatal(err)
	}
	origin, _ := opdsFixture(t, cfg)
	for _, tt := range []struct {
		name, user, pass string
		auth             bool
		want             int
	}{
		{"none", "", "", false, http.StatusUnauthorized},
		{"wrong password", "reader", "nope", true, http.StatusUnauthorized},
		{"shorter password", "reader", "s3", true, http.StatusUnauthorized},
		{"longer password", "reader", "s3cret-and-more", true, http.StatusUnauthorized},
		{"prefix of the right password", "reader", "s3cre", true, http.StatusUnauthorized},
		{"wrong user", "other", "s3cret", true, http.StatusUnauthorized},
		{"right", "reader", "s3cret", true, http.StatusOK},
	} {
		req, _ := http.NewRequest(http.MethodGet, origin+"/", nil)
		if tt.auth {
			req.SetBasicAuth(tt.user, tt.pass)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != tt.want {
			t.Errorf("%s: status = %d, want %d", tt.name, resp.StatusCode, tt.want)
		}
		if tt.want == http.StatusUnauthorized && resp.Header.Get("WWW-Authenticate") == "" {
			t.Errorf("%s: 401 without a WWW-Authenticate challenge", tt.name)
		}
	}
}

func TestNewOPDSConfig(t *testing.T) {
	tests := []struct {
		name                          string
		addr, user, password, baseURL string
		wantErr                       bool
		wantLoopback                  bool
	}{
		{"default loopback", opdsDefaultAddr, "zlib", "", "", false, true},
		{"localhost", "localhost:9000", "zlib", "", "", false, true},
		{"ipv6 loopback", "[::1]:9000", "zlib", "", "", false, true},
		{"all interfaces need a password", ":8080", "zlib", "", "", true, false},
		{"lan address needs a password", "192.0.2.10:8080", "zlib", "", "", true, false},
		{"lan address with password", "192.0.2.10:8080", "zlib", "pw", "", false, false},
		{"password needs a user", "127.0.0.1:8080", "", "pw", "", true, true},
		{"missing port", "127.0.0.1", "zlib", "", "", true, false},
		{"bad port", "127.0.0.1:99999", "zlib", "", "", true, false},
		{"base url with path", "127.0.0.1:8080", "zlib", "", "https://books.example.com/opds", true, true},
		{"public base url needs a password", "127.0.0.1:8080", "zlib", "", "https://books.example.com/", true, true},
		{"public base url with password", "127.0.0.1:8080", "zlib", "pw", "https://books.example.com/", false, true},
		{"loopback base url needs no password", "127.0.0.1:8080", "zlib", "", "http://localhost:8080", false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := newOPDSConfig(tt.addr, tt.user, tt.password, tt.baseURL)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && cfg.loopback != tt.wantLoopback {
				t.Errorf("loopback = %v, want %v", cfg.loopback, tt.wantLoopback)
			}
		})
	}
}

func TestOPDSBaseURLShapesLinks(t *testing.T) {
	cfg, err := newOPDSConfig("127.0.0.1:0", "zlib", "pw", "https://books.example.com")
	if err != nil {
		t.Fatal(err)
	}
	origin, _ := opdsFixture(t, cfg)
	for host, want := range map[string]int{"books.example.com": http.StatusOK, "evil.example": http.StatusForbidden} {
		req, _ := http.NewRequest(http.MethodGet, origin+"/", nil)
		req.Host = host
		req.SetBasicAuth("zlib", "pw")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != want {
			t.Errorf("Host %q = %d, want %d", host, resp.StatusCode, want)
		}
		if want != http.StatusOK {
			continue
		}
		var feed parsedFeed
		if err := xml.Unmarshal(body, &feed); err != nil {
			t.Fatalf("not a valid feed: %v", err)
		}
		if got := feed.link("start"); got != "https://books.example.com/" {
			t.Errorf("start = %q, want the base URL", got)
		}
	}
}

func TestOPDSErrorsNeverLeakURLs(t *testing.T) {
	origin, _ := opdsFixture(t, loopbackConfig(t))
	dead := httptest.NewServer(http.NotFoundHandler())
	deadURL := dead.URL
	dead.Close()
	loadClient = func() (*zlib.Client, error) {
		c := zlib.NewClient(zlib.WithDomain(deadURL))
		c.SetCookies(map[string]string{"remix_userid": "1", "remix_userkey": "demo"})
		return c, nil
	}

	for _, path := range []string{"/recommended", "/search?q=dune", "/download/1/a.epub"} {
		resp, err := http.Get(origin + path)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusBadGateway {
			t.Errorf("GET %s = %d, want 502", path, resp.StatusCode)
		}
		if strings.Contains(string(body), "/eapi/") || strings.Contains(string(body), "remix") {
			t.Errorf("GET %s leaked a URL or credential: %q", path, body)
		}
	}
}

func TestOPDSNotLoggedInIs503NotAuthChallenge(t *testing.T) {
	origin, _ := opdsFixture(t, loopbackConfig(t))
	loadClient = func() (*zlib.Client, error) { return nil, errNotLoggedIn }

	resp, err := http.Get(origin + "/recommended")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusServiceUnavailable || resp.Header.Get("WWW-Authenticate") != "" {
		t.Errorf("status = %d, challenge = %q; want 503 without a challenge", resp.StatusCode, resp.Header.Get("WWW-Authenticate"))
	}
	if !strings.Contains(string(body), "zlib login") {
		t.Errorf("body = %q, want the login hint", body)
	}
}

func TestOPDSEntryWithoutHashHasNoAcquisition(t *testing.T) {
	l := opdsLinks{base: "http://127.0.0.1:8080"}
	now := time.Unix(0, 0)
	entry := l.bookEntry("", "Old Download", []string{"A"}, opdsBookFields{extension: "epub"}, now)
	for _, link := range entry.Links {
		if link.Rel == relAcquisition {
			t.Errorf("entry without id:hash has acquisition link %+v", link)
		}
	}
	if entry.ID == "" || entry.Updated == "" {
		t.Errorf("entry = %+v, want an id and updated stamp", entry)
	}

	// A cover that is not an absolute http(s) URL is dropped.
	entry = l.bookEntry("1:abc", "Book", nil, opdsBookFields{extension: "pdf", cover: "javascript:alert(1)"}, now)
	for _, link := range entry.Links {
		if link.Rel == relImage {
			t.Errorf("unsafe cover kept: %+v", link)
		}
	}
}

func TestOPDSEntryIDsAreUniqueInAFeed(t *testing.T) {
	l := opdsLinks{base: "http://127.0.0.1:8080"}
	now := time.Unix(0, 0)

	// Two books without a usable reference and the same title, and the same
	// book listed twice, would share one atom:id.
	books := l.bookEntries([]zlib.Book{{Name: "Same Title"}, {Name: "Same Title"}, {Name: "Same Title"}}, now)
	history := l.historyEntries([]zlib.DownloadHistoryItem{{Name: "Same Title"}, {Name: "Same Title"}}, now)
	listed := uniqueEntryIDs([]atomEntry{l.bookEntry("1:abc", "Book", nil, opdsBookFields{}, now), l.bookEntry("1:abc", "Book", nil, opdsBookFields{}, now)})

	for name, entries := range map[string][]atomEntry{"books": books, "history": history, "same book twice": listed} {
		seen := map[string]bool{}
		for _, e := range entries {
			if e.ID == "" || seen[e.ID] {
				t.Errorf("%s: id %q is empty or repeated in %+v", name, e.ID, entries)
			}
			seen[e.ID] = true
		}
	}
	if books[0].ID != "urn:zlib:book:Same%20Title" {
		t.Errorf("first id = %q, want the unsuffixed id", books[0].ID)
	}
}

func TestOPDSFeedEscapesBookText(t *testing.T) {
	l := opdsLinks{base: "http://127.0.0.1:8080"}
	now := time.Unix(0, 0)
	feed := l.acquisitionFeed("urn:test", "Search", "/search", nil, 1, 1,
		[]atomEntry{l.bookEntry("1:abc", "A <b>&</b> \x01B", []string{"</author>"}, opdsBookFields{extension: "epub"}, now)}, now)
	body, err := xml.Marshal(feed)
	if err != nil {
		t.Fatal(err)
	}
	var back parsedFeed
	if err := xml.Unmarshal(body, &back); err != nil {
		t.Fatalf("feed with hostile text is not well-formed: %v\n%s", err, body)
	}
	if len(back.Entries) != 1 || back.Entries[0].Authors[0].Name != "</author>" {
		t.Errorf("round trip = %+v", back.Entries)
	}
}

func TestOPDSServeShutsDownOnCancel(t *testing.T) {
	opdsFixture(t, loopbackConfig(t))
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- serveOPDS(ctx, loopbackConfig(t), ln, io.Discard) }()

	resp, err := http.Get("http://" + ln.Addr().String() + "/")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("serveOPDS() = %v, want nil on shutdown", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("serveOPDS did not return after cancel")
	}
}
