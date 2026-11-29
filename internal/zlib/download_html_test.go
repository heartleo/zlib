package zlib

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func htmlServer(t *testing.T, contentType, filename, body string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if contentType != "" {
			w.Header().Set("Content-Type", contentType)
		}
		if filename != "" {
			w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
		}
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return server
}

func dirEntries(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

// A block or error page served with status 200 is not the book. Saving it
// under the book's name left an HTML file called book.epub and reported
// success.
func TestDownloadRejectsAWebPageServedAsTheBook(t *testing.T) {
	const diamWall = `<html><head><title>DiamWall - Verifying your browser</title></head><body>wait</body></html>`
	const other = `<html><head><title>Service unavailable</title></head><body>try later</body></html>`

	t.Run("anti-bot page", func(t *testing.T) {
		server := htmlServer(t, "text/html; charset=utf-8", "book.epub", diamWall)
		dir := t.TempDir()
		_, err := loggedInClient().Download(server.URL+"/dl", dir, nil)
		if !errors.Is(err, ErrBotProtection) {
			t.Fatalf("Download() error = %v, want ErrBotProtection", err)
		}
		if names := dirEntries(t, dir); len(names) != 0 {
			t.Fatalf("files left behind: %v", names)
		}
	})
	t.Run("other web page", func(t *testing.T) {
		server := htmlServer(t, "text/html", "book.epub", other)
		dir := t.TempDir()
		_, err := loggedInClient().Download(server.URL+"/dl", dir, nil)
		if !errors.Is(err, ErrDownloadFailed) {
			t.Fatalf("Download() error = %v, want ErrDownloadFailed", err)
		}
		if names := dirEntries(t, dir); len(names) != 0 {
			t.Fatalf("files left behind: %v", names)
		}
	})
}

// Mirrors and CDNs label files in many ways. Only a declared web page is
// refused; everything else is the book, whatever it says about itself.
func TestDownloadStillSavesFilesWithOtherContentTypes(t *testing.T) {
	for name, tc := range map[string]struct{ contentType, file, body string }{
		"octet-stream":         {"application/octet-stream", "book.epub", "PK\x03\x04 book"},
		"epub type":            {"application/epub+zip", "book.epub", "PK\x03\x04 book"},
		"no content type":      {"", "book.pdf", "%PDF-1.7 book"},
		"plain text book":      {"text/plain; charset=utf-8", "book.txt", "Chapter one."},
		"a book that is HTML":  {"text/html", "book.html", "<html><body>Chapter one.</body></html>"},
		"mislabelled but safe": {"binary/octet-stream", "book.mobi", "BOOKMOBI"},
	} {
		t.Run(name, func(t *testing.T) {
			server := htmlServer(t, tc.contentType, tc.file, tc.body)
			dir := t.TempDir()
			result, err := loggedInClient().Download(server.URL+"/dl", dir, nil)
			if err != nil {
				t.Fatalf("Download() error = %v", err)
			}
			if got, _ := os.ReadFile(filepath.Join(dir, tc.file)); string(got) != tc.body || result.Size != int64(len(tc.body)) {
				t.Fatalf("saved %q (size %d), want %q", got, result.Size, tc.body)
			}
		})
	}
}
