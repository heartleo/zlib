package zlib

import (
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"
)

// The stall timeout measures a connection that stops delivering data. Waiting
// out a retry backoff is not that: the client chose to sleep, so with a large
// retry count the sleeps alone would otherwise reach the timeout and replace
// the last real error with "no data received".
func TestBackoffSleepIsNotAStall(t *testing.T) {
	setStallTimeout(t, 150*time.Millisecond)
	setRetryBackoff(t, 100*time.Millisecond) // sleeps of 100, 200 and 400 ms

	t.Run("the download still succeeds", func(t *testing.T) {
		server, requests := downloadServer(t, 3, http.StatusBadGateway)
		if _, err := loggedInClient().Download(server.URL+"/dl", t.TempDir(), nil); err != nil {
			t.Fatalf("Download() error = %v", err)
		}
		if got := requests.Load(); got != 4 {
			t.Errorf("requests = %d, want 4", got)
		}
	})

	t.Run("a final failure names the real error", func(t *testing.T) {
		server, _ := downloadServer(t, 99, http.StatusBadGateway)
		_, err := loggedInClient().Download(server.URL+"/dl", t.TempDir(), nil)
		if !errors.Is(err, ErrDownloadFailed) || !strings.Contains(err.Error(), "HTTP 502") || strings.Contains(err.Error(), "no data received") {
			t.Fatalf("Download() error = %v, want the HTTP 502 failure", err)
		}
	})
}
