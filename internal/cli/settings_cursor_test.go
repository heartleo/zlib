package cli

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

// The login form's inputs draw a cursor, and so must every text box in the
// settings: the Proxy URL box showed none, so a pasted or typed value had no
// visible insertion point.
func TestSettingsTextBoxesShowACursor(t *testing.T) {
	edited := 0
	for _, section := range settingsSections {
		for _, key := range section.keys {
			m, err := newSettingsModel(t.Context(), testSettingsStore(t), section.page)
			if err != nil {
				t.Fatal(err)
			}
			m.edit(key)
			if m.page != "edit" {
				continue // a list of choices, a checklist or an account page: no text box
			}
			edited++
			if !m.input.Focused() {
				t.Errorf("%s: the text box is not focused", key)
			}
			if !m.input.VirtualCursor() {
				t.Errorf("%s: the text box draws no cursor", key)
			}
		}
	}
	if edited < 5 {
		t.Fatalf("only %d settings had a text box to check", edited)
	}
}

// The add-mirror box is a text box too.
func TestSettingsMirrorBoxShowsACursor(t *testing.T) {
	m, err := newSettingsModel(t.Context(), testSettingsStore(t), "domain")
	if err != nil {
		t.Fatal(err)
	}
	next, _, _ := m.updateDomainKeys(tea.KeyPressMsg{Code: 'a', Text: "a"})
	if next.page != "mirror" {
		t.Fatalf("page = %q, want the add-mirror box", next.page)
	}
	if !next.input.Focused() || !next.input.VirtualCursor() {
		t.Errorf("the mirror box: focused %v, draws a cursor %v", next.input.Focused(), next.input.VirtualCursor())
	}
}
