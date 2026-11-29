package zlib

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// FetchCover fetches an untrusted image without account cookies or EAPI headers.
// It shares only the configured transport (including the user's proxy).
func (c *Client) FetchCover(ctx context.Context, raw string) (image.Image, error) {
	base, err := url.Parse(c.domain)
	if err != nil {
		return nil, fmt.Errorf("invalid cover origin")
	}
	u, err := base.Parse(raw)
	if err != nil || raw == "" {
		return nil, fmt.Errorf("invalid cover URL")
	}
	validate := func(u *url.URL) error {
		if u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Port() != "" || isLocalHost(u.Hostname()) {
			return fmt.Errorf("invalid cover URL")
		}
		return nil
	}
	if err := validate(u); err != nil {
		return nil, err
	}
	if img := c.readCoverCache(u.String()); img != nil {
		return img, nil
	}
	client := &http.Client{Transport: c.coverTransport(), Timeout: 6 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fmt.Errorf("too many cover redirects")
			}
			return validate(req.URL)
		},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("invalid cover request")
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("cover unavailable")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("cover unavailable")
	}
	const maxBytes = 2 << 20
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil || len(data) > maxBytes {
		return nil, fmt.Errorf("cover exceeds size limit")
	}
	img, err := decodeCover(data)
	if err != nil {
		return nil, err
	}
	c.writeCoverCache(u.String(), data)
	return img, nil
}

// isLocalHost reports a host that names the user's own machine or network: an
// IP literal in a loopback, private, link-local or unspecified range (cloud
// metadata services live at 169.254.169.254), or a name that is local by
// convention. A cover URL comes from a mirror's reply, so without this a
// hostile mirror could make the client send requests to local services.
//
// It checks what the URL says. What a name resolves to is checked where the
// connection is made, by guardedCoverDial.
func isLocalHost(host string) bool {
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	if addr, err := netip.ParseAddr(host); err == nil {
		return isLocalAddr(addr)
	}
	switch host {
	case "localhost":
		return true
	}
	for _, suffix := range []string{".localhost", ".local", ".internal", ".lan", ".home.arpa"} {
		if strings.HasSuffix(host, suffix) {
			return true
		}
	}
	return false
}

func isLocalAddr(addr netip.Addr) bool {
	addr = addr.Unmap()
	return addr.IsLoopback() || addr.IsPrivate() || addr.IsLinkLocalUnicast() || addr.IsLinkLocalMulticast() ||
		addr.IsMulticast() || addr.IsUnspecified()
}

// lookupCoverHost resolves a cover host. A variable so a test can say what a
// hostile name resolves to.
var lookupCoverHost = func(ctx context.Context, host string) ([]netip.Addr, error) {
	return net.DefaultResolver.LookupNetIP(ctx, "ip", host)
}

// guardedCoverDial connects to a cover host directly. It resolves the name,
// refuses addresses on the user's own machine or network, and dials the very
// address it checked, so the answer cannot change between the check and the
// connection (DNS rebinding).
func guardedCoverDial(ctx context.Context, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	addrs, err := lookupCoverHost(ctx, host)
	if err != nil {
		return nil, err
	}
	var dialer net.Dialer
	var lastErr error
	for _, a := range addrs {
		if isLocalAddr(a) {
			continue
		}
		conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(a.String(), port))
		if err == nil {
			return conn, nil
		}
		lastErr = err
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("cover host resolves to a local address")
	}
	return nil, lastErr
}

// coverTransport is the client's transport with a guard on direct connections.
// A request that goes through a proxy is left to it: the proxy resolves the
// name, and it is routinely on 127.0.0.1, so guarding that dial would break it.
// Any other transport, such as a test's, is used as it is.
func (c *Client) coverTransport() http.RoundTripper {
	c.coverRTOnce.Do(func() {
		c.coverRT = c.httpClient.Transport
		base, ok := c.httpClient.Transport.(*http.Transport)
		if c.httpClient.Transport == nil {
			base, ok = http.DefaultTransport.(*http.Transport)
		}
		if !ok || base == nil {
			return
		}
		direct := base.Clone()
		direct.Proxy = nil
		direct.DialContext = guardedCoverDial
		c.coverRT = coverRoundTripper{base: base, direct: direct}
	})
	return c.coverRT
}

type coverRoundTripper struct{ base, direct *http.Transport }

func (t coverRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	if t.base.Proxy != nil {
		if proxy, err := t.base.Proxy(req); err == nil && proxy != nil {
			return t.base.RoundTrip(req)
		}
	}
	return t.direct.RoundTrip(req)
}

// decodeCover applies the dimension limits before decoding untrusted bytes.
func decodeCover(data []byte) (image.Image, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 4096 || cfg.Height > 4096 || int64(cfg.Width)*int64(cfg.Height) > 4_000_000 {
		return nil, fmt.Errorf("unsupported cover dimensions")
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	return img, err
}

const (
	coverCacheMaxFiles = 300
	coverCacheMaxBytes = 96 << 20
)

// SetCoverCacheDir enables the on-disk cover cache. Entries are keyed by the
// SHA-256 of the cover URL and re-validated on every read.
func (c *Client) SetCoverCacheDir(dir string) { c.coverCacheDir = dir }

func (c *Client) coverCachePath(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return filepath.Join(c.coverCacheDir, hex.EncodeToString(sum[:])+".img")
}

func (c *Client) readCoverCache(raw string) image.Image {
	if c.coverCacheDir == "" {
		return nil
	}
	path := c.coverCachePath(raw)
	data, err := os.ReadFile(path)
	if err != nil || len(data) > 2<<20 {
		return nil
	}
	img, err := decodeCover(data)
	if err != nil {
		_ = os.Remove(path) // corrupt entry
		return nil
	}
	now := time.Now()
	_ = os.Chtimes(path, now, now) // keep recently used entries
	return img
}

func (c *Client) writeCoverCache(raw string, data []byte) {
	if c.coverCacheDir == "" || os.MkdirAll(c.coverCacheDir, 0o700) != nil {
		return
	}
	tmp, err := os.CreateTemp(c.coverCacheDir, ".cover-*.part")
	if err != nil {
		return
	}
	_, werr := tmp.Write(data)
	cerr := tmp.Close()
	if werr != nil || cerr != nil || os.Rename(tmp.Name(), c.coverCachePath(raw)) != nil {
		_ = os.Remove(tmp.Name())
		return
	}
	pruneCoverCache(c.coverCacheDir)
}

// pruneCoverCache removes the least recently used entries past the caps.
func pruneCoverCache(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	type file struct {
		path string
		size int64
		mod  time.Time
	}
	var files []file
	var total int64
	for _, e := range entries {
		info, err := e.Info()
		if err != nil || !info.Mode().IsRegular() || !strings.HasSuffix(e.Name(), ".img") {
			continue
		}
		files = append(files, file{filepath.Join(dir, e.Name()), info.Size(), info.ModTime()})
		total += info.Size()
	}
	if len(files) <= coverCacheMaxFiles && total <= coverCacheMaxBytes {
		return
	}
	sort.Slice(files, func(i, j int) bool { return files[i].mod.Before(files[j].mod) })
	remaining := len(files)
	for _, f := range files {
		if remaining <= coverCacheMaxFiles && total <= coverCacheMaxBytes {
			break
		}
		if os.Remove(f.path) == nil {
			total -= f.size
			remaining--
		}
	}
}
