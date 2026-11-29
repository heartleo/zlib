package cli

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/heartleo/zlib/internal/zlib"
)

// A list page answers a resize by queueing the selected book's cover and
// marking it in flight. The shell resizes its page itself, so it must run the
// command the page returns: marking a cover as requested and then dropping the
// request leaves it loading for good.
func TestResizingAListRunsTheCoverRequestItQueued(t *testing.T) {
	client := zlib.NewClient()
	book := zlib.Book{ID: "1", Hash: "fixture", Name: "Book", Cover: "https://covers.example/1.jpg"}
	m := newShellModel()
	list := newSearchSelectModel("books", client, nil, false)
	list.state = searchStateResults
	list.books = []zlib.Book{book}
	m.open("list", list)

	m, cmd := shellStep(m, tea.WindowSizeMsg{Width: 120, Height: 40})
	details := detailsOf(t, m.page)
	if details.coverPending[book.Cover] && cmd == nil {
		t.Fatal("the cover is marked in flight but its request was dropped")
	}
	if !details.coverPending[book.Cover] {
		t.Fatal("resizing did not queue the selected cover")
	}
}
