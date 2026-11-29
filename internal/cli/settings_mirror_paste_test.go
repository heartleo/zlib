package cli

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

// A mirror address is usually copied from somewhere, so the Add mirror field
// has to take a paste the way the other settings fields do.
func TestAddMirrorFieldAcceptsAPaste(t *testing.T) {
	m, err := newSettingsModel(t.Context(), testSettingsStore(t), "network")
	if err != nil {
		t.Fatal(err)
	}
	m.width, m.height = 80, 24
	m.page = "mirror"
	m.input.SetValue("")
	m.input.Focus()

	next, _ := m.Update(tea.PasteMsg{Content: "mirror.example"})
	if got := next.(settingsModel).input.Value(); got != "mirror.example" {
		t.Fatalf("the field holds %q after a paste", got)
	}
}
