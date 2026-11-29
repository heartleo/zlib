package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

func useTempHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	return home
}

// Another process, such as a running MCP server, reads the session on every
// call. A save must never show it a half-written file, which it would take for
// a missing login.
func TestSaveSessionNeverExposesAPartialFile(t *testing.T) {
	useTempHome(t)
	cookies := make(map[string]string)
	for i := range 800 {
		cookies[fmt.Sprint("cookie", i)] = strings.Repeat("FAKE-KEY", 8)
	}
	session := Session{Cookies: cookies, Domain: "example.test"}
	if err := SaveSession(session); err != nil {
		t.Fatal(err)
	}

	stop := make(chan struct{})
	var writer sync.WaitGroup
	writer.Add(1)
	go func() {
		defer writer.Done()
		for {
			select {
			case <-stop:
				return
			default:
				if err := SaveSession(session); err != nil {
					t.Error(err)
					return
				}
			}
		}
	}()
	defer func() {
		close(stop)
		writer.Wait()
	}()

	for range 1000 {
		if _, err := LoadSession(); err != nil && !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("a save exposed a partial session file: %v", err)
		}
	}
}

func TestAtomicSavesLeaveOnlyTheFileAndKeepItPrivate(t *testing.T) {
	home := useTempHome(t)
	if err := SaveSession(Session{Cookies: map[string]string{"a": "b"}, Domain: "example.test"}); err != nil {
		t.Fatal(err)
	}
	if err := SaveConfig(Config{}); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(home, ".config", "zlib")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() != "session.json" && e.Name() != "config.json" {
			t.Fatalf("save left %q behind", e.Name())
		}
		info, err := e.Info()
		if err != nil {
			t.Fatal(err)
		}
		if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
			t.Fatalf("%s mode = %v, want 0600", e.Name(), info.Mode().Perm())
		}
	}
}
