package cli

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/heartleo/zlib/internal/config"
	"github.com/heartleo/zlib/internal/server"
	"github.com/heartleo/zlib/internal/service"
	"github.com/heartleo/zlib/internal/zlib"
)

const defaultPalette = "teal"

func validTheme(value string) bool {
	return slices.Contains([]string{"light", "dark", "system"}, value)
}

func validPalette(value string) bool {
	return slices.Contains([]string{defaultPalette, "indigo", "amber", "rose"}, value)
}

type webOptions struct {
	Domain, Folder, Layout, Language, Format, Order string
	Theme, Palette, Locale, View                    string
	FromYear, ToYear, PageSize                      int
	Retries                                         int
	Exact, OPDS                                     bool
	User, Origin                                    string
	Kindle                                          zlib.KindleConfig
}

type webPreferences struct {
	webOptions
	Reader                   server.Password
	Proxy, WeReadProxy, SMTP string
	ProxyDisabled            bool `json:",omitempty"`
}

func (a *webApp) load() error {
	p := webPreferences{webOptions: webOptions{User: "zlib", Theme: "system", View: "grid", Locale: "auto", Retries: zlib.DefaultDownloadRetries, PageSize: 24}}
	p.Domain, _ = zlib.ParseAllowedDomain(os.Getenv(zlib.EnvDomain))
	p.Format = os.Getenv(searchExtensionsEnv)
	p.Layout = os.Getenv(nameLayoutEnv)
	if n, e := strconv.Atoi(os.Getenv(zlib.EnvRetries)); e == nil && n >= 0 {
		p.Retries = n
	}
	k, err := config.LoadKindleConfig()
	if err != nil {
		k = zlib.KindleConfig{}
	}
	a.kindleEnv = loadWebKindleEnv(k)

	a.proxyEnv, err = validateNonPathSetting(zlib.EnvProxy, os.Getenv(zlib.EnvProxy))
	if err != nil {
		return errors.New("invalid " + zlib.EnvProxy + " URL")
	}
	p.WeReadProxy = os.Getenv(wereadProxyEnv)
	// Never merge a saved Web recipient with devices from the CLI file.
	stored := struct {
		*webPreferences
		Kindle *zlib.KindleConfig
	}{webPreferences: &p}
	if err := config.ReadWeb("preferences", &stored); err != nil {
		return err
	}
	if stored.Kindle != nil {
		p.Kindle = *stored.Kindle
	} else if a.kindleEnv == nil {
		p.Kindle = k
	}
	// Earlier builds copied the environment password into saved preferences.
	// Drop that copy on the next write, keeping independent manual settings.
	if a.kindleEnv != nil && p.SMTP == a.kindleEnv.password {
		p.SMTP = ""
	}
	if !validPalette(p.Palette) {
		p.Palette = defaultPalette
	}
	// Older preferences allowed redundant separators and dot segments. Never
	// clean away a parent traversal or turn an invalid path into the root.
	if p.Folder != "" && !slices.Contains(strings.Split(p.Folder, "/"), "..") {
		clean := path.Clean(p.Folder)
		if _, err := service.ValidateServerPath(clean); clean == "." || err == nil {
			p.Folder = clean
		}
	}
	a.prefs = p
	return nil
}

func (a *webApp) snapshot() webPreferences {
	p, _ := a.snapshotWithProxySource()
	return p
}

func (a *webApp) snapshotWithProxySource() (webPreferences, string) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	p := a.prefs
	if env := a.kindleEnv; env != nil {
		p.Kindle, p.SMTP = env.config, env.password
	}
	p.Kindle = p.Kindle.Clone()
	// Keep deployment credentials out of saved preferences. Earlier builds
	// wrote an empty Proxy even when the user never chose a proxy.
	if p.Proxy != "" {
		return p, "custom"
	}
	if !p.ProxyDisabled && a.proxyEnv != "" {
		p.Proxy = a.proxyEnv
		return p, "environment"
	}
	return p, "system"
}

func (a *webApp) settings(w http.ResponseWriter, r *http.Request) {
	p, proxySource := a.snapshotWithProxySource()
	s, _ := config.LoadSession()
	wr, _ := config.LoadWeRead()
	var kindleEnv map[string]any
	if a.kindleEnv != nil {
		kindleEnv = map[string]any{"ready": p.kindleReady(), "security": p.Kindle.Security()}
	}
	server.JSON(w, map[string]any{
		"kindleEnv": kindleEnv,
		"proxyEnv":  a.proxyEnv != "", "proxySource": proxySource,
		"options": p.webOptions, "version": zlib.Version,
		"signedIn": len(s.Cookies) > 0, "weRead": wr.Valid(),
		"domain": firstNonEmpty(p.Domain, s.Domain), "domains": zlib.KnownDomains(), "root": a.root,
		"deliveryFormats":  deliveryFormats,
		"maxKindleDevices": zlib.MaxKindleDevices,
		"configured": map[string]bool{
			"Proxy": p.Proxy != "", "WeReadProxy": p.WeReadProxy != "",
			"SMTP": p.SMTP != "", "Reader": p.Reader.Hash != "",
		},
	})
}

