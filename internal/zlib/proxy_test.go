package zlib

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

// A proxy URL that does not parse used to be skipped, so the request went out
// directly and the user's address was exposed to the very host they meant to
// hide it from. The request must fail instead, without echoing the setting
// (it may carry credentials).
func TestUnparsableProxyFailsClosedInsteadOfGoingDirect(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
	}))
	defer srv.Close()

	for name, build := range map[string]func(t *testing.T) *Client{
		"environment": func(t *testing.T) *Client {
			t.Setenv(EnvProxy, "http://user:FAKE-KEY@[::1")
			return NewClient()
		},
		"option": func(t *testing.T) *Client {
			t.Setenv(EnvProxy, "")
			return NewClient(WithProxy("127.0.0.1:7890"))
		},
	} {
		t.Run(name, func(t *testing.T) {
			c := build(t)
			resp, err := c.httpClient.Get(srv.URL)
			if err == nil {
				resp.Body.Close()
				t.Fatal("a request with an unusable proxy setting was sent")
			}
			if strings.Contains(err.Error(), "FAKE-KEY") {
				t.Fatalf("the error repeats the proxy credentials: %v", err)
			}
			if hits.Load() != 0 {
				t.Fatal("the server was reached without the proxy")
			}
		})
	}
}
