package cli

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/heartleo/zlib/internal/config"
	"github.com/heartleo/zlib/internal/zlib"
)

func TestWebProxyEnvironment(t *testing.T) {
	t.Setenv("ZLIB_DATA_DIR", t.TempDir())
	for _, key := range settingEnvNames() {
		t.Setenv(key, "")
	}
	const first = "http://user:fixture@proxy.example:8080"
	const rotated = "socks5://user:rotated@proxy.example:1080"
	a := new(webApp)
	load := func(env string) {
		t.Helper()
		t.Setenv(zlib.EnvProxy, env)
		if err := a.load(); err != nil {
			t.Fatal(err)
		}
	}
	check := func(proxy, source string, env bool) {
		t.Helper()
		if opts := a.snapshot().probeOptions(); opts.ProxyURL != proxy || opts.SystemProxy != (proxy == "") {
			t.Errorf("wrong transport for %s proxy", source)
		}
		w := httptest.NewRecorder()
		a.settings(w, httptest.NewRequest("GET", "/settings", nil))
		for _, secret := range []string{"fixture", "rotated", "proxy.example"} {
			if strings.Contains(w.Body.String(), secret) {
				t.Fatal("proxy details in settings response")
			}
		}
		var got struct {
			ProxyEnv    *bool
			ProxySource string
			Configured  map[string]bool
		}
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if got.ProxyEnv == nil || *got.ProxyEnv != env || got.ProxySource != source || got.Configured["Proxy"] != (proxy != "") {
			t.Errorf("expected %s proxy with environment present=%t", source, env)
		}
	}

	load(first)
	check(first, "environment", true)
	w := httptest.NewRecorder()
	a.patchTheme(w, httptest.NewRequest("PATCH", "/settings/theme", strings.NewReader(`{"Theme":"dark"}`)))
	var saved webPreferences
	if err := config.ReadWeb("preferences", &saved); err != nil || w.Code != 200 || saved.Theme != "dark" || saved.Proxy != "" {
		t.Fatal("saving a theme must leave the deployment proxy out of preferences")
	}
	// Existing preferences include an empty Proxy even if it was never edited.
	load(rotated)
	check(rotated, "environment", true)
	load("")
	check("", "system", false)

	save := func(fields string, status int) {
		t.Helper()
		body := `{"Options":{"Theme":"dark","View":"grid","Locale":"auto"}` + fields + `}`
		w := httptest.NewRecorder()
		a.save(w, httptest.NewRequest("PUT", "/settings", strings.NewReader(body)))
		if w.Code != status {
			t.Fatalf("save %s = %d, want %d", fields, w.Code, status)
		}
	}
	save(`,"UseProxyEnv":true`, 400)
	save(`,"Proxy":""`, 200)
	load(first)
	check(first, "environment", true)
	save("", 200)
	load(rotated)
	check(rotated, "environment", true)

	const custom = "https://custom.proxy.example"
	save(`,"Proxy":"`+custom+`"`, 200)
	save("", 200)
	load(first)
	check(custom, "custom", true)
	save(`,"Proxy":"","UseProxyEnv":true`, 400)
	check(custom, "custom", true)
	save(`,"UseProxyEnv":true`, 200)
	check(first, "environment", true)
	load(rotated)
	check(rotated, "environment", true)
	save(`,"Proxy":""`, 200)
	save("", 200)
	load(first)
	check("", "system", true)
	save(`,"UseProxyEnv":true`, 200)
	load(rotated)
	check(rotated, "environment", true)
}

func TestWebInvalidProxyEnvironment(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ZLIB_DATA_DIR", dir)
	t.Setenv(zlib.EnvProxy, "fixture://user:fixture@proxy.example")
	var log strings.Builder
	_, err := newWeb(dir, &log)
	if err == nil || !strings.Contains(err.Error(), zlib.EnvProxy) {
		t.Fatal("expected startup to report an invalid ZLIB_PROXY")
	}
	for _, secret := range []string{"fixture", "proxy.example"} {
		if strings.Contains(err.Error()+log.String(), secret) {
			t.Fatal("proxy details in startup error or log")
		}
	}
}
