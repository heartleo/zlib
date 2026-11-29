package cli

import (
	"image"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/heartleo/zlib/internal/zlib"
)

func detailsOf(t *testing.T, page tea.Model) bookDetailState {
	t.Helper()
	switch list := page.(type) {
	case searchSelectModel:
		return list.details
	case historySelectModel:
		return list.details
	}
	t.Fatalf("%T is not a list page", page)
	return bookDetailState{}
}

// The shell drops a result that belongs to an older generation, but a list
// page it kept in m.previous still counts that request as in flight. When the
// result is dropped without telling the page, the book's details and cover are
// never requested again after the list comes back.
func TestStaleDetailAndCoverResultsReachTheSavedList(t *testing.T) {
	client := zlib.NewClient()
	book := zlib.Book{ID: "1", Hash: "fixture", Name: "Book", Cover: "https://covers.example/1.jpg"}
	lists := map[string]func() tea.Model{
		"search": func() tea.Model {
			l := newSearchSelectModel("books", client, nil, false)
			l.state = searchStateResults
			l.books = []zlib.Book{book}
			l.details.fetch(client, "1")
			l.details.coverPending = map[string]bool{book.Cover: true}
			l.details.coverTicking = true
			return l
		},
		"history": func() tea.Model {
			l := newHistorySelectModel(client)
			l.state = historyStateResults
			l.items = []zlib.DownloadHistoryItem{{ID: "1", Hash: "fixture", Name: "Book"}}
			l.details.fetch(client, "1")
			l.details.coverPending = map[string]bool{book.Cover: true}
			l.details.coverTicking = true
			return l
		},
	}
	for name, newList := range lists {
		t.Run(name, func(t *testing.T) {
			m := newShellModel()
			m.width, m.height = 80, 24
			m.open("list", newList())
			stale := m.generation
			m.open("download", newDownloadModel("1:fixture", t.TempDir(), nil))
			m, _ = shellStep(m, shellEvent{generation: stale, msg: bookDetailResultMsg{ref: "1", book: book}})
			m, _ = shellStep(m, shellEvent{generation: stale, msg: bookCoverResultMsg{url: book.Cover, view: "cover", image: image.NewRGBA(image.Rect(0, 0, 1, 1))}})
			m, _ = shellStep(m, shellEvent{generation: stale, msg: coverTickMsg{}})
			details := detailsOf(t, m.previous)
			if details.coverTicking {
				t.Fatal("saved list still holds the spinner clock for a tick the shell dropped")
			}
			if details.pending["1"] || details.coverPending[book.Cover] {
				t.Fatalf("saved list still waits for results the shell dropped: pending %v, coverPending %v", details.pending, details.coverPending)
			}
			if _, ok := details.cache["1"]; !ok {
				t.Fatal("saved list lost the details it asked for")
			}
			if _, ok := details.covers[book.Cover]; !ok {
				t.Fatal("saved list lost the cover it asked for")
			}
		})
	}
}
