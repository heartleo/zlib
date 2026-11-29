package config

import (
	"fmt"
	"os"
	"path/filepath"
)

// Dir is ~/.config/zlib, where every saved file lives. Without a home directory
// it fails: the empty home used to turn the path into a relative .config/zlib,
// so a login was saved to, and read from, whatever directory the process
// started in. Anything that reads or writes under it must use Dir or the
// loaders here, never a path built for messages.
func Dir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("cannot locate your saved settings without a home directory: %w", err)
	}
	return filepath.Join(home, ".config", "zlib"), nil
}

func file(name string) (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, name), nil
}

// shownPath is for messages only. Reading and writing go through file, which
// reports the missing home instead of returning a relative path.
func shownPath(name string) string {
	if p, err := file(name); err == nil {
		return p
	}
	return filepath.Join("~", ".config", "zlib", name)
}
