package config

import (
	"os"
	"path/filepath"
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
	return os.Rename(tmp.Name(), path)
}
