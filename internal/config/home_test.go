package config

import (
	"os"
	"testing"

	"github.com/heartleo/zlib/internal/weread"
	"github.com/heartleo/zlib/internal/zlib"
)

// Without a home directory the paths used to collapse to a relative
// .config/zlib, so a login was saved into whatever directory the process
// started in: a project checkout, where it could be committed or shared.
func TestNothingIsSavedWithoutAHomeDirectory(t *testing.T) {
	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "")
	t.Chdir(t.TempDir())

	saves := map[string]func() error{
		"config":  func() error { return SaveConfig(Config{Theme: "nord"}) },
		"session": func() error { return SaveSession(Session{Domain: "example.test"}) },
		"kindle":  func() error { return SaveKindleConfig(zlib.KindleConfig{}) },
		"weread": func() error {
			return SaveWeRead(weread.Credentials{VID: "1", RefreshToken: "FAKE-KEY", DeviceID: "fixture"})
		},
	}
	for name, save := range saves {
		if err := save(); err == nil {
			t.Errorf("%s: saved without a home directory", name)
		}
	}
	if _, err := os.Stat(".config"); !os.IsNotExist(err) {
		t.Errorf("a .config directory was created in the working directory: %v", err)
	}
}

func TestNothingIsLoadedFromTheWorkingDirectoryWithoutAHome(t *testing.T) {
	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "")
	dir := t.TempDir()
	t.Chdir(dir)
	if err := os.MkdirAll(".config/zlib", 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(".config/zlib/session.json", []byte(`{"domain":"example.test"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if s, err := LoadSession(); err == nil {
		t.Fatalf("read a session from the working directory: %+v", s)
	}
}
