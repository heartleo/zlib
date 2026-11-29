package cli

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/heartleo/zlib/internal/config"
	"github.com/heartleo/zlib/internal/weread"
	"github.com/heartleo/zlib/internal/zlib"
)

// Logging out elsewhere removes the Log out row. The nickname refresh that
// reloads the page must keep the cursor on a row that still exists, or the
// next Enter indexes past the end.
func TestWeReadAccountCursorSurvivesALogoutElsewhere(t *testing.T) {
	isolateConfigHome(t)
	offlineWeRead(t)
	if err := config.SaveWeRead(weread.Credentials{VID: "42", RefreshToken: "r", DeviceID: "d", Name: "Reader"}); err != nil {
		t.Fatal(err)
	}
	m, err := newSettingsModel(t.Context(), testSettingsStore(t), "home")
	if err != nil {
		t.Fatal(err)
	}
	m, _ = settingsStep(t, m, tea.WindowSizeMsg{Width: 80, Height: 24})
	m.openWeReadAccount()
	m.cursor = len(m.rows()) - 1 // Log out

	if _, err := config.RemoveWeRead(); err != nil {
		t.Fatal(err)
	}
	m, _ = settingsStep(t, m, settingsWeReadNameMsg{})
	if m.cursor >= len(m.rows()) {
		t.Fatalf("cursor %d is past the %d remaining rows", m.cursor, len(m.rows()))
	}
	settingsStep(t, m, tea.KeyPressMsg{Code: tea.KeyEnter})
}

// save() reloads the settings while an editor is open, and a nickname refresh
// can arrive on any page. Neither may move the cursor of a page whose rows did
// not change: only the account page's cursor indexes a list that can shrink.
func TestReloadsDoNotMoveTheCursorOfOtherPages(t *testing.T) {
	isolateConfigHome(t)
	m, err := newSettingsModel(t.Context(), testSettingsStore(t), "home")
	if err != nil {
		t.Fatal(err)
	}
	m.width, m.height = 80, 24

	m = cursorTo(t, m, zlib.EnvProxy)
	row := m.cursor
	if row == 0 {
		t.Fatal("the test needs a row other than the first")
	}
	m, _ = settingsStep(t, m, tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.page != "edit" {
		t.Fatalf("Enter opened %q", m.page)
	}
	m.input.SetValue("http://proxy.example:7890")
	m, _ = settingsStep(t, m, tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.page != "home" || m.cursor != row {
		t.Fatalf("after saving: page %q, cursor %d, want home row %d", m.page, m.cursor, row)
	}

	m, _ = settingsStep(t, m, settingsWeReadNameMsg{})
	if m.cursor != row {
		t.Fatalf("a nickname refresh moved the home cursor from %d to %d", row, m.cursor)
	}
}
