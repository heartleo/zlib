package weread

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func TestWebLoginAndImport(t *testing.T) {
	var polls, puts, notifications int
	transport := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		w := httptest.NewRecorder()
		if r.Header.Get("accessToken") != "" || r.Header.Get("vid") != "" {
			t.Fatal("mobile credentials sent during web import")
		}
		if r.Method == "PUT" {
			puts++
			data, err := io.ReadAll(r.Body)
			if err != nil || string(data) != "fixture" || r.Header.Get("Cookie") != "" ||
				r.Header.Get("x-cos-security-token") != "fixture" || !strings.HasSuffix(r.URL.Host, cosHostSuffix) {
				t.Fatal("incorrect COS request or web cookie sent to storage")
			}
			return w.Result(), nil
		}
		if r.URL.Scheme != "https" || r.URL.Host != "weread.qq.com" {
			t.Fatal("unexpected origin")
		}
		if strings.HasPrefix(r.URL.Path, "/web/cos/") {
			if cookie, err := r.Cookie("wr_skey"); err != nil || cookie.Value != "fixture" {
				t.Fatal("missing web session")
			}
		}
		switch r.Method + " " + r.URL.Path {
		case "GET /api/auth/getLoginUid":
			writeJSON(w, map[string]string{"uid": "ticket"})
		case "GET /api/auth/getLoginInfo":
			polls++
			if r.URL.Query().Get("uid") != "ticket" {
				t.Fatal("incorrect ticket")
			}
			if polls == 1 {
				writeJSON(w, map[string]string{"logicCode": "NEED_OTP"})
				break
			}
			if r.URL.Query().Get("otp") != "fixture" {
				t.Fatal("missing code")
			}
			http.SetCookie(w, &http.Cookie{Name: "wr_vid", Value: "1001", Path: "/", Secure: true})
			http.SetCookie(w, &http.Cookie{Name: "wr_skey", Value: "fixture", Path: "/", Secure: true})
			writeJSON(w, map[string]bool{"succeed": true})
		case "GET /web/cos/getcredential":
			if r.URL.Query().Get("name") != "Test book" {
				t.Fatal("credential request needs the base name")
			}
			writeJSON(w, map[string]any{"bucket": "fixture-123", "ObjectName": "/books/test",
				"Response": map[string]any{"Credentials": cosCredentials{TmpSecretID: "fixture", TmpSecretKey: "fixture", Token: "fixture"}}})
		case "POST /web/cos/notify":
			notifications++
			var body map[string]string
			if json.NewDecoder(r.Body).Decode(&body) != nil || body["path"] != "/books/test" || body["name"] != "Test book.epub" || r.URL.RawQuery != "" {
				t.Fatal("invalid notification")
			}
			// The processing reply can already carry a book ID.
			writeJSON(w, map[string]any{"status": 2 - notifications, "bookId": "CB_fixture"})
		default:
			t.Fatalf("unexpected request path %q", r.URL.Path)
		}
		return w.Result(), nil
	})
	c := NewClient(WithTransport(transport))
	qr, err := c.RequestQRCode(t.Context())
	if err != nil || qr.URL != "https://weread.qq.com/web/confirm?uid=ticket" {
		t.Fatal("incorrect QR link")
	}
	if err = c.WaitForConfirmation(t.Context(), qr, ""); !errors.Is(err, ErrOTPRequired) {
		t.Fatal("verification code was not requested")
	}
	if err = c.WaitForConfirmation(t.Context(), qr, "fixture"); err != nil {
		t.Fatal(err)
	}
	result, err := c.ImportBook(t.Context(), writeBook(t, "Test book.epub", "fixture"), nil)
	if err != nil || result.BookID != "CB_fixture" || puts != 1 || notifications != 2 {
		t.Fatalf("result=%+v err=%v puts=%d notifications=%d", result, err, puts, notifications)
	}
}

func TestWebLoginRetriesTimedOutPoll(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		polls := 0
		c := NewClient(WithTransport(roundTripFunc(func(r *http.Request) (*http.Response, error) {
			w := httptest.NewRecorder()
			switch r.URL.Path {
			case "/api/auth/getLoginUid":
				writeJSON(w, map[string]string{"uid": "ticket"})
			case "/api/auth/getLoginInfo":
				if r.URL.Query().Get("uid") != "ticket" {
					t.Fatal("lost the original login ticket")
				}
				polls++
				if polls == 1 {
					<-r.Context().Done()
					return nil, r.Context().Err()
				}
				http.SetCookie(w, &http.Cookie{Name: "wr_vid", Value: "42", Path: "/"})
				http.SetCookie(w, &http.Cookie{Name: "wr_skey", Value: "fixture", Path: "/"})
				writeJSON(w, map[string]bool{"succeed": true})
			default:
				t.Fatalf("unexpected path %q", r.URL.Path)
			}
			return w.Result(), nil
		})))
		qr, err := c.RequestQRCode(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if err := c.WaitForConfirmation(t.Context(), qr, ""); err != nil {
			t.Fatal(err)
		}
		if polls != 2 || !c.Credentials().Valid() {
			t.Fatalf("expected a confirmed login on the second poll, got %d polls", polls)
		}
	})
}

func TestWebLoginStopsPolling(t *testing.T) {
	for _, tc := range []struct {
		name string
		want error
	}{
		{"caller deadline", context.DeadlineExceeded},
		{"caller cancellation", context.Canceled},
		{"ticket expiry", ErrQRExpired},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
				defer cancel()
				c := NewClient(WithTransport(roundTripFunc(func(r *http.Request) (*http.Response, error) {
					w := httptest.NewRecorder()
					if r.URL.Path == "/api/auth/getLoginUid" {
						writeJSON(w, map[string]string{"uid": "ticket"})
						return w.Result(), nil
					}
					if tc.want == context.Canceled {
						cancel()
					}
					<-r.Context().Done()
					return nil, r.Context().Err()
				})))
				qr, err := c.RequestQRCode(ctx)
				if err != nil {
					t.Fatal(err)
				}
				if tc.want == ErrQRExpired {
					qr.expires = time.Now().Add(time.Second)
				}
				if err := c.WaitForConfirmation(ctx, qr, ""); !errors.Is(err, tc.want) {
					t.Fatalf("got %v, want %v", err, tc.want)
				}
			})
		})
	}
}

func TestWebLoginErrorHidesTicket(t *testing.T) {
	c := NewClient(WithTransport(roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path == "/api/auth/getLoginUid" {
			w := httptest.NewRecorder()
			writeJSON(w, map[string]string{"uid": "private-fixture"})
			return w.Result(), nil
		}
		return nil, errors.New("connection lost")
	})))
	qr, err := c.RequestQRCode(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	err = c.WaitForConfirmation(t.Context(), qr, "")
	if err == nil || strings.Contains(err.Error(), "private-fixture") {
		t.Fatal("expected a redacted login error")
	}
}

func TestExpiredQRDoesNotSubmitCode(t *testing.T) {
	f := newFake(t)
	f.mux.HandleFunc("GET /api/auth/getLoginUid", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, map[string]string{"uid": "ticket"})
	})
	f.mux.HandleFunc("GET /api/auth/getLoginInfo", func(http.ResponseWriter, *http.Request) {
		t.Error("sent a verification code after the QR ticket expired")
	})
	c := f.client()
	qr, err := c.RequestQRCode(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	qr.expires = time.Now().Add(-time.Second)
	if err := c.WaitForConfirmation(t.Context(), qr, "fixture"); !errors.Is(err, ErrQRExpired) {
		t.Fatalf("got %v, want ErrQRExpired", err)
	}
}
