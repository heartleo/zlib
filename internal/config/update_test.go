package config

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// A theme or login-email change rewrites config.json. If the file exists but
// cannot be read, the rest of it (trusted mirrors, last email) is unknown, so
// writing a copy with only the changed field would erase it.
func TestUpdateConfigKeepsTheRestOfTheFile(t *testing.T) {
	useTempHome(t)
	if err := SaveConfig(Config{Theme: "dracula", LastLoginEmail: "you@example.test", UserMirrors: []string{"https://mirror.example"}}); err != nil {
		t.Fatal(err)
	}
	if err := UpdateConfig(func(c *Config) { c.Theme = "nord" }); err != nil {
		t.Fatal(err)
	}
	got, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if got.Theme != "nord" || got.LastLoginEmail != "you@example.test" || !slices.Equal(got.UserMirrors, []string{"https://mirror.example"}) {
		t.Fatalf("config after update = %+v", got)
	}
}

func TestUpdateConfigStartsEmptyWhenThereIsNoFile(t *testing.T) {
	useTempHome(t)
	if err := UpdateConfig(func(c *Config) { c.Theme = "nord" }); err != nil {
		t.Fatal(err)
	}
	if got, err := LoadConfig(); err != nil || got.Theme != "nord" {
		t.Fatalf("config = %+v, %v", got, err)
	}
}

func TestUpdateConfigRefusesToOverwriteACorruptFile(t *testing.T) {
	useTempHome(t)
	corrupt := []byte(`{"theme": "dracula", "user_mirrors": ["https://mirror.example"`)
	if err := os.MkdirAll(filepath.Dir(ConfigPath()), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ConfigPath(), corrupt, 0o600); err != nil {
		t.Fatal(err)
	}
	called := false
	err := UpdateConfig(func(c *Config) { called = true })
	if err == nil || errors.Is(err, os.ErrNotExist) || called {
		t.Fatalf("UpdateConfig on a corrupt file: err %v, change called %v", err, called)
	}
	if after, _ := os.ReadFile(ConfigPath()); string(after) != string(corrupt) {
		t.Fatalf("the corrupt file was rewritten: %q", after)
	}
}
