package weread

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"time"
)

const qrLifetime = 5 * time.Minute

// QRCode keeps the poll session with its ticket, separate from any saved login.
type QRCode struct {
	URL     string
	uid     string
	jar     http.CookieJar
	expires time.Time
}

// ExpiresAt is the deadline for both scanning and verification code entry.
func (qr QRCode) ExpiresAt() time.Time { return qr.expires }

func (c *Client) Ping(ctx context.Context) error {
	_, err := c.RequestQRCode(ctx)
	return err
}

func (c *Client) loginGet(ctx context.Context, jar http.CookieJar, path string, query url.Values, out any) error {
	hc := *c.httpClient
	hc.Jar = jar
	login := &Client{httpClient: &hc}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.apiBase+path, nil)
	if err != nil {
		return err
	}
	req.URL.RawQuery = query.Encode()
	req.Header.Set("Referer", webOrigin+"/")
	status, data, err := login.do(req)
	if err != nil {
		// A transport error can contain the ticket or verification code.
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errors.New("could not reach WeRead web login")
	}
	if status != http.StatusOK || json.Unmarshal(data, out) != nil {
		return fmt.Errorf("invalid WeRead login response (HTTP %d)", status)
	}
	return nil
}

func (c *Client) RequestQRCode(ctx context.Context) (QRCode, error) {
	ctx, stop := context.WithTimeout(ctx, apiTimeout)
	defer stop()
	jar, _ := cookiejar.New(nil)
	var ticket struct{ UID string }
	if err := c.loginGet(ctx, jar, "/api/auth/getLoginUid", nil, &ticket); err != nil {
		return QRCode{}, err
	}
	if ticket.UID == "" {
		return QRCode{}, errors.New("WeRead returned no login ticket")
	}
	return QRCode{
		URL:     webOrigin + "/web/confirm?uid=" + url.QueryEscape(ticket.UID),
		uid:     ticket.UID,
		jar:     jar,
		expires: time.Now().Add(qrLifetime),
	}, nil
}

// WaitForConfirmation returns ErrOTPRequired when the same ticket needs a
// verification code. Login cookies never enter the HTTP client used for COS.
func (c *Client) WaitForConfirmation(ctx context.Context, qr QRCode, otp string) error {
	if qr.uid == "" || qr.jar == nil || !time.Now().Before(qr.expires) {
		return ErrQRExpired
	}
	ctx, cancel := context.WithDeadlineCause(ctx, qr.expires, ErrQRExpired)
	defer cancel()
	query := url.Values{"uid": {qr.uid}, "otp": {otp}}
	for {
		var reply struct {
			Succeed   bool
			LogicCode string
		}
		poll, stop := context.WithTimeout(ctx, 65*time.Second)
		err := c.loginGet(poll, qr.jar, "/api/auth/getLoginInfo", query, &reply)
		stop()
		if cause := context.Cause(ctx); cause != nil {
			return cause
		}
		// Only the individual poll timed out. The ticket is still valid.
		if errors.Is(err, context.DeadlineExceeded) {
			continue
		}
		if err != nil {
			return err
		}
		if reply.Succeed {
			u, _ := url.Parse(c.apiBase + "/web/cos/getcredential")
			var creds Credentials
			for _, cookie := range qr.jar.Cookies(u) {
				switch cookie.Name {
				case "wr_vid":
					creds.VID = cookie.Value
				case "wr_skey":
					creds.SessionKey = cookie.Value
				case "wr_rt":
					creds.RefreshCookie = cookie.Value
				case "wr_ql":
					creds.LoginCookie = cookie.Value
				}
			}
			if !creds.Valid() {
				return errors.New("WeRead did not issue a complete session")
			}
			c.mu.Lock()
			c.creds = creds
			c.mu.Unlock()
			return nil
		}
		switch reply.LogicCode {
		case "NEED_OTP":
			return ErrOTPRequired
		case "OTP_NOT_MATCH":
			return ErrOTPMismatch
		case "OTP_EXPIRED", "QR_EXPIRED":
			return ErrQRExpired
		case "LOGIN_CANCEL", "LOGIN_DECLINED":
			return ErrQRDeclined
		case "LOGIN_TIMEOUT":
			select {
			case <-ctx.Done():
				return context.Cause(ctx)
			case <-time.After(time.Second):
			}
		default:
			return errors.New("WeRead did not confirm sign-in")
		}
	}
}
