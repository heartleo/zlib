package cli

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

// A cover is fetched for the selected match once the terminal can draw it. A
// window that grows to that size after the search finished must start the
// fetch, including when the side-by-side panels still do not fit.
func TestGrowingTheWindowFetchesTheSideCover(t *testing.T) {
	m := metaPageAfterLookup(t, answerWith(withCover(), nil, nil), nil, withMetaCover(okCover))
	m, _ = metaStep(t, m, tea.WindowSizeMsg{Width: 80, Height: 20}) // too small for any cover
	if m.stage != metaCandidates {
		t.Fatalf("stage = %v", m.stage)
	}

	m, cmd := metaStep(t, m, tea.WindowSizeMsg{Width: 100, Height: 20})
	if !coverFits(m.width, m.height) {
		t.Skip("covers do not fit at the test size")
	}
	if m.compareFits() {
		t.Skip("the panels fit at the test size, so they draw the covers themselves")
	}
	if cmd == nil {
		t.Fatal("no cover was requested after the window grew")
	}
}
