package cli

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/heartleo/zlib/internal/config"
	"github.com/heartleo/zlib/internal/weread"
)

// Esc on the QR page reports the login as cancelled. If the worker was already
// past the code exchange it used to save the login anyway, leaving the user
// signed in after being told they had cancelled.
func TestACancelledWeReadLoginIsNotSaved(t *testing.T) {
	isolateConfigHome(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	fakeWeReadAPI(t, func(w http.ResponseWriter, r *http.Request) {
		reply := map[string]any{}
		switch r.URL.Path {
		case "/api/auth/getLoginUid":
			reply = map[string]any{"uid": "ticket"}
		case "/api/auth/getLoginInfo":
			http.SetCookie(w, &http.Cookie{Name: "wr_vid", Value: "42", Path: "/"})
			http.SetCookie(w, &http.Cookie{Name: "wr_skey", Value: "fixture", Path: "/"})
			reply = map[string]any{"succeed": true}
		case "/web/user":
			cancel() // the user pressed Esc while the nickname was being fetched
			reply = map[string]any{"name": "Reader"}
		default:
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(reply)
	})

	c := newWeReadClient()
	qr, err := c.RequestQRCode(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = finishWeReadLogin(ctx, c, qr, "")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("finishWeReadLogin() error = %v, want the cancellation", err)
	}
	if creds, err := config.LoadWeRead(); err == nil {
		t.Fatalf("a cancelled login was saved: %+v", creds)
	}
}

// The page, not the worker, decides whether a confirmed login is kept. Esc and
// the worker's answer reach the page one after the other, so whichever comes
// first wins and the other cannot undo it: a login confirmed after Esc is
// dropped, and one confirmed first is saved.
func TestThePageSavesAConfirmedLoginOnlyIfItWasNotCancelled(t *testing.T) {
	creds := weread.Credentials{VID: "1", SessionKey: "fixture"}

	t.Run("cancelled first", func(t *testing.T) {
		isolateConfigHome(t)
		m := newWeReadLoginModel(nil)
		defer m.cancel()
		next, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
		next, _ = next.Update(wereadLoggedInMsg{creds: creds})
		got := next.(wereadLoginModel)
		if !errors.Is(got.err, errCancelled) || got.creds.Valid() {
			t.Fatalf("page = err %v, creds valid %v; want cancelled and no login", got.err, got.creds.Valid())
		}
		if saved, err := config.LoadWeRead(); err == nil {
			t.Fatalf("a login confirmed after Esc was saved: %+v", saved)
		}
	})

	t.Run("confirmed first", func(t *testing.T) {
		isolateConfigHome(t)
		m := newWeReadLoginModel(nil)
		defer m.cancel()
		next, _ := m.Update(wereadLoggedInMsg{creds: creds})
		got := next.(wereadLoginModel)
		if got.err != nil || !got.creds.Valid() {
			t.Fatalf("page = err %v, creds valid %v", got.err, got.creds.Valid())
		}
		if saved, err := config.LoadWeRead(); err != nil || saved.VID != "1" {
			t.Fatalf("the confirmed login was not saved: %+v, %v", saved, err)
		}
	})
}
