package cli

import (
	"errors"
	"testing"

	zlib "github.com/heartleo/zlib/internal/zlib"
)

// A failed page load leaves the previous page's books in the model, with the
// error screen drawn over them. The terminal's pixel cover is a separate layer
// the screen does not repaint, so it would stay on top of the error text.
func TestNoPixelCoverIsDrawnOverAnErrorScreen(t *testing.T) {
	const cover = "https://img.example/c.jpg"
	details := bookDetailState{covers: map[string]string{cover: "cover"}}
	search := func(err error) searchSelectModel {
		return searchSelectModel{
			state: searchStateResults, books: []zlib.Book{{ID: "1", Cover: cover}},
			details: details, width: 80, height: 24, detailOpen: true, err: err,
		}
	}
	history := func(err error) historySelectModel {
		m := newHistorySelectModel(nil)
		m.items = []zlib.DownloadHistoryItem{{ID: "42", Name: "A book"}}
		withBook := details
		withBook.cache = map[string]bookDetailResultMsg{historyCommandID(m.items[0]): {book: zlib.Book{Cover: cover}}}
		m.state, m.width, m.height, m.details, m.err = historyStateResults, 80, 24, withBook, err
		return m
	}
	var g coverGraphicsModel

	if g.cardSource(search(nil)).url == "" {
		t.Fatal("the control case has no cover to hide")
	}
	if got := g.cardSource(search(errors.New("boom"))); got.url != "" {
		t.Errorf("a cover is drawn over the search error screen: %q", got.url)
	}
	if got := g.cardSource(history(errors.New("boom"))); got.url != "" {
		t.Errorf("a cover is drawn over the history error screen: %q", got.url)
	}
	if got := g.cardSource(history(nil)); got.url == "" {
		t.Error("the history control case has no cover to hide")
	}
}
