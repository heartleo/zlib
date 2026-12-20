package cli

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/heartleo/zlib/internal/zlib"
)

func mockDoctor(t *testing.T, rt roundTripper) {
	t.Helper()
	// A cleared Web proxy must use the system transport, even with ZLIB_PROXY set.
	t.Setenv(zlib.EnvProxy, "://invalid")
	prev := http.DefaultTransport
	http.DefaultTransport = rt
	t.Cleanup(func() { http.DefaultTransport = prev })
}

func doctorReply(r *http.Request, body string) *http.Response {
	return &http.Response{Request: r, StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}
}

func openDoctorStream(t *testing.T, rt roundTripper) *http.Response {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(new(webApp).doctor))
	mockDoctor(t, rt)
	t.Cleanup(srv.Close)
	client := srv.Client()
	client.Timeout = 5 * time.Second
	req, err := http.NewRequestWithContext(t.Context(), "GET", srv.URL+"/doctor?domain=https://ignored.example", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Accept", "application/x-ndjson")
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	if resp.StatusCode != 200 || resp.Header.Get("Content-Type") != "application/x-ndjson" || resp.Header.Get("X-Accel-Buffering") != "no" {
		t.Fatalf("stream response %d %v", resp.StatusCode, resp.Header)
	}
	return resp
}

func TestWebDoctorStreamsEachResult(t *testing.T) {
	domains := zlib.KnownDomains()
	release := make(map[string]chan struct{})
	for _, d := range domains {
		release[d] = make(chan struct{})
	}
	resp := openDoctorStream(t, func(r *http.Request) (*http.Response, error) {
		origin := "https://" + r.URL.Host
		if release[origin] == nil || r.URL.Path != "/eapi/info/domains" {
			t.Errorf("unexpected request %s", r.URL)
			return nil, errors.New("unexpected request")
		}
		select {
		case <-r.Context().Done():
			return nil, r.Context().Err()
		case <-release[origin]:
		}
		if origin == domains[0] {
			return nil, errors.New("private detail")
		}
		reply := doctorReply(r, `{"success":1,"domains":[]}`)
		reply.Request = r.Clone(r.Context())
		reply.Request.URL.RawQuery = "private=fixture"
		if origin == domains[1] {
			reply.Request.URL.Host = "untrusted.example"
		}
		return reply, nil
	})
	lines := bufio.NewScanner(resp.Body)
	read := func(v any) {
		t.Helper()
		if !lines.Scan() {
			t.Fatalf("stream ended before expected record: %v", lines.Err())
		}
		if err := json.Unmarshal(lines.Bytes(), v); err != nil {
			t.Fatal(err)
		}
	}
	var start struct{ Domains []string }
	read(&start)
	if !slices.Equal(start.Domains, domains) {
		t.Fatalf("candidates %v, want %v", start.Domains, domains)
	}
	// No other probe can finish until its predecessor has reached the client.
	for i := len(domains) - 1; i >= 0; i-- {
		close(release[domains[i]])
		var result struct {
			Index *int
			Check zlib.DomainCheck
		}
		read(&result)
		want := zlib.DomainCheck{Domain: domains[i], Status: zlib.DomainStatusHealthy, HTTPStatus: 200, FinalURL: domains[i]}
		switch i {
		case 0:
			want = zlib.DomainCheck{Domain: domains[i], Status: zlib.DomainStatusNetworkError}
		case 1:
			want.FinalURL = ""
		}
		if result.Index == nil || *result.Index != i || result.Check != want {
			t.Fatalf("record %s, want index %d and %+v", lines.Text(), i, want)
		}
	}
	if lines.Scan() || lines.Err() != nil {
		t.Fatalf("want clean EOF, got %q, %v", lines.Text(), lines.Err())
	}
}

func TestWebDoctorCancelsProbesOnDisconnect(t *testing.T) {
	n := len(zlib.KnownDomains())
	started, stopped := make(chan struct{}, n), make(chan struct{}, n)
	resp := openDoctorStream(t, func(r *http.Request) (*http.Response, error) {
		started <- struct{}{}
		<-r.Context().Done()
		stopped <- struct{}{}
		return nil, r.Context().Err()
	})
	wait := func(events chan struct{}) {
		t.Helper()
		timeout := time.After(3 * time.Second)
		for range n {
			select {
			case <-events:
			case <-timeout:
				t.Fatal("timed out waiting for probes")
			}
		}
	}
	wait(started)
	resp.Body.Close()
	wait(stopped)
}

func TestWebDoctorDefaultJSON(t *testing.T) {
	domains := zlib.KnownDomains()
	mockDoctor(t, func(r *http.Request) (*http.Response, error) {
		switch "https://" + r.URL.Host {
		case domains[1], domains[3]:
			return doctorReply(r, `{"success":1,"domains":[]}`), nil
		case domains[0]:
			return doctorReply(r, `{}`), nil
		default:
			return nil, errors.New("private detail")
		}
	})
	w := httptest.NewRecorder()
	new(webApp).doctor(w, httptest.NewRequest("GET", "/doctor", nil))
	var got []zlib.DomainCheck
	if w.Header().Get("Content-Type") != "application/json" || json.Unmarshal(w.Body.Bytes(), &got) != nil || len(got) != len(domains) {
		t.Fatalf("want JSON array of %d checks, got %s", len(domains), w.Body)
	}
	want := append([]string{domains[1], domains[3], domains[0], domains[2]}, domains[4:]...)
	for i, check := range got {
		origin := ""
		if i < 2 {
			origin = want[i]
		}
		if check.Domain != want[i] || check.FinalURL != origin || check.Detail != "" {
			t.Errorf("check %d: %+v, want %s via %q with no detail", i, check, want[i], origin)
		}
	}
}
