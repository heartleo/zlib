package cli

import (
	"testing"

	zlib "github.com/heartleo/zlib/internal/zlib"
)

// A detail or cover request started on the list can finish while the filter
// form is open. The list already marked it in flight and the spinner clock as
// running, so dropping the answer leaves both stuck for the rest of the page.
func TestFilterFormStillStoresDetailAndCoverAnswers(t *testing.T) {
	m := newSearchSelectModel("go", nil, nil, false)
	m.state = searchStateResults
	m.details.pending = map[string]bool{"42": true}
	m.details.coverPending = map[string]bool{"https://img.example/c.jpg": true}
	m.details.coverTicking = true

	next, _ := m.Update(key("/"))
	m = next.(searchSelectModel)
	if m.state != searchStateFilter {
		t.Fatalf("state = %v, want the filter form", m.state)
	}

	next, _ = m.Update(bookDetailResultMsg{ref: "42", book: zlib.Book{ID: "42"}})
	m = next.(searchSelectModel)
	next, _ = m.Update(bookCoverResultMsg{url: "https://img.example/c.jpg"})
	m = next.(searchSelectModel)
	next, _ = m.Update(coverTickMsg{})
	m = next.(searchSelectModel)

	if m.details.pending["42"] || m.details.cache["42"].ref != "42" {
		t.Fatal("the detail answer was dropped")
	}
	if m.details.coverPending["https://img.example/c.jpg"] {
		t.Fatal("the cover answer was dropped")
	}
	if m.details.coverTicking {
		t.Fatal("the spinner clock stays marked as running")
	}
	if m.state != searchStateFilter {
		t.Fatalf("an async answer closed the filter form: state = %v", m.state)
	}
}
