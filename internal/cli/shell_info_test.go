package cli

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// An info page keeps its text in status. Opening the command palette over it
// and closing it again with Esc must give the page back as it was, not an
// empty body with the palette's input still focused.
func TestEscClosesThePaletteOverAnInfoPageAndKeepsItsText(t *testing.T) {
	m := newShellModel()
	m.signedIn = true
	m, _ = shellStep(m, tea.WindowSizeMsg{Width: 80, Height: 24})
	m.openInfo("Email sent to Kindle", "File\nbook.epub\n\nTo\nreader@example.test")

	m, _ = shellStep(m, key("/"))
	if !m.typing {
		t.Fatal("/ did not open the palette over the info page")
	}
	m, _ = shellStep(m, key("esc"))

	if m.typing || m.kind != "info" {
		t.Fatalf("after Esc: typing %v, kind %q; want the info page without the palette", m.typing, m.kind)
	}
	if view := ansi.Strip(m.View().Content); !strings.Contains(view, "book.epub") || !strings.Contains(view, "reader@example.test") {
		t.Fatalf("the info page lost its text:\n%s", view)
	}
}
