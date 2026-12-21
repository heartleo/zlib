package config

import (
	"errors"
	"os"
	"testing"

	"github.com/heartleo/zlib/internal/weread"
)

func TestWeReadLegacySessionNeedsLogin(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir)
	if err := writeFileAtomic(WeReadPath(), []byte(`{"vid":"1","refresh_token":"fixture","device_id":"fixture"}`)); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadWeRead(); !errors.Is(err, weread.ErrNotLoggedIn) {
		t.Fatal("legacy login used for web request")
	}
}

func TestWeReadSaverRejectsStaleLogin(t *testing.T) {
	for _, logout := range []bool{true, false} {
		t.Run(map[bool]string{true: "logout", false: "replacement"}[logout], func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("USERPROFILE", home)
			old := weread.Credentials{VID: "1", SessionKey: "fixture"}
			if err := SaveWeRead(old); err != nil {
				t.Fatal(err)
			}
			save := WeReadSaver(old)
			next := old
			next.Name = "Reader"
			if logout {
				if _, err := RemoveWeRead(); err != nil {
					t.Fatal(err)
				}
			} else {
				replacement := old
				replacement.VID = "2"
				if err := SaveWeRead(replacement); err != nil {
					t.Fatal(err)
				}
			}
			if err := save(next); err == nil {
				t.Fatal("stale save succeeded")
			}
			if logout {
				if _, err := os.Stat(WeReadPath()); !os.IsNotExist(err) {
					t.Fatal("login recreated")
				}
			} else {
				got, err := LoadWeRead()
				if err != nil || got.VID != "2" {
					t.Fatal("replacement overwritten")
				}
			}
		})
	}
}

func TestWeReadSaverRejectsReplacedSessionForSameAccount(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir)
	old := weread.Credentials{VID: "1", SessionKey: "old"}
	save := WeReadSaver(old)
	updated := old
	updated.SessionKey = "fixture"
	if err := SaveWeRead(updated); err != nil {
		t.Fatal(err)
	}
	old.Name = "stale"
	if err := save(old); err == nil {
		t.Fatal("replaced session overwritten")
	}
	if got, err := LoadWeRead(); err != nil || got != updated {
		t.Fatal("replacement changed")
	}
}
