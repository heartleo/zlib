// Package weread imports local books through the WeRead web API and Tencent COS.
package weread

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode"
)

const (
	// maxResponseBytes bounds every JSON body read from WeRead.
	maxResponseBytes = 1 << 20

	errCodeSessionExpired = -2012
	// errCodeAuthFailed means WeRead no longer accepts the credentials; the
	// server words it as an authentication failure.
	errCodeAuthFailed   = -2013
	errCodeVerification = -2041
)

// apiTimeout bounds one API request; a var so tests can shorten it.
var apiTimeout = 30 * time.Second

const webOrigin = "https://weread.qq.com"

// Credentials stores the web session cookies needed across CLI runs.
type Credentials struct {
	VID           string `json:"wr_vid"`
	SessionKey    string `json:"wr_skey"`
	RefreshCookie string `json:"wr_rt,omitempty"`
	LoginCookie   string `json:"wr_ql,omitempty"`
	Name          string `json:"name,omitempty"`
}

func (c Credentials) Valid() bool {
	return c.VID != "" && c.SessionKey != ""
}

// Client talks to WeRead over HTTPS. It is safe for concurrent use.
type Client struct {
	httpClient *http.Client
	apiBase    string

	// cosURL builds the upload URL for an object; tests point it at a
	// local server.
	cosURL func(bucket, key string) string

	mu    sync.Mutex // guards credentials and nickname updates
	creds Credentials
	save  func(Credentials) error
}

// Option configures a Client.
type Option func(*Client)

// WithCredentials starts the client with saved credentials.
func WithCredentials(creds Credentials) Option {
	return func(c *Client) { c.creds = creds }
}

// WithCredentialsSaver persists nickname updates.
func WithCredentialsSaver(save func(Credentials) error) Option {
	return func(c *Client) { c.save = save }
}

// WithTransport sets the transport, for example to choose a proxy, and keeps
// the client's refusal to follow redirects.
func WithTransport(rt http.RoundTripper) Option {
	return func(c *Client) { c.httpClient.Transport = rt }
}

// NewClient returns a client that honors the standard proxy environment
// variables (HTTPS_PROXY, NO_PROXY). ZLIB_PROXY is for Z-Library mirrors and
// does not apply here.
func NewClient(opts ...Option) *Client {
	c := &Client{
		httpClient: &http.Client{
			// Never forward session cookies to a redirect target. No
			// endpoint used here is expected to move.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		apiBase: webOrigin,
		cosURL:  defaultCOSURL,
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// Credentials returns the current credentials, including any nickname update.
func (c *Client) Credentials() Credentials {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.creds
}

// envelope holds the error fields WeRead adds to a failed response. Both
// spellings occur.
type envelope struct {
	ErrCode  *int   `json:"errCode"`
	ErrCode2 *int   `json:"errcode"`
	ErrMsg   string `json:"errMsg"`
	ErrMsg2  string `json:"errmsg"`
}

func (e envelope) code() int {
	switch {
	case e.ErrCode != nil:
		return *e.ErrCode
	case e.ErrCode2 != nil:
		return *e.ErrCode2
	}
	return 0
}

func (e envelope) message() string {
	if e.ErrMsg != "" {
		return cleanText(e.ErrMsg)
	}
	return cleanText(e.ErrMsg2)
}

func (c *Client) call(ctx context.Context, path string, query url.Values, body map[string]any, out any) error {
	creds := c.Credentials()
	if !creds.Valid() {
		return ErrNotLoggedIn
	}
	ctx, cancel := context.WithTimeout(ctx, apiTimeout)
	defer cancel()
	method := http.MethodGet
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return err
		}
		method = http.MethodPost
		reader = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.apiBase+path, reader)
	if err != nil {
		return err
	}
	req.URL.RawQuery = query.Encode()
	req.Header.Set("Referer", webOrigin+"/web/upload")
	if body != nil {
		req.Header.Set("Origin", webOrigin)
		req.Header.Set("Content-Type", "application/json; charset=UTF-8")
	}
	for name, value := range map[string]string{
		"wr_vid":  creds.VID,
		"wr_skey": creds.SessionKey,
		"wr_rt":   creds.RefreshCookie,
		"wr_ql":   creds.LoginCookie,
	} {
		if value == "" {
			continue
		}
		cookie := &http.Cookie{Name: name, Value: value}
		if cookie.Valid() != nil {
			return ErrSessionExpired
		}
		req.AddCookie(cookie)
	}
	status, data, err := c.do(req)
	if err != nil {
		return err
	}
	var env envelope
	_ = json.Unmarshal(data, &env)
	code := env.code()
	if code == errCodeVerification {
		return ErrVerificationRequired
	}
	if status == http.StatusUnauthorized || status == http.StatusForbidden || code == errCodeSessionExpired || code == errCodeAuthFailed {
		return &sessionError{cause: &APIError{Path: path, Status: status, Code: code}}
	}
	if status != http.StatusOK || code < 0 {
		return &APIError{Path: path, Status: status, Code: code, Message: env.message()}
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("WeRead %s returned invalid JSON", path)
	}
	return nil
}

// do runs req and reads at most maxResponseBytes of the reply.
func (c *Client) do(req *http.Request) (int, []byte, error) {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return resp.StatusCode, nil, err
	}
	if len(raw) > maxResponseBytes {
		return resp.StatusCode, nil, fmt.Errorf("WeRead %s: response exceeds %d bytes", req.URL.Path, maxResponseBytes)
	}
	return resp.StatusCode, raw, nil
}

// cleanText drops control and bidi formatting characters from server text
// so it cannot reach a terminal as an escape sequence. strings.Map also
// replaces invalid UTF-8.
func cleanText(s string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' {
			return r
		}
		if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) {
			return -1
		}
		return r
	}, s))
}
