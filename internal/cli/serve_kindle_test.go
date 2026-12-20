package cli

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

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
	if p.Kindle != cfg || p.SMTP != "fixture-smtp" {
		t.Fatal("saved Web preferences shadowed CLI settings")
	}
	w := httptest.NewRecorder()
	a.settings(w, httptest.NewRequest("GET", "/", nil))
	if strings.Contains(w.Body.String(), "fixture-smtp") || !strings.Contains(w.Body.String(), `"ready":true`) {
		t.Fatal("settings must report readiness without exposing the password")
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
	if err := config.ReadWeb("preferences", &stored); err != nil || stored.Locale != "en" || stored.SMTP != "" || stored.Kindle != stale.Kindle {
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
		if _, code := p.prepareDelivery("kindle"); code != "kindle_settings" {
			t.Fatal("invalid port allowed delivery")
		}
		save(p.webOptions, nil, 200)
	}
}
