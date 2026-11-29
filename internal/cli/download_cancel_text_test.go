package cli

import (
	"strings"
	"testing"
)

// The cancelled page promises that no partial file is left. That is true only
// while the transfer is unfinished: once every byte has arrived the file is
// renamed into place, and nothing removes it afterwards.
func TestCancelledDownloadOnlyClaimsRemovalWhileUnfinished(t *testing.T) {
	m := newDownloadModel("1:abc", t.TempDir(), nil)
	m.bookName = "A book"
	m.state, m.written, m.total = stateCancelled, 40, 100
	if view := m.viewContent(); !strings.Contains(view, "incomplete file removed") {
		t.Fatalf("an unfinished transfer lost its removal notice:\n%s", view)
	}

	m.written = 100
	if view := m.viewContent(); strings.Contains(view, "incomplete file removed") {
		t.Fatalf("the page claims a file was removed after the transfer finished:\n%s", view)
	}
}
