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

// Logout deletes the session while another process may be reading it, and on
// Windows that delete fails with the same transient lock as a save. It has to
// wait it out too, and still tell a file that was never there from one removed.
func TestRemovingASavedFileWaitsOutAWindowsLock(t *testing.T) {
	lock := &os.PathError{Op: "remove", Path: "session.json", Err: syscall.Errno(32)}
	calls := 0
	flaky := func(string) error {
		calls++
		if calls < 3 {
			return lock
		}
		return nil
	}
	if err := removeFileWith("windows", "session.json", flaky); err != nil || calls != 3 {
		t.Fatalf("err = %v after %d calls, want success on the third", err, calls)
	}
	calls = 0
	if err := removeFileWith("linux", "session.json", flaky); !errors.Is(err, lock) || calls != 1 {
		t.Fatalf("on linux: err = %v after %d calls, want the first error untouched", err, calls)
	}
}

func TestRemoveSessionAndWeReadReportWhetherAFileExisted(t *testing.T) {
	useTempHome(t)
	if removed, err := RemoveSession(); err != nil || removed {
		t.Fatalf("RemoveSession() with no file = %v, %v; want false, nil", removed, err)
	}
	if err := SaveSession(Session{Domain: "example.test"}); err != nil {
		t.Fatal(err)
	}
	if removed, err := RemoveSession(); err != nil || !removed {
		t.Fatalf("RemoveSession() = %v, %v; want true, nil", removed, err)
	}
	if removed, err := RemoveWeRead(); err != nil || removed {
		t.Fatalf("RemoveWeRead() with no file = %v, %v; want false, nil", removed, err)
	}
}
