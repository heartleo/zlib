package service

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heartleo/zlib/internal/zlib"
)

func TestSave(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	save := func(folder, name string, n int64) error {
		_, err := Save(root, folder, &zlib.DownloadStream{Filename: name, Body: io.NopCloser(strings.NewReader("demo")), ContentLength: n})
		return err
	}
	if save("../escape", "book.txt", 4) == nil || save(".", "../book.txt", 4) == nil || save(".", "short.txt", 8) == nil {
		t.Fatal("unsafe or incomplete download accepted")
	}
	if _, err := os.Stat(filepath.Join(root, "short.txt")); !os.IsNotExist(err) {
		t.Fatal("partial retained")
	}
	if err := os.Symlink(outside, filepath.Join(root, "link")); err == nil && save("link", "book.txt", 4) == nil {
		t.Fatal("followed escaping link")
	}
	for range 2 {
		if err := save("books", "book.txt", 4); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "books", "book (1).txt")); err != nil {
		t.Fatal(err)
	}
}

func TestFavoritesReload(t *testing.T) {
	t.Setenv("ZLIB_DATA_DIR", t.TempDir())
	var before, after Favorites
	book := zlib.Book{ID: "123", Hash: "abc"}
	if err := before.Set("user", book, true); err != nil {
		t.Fatal(err)
	}
	if err := after.Load(); err != nil {
		t.Fatal(err)
	}
	got := after.Merge("user", nil, 1)
	if len(got) != 1 || got[0].ID != book.ID || got[0].Hash != book.Hash {
		t.Fatalf("unexpected saved reference: %+v", got)
	}
	added, hidden := after.Refs("user")
	if len(added) != 1 || added[0] != "123:abc" || len(hidden) != 0 {
		t.Fatalf("unexpected favorite refs: added=%v hidden=%v", added, hidden)
	}
	if err := after.Set("user", book, false); err != nil {
		t.Fatal(err)
	}
	added, hidden = after.Refs("user")
	if len(added) != 0 || len(hidden) != 1 || hidden[0] != "123:abc" {
		t.Fatalf("unexpected hidden refs: added=%v hidden=%v", added, hidden)
	}
}

func TestSavedFiles(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "secret.epub"), []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Save(root, "Books", &zlib.DownloadStream{Filename: "atlas.epub", Body: io.NopCloser(strings.NewReader("epub-bytes")), ContentLength: 10}); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, ".delivery-temp"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".delivery-temp", "hidden.epub"), []byte("tmp"), 0o600); err != nil {
		t.Fatal(err)
	}

	files, err := ListFiles(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || files[0].Path != "Books/atlas.epub" || files[0].Extension != "EPUB" || files[0].Size != 10 {
		t.Fatalf("unexpected listed files: %+v", files)
	}

	for _, bad := range []string{"", "../secret.epub", "Books/../secret.epub", ".delivery-temp/hidden.epub", "C:\\secret.epub"} {
		if _, err := ValidateServerPath(bad); err == nil {
			t.Fatalf("expected invalid path error for %q", bad)
		}
		if _, _, err := OpenSavedFile(root, bad); err == nil {
			t.Fatalf("expected OpenSavedFile to reject %q", bad)
		}
		if err := DeleteSavedFile(root, bad); err == nil {
			t.Fatalf("expected DeleteSavedFile to reject %q", bad)
		}
		if _, err := ResolveSavedFile(root, bad); err == nil {
			t.Fatalf("expected ResolveSavedFile to reject %q", bad)
		}
	}

	if err := os.Symlink(filepath.Join(outside, "secret.epub"), filepath.Join(root, "escape.epub")); err == nil {
		if _, _, err := OpenSavedFile(root, "escape.epub"); err == nil {
			t.Fatal("OpenSavedFile followed symlink outside root")
		}
		if _, err := ResolveSavedFile(root, "escape.epub"); err == nil {
			t.Fatal("ResolveSavedFile followed symlink outside root")
		}
	}

	f, info, err := OpenSavedFile(root, "Books/atlas.epub")
	if err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
	if info.Size() != 10 {
		t.Fatalf("unexpected opened size %d", info.Size())
	}
	resolved, err := ResolveSavedFile(root, "Books/atlas.epub")
	if err != nil || !strings.HasSuffix(resolved, filepath.Join("Books", "atlas.epub")) {
		t.Fatalf("unexpected resolved path: %q err=%v", resolved, err)
	}
	if err := DeleteSavedFile(root, "Books/atlas.epub"); err != nil {
		t.Fatal(err)
	}
	files, err = ListFiles(root)
	if err != nil || len(files) != 0 {
		t.Fatalf("expected file deleted, got %+v err=%v", files, err)
	}
}

func TestHistoryCopiesCoverAndYear(t *testing.T) {
	book := History(zlib.DownloadHistoryItem{
		ID:        "42",
		Hash:      "abc123",
		Name:      "History Book",
		Cover:     "https://covers.example/42.jpg",
		Year:      "2024",
		Extension: "epub",
	})
	if book.Cover != "https://covers.example/42.jpg" || book.Year != "2024" {
		t.Fatalf("History() = %+v, want cover and year copied", book)
	}
}
