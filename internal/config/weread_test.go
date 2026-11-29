package config

import (
	"os"
	"testing"

	"github.com/heartleo/zlib/internal/weread"
)

func TestWeReadSaverRejectsStaleLogin(t *testing.T) {
	for _, logout := range []bool{true, false} {
		t.Run(map[bool]string{true: "logout", false: "replacement"}[logout], func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("USERPROFILE", home)
			old := weread.Credentials{VID: "1", AccessToken: "fixture", RefreshToken: "fixture", DeviceID: "fixture"}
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

// The nickname is for display only. Another command refreshing it between this
// client's load and its token refresh must not make the refresh fail: the
// rotated tokens are the only valid ones, and losing them logs the user out.
// Tokens, and the account itself, are still compared.
func TestWeReadSaverIgnoresADisplayNameChangedMeanwhile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	old := weread.Credentials{VID: "1", AccessToken: "a0", RefreshToken: "r0", DeviceID: "d"}
	if err := SaveWeRead(old); err != nil {
		t.Fatal(err)
	}
	save := WeReadSaver(old)

	renamed := old
	renamed.Name = "Reader"
	if err := SaveWeRead(renamed); err != nil {
		t.Fatal(err)
	}

	next := old
	next.AccessToken, next.RefreshToken = "a1", "r1"
	if err := save(next); err != nil {
		t.Fatalf("a refresh failed because the nickname changed: %v", err)
	}
	got, err := LoadWeRead()
	if err != nil || got.RefreshToken != "r1" || got.Name != "Reader" {
		t.Fatalf("saved login = %+v, %v; want the new tokens and the other command's nickname", got, err)
	}

	// A changed token still means someone else refreshed: stale.
	other := got
	other.RefreshToken = "r2"
	if err := SaveWeRead(other); err != nil {
		t.Fatal(err)
	}
	stale := got
	stale.AccessToken = "a3"
	if err := save(stale); err == nil {
		t.Fatal("a save over another process's token refresh succeeded")
	}
}
