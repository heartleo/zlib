package cli

import (
	"strings"
	"testing"
)

// Renaming from the candidates list returns to that list. Only the prepare and
// rename pages drew the message, so the rename succeeded and the user was told
// nothing.
func TestRenameFromTheCandidatesListConfirmsOnThatList(t *testing.T) {
	m, _, _ := renameFixture(t)
	m = searchFromPrepare(t, m)
	if m.stage != metaCandidates {
		t.Fatalf("the search did not reach the candidates: stage %v", m.stage)
	}
	m, _ = metaStep(t, m, key("n"))
	m = chooseRename(t, m, "The file's own title")
	m, _ = metaStep(t, m, key("enter"))
	if m.stage != metaCandidates {
		t.Fatalf("the rename returned to stage %v", m.stage)
	}
	if screen := metaScreen(m); !strings.Contains(screen, "Renamed to Dune - Frank Herbert.epub") {
		t.Fatalf("the rename is not confirmed on the candidates list:\n%s", screen)
	}
}
