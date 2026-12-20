package zlib

import (
	"net/http"
	"testing"
)

func TestWithSystemProxyOverridesProxyForOneClient(t *testing.T) {
	t.Setenv(EnvProxy, "http://127.0.0.1:7890")
	system := NewClient(WithSystemProxy())
	if system.httpClient.Transport != nil {
		t.Fatal("expected net/http to use the default system transport")
	}
	other := NewClient()
	normal, ok := other.httpClient.Transport.(*http.Transport)
	if !ok || normal.Proxy == nil {
		t.Fatal("another client's environment proxy was disabled")
	}
}

type idleCloseRecorder struct {
	http.RoundTripper
	closed int
}

func (r *idleCloseRecorder) CloseIdleConnections() { r.closed++ }

func TestCloseIdleConnectionsLeavesDefaultPoolOpen(t *testing.T) {
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })
	shared := &idleCloseRecorder{RoundTripper: original}
	http.DefaultTransport = shared

	t.Setenv(EnvProxy, "http://proxy.example:3128")
	c := NewClient(WithSystemProxy())
	c.CloseIdleConnections()
	if shared.closed != 0 {
		t.Fatal("system proxy client closed the process-wide idle pool")
	}
	private := &idleCloseRecorder{RoundTripper: original}
	c.httpClient.Transport = private
	c.CloseIdleConnections()
	if private.closed != 1 {
		t.Fatal("client did not close its own idle pool")
	}
}
