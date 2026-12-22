package cli

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/heartleo/zlib/internal/config"
	"github.com/heartleo/zlib/internal/weread"
)

func TestWebUnconfirmedWeReadDelivery(t *testing.T) {
	send := webDelivery(func(context.Context, string) error {
		return fmt.Errorf("%w: fixture", weread.ErrImportUnconfirmed)
	})
	w := httptest.NewRecorder()
	send.deliver(w, httptest.NewRequest("POST", "/", nil), "fixture.epub")
	if w.Code != 502 || strings.TrimSpace(w.Body.String()) != `{"error":"weread_unconfirmed"}` {
		t.Fatalf("delivery response: %d %s", w.Code, w.Body)
	}
}

func TestWeReadCodeEntryExpires(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := weread.NewClient(weread.WithTransport(roundTripper(func(r *http.Request) (*http.Response, error) {
			w := httptest.NewRecorder()
			switch r.URL.Path {
			case "/api/auth/getLoginUid":
				fmt.Fprint(w, `{"uid":"ticket"}`)
			case "/api/auth/getLoginInfo":
				if r.URL.Query().Get("otp") == "" {
					fmt.Fprint(w, `{"logicCode":"NEED_OTP"}`)
				} else {
					fmt.Fprint(w, `{"logicCode":"OTP_NOT_MATCH"}`)
				}
			default:
				t.Errorf("unexpected path %s", r.URL.Path)
			}
			return w.Result(), nil
		})))
		m := newWeReadLoginModel(c)
		defer m.cancel()
		m.Init()
		step := func(msg tea.Msg) {
			next, _ := m.Update(msg)
			m = next.(wereadLoginModel)
		}
		step(<-m.ch)
		step(<-m.ch)
		if !strings.Contains(m.View().Content, "Enter the verification code") {
			t.Fatal("expected verification prompt")
		}
		time.Sleep(time.Minute)
		step(tea.KeyPressMsg{Code: '7', Text: "7"})
		step(tea.KeyPressMsg{Code: tea.KeyEnter})
		step(<-m.ch)
		if !strings.Contains(m.View().Content, "Incorrect code") || m.otp != "" {
			t.Fatal("expected a fresh prompt after a wrong code")
		}
		step(tea.KeyPressMsg{Code: '8', Text: "8"})
		// Another attempt must not extend the original five-minute lifetime.
		time.Sleep(4*time.Minute + time.Second)
		select {
		case msg := <-m.ch:
			step(msg)
		default:
			t.Fatal("still waiting for input after the ticket expired")
		}
		if m.otp != "" || m.codeRequest != nil || !strings.Contains(m.View().Content, "Press r") {
			t.Fatal("expired ticket still accepts input")
		}
		old := m.ch
		step(tea.KeyPressMsg{Code: 'r', Text: "r"})
		defer m.cancel()
		if m.ch == old || m.retry != "" {
			t.Fatal("r did not restart login")
		}
	})
}

// A timeout keeps polling. A challenge hands control back to the user.
// Only success saves a session. All terminal replies consume the ticket.
func loginResponse(reply string) (int, string) {
	switch reply {
	case "NEED_OTP":
		return 200, `{"needsCode":true}`
	case "OTP_NOT_MATCH":
		return 200, `{"incorrect":true,"needsCode":true}`
	case "QR_EXPIRED":
		return 410, `{"error":"weread_expired"}`
	case "LOGIN_CANCEL":
		return 409, `{"error":"weread_declined"}`
	case "success":
		return 200, "true"
	default:
		return 502, `{"error":"weread_login_failed"}`
	}
}

func TestWebWeReadLoginSequences(t *testing.T) {
	challenges := []string{"NEED_OTP", "OTP_NOT_MATCH", "OTP_NOT_MATCH"}
	for delays := range 3 {
		for n := range len(challenges) + 1 {
			for _, end := range []string{"QR_EXPIRED", "LOGIN_CANCEL", "unknown", "success"} {
				t.Run(fmt.Sprintf("%d/%d/%s", delays, n, end), func(t *testing.T) {
					t.Setenv("ZLIB_DATA_DIR", t.TempDir())
					synctest.Test(t, func(t *testing.T) {
						checkLoginSequence(t, delays, append(challenges[:n:n], end))
					})
				})
			}
		}
	}
}

func checkLoginSequence(t *testing.T, delays int, replies []string) {
	t.Helper()
	var polls int
	c := weread.NewClient(weread.WithTransport(roundTripper(func(r *http.Request) (*http.Response, error) {
		w := httptest.NewRecorder()
		switch r.URL.Path {
		case "/api/auth/getLoginUid":
			fmt.Fprint(w, `{"uid":"ticket"}`)
		case "/api/auth/getLoginInfo":
			if r.URL.Query().Get("uid") != "ticket" || polls >= len(replies)*(delays+1) {
				t.Fatal("unexpected login poll")
			}
			reply := replies[polls/(delays+1)]
			polls++
			if polls%(delays+1) != 0 {
				reply = "LOGIN_TIMEOUT"
			}
			if reply == "success" {
				http.SetCookie(w, &http.Cookie{Name: "wr_skey", Value: "fixture", Path: "/"})
				http.SetCookie(w, &http.Cookie{Name: "wr_vid", Value: "42", Path: "/"})
				fmt.Fprint(w, `{"succeed":true}`)
			} else {
				fmt.Fprintf(w, `{"logicCode":%q}`, reply)
			}
		case "/web/user":
			fmt.Fprint(w, `{"name":"Reader"}`)
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		return w.Result(), nil
	})))
	qr, err := c.RequestQRCode(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	a := &webApp{qr: &webQR{c, qr}}
	for i, reply := range replies {
		body := "{}"
		if i > 0 {
			body = `{"otp":"123456"}`
		}
		r := httptest.NewRequest("POST", "/weread/confirm", strings.NewReader(body))
		r.SetPathValue("action", "confirm")
		w := httptest.NewRecorder()
		a.weRead(w, r)
		status, want := loginResponse(reply)
		if got := strings.TrimSpace(w.Body.String()); got != want || w.Code != status {
			t.Fatalf("%s: got %d %s, want %d %s", reply, w.Code, got, status, want)
		}
		creds, _ := config.LoadWeRead()
		if polls != (i+1)*(delays+1) || (a.qr != nil) != (i+1 < len(replies)) || creds.Valid() != (reply == "success") {
			t.Fatalf("unexpected state after %s: polls=%d pending=%v saved=%v", reply, polls, a.qr != nil, creds.Valid())
		}
	}
}
