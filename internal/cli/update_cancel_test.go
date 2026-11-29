package cli

import (
	"context"
	"errors"
	"os"
	"runtime"
	"testing"
)

// Ctrl+C during the install step cancels the context and the screen reports the
// update as cancelled. The binary used to be replaced regardless, so a user who
// was told "cancelled" was running the new version after the next start.
func TestCancellingBeforeTheSwapLeavesTheExecutableAlone(t *testing.T) {
	updater, executable := localReleaseFixture(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	updater.onEvent = func(e updateEvent) {
		if e.kind == updateVerified {
			cancel() // the user pressed Ctrl+C once the checksum was verified
		}
	}

	result, err := updater.update(ctx, executable, "v0.0.7", runtime.GOOS, runtime.GOARCH)
	if !errors.Is(err, context.Canceled) || result.updated {
		t.Fatalf("update = %+v, %v; want it cancelled", result, err)
	}
	if got, _ := os.ReadFile(executable); string(got) != "old executable" {
		t.Fatalf("the executable was replaced after the cancel: %q", got)
	}
}
