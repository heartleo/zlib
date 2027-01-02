package zlib

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"

	"golang.org/x/net/proxy"
)

// ErrSMTPProxy means no SMTP session started. Never retry outside the proxy.
var ErrSMTPProxy = errors.New("SMTP proxy connection failed")

func dialSMTP(ctx context.Context, addr, raw string) (net.Conn, error) {
	ctx, cancel := context.WithTimeout(ctx, smtpDialTimeout)
	defer cancel()
	u, err := ParseProxyURL(raw)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid proxy URL", ErrSMTPProxy)
	}
	var dialer net.Dialer
	if u == nil {
		return dialer.DialContext(ctx, "tcp", addr)
	}
	var conn net.Conn
	switch u.Scheme {
	case "socks5", "socks5h":
		// Both schemes delegate hostname resolution to the proxy.
		d, dialErr := proxy.FromURL(u, &dialer)
		cd, ok := d.(proxy.ContextDialer)
		if dialErr != nil || !ok {
			return nil, ErrSMTPProxy
		}
		conn, err = cd.DialContext(ctx, "tcp", addr)
	case "http", "https":
		conn, err = dialSMTPConnect(ctx, u, addr)
	default:
		return nil, ErrSMTPProxy
	}
	if err == nil {
		return conn, nil
	}
	// Proxy errors can quote the URL, credentials or an arbitrary response.
	if ctx.Err() != nil {
		return nil, fmt.Errorf("%w: %w", ErrSMTPProxy, ctx.Err())
	}
	if errors.Is(err, ErrSMTPProxy) {
		return nil, err
	}
	return nil, ErrSMTPProxy
}

func dialSMTPConnect(ctx context.Context, u *url.URL, addr string) (net.Conn, error) {
	port := u.Port()
	if port == "" {
		port = "80"
		if u.Scheme == "https" {
			port = "443"
		}
	}
	var dialer net.Dialer
	raw, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(u.Hostname(), port))
	if err != nil {
		return nil, err
	}
	stop := context.AfterFunc(ctx, func() { raw.Close() })
	defer stop()
	conn := raw
	if u.Scheme == "https" {
		// The outer certificate is for the proxy. SMTP verifies the mail host
		// independently inside the tunnel, including when STARTTLS is used.
		conn = tls.Client(raw, &tls.Config{ServerName: u.Hostname(), RootCAs: smtpRootCAs, MinVersion: tls.VersionTLS12})
	}
	tunnel, err := smtpConnect(conn, u.User, addr)
	if err != nil {
		raw.Close()
	}
	return tunnel, err
}

func smtpConnect(conn net.Conn, user *url.Userinfo, addr string) (net.Conn, error) {
	req := &http.Request{Method: http.MethodConnect, URL: &url.URL{Host: addr}, Header: make(http.Header)}
	if user != nil {
		pwd, _ := user.Password()
		req.Header.Set("Proxy-Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(user.Username()+":"+pwd)))
	}
	if err := req.Write(conn); err != nil {
		return nil, err
	}
	br := bufio.NewReader(io.LimitReader(conn, 64<<10))
	resp, err := http.ReadResponse(br, req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode/100 != 2 {
		return nil, fmt.Errorf("%w: CONNECT returned HTTP %d", ErrSMTPProxy, resp.StatusCode)
	}
	// CONNECT headers and the STARTTLS server's greeting can share a packet.
	// Drain only prefetched bytes before dropping the HTTP header limit.
	if n := br.Buffered(); n > 0 {
		return &smtpTunnel{conn, io.MultiReader(io.LimitReader(br, int64(n)), conn)}, nil
	}
	return conn, nil
}

type smtpTunnel struct {
	net.Conn
	reader io.Reader
}

func (c *smtpTunnel) Read(p []byte) (int, error) { return c.reader.Read(p) }
