package cli

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/heartleo/zlib/internal/config"
	"github.com/heartleo/zlib/internal/server"
	"github.com/heartleo/zlib/internal/zlib"
)

type webOptions struct {
	Domain, Folder, Layout, Language, Format, Order, Theme, Locale, View string
	Retries                                                              int
	Exact, OPDS                                                          bool
	User, Origin                                                         string
	Kindle                                                               zlib.KindleConfig
}

type webPreferences struct {
	webOptions
	Reader                   server.Password
	Proxy, WeReadProxy, SMTP string
}

func (a *webApp) load() error {
	p := webPreferences{webOptions: webOptions{User: "zlib", Theme: "system", View: "grid", Locale: "auto", Retries: zlib.DefaultDownloadRetries}}
	p.Domain, _ = zlib.ParseAllowedDomain(os.Getenv(zlib.EnvDomain))
	p.Format = os.Getenv(searchExtensionsEnv)
	p.Layout = os.Getenv(nameLayoutEnv)
	if n, e := strconv.Atoi(os.Getenv(zlib.EnvRetries)); e == nil && n >= 0 {
		p.Retries = n
	}
	if k, e := config.LoadKindleConfig(); e == nil {
		p.Kindle = k
	}
	p.Proxy = os.Getenv(zlib.EnvProxy)
	p.WeReadProxy = os.Getenv(wereadProxyEnv)
	p.SMTP = os.Getenv(kindleSMTPPasswordEnv)
	if err := config.ReadWeb("preferences", &p); err != nil {
		return err
	}
	a.prefs = p
	return nil
}

func (a *webApp) snapshot() webPreferences { a.mu.RLock(); defer a.mu.RUnlock(); return a.prefs }

func (a *webApp) settings(w http.ResponseWriter, r *http.Request) {
	p := a.snapshot()
	s, _ := config.LoadSession()
	wr, _ := config.LoadWeRead()
	server.JSON(w, map[string]any{
		"options": p.webOptions, "version": zlib.Version,
		"signedIn": len(s.Cookies) > 0, "weRead": wr.Valid(),
		"domain": firstNonEmpty(p.Domain, s.Domain), "domains": zlib.KnownDomains(), "root": a.root,
		"configured": map[string]bool{
			"Proxy": p.Proxy != "", "WeReadProxy": p.WeReadProxy != "",
			"SMTP": p.SMTP != "", "Reader": p.Reader.Hash != "",
		},
	})
}

func (p *webPreferences) validate() bool {
	for k, ptr := range map[string]*string{zlib.EnvDomain: &p.Domain, zlib.EnvProxy: &p.Proxy, wereadProxyEnv: &p.WeReadProxy, nameLayoutEnv: &p.Layout, searchExtensionsEnv: &p.Format} {
		v, err := validateSetting(k, *ptr)
		if err != nil {
			return false
		}
		*ptr = v
	}
	if !slices.Contains([]string{"light", "dark", "system"}, p.Theme) || !slices.Contains([]string{"auto", "en", "zh"}, p.Locale) || !slices.Contains([]string{"grid", "list"}, p.View) {
		return false
	}
	if p.Retries < 0 || p.Retries > 10 || len(p.Language) > 256 {
		return false
	}
	if _, err := searchOptions(searchFilterValues{Order: p.Order}); err != nil {
		return false
	}
	if p.Folder != "" && (!filepath.IsLocal(p.Folder) || strings.ContainsAny(p.Folder, "\\:") || strings.Contains(p.Folder, "..")) {
		return false
	}
	if p.Origin != "" {
		u, err := url.Parse(p.Origin)
		if err != nil || u.Scheme != "https" && u.Scheme != "http" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Path != "" && u.Path != "/" {
			return false
		}
		p.Origin = u.Scheme + "://" + u.Host
	}
	if p.OPDS && (strings.TrimSpace(p.User) == "" || strings.ContainsAny(p.User, ":\r\n") || p.Reader.Hash == "") {
		return false
	}
	if p.Kindle != (zlib.KindleConfig{}) && p.Kindle.Validate() != nil {
		return false
	}
	return true
}

func (a *webApp) save(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Options                          webOptions
		Proxy, WeReadProxy, SMTP, Reader *string
	}
	if !server.Read(w, r, &in) {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	p := a.prefs
	if in.SMTP == nil && p.SMTP != "" && (p.Kindle.SMTPHost != in.Options.Kindle.SMTPHost || p.Kindle.From != in.Options.Kindle.From) {
		server.Fail(w, 400, "smtp_password")
		return
	}
	p.webOptions = in.Options
	if in.Proxy != nil {
		p.Proxy = *in.Proxy
	}
	if in.WeReadProxy != nil {
		p.WeReadProxy = *in.WeReadProxy
	}
	if in.SMTP != nil {
		p.SMTP = *in.SMTP
	}
	if in.Reader != nil {
		if *in.Reader == "" {
			p.Reader = server.Password{}
		} else {
			h, err := server.NewPassword(*in.Reader)
			if err != nil {
				server.Fail(w, 400, "password_length")
				return
			}
			p.Reader = h
		}
	}
	if !p.validate() {
		server.Fail(w, 400, "invalid_settings")
		return
	}
	if config.SaveWeb("preferences", p) != nil {
		server.Fail(w, 500, "save_failed")
		return
	}
	a.prefs = p
	server.JSON(w, true)
}

