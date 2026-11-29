package cli

import (
	"errors"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/heartleo/zlib/internal/weread"
)

// A page that has reported its outcome is finished. The program quits on the
// next turn, and a key or message that arrives before then must not change
// what the caller reads afterwards: a finished update would be reported as
// cancelled, a saved WeRead login or an imported book as failed.

func TestFinishedUpdateIgnoresCtrlC(t *testing.T) {
	cancelled := false
	m := newUpdateProgressModel(func() { cancelled = true })
	next, _ := m.Update(updateFinishedMsg{result: updateResult{version: "v1", updated: true}})
	next, _ = next.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	got := next.(updateProgressModel)
	if got.cancelled || cancelled || !got.done || got.err != nil || !got.result.updated {
		t.Fatalf("finished update = cancelled %v, done %v, err %v, result %+v", got.cancelled, got.done, got.err, got.result)
	}
}

func TestFinishedWeReadImportIgnoresKeysAndErrors(t *testing.T) {
	for name, late := range map[string]tea.Msg{
		"ctrl+c": tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl},
		"esc":    tea.KeyPressMsg{Code: tea.KeyEscape},
		"error":  errMsg{errors.New("boom")},
	} {
		t.Run(name, func(t *testing.T) {
			m := newWeReadImportModel("book.epub", nil)
			defer m.cancel()
			m.cancelling = true // Esc was pressed, then the import finished anyway
			next, _ := m.Update(wereadImportedMsg{result: weread.ImportResult{}})
			next, _ = next.Update(late)
			got := next.(wereadImportModel)
			if !got.done || got.err != nil {
				t.Fatalf("finished import = done %v, err %v", got.done, got.err)
			}
		})
	}
}

func TestSavedWeReadLoginIgnoresKeysAndErrors(t *testing.T) {
	creds := weread.Credentials{VID: "1", RefreshToken: "FAKE-KEY", DeviceID: "fixture"}
	for name, late := range map[string]tea.Msg{
		"esc":   tea.KeyPressMsg{Code: tea.KeyEscape},
		"q":     tea.KeyPressMsg{Code: 'q', Text: "q"},
		"error": errMsg{errors.New("boom")},
	} {
		t.Run(name, func(t *testing.T) {
			isolateConfigHome(t) // the page saves the login it is given
			m := newWeReadLoginModel(nil)
			defer m.cancel()
			next, _ := m.Update(wereadLoggedInMsg{creds: creds})
			next, _ = next.Update(late)
			got := next.(wereadLoginModel)
			if got.err != nil || !got.creds.Valid() {
				t.Fatalf("saved login = err %v, creds valid %v", got.err, got.creds.Valid())
			}
		})
	}
}
