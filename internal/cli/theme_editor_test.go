package cli

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

// The name editor reports a rejected name in the picker's shared message line.
// Leaving the editor must take that message with it, as leaving the colors
// editor does, or the list keeps showing an error about a name nobody is
// entering any more.
func TestLeavingTheNameEditorClearsItsError(t *testing.T) {
	isolateConfigHome(t)
	m := newThemePicker(defaultTheme, "")
	m.beginCustomTheme()
	next, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter}) // empty name
	m = next.(themePickerModel)
	if m.message == "" || m.mode != "name" {
		t.Fatalf("an empty name was accepted: mode %q, message %q", m.mode, m.message)
	}
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	m = next.(themePickerModel)
	if m.mode != "" || m.message != "" {
		t.Fatalf("after Esc: mode %q, message %q", m.mode, m.message)
	}
}
