package cli

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// The screens that gained or changed a notice must still fill exactly the
// terminal at 80x24 and at the small sizes the layout supports: a longer status
// line must truncate, not wrap, and must not push the controls off the screen.
func TestScreensWithNoticesStillFitTheTerminal(t *testing.T) {
	isolateConfigHome(t)

	domain := domainPage(t, "https://mirror.example")
	domain, _ = settingsStep(t, domain, settingsStartProbeMsg{})
	domain.cursor = len(domain.domains) - 1
	domain, _ = settingsStep(t, domain, key("d")) // busy, with a reply to show

	formats, err := newSettingsModel(t.Context(), testSettingsStore(t), "search")
	if err != nil {
		t.Fatal(err)
	}
	formats.edit(searchExtensionsEnv)
	formats.message = "Could not save: " + strings.Repeat("a long reason ", 8)

	themes := newThemePicker("dark", "dracula")
	themes.message = "Saved a-custom-theme-with-a-long-name"

	form := newInlineForm("Log in", "Log in", []formField{{label: "Email", validate: requiredField("Email")}})
	form.message = strings.Repeat("enter your email address ", 6)

	cancelled := newDownloadModel("1:abc", ".", nil)
	cancelled.bookName = "A book"
	cancelled.state, cancelled.written, cancelled.total = stateCancelled, 100, 100

	history := newHistorySelectModel(nil)
	history.state = historyStateResults
	history.deleteError = errors.New(strings.Repeat("denied ", 12))

	renamed, _, _ := renameFixture(t)
	renamed = searchFromPrepare(t, renamed)
	renamed.message = "Renamed to " + strings.Repeat("a long name ", 6) + ".epub"

	for name, model := range map[string]tea.Model{
		"domain page, busy with a reply": domain, "format picker with an error": formats,
		"theme picker with a notice": themes, "inline form with an error": form,
		"download cancelled after finishing": cancelled, "history delete error": history,
		"candidates with a rename notice": renamed,
	} {
		for _, size := range [][2]int{{80, 24}, {40, 16}, {20, 5}} {
			next, _ := model.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
			lines := strings.Split(next.View().Content, "\n")
			if len(lines) != size[1] {
				t.Errorf("%s at %v: %d rows", name, size, len(lines))
				continue
			}
			for i, line := range lines {
				if got := ansi.StringWidth(line); got != size[0] {
					t.Errorf("%s at %v: row %d is %d wide", name, size, i, got)
					break
				}
			}
		}
	}
}
