package cli

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

// The Search page is a list page like Network and Download, so Enter on its
// row must open the editor instead of doing nothing.
func TestEnterOnTheSearchSettingsPageOpensTheEditor(t *testing.T) {
	m, err := newSettingsModel(t.Context(), testSettingsStore(t), "search")
	if err != nil {
		t.Fatal(err)
	}
	m.width, m.height = 80, 24
	next, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if got := next.(settingsModel).page; got == "search" {
		t.Fatalf("Enter on the Search page stayed on %q", got)
	}
}
