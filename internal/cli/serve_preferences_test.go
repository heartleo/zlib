package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/heartleo/zlib/internal/config"
	"github.com/heartleo/zlib/internal/zlib"
)

func TestWebPatchTheme(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ZLIB_DATA_DIR", dir)
	for _, k := range settingEnvNames() {
		t.Setenv(k, "")
	}
	want := webPreferences{
		webOptions: webOptions{
			Theme: "system", Palette: "rose", View: "list", Locale: "zh",
			PageSize: 36, Origin: "https://books.example/", Folder: "books",
		},
		Proxy: "https://proxy.example", WeReadProxy: "https://reader.example", SMTP: "fixture",
	}
	want.Reader.Hash = "fixture"
	if err := config.SaveWeb("preferences", want); err != nil {
		t.Fatal(err)
	}
	var log strings.Builder
	h, err := newWeb(dir, &log)
	if err != nil {
		t.Fatal(err)
	}
	var cookie *http.Cookie
	var session struct{ CSRF string }
	call := func(method, path, body string, status int) string {
		t.Helper()
		r := httptest.NewRequest(method, "/api/v1/"+path, strings.NewReader(body))
		r.Header.Set("X-Zlib-Web", "1")
		r.Header.Set("X-CSRF-Token", session.CSRF)
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("%s %s got %d, want %d", method, path, w.Code, status)
		}
		if cookies := w.Result().Cookies(); len(cookies) > 0 {
			cookie = cookies[0]
		}
		return strings.TrimSpace(w.Body.String())
	}
	const route = "settings/theme"
	call("PATCH", route, `{"Theme":"dark"}`, 401)
	token := strings.TrimSpace(strings.TrimPrefix(log.String(), "One-time setup token: "))
	call("POST", "session", `{"Token":"`+token+`","Password":"fixture-admin"}`, 200)
	call("PATCH", route, `{"Theme":"dark"}`, 403)
	if err := json.Unmarshal([]byte(call("GET", "session", "", 200)), &session); err != nil {
		t.Fatal(err)
	}
	checkSettings := func() {
		t.Helper()
		var got struct{ Options webOptions }
		if err := json.Unmarshal([]byte(call("GET", "settings", "", 200)), &got); err != nil || !reflect.DeepEqual(got.Options, want.webOptions) {
			t.Fatalf("unexpected active settings, expected theme %s", want.Theme)
		}
		var saved webPreferences
		if err := config.ReadWeb("preferences", &saved); err != nil || !reflect.DeepEqual(saved, want) {
			t.Fatalf("unexpected saved settings, expected theme %s", want.Theme)
		}
	}
	for _, theme := range []string{"dark", "light", "system"} {
		if call("PATCH", route, `{"Theme":"`+theme+`"}`, 200) != "true" {
			t.Fatal("expected a boolean success response")
		}
		want.Theme = theme
		checkSettings()
	}
	for _, tc := range []struct{ body, code string }{
		{`{}`, "invalid_settings"},
		{`{"Theme":null}`, "invalid_settings"},
		{`{"Theme":"unknown"}`, "invalid_settings"},
		{`{"Theme":1}`, "invalid_input"},
		{`{"Theme":"dark","Palette":"amber"}`, "invalid_input"},
	} {
		if got := call("PATCH", route, tc.body, 400); got != `{"error":"`+tc.code+`"}` {
			t.Errorf("unexpected error for %s: %s", tc.body, got)
		}
		checkSettings()
	}
	t.Setenv("ZLIB_DATA_DIR", "relative")
	if got := call("PATCH", route, `{"Theme":"light"}`, 500); got != `{"error":"save_failed"}` {
		t.Errorf("unexpected save error: %s", got)
	}
	t.Setenv("ZLIB_DATA_DIR", dir)
	checkSettings()
}

func TestWebPalettePreference(t *testing.T) {
	t.Setenv("ZLIB_DATA_DIR", t.TempDir())
	for _, k := range settingEnvNames() {
		t.Setenv(k, "")
	}
	a := new(webApp)
	check := func(want string) {
		t.Helper()
		if err := a.load(); err != nil {
			t.Fatal(err)
		}
		w := httptest.NewRecorder()
		a.settings(w, httptest.NewRequest("GET", "/settings", nil))
		var got struct{ Options struct{ Palette string } }
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if got.Options.Palette != want {
			t.Errorf("palette = %q, want %q", got.Options.Palette, want)
		}
	}
	check("teal")
	for _, tc := range []struct {
		field  string
		status int
		want   string
	}{
		{"", 200, "teal"},
		{`,"Palette":"indigo"`, 200, "indigo"},
		{`,"Palette":"amber"`, 200, "amber"},
		{`,"Palette":"rose"`, 200, "rose"},
		{`,"Palette":"unknown"`, 400, "rose"},
		{`,"Palette":"teal"`, 200, "teal"},
	} {
		w := httptest.NewRecorder()
		body := `{"Options":{"View":"grid","Theme":"system","Locale":"auto"` + tc.field + `}}`
		a.save(w, httptest.NewRequest("PUT", "/settings", strings.NewReader(body)))
		if w.Code != tc.status {
			t.Errorf("%s got %d, want %d", tc.field, w.Code, tc.status)
		}
		check(tc.want)
	}
}

