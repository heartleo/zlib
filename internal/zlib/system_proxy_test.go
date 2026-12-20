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
