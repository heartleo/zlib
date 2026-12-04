package zlib

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestOpenDownloadStreamsTheBook(t *testing.T) {
	server, _ := downloadServer(t, 0, 0)

	stream, err := loggedInClient().OpenDownload(context.Background(), server.URL+"/dl")
	if err != nil {
		t.Fatalf("OpenDownload() error = %v", err)
	}
	defer stream.Body.Close()
	if stream.Filename != "book.epub" {
		t.Errorf("Filename = %q, want book.epub", stream.Filename)
	}
	if stream.ContentLength != int64(len("book body")) {
		t.Errorf("ContentLength = %d, want %d", stream.ContentLength, len("book body"))
	}
	body, err := io.ReadAll(stream.Body)
	if err != nil || string(body) != "book body" {
		t.Errorf("body = %q, %v; want %q", body, err, "book body")
	}
}

func TestOpenDownloadRequiresLogin(t *testing.T) {
	if _, err := NewClient().OpenDownload(context.Background(), "http://127.0.0.1/dl"); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("OpenDownload() error = %v, want ErrNotLoggedIn", err)
	}
}

func TestOpenDownloadRetriesAndRejectsWebPages(t *testing.T) {
	setRetryBackoff(t, time.Millisecond)
	server, requests := downloadServer(t, 1, http.StatusBadGateway)
	stream, err := loggedInClient().OpenDownload(context.Background(), server.URL+"/dl")
	if err != nil {
		t.Fatalf("OpenDownload() error = %v", err)
	}
	stream.Body.Close()
	if got := requests.Load(); got != 2 {
		t.Errorf("requests = %d, want 2", got)
	}

	page := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Header().Set("Content-Disposition", `attachment; filename="book.epub"`)
		_, _ = w.Write([]byte("<html><title>Welcome</title></html>"))
	}))
	t.Cleanup(page.Close)
	if _, err := loggedInClient().OpenDownload(context.Background(), page.URL+"/dl"); !errors.Is(err, ErrDownloadFailed) {
		t.Errorf("OpenDownload(web page) error = %v, want ErrDownloadFailed", err)
	}
}

func TestOpenDownloadBodyStallsOut(t *testing.T) {
	setStallTimeout(t, 50*time.Millisecond)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Disposition", `attachment; filename="book.epub"`)
		w.Header().Set("Content-Length", "1000")
		_, _ = w.Write([]byte("partial"))
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	t.Cleanup(server.Close)

	stream, err := loggedInClient().OpenDownload(context.Background(), server.URL+"/dl")
	if err != nil {
		t.Fatalf("OpenDownload() error = %v", err)
	}
	defer stream.Body.Close()
	if _, err := io.ReadAll(stream.Body); !errors.Is(err, ErrDownloadFailed) {
		t.Fatalf("ReadAll() error = %v, want ErrDownloadFailed", err)
	}
}