func TestWebOPDSSearchDefaults(t *testing.T) {
	t.Setenv(zlib.EnvProxy, "")
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		if got := r.PostForm["languages[]"]; !slices.Equal(got, []string{"english", "chinese"}) {
			t.Errorf("languages = %q", got)
		}
		for key, want := range map[string]string{"limit": "36", "yearFrom": "1990", "yearTo": "2025", "order": "popular", "e": "1"} {
			if got := r.PostForm.Get(key); got != want {
				t.Errorf("%s = %q, want %q", key, got, want)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"success":1,"books":[]}`)
	}))
	defer upstream.Close()
	a := &webApp{client: func() (*zlib.Client, string, error) {
		c := zlib.NewClient(zlib.WithDomain(upstream.URL))
		c.SetCookies(map[string]string{"remix_userid": "1", "remix_userkey": "fixture"})
		return c, "1", nil
	}}
	a.prefs.webOptions = webOptions{
		OPDS: true, Language: "english,chinese", FromYear: 1990,
		ToYear: 2025, PageSize: 36, Exact: true, Order: "popular",
	}
	w := httptest.NewRecorder()
	a.catalog().Handler.ServeHTTP(w, httptest.NewRequest("GET", "/search?q=word", nil))
	if w.Code != 200 {
		t.Fatalf("status %d", w.Code)
	}
}

func TestWebSearchAndFolderPreferences(t *testing.T) {
	t.Setenv("ZLIB_DATA_DIR", t.TempDir())
	a := new(webApp)
	for _, tc := range []struct {
		fields string
		want   int
	}{
		{`"Folder":".books"`, 400},
		{`"Folder":"books/.private"`, 400},
		{`"Folder":"."`, 200},
		{`"FromYear":1001,"ToYear":1000`, 400},
		{`"PageSize":51`, 400},
		{`"Folder":"books/new","PageSize":36,"FromYear":1990,"ToYear":2025`, 200},
	} {
		w := httptest.NewRecorder()
		a.save(w, httptest.NewRequest("PUT", "/settings", strings.NewReader(`{"Options":{"View":"grid","Locale":"auto","Theme":"system",`+tc.fields+`}}`)))
		if w.Code != tc.want {
			t.Errorf("settings %s returned %d, want %d", tc.fields, w.Code, tc.want)
		}
	}
	b := new(webApp)
	if err := b.load(); err != nil {
		t.Fatal(err)
	}
	got := b.snapshot().webOptions
	if !reflect.DeepEqual(got, a.snapshot().webOptions) || got.FromYear != 1990 || got.ToYear != 2025 || got.PageSize != 36 {
		t.Error("saved options changed on restart")
	}
}

func TestWebLegacyDownloadFolders(t *testing.T) {
	t.Setenv("ZLIB_DATA_DIR", t.TempDir())
	for _, k := range settingEnvNames() {
		t.Setenv(k, "")
	}
	for _, tc := range []struct {
		folder, want string
		valid        bool
	}{
		{"", "", true},
		{"./", ".", true},
		{"Books/", "Books", true},
		{"./Books", "Books", true},
		{"Books//Lib", "Books/Lib", true},
		{"Books/../Lib", "Books/../Lib", false},
		{"Books/.hidden/", "Books/.hidden/", false},
		{"/Books/", "/Books/", false},
	} {
		if err := config.SaveWeb("preferences", map[string]string{"Folder": tc.folder}); err != nil {
			t.Fatal(err)
		}
		a := new(webApp)
		if err := a.load(); err != nil {
			t.Fatal(err)
		}
		p := a.snapshot()
		if p.Folder != tc.want || p.validate() != tc.valid {
			t.Errorf("loaded %q as %q, want %q (valid=%t)", tc.folder, p.Folder, tc.want, tc.valid)
		}
	}
}

func TestWebClearProxyOverridesEnvironment(t *testing.T) {
	t.Setenv("ZLIB_DATA_DIR", t.TempDir())
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer proxy.Close()
	t.Setenv(zlib.EnvProxy, proxy.URL)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"success":1,"domains":["example.com"],"books":[]}`)
	}))
	defer upstream.Close()
	// Stand in for the system proxy without relying on the process-wide
	// environment cached by http.ProxyFromEnvironment. Direct requests and
	// requests through ZLIB_PROXY both hit the failing server.
	systemProxy, err := url.Parse(upstream.URL)
	if err != nil {
		t.Fatal(err)
	}
	base := http.DefaultTransport
	transport := base.(*http.Transport).Clone()
	transport.Proxy = http.ProxyURL(systemProxy)
	http.DefaultTransport = transport
	t.Cleanup(func() { http.DefaultTransport = base; transport.CloseIdleConnections() })
	a := new(webApp)
	if err := a.load(); err != nil {
		t.Fatal(err)
	}
	if a.snapshot().Proxy != proxy.URL {
		t.Fatal("proxy default not imported")
	}
	w := httptest.NewRecorder()
	a.save(w, httptest.NewRequest("PUT", "/settings", strings.NewReader(`{"Options":{"View":"grid","Locale":"auto","Theme":"system"},"Proxy":""}`)))
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
	if err := a.load(); err != nil {
		t.Fatal(err)
	}
	p := a.snapshot()
	checks := probes(t.Context(), p, []string{proxy.URL})
	if checks[0].HTTPStatus != 200 {
		t.Errorf("probe status %d", checks[0].HTTPStatus)
	}
	c, err := p.newClient(zlib.KnownDomains()[0])
	if err != nil {
		t.Fatal(err)
	}
	defer c.CloseIdleConnections()
	c.SetDomain(proxy.URL)
	c.SetCookies(map[string]string{"remix_userid": "1", "remix_userkey": "fixture"})
	if _, err := c.Search("word", 1, 24, nil); err != nil {
		t.Error(err)
	}
}
