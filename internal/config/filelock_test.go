package config

import (
	"errors"
	"os"
	"syscall"
	"testing"
)

// On Windows a file that another process is replacing or reading briefly refuses
// to open or rename (sharing and lock violations, access denied). That passes in
// a moment and says nothing about the file, so a reader must wait it out rather
// than report it, or a login read at the wrong instant looks like a missing one.
// The platform comes in as an argument so every branch runs on any OS.
func TestTransientFileLocksAreRetriedOnlyOnWindows(t *testing.T) {
	lock := &os.PathError{Op: "open", Path: "session.json", Err: syscall.Errno(32)}

	t.Run("windows waits and then succeeds", func(t *testing.T) {
		calls := 0
		err := retryFileLock("windows", func() error {
			calls++
			if calls < 3 {
				return lock
			}
			return nil
		})
		if err != nil || calls != 3 {
			t.Fatalf("err = %v after %d calls, want success on the third", err, calls)
		}
	})
	t.Run("windows gives up after a bounded number of tries", func(t *testing.T) {
		calls := 0
		err := retryFileLock("windows", func() error { calls++; return lock })
		if !errors.Is(err, lock) || calls != fileLockAttempts {
			t.Fatalf("err = %v after %d calls, want the lock error after %d", err, calls, fileLockAttempts)
		}
	})
	t.Run("other systems never retry", func(t *testing.T) {
		calls := 0
		_ = retryFileLock("linux", func() error { calls++; return lock })
		if calls != 1 {
			t.Fatalf("%d calls on linux, want 1", calls)
		}
	})
	t.Run("a missing file or other error is not a lock", func(t *testing.T) {
		for _, err := range []error{os.ErrNotExist, errors.New("disk on fire"), &os.PathError{Op: "open", Err: syscall.Errno(2)}} {
			calls := 0
			got := retryFileLock("windows", func() error { calls++; return err })
			if calls != 1 || got != err {
				t.Fatalf("%v: %d calls, returned %v; want one call and the same error", err, calls, got)
			}
		}
	})
}
