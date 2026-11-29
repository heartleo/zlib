package cli

import (
	"testing"

	"github.com/heartleo/zlib/internal/weread"
)

// zlib weread import exits with the error the command ended on. An expired
// login is shown first, then the user signs in again and the import succeeds:
// the command worked, so the expired-login error must not become the exit code.
func TestRecoveredWeReadImportDoesNotExitWithTheExpiredLogin(t *testing.T) {
	m := newShellModel()
	m.standalone = true
	m.wereadFailed("WeRead import failed", "book.epub", weread.ErrSessionExpired)
	if m.commandErr == nil {
		t.Fatal("an expired login did not set the exit error")
	}

	m.wereadImportDone(wereadImportModel{path: "book.epub", result: weread.ImportResult{BookID: "1"}, done: true})
	if m.commandErr != nil {
		t.Fatalf("the import succeeded but the command still exits with %v", m.commandErr)
	}
}