func (p webPreferences) newClient(domain string) (*zlib.Client, error) {
	domain, err := zlib.ParseAllowedDomain(domain)
	if err != nil {
		return nil, err
	}
	opts := []zlib.ClientOption{zlib.WithDomain(domain), zlib.WithDownloadRetries(p.Retries)}
	if p.Proxy != "" {
		opts = append(opts, zlib.WithProxy(p.Proxy))
	}
	c := zlib.NewClient(opts...)
	if dir, err := config.Dir(); err == nil {
		c.SetCoverCacheDir(filepath.Join(dir, "covers"))
	}
	return c, nil
}

func (a *webApp) sessionClient() (*zlib.Client, string, error) {
	s, err := config.LoadSession()
	if err != nil || len(s.Cookies) == 0 {
		return nil, "", errNotLoggedIn
	}
	p := a.snapshot()
	c, err := p.newClient(firstNonEmpty(p.Domain, s.Domain))
	if err != nil {
		return nil, "", err
	}
	c.SetCookies(s.Cookies)
	return c, s.Cookies["remix_userid"], nil
}

func probes(ctx context.Context, p webPreferences, domains []string) []zlib.DomainCheck {
	return zlib.ProbeDomainsWithOptions(ctx, domains, zlib.DomainProbeOptions{ProxyURL: p.Proxy, Path: "/eapi/info/domains"})
}

func (a *webApp) doctor(w http.ResponseWriter, r *http.Request) {
	checks := probes(r.Context(), a.snapshot(), zlib.KnownDomains())
	for i, v := range checks {
		origin, _ := usableOrigin(v)
		checks[i].Detail = ""
		checks[i].FinalURL = origin
	}
	server.JSON(w, checks)
}

func (a *webApp) login(w http.ResponseWriter, r *http.Request) {
	var v struct{ Email, Password, Domain string }
	if !server.Read(w, r, &v) {
		return
	}
	a.libraryMu.Lock()
	defer a.libraryMu.Unlock()
	p := a.snapshot()
	domains := zlib.KnownDomains()
	if d := v.Domain; d != "" {
		d, err := zlib.ParseAllowedDomain(d)
		if err != nil {
			server.Fail(w, 400, "invalid_settings")
			return
		}
		domains = []string{d}
	}
	for _, check := range probes(r.Context(), p, domains) {
		domain, ok := usableOrigin(check)
		if !ok {
			continue
		}
		c, err := p.newClient(domain)
		if err != nil {
			continue
		}
		defer c.CloseIdleConnections()
		if err = c.LoginEAPIContext(r.Context(), v.Email, v.Password); err != nil {
			server.Fail(w, 422, "library_login")
			return
		}
		// A selection made at login must also be used for later requests.
		// Empty keeps automatic discovery and the resolved session origin.
		selected := ""
		if v.Domain != "" {
			selected = c.Domain()
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		if selected != a.prefs.Domain {
			next := a.prefs
			next.Domain = selected
			if config.SaveWeb("preferences", next) != nil {
				server.Fail(w, 500, "save_failed")
				return
			}
			a.prefs = next
		}
		if err = config.SaveSession(config.Session{Domain: c.Domain(), Cookies: c.Cookies(), Mode: string(c.Mode())}); err != nil {
			server.Fail(w, 500, "save_failed")
			return
		}
		server.JSON(w, true)
		return
	}
	server.Fail(w, 502, "no_domain")
}

func (a *webApp) logout(w http.ResponseWriter, r *http.Request) {
	a.libraryMu.Lock()
	defer a.libraryMu.Unlock()
	if _, err := config.RemoveSession(); err != nil {
		server.Fail(w, 500, "save_failed")
		return
	}
	a.coverMu.Lock()
	clear(a.covers)
	clear(a.bookCovers)
	a.coverMu.Unlock()
	server.JSON(w, true)
}

func webError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errNotLoggedIn), errors.Is(err, zlib.ErrNotLoggedIn), errors.Is(err, zlib.ErrSessionExpired):
		server.Fail(w, 409, "login_required")
	case errors.Is(err, context.Canceled):
		return
	default:
		server.Fail(w, 502, "upstream")
	}
}

func (a *webApp) profile(w http.ResponseWriter, r *http.Request) {
	c, _, err := a.client()
	if err != nil {
		webError(w, err)
		return
	}
	defer c.CloseIdleConnections()
	v, err := c.GetProfileContext(r.Context())
	if err != nil {
		webError(w, err)
		return
	}
	v.PersonalDomains = nil
	server.JSON(w, v)
}

// The metadata tools run in the CLI. Only their four validated settings
// may be edited here, and the two keys are write-only.
func (a *webApp) metadataSettings(w http.ResponseWriter, r *http.Request) {
	keys := map[string]string{"sources": metaSourcesEnv, "results": metaResultsEnv, "google": googleBooksKeyEnv, "weread": wereadAPIKeyEnv}
	store, err := newSettingsStore()
	if err != nil {
		server.Fail(w, 500, "save_failed")
		return
	}
	if r.Method == "PUT" {
		var in struct{ Key, Value string }
		if !server.Read(w, r, &in) {
			return
		}
		key, ok := keys[in.Key]
		if !ok {
			server.Fail(w, 400, "invalid_input")
			return
		}
		a.mu.Lock()
		err = store.save(key, in.Value)
		a.mu.Unlock()
		if err != nil {
			server.Fail(w, 400, "invalid_input")
			return
		}
		server.JSON(w, true)
		return
	}
	values, err := store.values()
	if err != nil {
		server.Fail(w, 500, "save_failed")
		return
	}
	result := map[string]any{}
	for _, item := range values {
		for field, key := range keys {
			if key != item.Key {
				continue
			}
			if isSecretSetting(key) {
				result[field] = item.Source != "Default"
			} else if item.Source != "Default" {
				result[field] = item.Value
			}
		}
	}
	server.JSON(w, result)
}