func (o webOptions) searchDefaults() (*zlib.SearchOptions, error) {
	return searchOptions(searchFilterValues{
		Languages: strings.Split(o.Language, ","), Extensions: strings.Split(o.Format, ","),
		FromYear: o.FromYear, ToYear: o.ToYear, Exact: o.Exact, Order: o.Order,
	})
}

func (p *webPreferences) validate() bool {
	for k, ptr := range map[string]*string{zlib.EnvDomain: &p.Domain, zlib.EnvProxy: &p.Proxy, wereadProxyEnv: &p.WeReadProxy, nameLayoutEnv: &p.Layout, searchExtensionsEnv: &p.Format} {
		v, err := validateNonPathSetting(k, *ptr)
		if err != nil {
			return false
		}
		*ptr = v
	}
	if !validTheme(p.Theme) || !slices.Contains([]string{"auto", "en", "zh"}, p.Locale) || !slices.Contains([]string{"grid", "list"}, p.View) {
		return false
	}
	if p.Palette == "" {
		p.Palette = defaultPalette
	}
	if !validPalette(p.Palette) {
		return false
	}
	if p.Retries < 0 || p.Retries > 10 || len(p.Language) > 256 {
		return false
	}
	if p.PageSize == 0 {
		p.PageSize = 24
	}
	if !slices.Contains([]int{18, 24, 36, 50}, p.PageSize) {
		return false
	}
	if _, err := p.searchDefaults(); err != nil {
		return false
	}
	if p.Folder != "" && p.Folder != "." {
		if _, err := service.ValidateServerPath(p.Folder); err != nil {
			return false
		}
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
	if !p.Kindle.IsZero() && p.Kindle.Validate() != nil {
		return false
	}
	return true
}

func (a *webApp) save(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Options                          webOptions
		Proxy, WeReadProxy, SMTP, Reader *string
		UseProxyEnv                      bool
	}
	if !server.Read(w, r, &in) {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	p := a.prefs
	if env := a.kindleEnv; env != nil {
		if in.SMTP != nil || (!in.Options.Kindle.Equal(env.config) && !in.Options.Kindle.IsZero()) {
			server.Fail(w, 400, "kindle_managed")
			return
		}
		// The settings form also submits the read-only values on other tabs.
		in.Options.Kindle = p.Kindle
	}
	if in.SMTP == nil && p.SMTP != "" && (p.Kindle.SMTPHost != in.Options.Kindle.SMTPHost || p.Kindle.From != in.Options.Kindle.From) {
		server.Fail(w, 400, "smtp_password")
		return
	}
	p.webOptions = in.Options
	if in.UseProxyEnv {
		if in.Proxy != nil || a.proxyEnv == "" {
			server.Fail(w, 400, "invalid_settings")
			return
		}
		p.Proxy, p.ProxyDisabled = "", false
	} else if in.Proxy != nil {
		p.Proxy = *in.Proxy
		p.ProxyDisabled = strings.TrimSpace(p.Proxy) == "" && a.proxyEnv != ""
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
	a.savePreferencesLocked(w, p)
}

func (a *webApp) patchTheme(w http.ResponseWriter, r *http.Request) {
	var in struct{ Theme string }
	if !server.Read(w, r, &in) {
		return
	}
	if !validTheme(in.Theme) {
		server.Fail(w, 400, "invalid_settings")
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	p := a.prefs
	p.Theme = in.Theme
	a.savePreferencesLocked(w, p)
}

func (a *webApp) savePreferencesLocked(w http.ResponseWriter, p webPreferences) {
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
	} else {
		opts = append(opts, zlib.WithSystemProxy())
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

func (p webPreferences) probeOptions() zlib.DomainProbeOptions {
	return zlib.DomainProbeOptions{ProxyURL: p.Proxy, SystemProxy: p.Proxy == "", Path: "/eapi/info/domains"}
}

func probes(ctx context.Context, p webPreferences, domains []string) []zlib.DomainCheck {
	return zlib.ProbeDomainsWithOptions(ctx, domains, p.probeOptions())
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
	case errors.Is(err, service.ErrUnsupportedFormat):
		server.Fail(w, 400, "unsupported_format")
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
		err = store.saveNonPath(key, in.Value)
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
