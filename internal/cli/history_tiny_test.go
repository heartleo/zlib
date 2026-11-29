package cli

import (
	"errors"
	"testing"

	zlib "github.com/heartleo/zlib/internal/zlib"
)

// A terminal too small for the list leaves one line of content, so the
// delete error and spinner must not index past it.
func TestHistoryDeleteStatesRenderOnATinyTerminal(t *testing.T) {
	for _, state := range []struct {
		name string
		set  func(*historySelectModel)
	}{
		{"delete error", func(m *historySelectModel) { m.deleteError = errors.New("denied") }},
		{"deleting", func(m *historySelectModel) { m.state = historyStateDeleting }},
	} {
		for _, size := range [][2]int{{1, 1}, {10, 2}, {29, 5}, {29, 13}} {
			t.Run(state.name, func(t *testing.T) {
				m := newHistorySelectModel(nil)
				m.state, m.width, m.height = historyStateResults, size[0], size[1]
				m.items = []zlib.DownloadHistoryItem{{ID: "42", Name: "A book"}}
				state.set(&m)
				_ = m.View()
			})
		}
	}
}
