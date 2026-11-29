package config

import (
	"errors"
	"os"
	"testing"
)

// A rename is atomic for readers but not durable: after a crash the new name can
// point at a file whose data never reached the disk, which reads back empty. The
// data has to be flushed before the rename, and a flush that fails must stop the
// replacement, not be ignored.
func TestSavesFlushTheDataBeforeReplacingTheFile(t *testing.T) {
	home := useTempHome(t)
	_ = home
	if err := SaveConfig(Config{Theme: "dracula"}); err != nil {
		t.Fatal(err)
	}

	synced := 0
	prev := syncFile
	t.Cleanup(func() { syncFile = prev })
	syncFile = func(f *os.File) error { synced++; return nil }
	if err := SaveConfig(Config{Theme: "nord"}); err != nil {
		t.Fatal(err)
	}
	if synced != 1 {
		t.Fatalf("the data was flushed %d times before the rename, want 1", synced)
	}

	syncFile = func(*os.File) error { return errors.New("disk full") }
	if err := SaveConfig(Config{Theme: "gruvbox"}); err == nil {
		t.Fatal("a save whose flush failed reported success")
	}
	if got, err := LoadConfig(); err != nil || got.Theme != "nord" {
		t.Fatalf("a failed flush replaced the file: %+v, %v", got, err)
	}
}
