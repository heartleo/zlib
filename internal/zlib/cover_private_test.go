package zlib

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
)

type countingTransport struct{ requests atomic.Int32 }

func (c *countingTransport) RoundTrip(*http.Request) (*http.Response, error) {
	c.requests.Add(1)
	return &http.Response{StatusCode: http.StatusNotFound, Body: http.NoBody, Header: http.Header{}}, nil
}

// A cover URL comes from a mirror's reply, so a hostile mirror chooses where the
// client connects. Addresses on the user's own machine and network must not be
// requested at all: a request to a local service or a cloud metadata address is
// an attack even when the answer is thrown away.
func TestCoverURLsPointingAtPrivateAddressesAreNeverRequested(t *testing.T) {
	transport := &countingTransport{}
	c := NewClient(WithDomain("https://mirror.example"))
	c.httpClient.Transport = transport

	for _, raw := range []string{
		"https://127.0.0.1/c.jpg", "https://[::1]/c.jpg", "https://10.1.2.3/c.jpg",
		"https://192.168.0.5/c.jpg", "https://172.16.0.1/c.jpg", "https://169.254.169.254/latest/meta-data",
		"https://0.0.0.0/c.jpg", "https://localhost/c.jpg", "https://app.localhost/c.jpg",
		"https://printer.local/c.jpg", "https://db.internal/c.jpg", "https://[fd00::1]/c.jpg",
	} {
		if _, err := c.FetchCover(t.Context(), raw); err == nil || !strings.Contains(err.Error(), "invalid cover URL") {
			t.Errorf("%s: error = %v, want the URL refused as invalid", raw, err)
		}
	}
	if n := transport.requests.Load(); n != 0 {
		t.Errorf("%d requests were made to private addresses", n)
	}

	// An ordinary host still gets through validation.
	if _, err := c.FetchCover(t.Context(), "https://covers.example/c.jpg"); err == nil || strings.Contains(err.Error(), "invalid cover URL") {
		t.Errorf("an ordinary cover host was refused: %v", err)
	}
	if transport.requests.Load() != 1 {
		t.Errorf("the ordinary host made %d requests, want 1", transport.requests.Load())
	}
}

// A public-looking name can resolve to a private address, and a hostile mirror
// controls what its cover host resolves to. For a direct connection the address
// that is checked must be the address that is dialed.
func TestACoverHostResolvingToAPrivateAddressIsNeverDialed(t *testing.T) {
	prev := lookupCoverHost
	t.Cleanup(func() { lookupCoverHost = prev })
	lookups := 0
	lookupCoverHost = func(_ context.Context, host string) ([]netip.Addr, error) {
		lookups++
		return []netip.Addr{netip.MustParseAddr("127.0.0.1"), netip.MustParseAddr("10.0.0.7")}, nil
	}

	if _, err := guardedCoverDial(t.Context(), "tcp", "rebind.example:443"); err == nil || !strings.Contains(err.Error(), "local address") {
		t.Fatalf("guardedCoverDial() error = %v, want a refusal naming the local address", err)
	}

	c := NewClient(WithDomain("https://mirror.example"))
	c.httpClient.Transport = &http.Transport{}
	if _, err := c.FetchCover(t.Context(), "https://rebind.example/c.jpg"); err == nil {
		t.Fatal("a cover from a host that resolves to a private address was fetched")
	}
	if lookups < 2 {
		t.Fatalf("the host was resolved %d times; the direct path must resolve it itself", lookups)
	}
}

// With a proxy the proxy resolves the name, so the guard must leave the
// connection alone: the proxy is routinely on 127.0.0.1 and must stay reachable.
func TestCoverFetchesThroughAProxyAreNotBlockedByTheLocalAddressGuard(t *testing.T) {
	var connects atomic.Int32
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodConnect {
			connects.Add(1)
		}
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer proxy.Close()
	proxyURL, _ := url.Parse(proxy.URL)

	c := NewClient(WithDomain("https://mirror.example"))
	c.httpClient.Transport = &http.Transport{Proxy: http.ProxyURL(proxyURL)}
	_, _ = c.FetchCover(t.Context(), "https://covers.example/c.jpg")
	if connects.Load() != 1 {
		t.Fatalf("the proxy saw %d CONNECT requests, want 1", connects.Load())
	}
}
