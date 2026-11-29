package cli

import (
	"errors"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/heartleo/zlib/internal/weread"
)

// Progress updates the page has not caught up with are dropped, so the page's
// own stage can trail the import. A second Ctrl+C then decides between "cancelled"
// and "may still appear in the library" from a stale stage. The import's real
// stage is what counts: once WeRead is processing the book it may finish.
func TestStoppingWaitingUsesTheImportsRealStageNotTheLaggingOne(t *testing.T) {
	m := newWeReadImportModel("book.epub", nil)
	m.stage = weread.StageUpload // what the page last drew
	m.reached.Store(int32(weread.StageProcess))

	next, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	next, _ = next.(wereadImportModel).Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	got := next.(wereadImportModel)
	if !errors.Is(got.err, weread.ErrImportUnconfirmed) {
		t.Fatalf("err = %v, want the unconfirmed outcome: the book may still be imported", got.err)
	}
}
