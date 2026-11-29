package cli

import (
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// The user presses Esc as the last byte arrives. The file is already renamed
// into place, so the finished download is on disk even though the page was
// cancelled. Returning to the list without a word leaves them thinking nothing
// was saved.
func TestEscAsTheDownloadFinishesStillTellsWhereTheFileIs(t *testing.T) {
	m := newShellModel()
	list := newBookFeedSelectModel("Recommended", nil)
	list.state = searchStateResults
	m.open("list", list)
	m.previous = m.page
	dl := newDownloadModel("1:abc", t.TempDir(), nil)
	dl.state, dl.stayOnComplete, dl.bookName = stateDownloading, true, "Book"
	dl.written, dl.total = 100, 100
	m.open("download", dl)

	m, _ = shellStep(m, key("esc"))
	saved := filepath.Join(t.TempDir(), "book.epub")
	m, _ = shellStep(m, shellEvent{generation: m.generation, msg: downloadDoneMsg{path: saved, size: 100}})
	m, _ = shellStep(m, shellEvent{generation: m.generation, msg: tea.QuitMsg{}})

	if !strings.Contains(m.status, "book.epub") {
		t.Fatalf("no notice names the saved file; status = %q", m.status)
	}
}
