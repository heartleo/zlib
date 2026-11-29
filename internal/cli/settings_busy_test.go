package cli

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/heartleo/zlib/internal/zlib"
)

// While a proxy test runs the page shows only a spinner, so a discard dialog
// opened then would be invisible and the next y or Enter would throw away the
// edit without the user seeing a question. Esc stops the test first.
func TestEscDuringProxyTestStopsTheTestInsteadOfOpeningAHiddenDialog(t *testing.T) {
	m, _ := newSettingsModel(t.Context(), testSettingsStore(t), "network")
	m.edit(zlib.EnvProxy)
	m.input.SetValue("http://proxy.example:7890")
	stopped := false
	m.busy, m.cancel, m.probeReturn = true, func() { stopped = true }, "edit"
	generation := m.generation

	next, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	got := next.(settingsModel)
	if got.discard || got.busy || !stopped || got.page != "edit" || got.input.Value() != "http://proxy.example:7890" {
		t.Fatalf("after Esc: discard %v, busy %v, stopped %v, page %q, value %q", got.discard, got.busy, stopped, got.page, got.input.Value())
	}
	if got.generation == generation {
		t.Fatal("the stopped test's late result would still be accepted")
	}

	// With the test stopped the dialog is visible, so Esc may ask.
	next, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	got = next.(settingsModel)
	if !got.discard {
		t.Fatal("a second Esc did not ask about the unsaved edit")
	}
}

func TestBusyProxyTestHintNamesWhatEscDoes(t *testing.T) {
	m, _ := newSettingsModel(t.Context(), testSettingsStore(t), "network")
	m.edit(zlib.EnvProxy)
	m.input.SetValue("http://proxy.example:7890")
	m.busy, m.cancel, m.probeReturn = true, func() {}, "edit"
	m.width, m.height = 80, 24
	if view := ansi.Strip(m.View().Content); !strings.Contains(view, "esc stop") {
		t.Fatalf("busy hint does not say Esc stops the test: %q", view)
	}
}
