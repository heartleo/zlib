package cli

import (
	"strings"
	"testing"
)

// A search typed without its slash is still a command, and it is kept to run
// after sign-in. Put back into the input as bare text it would be treated as
// idle home typing, where Enter does nothing, so the query would be lost.
func TestPendingCommandAlwaysCarriesItsSlash(t *testing.T) {
	isolateConfigHome(t)
	m := newShellModel()
	m.signedIn = false

	m.dispatch("some query")
	if m.pending == "" {
		t.Fatal("the signed-out search was not kept for after sign-in")
	}
	if !strings.HasPrefix(m.pending, "/") {
		t.Fatalf("pending = %q, want a command that starts with /", m.pending)
	}
}
