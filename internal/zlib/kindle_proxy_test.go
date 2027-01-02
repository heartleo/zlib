package zlib

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestKindleProxyNeverFallsBackToDirect(t *testing.T) {
	p := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", "http://example.invalid/FAKE-KEY")
		http.Error(w, "FAKE-KEY", http.StatusProxyAuthRequired)
	}))
	defer p.Close()
	for _, raw := range []string{"http://user:FAKE-KEY@[::1", "ftp://user:FAKE-KEY@127.0.0.1", p.URL + "/FAKE-KEY", strings.Replace(p.URL, "://", "://user:FAKE-KEY@", 1)} {
		f := startFakeSMTP(t, smtpTestTLS(t), true, false)
		t.Setenv(EnvProxy, raw)
		err := SendToKindle(kindleTestFile(t), kindleTestConfig(f.port, SMTPSecurityTLS), "fixture")
		if !errors.Is(err, ErrSMTPProxy) || !errors.Is(err, ErrSMTPSend) || strings.Contains(err.Error(), "FAKE-KEY") {
			t.Fatalf("expected a safe proxy error, got %v", err)
		}
		select {
		case <-f.accepted:
			t.Fatal("SMTP bypassed proxy")
		default:
		}
	}
}

func TestKindleHTTPProxy(t *testing.T) {
	for _, secure := range []bool{false, true} {
		t.Run(fmt.Sprintf("https=%t", secure), func(t *testing.T) {
			f := startFakeSMTP(t, smtpTestTLS(t), secure, !secure)
			target := net.JoinHostPort("127.0.0.1", strconv.Itoa(f.port))
			used := make(chan bool, 1)
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				auth := "Basic " + base64.StdEncoding.EncodeToString([]byte("user:fixture"))
				if r.Method != "CONNECT" || r.Host != target || r.Header.Get("Proxy-Authorization") != auth || r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" {
					t.Error("unexpected CONNECT destination or credentials")
					w.WriteHeader(403)
					return
				}
				used <- true
				upstream, err := net.DialTimeout("tcp", target, time.Second)
				if err != nil {
					t.Error(err)
					return
				}
				defer upstream.Close()
				conn, _, err := w.(http.Hijacker).Hijack()
				if err != nil {
					t.Error(err)
					return
				}
				defer conn.Close()
				response := "HTTP/1.1 200 Connection established\r\n\r\n"
				if !secure {
					// Both protocols can arrive in one read. A discarded greeting stalls STARTTLS.
					var greeting [len("220 fake ESMTP\r\n")]byte
					if _, err = io.ReadFull(upstream, greeting[:]); err != nil {
						t.Error(err)
						return
					}
					response += string(greeting[:])
				}
				if _, err = io.WriteString(conn, response); err != nil {
					return
				}
				go io.Copy(upstream, conn)
				io.Copy(conn, upstream)
			})
			start, mode := httptest.NewServer, SMTPSecuritySTARTTLS
			if secure {
				start, mode = httptest.NewTLSServer, SMTPSecurityTLS
			}
			p := start(handler)
			defer p.Close()
			t.Setenv(EnvProxy, strings.Replace(p.URL, "://", "://user:fixture@", 1))
			ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
			defer cancel()
			if err := SendToKindleContext(ctx, kindleTestFile(t), kindleTestConfig(f.port, mode), "smtp-fixture"); err != nil {
				t.Fatal(err)
			}
			if len(used) != 1 {
				t.Fatal("missing CONNECT")
			}
			wantAuth := "AUTH PLAIN " + base64.StdEncoding.EncodeToString([]byte("\x00sender@example.com\x00smtp-fixture"))
			if s := <-f.sessions; !s.authOverTLS || s.authCommand != wantAuth || s.data == "" {
				t.Fatal("missing protected SMTP transaction")
			}
		})
	}
}

// A hostname ending in .invalid must reach the proxy intact, without local DNS.
func TestKindleSOCKSProxy(t *testing.T) {
	for _, scheme := range []string{"socks5", "socks5h"} {
		t.Run(scheme, func(t *testing.T) {
			ln, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer ln.Close()
			t.Setenv(EnvProxy, scheme+"://user:fixture@"+ln.Addr().String())
			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancel()
			done := make(chan error, 1)
			go func() {
				c, err := dialSMTP(ctx, "smtp.invalid:587", os.Getenv(EnvProxy))
				if err == nil {
					c.Close()
				}
				done <- err
				ln.Close()
			}()
			c, err := ln.Accept()
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()
			deadline, _ := ctx.Deadline()
			c.SetDeadline(deadline)
			for _, step := range []struct{ request, response string }{
				{"\x05\x02\x00\x02", "\x05\x02"},
				{"\x01\x04user\x07fixture", "\x01\x00"},
				{"\x05\x01\x00\x03\x0csmtp.invalid\x02\x4b", "\x05\x00\x00\x01\x7f\x00\x00\x01\x00\x00"},
			} {
				b := make([]byte, len(step.request))
				if _, err := io.ReadFull(c, b); err != nil || string(b) != step.request {
					t.Fatal("wrong SOCKS5 handshake, credentials or destination")
				}
				if _, err := io.WriteString(c, step.response); err != nil {
					t.Fatal(err)
				}
			}
			if err := <-done; err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestKindleCancelStalledProxy(t *testing.T) {
	for _, scheme := range []string{"http", "https", "socks5"} {
		t.Run(scheme, func(t *testing.T) {
			ln, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer ln.Close()
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			result := make(chan error, 1)
			go func() {
				_, err := dialSMTP(ctx, "smtp.invalid:587", scheme+"://"+ln.Addr().String())
				result <- err
				ln.Close()
			}()
			c, err := ln.Accept()
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()
			c.SetReadDeadline(time.Now().Add(3 * time.Second))
			var b [1]byte
			if _, err := c.Read(b[:]); err != nil {
				t.Fatal(err)
			}
			cancel()
			select {
			case err := <-result:
				if !errors.Is(err, context.Canceled) || !errors.Is(err, ErrSMTPProxy) {
					t.Fatalf("lost proxy cancellation: %v", err)
				}
			case <-time.After(3 * time.Second):
				t.Fatal("proxy blocked cancellation")
			}
		})
	}
}
