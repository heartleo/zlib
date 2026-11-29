package zlib

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func savedBooksClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client := NewClient(WithDomain(server.URL))
	client.SetCookies(map[string]string{"remix_userid": "123", "remix_userkey": "key123"})
	return client
}

// A mirror that answers an API call with a browser challenge page has not given
// an API answer. Reporting "invalid character '<'" hides that it is anti-bot
// protection, which is what the CLI, the exit code and the domain prompt key on.
func TestAnEAPIChallengePageIsReportedAsBotProtection(t *testing.T) {
	client := savedBooksClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><script>document.cookie="x=" + ('0123456789abcdef0123456789abcdef01234567','c_token=1');</script></html>`)
	})
	_, err := client.SavedBooks(1)
	if !errors.Is(err, ErrBotProtection) {
		t.Fatalf("SavedBooks() error = %v, want ErrBotProtection", err)
	}
}

// The reply is held in memory whole, so a mirror that never stops sending must
// not be able to exhaust it.
func TestAnOversizedEAPIResponseIsRefused(t *testing.T) {
	client := savedBooksClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		chunk := []byte(strings.Repeat("x", 1<<20))
		for range maxEAPIResponse/len(chunk) + 2 {
			if _, err := w.Write(chunk); err != nil {
				return
			}
		}
	})
	_, err := client.SavedBooks(1)
	if err == nil || !strings.Contains(err.Error(), "too large") {
		t.Fatalf("SavedBooks() error = %v, want a too-large error", err)
	}
}
