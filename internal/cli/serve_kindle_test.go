package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/heartleo/zlib/internal/config"
	"github.com/heartleo/zlib/internal/zlib"
)

func TestWebKindleEnvironment(t *testing.T) {
	t.Setenv("ZLIB_DATA_DIR", t.TempDir())
	for _, key := range settingEnvNames() {
		t.Setenv(key, "")
	}
	cfg := zlib.KindleConfig{To: "reader@kindle.com", From: "user@example.com", SMTPHost: "smtp.example.com", SMTPPort: 587}
	if err := config.SaveKindleConfig(cfg); err != nil {
		t.Fatal(err)
	}
	t.Setenv(kindleSMTPPasswordEnv, "fixture-smtp")
	// Old web builds saved the inherited password alongside empty or stale settings.
	stale := webPreferences{webOptions: webOptions{Theme: "dark", View: "grid", Locale: "zh"}, SMTP: "fixture-smtp"}
	if err := config.SaveWeb("preferences", stale); err != nil {
		t.Fatal(err)
	}
	a := new(webApp)
	load := func() webPreferences {
		t.Helper()
		if err := a.load(); err != nil {
			t.Fatal(err)
		}
		return a.snapshot()
	}
	p := load()
	if !p.Kindle.Equal(cfg) || p.SMTP != "fixture-smtp" {
		t.Fatal("saved Web preferences shadowed CLI settings")
	}
	w := httptest.NewRecorder()
	a.settings(w, httptest.NewRequest("GET", "/", nil))
	if strings.Contains(w.Body.String(), "fixture-smtp") || !strings.Contains(w.Body.String(), `"ready":true`) {
		t.Fatal("settings must report readiness without exposing the password")
	}
	var settings struct {
		MaxKindleDevices int `json:"maxKindleDevices"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &settings); err != nil {
		t.Fatal(err)
	}
	if settings.MaxKindleDevices != zlib.MaxKindleDevices {
		t.Fatalf("maxKindleDevices = %d, want %d", settings.MaxKindleDevices, zlib.MaxKindleDevices)
	}
	save := func(o webOptions, password *string, status int) {
		t.Helper()
		b, err := json.Marshal(map[string]any{"Options": o, "SMTP": password})
		if err != nil {
			t.Fatal(err)
		}
		w := httptest.NewRecorder()
		a.save(w, httptest.NewRequest("PUT", "/", bytes.NewReader(b)))
		if w.Code != status {
			t.Fatalf("save = %d, want %d", w.Code, status)
		}
	}
	p.Locale = "en"
	save(p.webOptions, nil, 200)
	var stored webPreferences
	if err := config.ReadWeb("preferences", &stored); err != nil || stored.Locale != "en" || stored.SMTP != "" || !stored.Kindle.Equal(stale.Kindle) {
		t.Fatal("saving unrelated settings copied environment values")
	}
	other := "fixture-new"
	save(p.webOptions, &other, 400)
	p.Kindle.SMTPHost = "other.example.com"
	save(p.webOptions, nil, 400)
	t.Setenv(kindleSMTPPasswordEnv, "fixture-rotated")
	t.Setenv("ZLIB_SMTP_PORT", "465")
	t.Setenv("ZLIB_SMTP_HOST", "mail.example.com")
	p = load()
	if p.SMTP != "fixture-rotated" || p.Kindle.SMTPHost != "mail.example.com" || p.Kindle.SMTPPort != 465 || p.Kindle.To != cfg.To {
		t.Fatal("environment overrides or password rotation not applied")
	}
	for _, port := range []string{"bad", "-1", "65536"} {
		t.Setenv("ZLIB_SMTP_PORT", port)
		p = load()
		if _, code := p.prepareDelivery("kindle", nil); code != "kindle_settings" {
			t.Fatal("invalid port allowed delivery")
		}
		save(p.webOptions, nil, 200)
	}
}

func TestWebNamedKindlePreflight(t *testing.T) {
	a := webDeliveryApp(t)
	a.prefs.Kindle = namedKindles()
	a.client = func() (*zlib.Client, string, error) {
		t.Fatal("invalid destination reached upstream")
		return nil, "", nil
	}
	for _, saved := range []bool{true, false} {
		for _, extra := range []string{`"device_ids":[]`, `"device_ids":null`, `"device_ids":["first","first"]`, `"device_ids":["Home"]`, `"device_ids":["other@example.org"]`, `"to":"user@example.org"`} {
			body := `{"target":"kindle",` + extra
			if saved {
				body += `,"path":"book.epub"`
			}
			w := httptest.NewRecorder()
			req := httptest.NewRequest("POST", "/", strings.NewReader(body+"}"))
			req.SetPathValue("ref", "1:abc")
			if saved {
				a.deliverFile(w, req)
			} else {
				a.download(w, req)
			}
			if w.Code != 400 {
				t.Errorf("saved=%t %s: %d %s", saved, extra, w.Code, w.Body.String())
			}
		}
	}
	if send, code := a.snapshot().prepareDelivery("kindle", []string{"second"}); send == nil || code != "" {
		t.Fatal(code)
	}
}

func TestWebKindleRecipientSources(t *testing.T) {
	t.Setenv("ZLIB_DATA_DIR", t.TempDir())
	for _, key := range settingEnvNames() {
		t.Setenv(key, "")
	}
	cfg := namedKindles()
	if err := config.SaveKindleConfig(cfg); err != nil {
		t.Fatal(err)
	}
	load := func() *webApp {
		t.Helper()
		a := new(webApp)
		if err := a.load(); err != nil {
			t.Fatal(err)
		}
		return a
	}
	a := load()
	p := a.snapshot()
	if !p.Kindle.Equal(cfg) {
		t.Fatal("CLI devices missing")
	}
	p.Kindle.Devices[0].Name = "change"
	if !a.snapshot().Kindle.Equal(cfg) {
		t.Fatal("snapshot aliases live settings")
	}
	manual := cfg.Clone()
	manual.Devices = nil
	manual.To = "reader@kindle.com"
	p.Kindle = manual
	if err := config.SaveWeb("preferences", p); err != nil {
		t.Fatal(err)
	}
	if !load().snapshot().Kindle.Equal(manual) {
		t.Fatal("mixed legacy Web address and CLI devices")
	}
	t.Setenv(kindleSMTPPasswordEnv, "fixture")
	t.Setenv("ZLIB_KINDLE_TO", "env@example.org")
	if k := load().snapshot().Kindle; k.To != "env@example.org" || len(k.Devices) != 0 {
		t.Fatal("legacy environment did not replace recipients")
	}
	t.Setenv("ZLIB_KINDLE_DEVICES", `[{"name":"Desk","email":"desk@example.org","default":true}]`)
	if load().snapshot().kindleReady() {
		t.Fatal("conflicting sources allowed")
	}
	t.Setenv("ZLIB_KINDLE_TO", "")
	a = load()
	p = a.snapshot()
	if !p.kindleReady() || len(p.Kindle.Devices) != 1 || !p.Kindle.Equal(load().snapshot().Kindle) {
		t.Fatal("unstable managed devices")
	}
	p.Kindle.Devices[0].Email = "new@example.org"
	body, _ := json.Marshal(map[string]any{"Options": p.webOptions})
	w := httptest.NewRecorder()
	a.save(w, httptest.NewRequest("PUT", "/", bytes.NewReader(body)))
	if w.Code != 400 || !strings.Contains(w.Body.String(), "kindle_managed") {
		t.Fatalf("replaced managed device: %s", w.Body.String())
	}
	for _, bad := range []string{"[", "null", "[]", `[{"name":"Desk","email":"desk@example.org"}]`} {
		t.Setenv("ZLIB_KINDLE_DEVICES", bad)
		if load().snapshot().kindleReady() {
			t.Fatal("invalid managed list fell back to local devices")
		}
	}
}

func TestWebKindleUsesSelectedProxy(t *testing.T) {
	proxy := func(code int) *httptest.Server {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "CONNECT" {
				t.Error("expected SMTP tunnel")
			}
			w.WriteHeader(code)
		}))
		t.Cleanup(srv.Close)
		return srv
	}
	env, custom := proxy(407), proxy(403)
	direct, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer direct.Close()
	go func() {
		if conn, err := direct.Accept(); err == nil {
			conn.Write([]byte("421 fixture closing\r\n"))
			conn.Close()
		}
	}()
	t.Setenv(zlib.EnvProxy, env.URL)
	a := &webApp{proxyEnv: env.URL}
	a.prefs.SMTP = "fixture"
	a.prefs.Kindle = zlib.KindleConfig{To: "reader@kindle.com", From: "sender@example.com", SMTPHost: "127.0.0.1", SMTPPort: direct.Addr().(*net.TCPAddr).Port}
	path := writeEPUB(t, "Book", "text")
	for _, tc := range []struct {
		proxy    string
		disabled bool
		want     string
	}{
		{"", false, "HTTP 407"}, {custom.URL, false, "HTTP 403"}, {"", true, "421"},
	} {
		a.prefs.Proxy, a.prefs.ProxyDisabled = tc.proxy, tc.disabled
		send, code := a.snapshot().prepareDelivery("kindle", nil)
		if code != "" {
			t.Fatal(code)
		}
		ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
		err := send(ctx, path)
		cancel()
		if err == nil || errors.Is(err, zlib.ErrSMTPProxy) == tc.disabled || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("wrong proxy: %v", err)
		}
	}
}
