package cli

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// A failed save names its error in red. Once the user changes the selection the
// error is about a draft that no longer exists, and the checklist pages next to
// this one (sources) already drop it.
func TestFormatPickerDropsASaveErrorWhenTheSelectionChanges(t *testing.T) {
	for _, change := range []string{"space", "down", "ctrl+a"} {
		t.Run(change, func(t *testing.T) {
			t.Setenv(searchExtensionsEnv, "")
			m, err := newSettingsModel(t.Context(), testSettingsStore(t), "search")
			if err != nil {
				t.Fatal(err)
			}
			m.edit(searchExtensionsEnv)
			m.store.global = t.TempDir() // a directory cannot be replaced by the .env writer
			m, _ = settingsStep(t, m, key("ctrl+s"))
			if m.message == "" {
				t.Fatal("the failed save left no message to clear")
			}
			m, _ = settingsStep(t, m, key(change))
			if m.message != "" {
				t.Fatalf("after %s the page still says %q", change, m.message)
			}
		})
	}
}

// Saving a custom theme sets a notice in the picker. It must not replace the
// reminder that ZLIB_THEME overrides the saved choice, which is why the new
// theme will not show.
func TestThemePickerKeepsTheOverrideNoticeAfterASave(t *testing.T) {
	m := newThemePicker("dark", "dracula")
	m.width, m.height = 100, 30
	m.message = "Saved my-theme"
	view := ansi.Strip(m.View().Content)
	if !strings.Contains(view, "Saved my-theme") || !strings.Contains(view, "overrides") {
		t.Fatalf("the save notice and the override reminder must both show:\n%s", view)
	}
}
