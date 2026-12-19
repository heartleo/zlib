package zlib

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

// A search stops at the first definitive response or after three attempts.
func searchRetryModel(sequence [3]int) (requests int, exhausted bool) {
	for i, code := range sequence {
		switch code {
		case 502, 503, 504:
			continue
		default:
			return i + 1, false
		}
	}
	return 3, true
}

func TestSearchRetriesFollowModel(t *testing.T) {
	t.Setenv(EnvRetries, "0") // Download settings must not change the search budget.
	synctest.Test(t, func(t *testing.T) {
		codes := []int{200, 401, 403, 429, 500, 502, 503, 504}
		for _, a := range codes {
			for _, b := range codes {
				for _, c := range codes {
					checkSearchSequence(t, [3]int{a, b, c})
				}
			}
		}
	})
}

func checkSearchSequence(t *testing.T, seq [3]int) {
	t.Helper()
	client := loggedInClient()
	calls := 0
	last := time.Now()
	client.httpClient.Transport = fakeRoundTripper(func(r *http.Request) (*http.Response, error) {
		if calls >= len(seq) {
			t.Fatalf("%v exceeded retry budget", seq)
		}
		base := [...]time.Duration{0, 300 * time.Millisecond, 800 * time.Millisecond}[calls]
		if elapsed := time.Since(last); elapsed < base*4/5 || elapsed > base*6/5 {
			t.Fatalf("%v request %d waited %v, expected %v +/- 20%%", seq, calls+1, elapsed, base)
		}
		last = time.Now()
		code := seq[calls]
		calls++
		body := "temporary"
		if code == 200 {
			body = `{"success":1,"books":[]}`
		}
		return fakeResponse(r, code, nil, body), nil
	})
	_, err := client.Search("fixture", 1, 5, nil)
	want, exhausted := searchRetryModel(seq)
	if calls != want {
		t.Fatalf("%v made %d requests, want %d", seq, calls, want)
	}
	code := seq[want-1]
	if code == 200 {
		if err != nil {
			t.Fatalf("%v unexpected error: %v", seq, err)
		}
		return
	}
	var status *HTTPStatusError
	if !errors.As(err, &status) || status.StatusCode != code {
		t.Fatalf("%v got %v, want HTTP %d", seq, err, code)
	}
	var gateway *SearchGatewayError
	if errors.As(err, &gateway) != exhausted {
		t.Fatalf("%v got %v, want exhausted=%t", seq, err, exhausted)
	}
	if exhausted {
		wantText := fmt.Sprintf("Search failed after 3 attempts (HTTP %d). Retry this search later.", code)
		if gateway.Attempts != want || err.Error() != wantText {
			t.Fatalf("%v error %q, want %q", seq, err, wantText)
		}
	}
}

func TestSearchRetryPreservesFilters(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := loggedInClient()
		var first string
		c.httpClient.Transport = fakeRoundTripper(func(r *http.Request) (*http.Response, error) {
			body, err := io.ReadAll(r.Body)
			if err != nil {
				t.Fatal(err)
			}
			if r.Method != http.MethodPost || r.URL.Path != eapiSearchPath || r.Header.Get("source") != "android" || len(body) == 0 {
				t.Fatal("missing search request parameters")
			}
			if first == "" {
				first = string(body)
				return fakeResponse(r, 502, nil, "gateway"), nil
			}
			if string(body) != first {
				t.Fatal("retried search changed filters")
			}
			return fakeResponse(r, 200, nil, `{"success":1,"books":[{"id":1,"title":"Book"}]}`), nil
		})
		result, err := c.SearchContext(t.Context(), "A & B", 2, 5, &SearchOptions{
			Languages: []Language{LangEnglish}, Extensions: []Extension{ExtEPUB, ExtPDF},
			Exact: true, Order: OrderDate,
		})
		if err != nil || result.Page != 2 || len(result.Books) != 1 {
			t.Fatalf("result %v, error %v", result, err)
		}
	})
}

func TestSearchDoesNotRetryRecognizedEAPIFailures(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		want       error
	}{
		{"challenge", "<title>DiamWall</title>", ErrBotProtection},
		{"session", `{"success":0,"error":"Please login"}`, ErrSessionExpired},
		{"rejection", `{"success":0,"error":"daily limit reached"}`, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := newLoggedInEAPITestClient("https://example.test")
			calls := 0
			c.httpClient.Transport = fakeRoundTripper(func(r *http.Request) (*http.Response, error) {
				calls++
				return fakeResponse(r, 503, nil, tc.body), nil
			})
			_, err := c.Search("fixture", 1, 5, nil)
			if calls != 1 || err == nil {
				t.Fatalf("got %d requests, error %v", calls, err)
			}
			if tc.want != nil && !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
			if tc.want == nil && !strings.Contains(err.Error(), "daily limit reached") {
				t.Fatalf("lost EAPI rejection: %v", err)
			}
		})
	}
}

func TestLoginDoesNotRetryGatewayFailures(t *testing.T) {
	c := NewClient(WithDomain("https://example.test"))
	calls := 0
	c.httpClient.Transport = fakeRoundTripper(func(r *http.Request) (*http.Response, error) {
		calls++
		return fakeResponse(r, 502, nil, "gateway"), nil
	})
	if err := c.LoginEAPI("user@example.test", "fixture"); calls != 1 || !errors.Is(err, ErrLoginFailed) {
		t.Fatalf("got %d login requests, error %v", calls, err)
	}
}

func TestSearchCancellationDuringBackoff(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := loggedInClient()
		calls := 0
		c.httpClient.Transport = fakeRoundTripper(func(r *http.Request) (*http.Response, error) {
			calls++
			return fakeResponse(r, 503, nil, "gateway"), nil
		})
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		time.AfterFunc(50*time.Millisecond, cancel)
		start := time.Now()
		_, err := c.SearchContext(ctx, "fixture", 1, 5, nil)
		if calls != 1 || !errors.Is(err, context.Canceled) || time.Since(start) != 50*time.Millisecond {
			t.Fatalf("got %d requests, error %v, elapsed %v", calls, err, time.Since(start))
		}
	})
}
