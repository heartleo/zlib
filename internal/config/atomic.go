package config

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
)

// writeFileAtomic saves data through a temporary file and a rename, so a
// reader in another process (such as an MCP call that loads the session each
// time) sees the old file or the new one, never a partial one. The file is
// private to the user: CreateTemp opens it with mode 0600.
// syncFile flushes a file to disk. A variable so a test can say it fails.
var syncFile = (*os.File).Sync

func writeFileAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+"-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	// Flush before the rename: otherwise a crash can leave the new name on a
	// file whose data was never written, and the login or config reads back empty.
	if err := syncFile(tmp); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return retryFileLock(runtime.GOOS, func() error { return os.Rename(tmp.Name(), path) })
}

// fileLockAttempts and fileLockWait bound how long a Windows lock is waited out:
// about a fifth of a second, far longer than a rename holds one.
const (
	fileLockAttempts = 20
	fileLockWait     = 10 * time.Millisecond
)

// isTransientFileLock reports a Windows error that another process causes by
// opening or replacing the same file at that instant: access denied, sharing
// violation and lock violation. It passes in a moment and says nothing about the
// file. Other systems let a file be read while it is replaced, so there it is
// never transient.
func isTransientFileLock(goos string, err error) bool {
	if goos != "windows" || err == nil {
		return false
	}
	var errno syscall.Errno
	if !errors.As(err, &errno) {
		return false
	}
	switch errno {
	case 5, 32, 33: // ERROR_ACCESS_DENIED, ERROR_SHARING_VIOLATION, ERROR_LOCK_VIOLATION
		return true
	}
	return false
}

// retryFileLock runs op, waiting out a transient Windows file lock. The save is
// atomic for readers on every system, but on Windows a reader that opens the file
// while it is being replaced fails with a lock error instead of seeing the old or
// the new file, and to the caller that looks like a missing login.
func retryFileLock(goos string, op func() error) error {
	var err error
	for range fileLockAttempts {
		if err = op(); !isTransientFileLock(goos, err) {
			return err
		}
		time.Sleep(fileLockWait)
	}
	return err
}

// readFile is os.ReadFile that waits out a transient Windows file lock.
func readFile(path string) ([]byte, error) {
	var data []byte
	err := retryFileLock(runtime.GOOS, func() (err error) {
		data, err = os.ReadFile(path)
		return err
	})
	return data, err
}

// removeFileWith deletes path with remove, waiting out a transient Windows file
// lock. Go opens files without FILE_SHARE_DELETE, so deleting one that another
// process is reading fails there with a sharing violation. The platform comes in
// as an argument so the retry is tested on every system.
func removeFileWith(goos, path string, remove func(string) error) error {
	return retryFileLock(goos, func() error { return remove(path) })
}

// removeFile is os.Remove that waits out a transient Windows file lock.
func removeFile(path string) error {
	return removeFileWith(runtime.GOOS, path, os.Remove)
}
