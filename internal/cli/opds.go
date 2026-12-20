package cli

import (
	"cmp"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	zlib "github.com/heartleo/zlib/internal/zlib"
	"github.com/spf13/cobra"
)

const (
	// opdsPasswordEnv holds the HTTP Basic password. It is read from the
	// environment only: a flag would show in the process list.
	opdsPasswordEnv = "ZLIB_OPDS_PASSWORD"

	opdsDefaultAddr = "127.0.0.1:8080"
	opdsPageSize    = 25
)

var opdsCmd = &cobra.Command{
	Use:   "opds",
	Short: "Serve your Z-Library account as an OPDS catalog",
	Long: "Run an OPDS 1.2 catalog server so e-reader apps that support OPDS can search, browse and download books.\n\n" +
		"The server uses the saved zlib session, so every download counts against that account's daily quota. It listens on the loopback interface by default. " +
		"Listening on any other address requires HTTP Basic authentication: set " + opdsPasswordEnv + " (the user name is --user).",
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		addr, _ := cmd.Flags().GetString("addr")
		user, _ := cmd.Flags().GetString("user")
		baseURL, _ := cmd.Flags().GetString("base-url")
		cfg, err := newOPDSConfig(addr, user, os.Getenv(opdsPasswordEnv), baseURL)
		if err != nil {
			return &usageError{err}
		}
		ln, err := net.Listen("tcp", cfg.addr)
		if err != nil {
			return err
		}
		ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		if _, err := loadClient(); err != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "warning: %s; the catalog answers 503 until you run `zlib login`.\n", safeText(err.Error()))
		}
		return serveOPDS(ctx, cfg, ln, cmd.ErrOrStderr())
	},
}

func init() {
	opdsCmd.Flags().String("addr", opdsDefaultAddr, "Address to listen on (host:port); a non-loopback address requires "+opdsPasswordEnv)
	opdsCmd.Flags().String("user", "zlib", "HTTP Basic user name")
	opdsCmd.Flags().String("base-url", "", "Public origin to put in catalog links, such as https://books.example.com (for a reverse proxy); a non-loopback origin requires "+opdsPasswordEnv)
	rootCmd.AddCommand(opdsCmd)
}

type opdsConfig struct {
	prefix         string
	clientFactory  func() (*zlib.Client, error)
	searchDefaults func() (*zlib.SearchOptions, error)
	pageSize       int
	savedBooks     func(string, []zlib.Book, int) []zlib.Book
	addr           string
	loopback       bool
	user           string
	password       string
	baseURL        string
	// baseHost is the host of baseURL: the one non-loopback Host a loopback
	// listener accepts, for a reverse proxy that forwards the public name.
	baseHost string
}

func newOPDSConfig(addr, user, password, baseURL string) (opdsConfig, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return opdsConfig{}, fmt.Errorf("invalid --addr %q: %w", addr, err)
	}
	if n, err := strconv.Atoi(port); err != nil || n < 0 || n > 65535 {
		return opdsConfig{}, fmt.Errorf("invalid --addr %q: bad port", addr)
	}
	cfg := opdsConfig{addr: addr, loopback: isLoopbackHost(host), user: user, password: password}
	if cfg.password != "" && cfg.user == "" {
		return opdsConfig{}, errors.New("--user must not be empty when " + opdsPasswordEnv + " is set")
	}
	if !cfg.loopback && cfg.password == "" {
		return opdsConfig{}, fmt.Errorf("listening on %s exposes your Z-Library account to the network; set %s to require a password, or use a loopback address", addr, opdsPasswordEnv)
	}
	if baseURL != "" {
		u, err := url.Parse(baseURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.User != nil {
			return opdsConfig{}, fmt.Errorf("invalid --base-url %q: want an http(s) origin such as https://books.example.com", baseURL)
		}
		cfg.baseURL, cfg.baseHost = u.Scheme+"://"+u.Host, u.Host
		// A public base URL means a reverse proxy forwards outside traffic to
		// this listener, so the account is as exposed as on a non-loopback
		// address and needs the same password.
		if !isLoopbackHost(u.Hostname()) && cfg.password == "" {
			return opdsConfig{}, fmt.Errorf("--base-url %s is not a loopback address, so the catalog is reachable from other machines; set %s to require a password", baseURL, opdsPasswordEnv)
		}
	}
	return cfg, nil
}

// isLoopbackHost reports whether host names only this machine. The empty host
// and the unspecified addresses listen on every interface.
func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	return ip != nil && ip.IsLoopback()
}

func serveOPDS(ctx context.Context, cfg opdsConfig, ln net.Listener, logw io.Writer) error {
	logger := slog.New(slog.NewTextHandler(logw, &slog.HandlerOptions{Level: slog.LevelWarn}))
	transport := zlib.NewClient()
	defer transport.CloseIdleConnections()
	srv := &http.Server{
		Handler: newOPDSHandler(cfg, logger, transport),
		// Downloads stream for as long as the file takes, so there is no write
		// timeout; the header timeout stops idle connections piling up.
		ReadHeaderTimeout: 10 * time.Second,
	}
	fmt.Fprintf(logw, "OPDS catalog: %s/\n", cfg.originFor(ln.Addr().String()))
	if cfg.password != "" {
		fmt.Fprintf(logw, "HTTP Basic user: %s\n", cfg.user)
	}
	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(ln) }()
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		_ = srv.Close()
	}
	if err := <-errc; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func (c opdsConfig) originFor(listen string) string {
	if c.baseURL != "" {
		return c.baseURL
	}
	return "http://" + listen
}

type opdsServer struct {
	cfg       opdsConfig
	logger    *slog.Logger
	transport *zlib.Client
	// macKey is random per server and never leaves memory. Credentials are
	// compared as HMACs under it (see mac), and wantUser and wantPass are the
	// configured ones, computed once.
	macKey             []byte
	wantUser, wantPass []byte
}

func newOPDSHandler(cfg opdsConfig, logger *slog.Logger, transport *zlib.Client) http.Handler {
	s := &opdsServer{cfg: cfg, logger: logger, transport: transport, macKey: make([]byte, 32)}
	rand.Read(s.macKey) // never fails: the runtime aborts if the system source does
	s.wantUser, s.wantPass = s.mac(cfg.user), s.mac(cfg.password)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.root)
	mux.HandleFunc("GET /opensearch.xml", s.openSearch)
	mux.HandleFunc("GET /search", s.search)
	mux.HandleFunc("GET /recommended", s.recommended)
	mux.HandleFunc("GET /popular", s.popular)
	mux.HandleFunc("GET /favorites", s.favorites)
	mux.HandleFunc("GET /history", s.history)
	mux.HandleFunc("GET /download/{id}/{file}", s.download)
	// A GET pattern also answers HEAD, and a HEAD must never start a real
	// download and spend quota, so it gets its own handler.
	mux.HandleFunc("HEAD /download/{id}/{file}", s.downloadHead)
	return s.guard(mux)
}

// guard rejects what must not reach a handler. On a loopback listener a Host
// header that is not loopback is a DNS-rebinding attempt: a web page the user
// opened would otherwise drive the account through their own browser. Basic
// auth, when configured, protects every route.
func (s *opdsServer) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.cfg.loopback && !isLoopbackHost(hostOnly(r.Host)) && (s.cfg.baseHost == "" || !strings.EqualFold(r.Host, s.cfg.baseHost)) {
			http.Error(w, "forbidden host", http.StatusForbidden)
			return
		}
		if s.cfg.password != "" && !s.authorized(r) {
			w.Header().Set("WWW-Authenticate", `Basic realm="zlib", charset="UTF-8"`)
			http.Error(w, "authentication required", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *opdsServer) authorized(r *http.Request) bool {
	user, pass, ok := r.BasicAuth()
	if !ok {
		return false
	}
	okUser := subtle.ConstantTimeCompare(s.mac(user), s.wantUser)
	okPass := subtle.ConstantTimeCompare(s.mac(pass), s.wantPass)
	return okUser&okPass == 1
}

// mac maps a credential to a fixed-length value, so that comparing it in
// constant time does not reveal the length of the configured one. It is a keyed
// MAC held in memory only, not a stored or transmitted password hash.
func (s *opdsServer) mac(v string) []byte {
	h := hmac.New(sha256.New, s.macKey)
	h.Write([]byte(v))
	return h.Sum(nil)
}

func hostOnly(hostport string) string {
	if h, _, err := net.SplitHostPort(hostport); err == nil {
		return h
	}
	return strings.Trim(hostport, "[]")
}

// links builds the absolute-link helper for r. The Host header is checked to be
// a plain host[:port] before it ends up in a link.
func (s *opdsServer) links(r *http.Request) (opdsLinks, bool) {
	if s.cfg.baseURL != "" {
		return opdsLinks{base: s.cfg.baseURL + s.cfg.prefix}, true
	}
	u, err := url.Parse("http://" + r.Host)
	if err != nil || u.Host != r.Host || r.Host == "" || u.Path != "" {
		return opdsLinks{}, false
	}
	return opdsLinks{base: "http://" + r.Host + s.cfg.prefix}, true
}

// client reloads the session on every request, so a `zlib login` in another
// terminal takes effect without a restart, and shares one connection pool.
func (s *opdsServer) client() (*zlib.Client, error) {
	if s.cfg.clientFactory != nil {
		return s.cfg.clientFactory()
	}
	c, err := loadClient()
	if err != nil {
		return nil, err
	}
	zlib.WithTransportFrom(s.transport)(c)
	return c, nil
}

// writeXML marshals v with the declaration and content type the OPDS clients
// expect.
func (s *opdsServer) writeXML(w http.ResponseWriter, contentType string, v any) {
	body, err := xml.MarshalIndent(v, "", "  ")
	if err != nil {
		s.fail(w, http.StatusInternalServerError, err)
		return
	}
	w.Header().Set("Content-Type", contentType+"; charset=utf-8")
	_, _ = io.WriteString(w, xml.Header)
	_, _ = w.Write(body)
}

// fail answers an upstream or internal error. The text goes through the same
// redaction as MCP errors: download errors can carry signed CDN links and
// proxy credentials. A missing or expired session is a 503, never a 401, so a
// reader does not mistake it for a wrong catalog password and prompt again.
func (s *opdsServer) fail(w http.ResponseWriter, status int, err error) {
	msg := formatMCPErrorText(err)
	if errors.Is(err, errNotLoggedIn) || errors.Is(err, zlib.ErrNotLoggedIn) || errors.Is(err, zlib.ErrSessionExpired) {
		status = http.StatusServiceUnavailable
		msg = strings.Replace(msg, "Ask the user to run `zlib login` in their terminal.", "Run `zlib login` on the machine serving this catalog.", 1)
	}
	if status >= 500 {
		s.logger.Warn("opds request failed", "status", status, "error", msg)
	}
	http.Error(w, msg, status)
}

func pageParam(r *http.Request) int {
	n, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil || n < 1 {
		return 1
	}
	return n
}

func (s *opdsServer) root(w http.ResponseWriter, r *http.Request) {
	l, ok := s.links(r)
	if !ok {
		http.Error(w, "bad host", http.StatusBadRequest)
		return
	}
	s.writeXML(w, opdsNavigationType, l.root(time.Now()))
}

func (s *opdsServer) openSearch(w http.ResponseWriter, r *http.Request) {
	l, ok := s.links(r)
	if !ok {
		http.Error(w, "bad host", http.StatusBadRequest)
		return
	}
	s.writeXML(w, opdsSearchType, l.search())
}

func (s *opdsServer) search(w http.ResponseWriter, r *http.Request) {
	l, ok := s.links(r)
	if !ok {
		http.Error(w, "bad host", http.StatusBadRequest)
		return
	}
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if query == "" {
		http.Error(w, "q must not be empty", http.StatusBadRequest)
		return
	}
	defaults := s.cfg.searchDefaults
	if defaults == nil {
		defaults = defaultSearchOptions
	}
	opts, err := defaults()
	if err != nil {
		s.fail(w, http.StatusBadGateway, err)
		return
	}
	c, err := s.client()
	if err != nil {
		s.fail(w, http.StatusBadGateway, err)
		return
	}
	page := pageParam(r)
	result, err := c.SearchContext(r.Context(), query, page, cmp.Or(s.cfg.pageSize, opdsPageSize), opts)
	if err != nil {
		s.fail(w, http.StatusBadGateway, err)
		return
	}
	now := time.Now()
	feed := l.acquisitionFeed("urn:zlib:opds:search:"+url.QueryEscape(query), "Search: "+query, "/search", url.Values{"q": {query}}, page, result.TotalPages, l.bookEntries(result.Books, now), now)
	s.writeXML(w, opdsAcquisitionType, feed)
}

func (s *opdsServer) bookFeed(w http.ResponseWriter, r *http.Request, id, title, path string, load func(context.Context, *zlib.Client) ([]zlib.Book, error)) {
	l, ok := s.links(r)
	if !ok {
		http.Error(w, "bad host", http.StatusBadRequest)
		return
	}
	c, err := s.client()
	if err != nil {
		s.fail(w, http.StatusBadGateway, err)
		return
	}
	books, err := load(r.Context(), c)
	if err != nil {
		s.fail(w, http.StatusBadGateway, err)
		return
	}
	now := time.Now()
	s.writeXML(w, opdsAcquisitionType, l.acquisitionFeed(id, title, path, nil, 1, 1, l.bookEntries(books, now), now))
}

func (s *opdsServer) recommended(w http.ResponseWriter, r *http.Request) {
	s.bookFeed(w, r, "urn:zlib:opds:recommended", "Recommended", "/recommended", func(ctx context.Context, c *zlib.Client) ([]zlib.Book, error) {
		return c.RecommendedBooksContext(ctx)
	})
}

func (s *opdsServer) popular(w http.ResponseWriter, r *http.Request) {
	s.bookFeed(w, r, "urn:zlib:opds:popular", "Most popular", "/popular", func(ctx context.Context, c *zlib.Client) ([]zlib.Book, error) {
		return c.MostPopularBooksContext(ctx)
	})
}

func (s *opdsServer) favorites(w http.ResponseWriter, r *http.Request) {
	l, ok := s.links(r)
	if !ok {
		http.Error(w, "bad host", http.StatusBadRequest)
		return
	}
	c, err := s.client()
	if err != nil {
		s.fail(w, http.StatusBadGateway, err)
		return
	}
	page := pageParam(r)
	result, err := c.SavedBooksContext(r.Context(), page)
	if err != nil {
		s.fail(w, http.StatusBadGateway, err)
		return
	}
	if s.cfg.savedBooks != nil {
		result.Books = s.cfg.savedBooks(c.Cookies()["remix_userid"], result.Books, page)
	}
	now := time.Now()
	s.writeXML(w, opdsAcquisitionType, l.acquisitionFeed("urn:zlib:opds:favorites", "Favorites", "/favorites", nil, page, result.TotalPages, l.bookEntries(result.Books, now), now))
}

func (s *opdsServer) history(w http.ResponseWriter, r *http.Request) {
	l, ok := s.links(r)
	if !ok {
		http.Error(w, "bad host", http.StatusBadRequest)
		return
	}
	c, err := s.client()
	if err != nil {
		s.fail(w, http.StatusBadGateway, err)
		return
	}
	page := pageParam(r)
	result, err := c.DownloadHistoryContext(r.Context(), page)
	if err != nil {
		s.fail(w, http.StatusBadGateway, err)
		return
	}
	now := time.Now()
	s.writeXML(w, opdsAcquisitionType, l.acquisitionFeed("urn:zlib:opds:history", "Download history", "/history", nil, page, result.TotalPages, l.historyEntries(result.Items, now), now))
}

// downloadRef validates the path segments of a download request and returns the
// composite book reference and the extension the link carried.
func downloadRef(r *http.Request) (ref, ext string, ok bool) {
	id := r.PathValue("id")
	hash, ext, _ := strings.Cut(r.PathValue("file"), ".")
	if !validOPDSSegment(id) || !validOPDSSegment(hash) || (ext != "" && !validOPDSSegment(ext)) {
		return "", "", false
	}
	return id + ":" + hash, strings.ToLower(ext), true
}

// downloadHead answers without contacting Z-Library: it only says the link
// exists, so a reader probing it spends no quota.
func (s *opdsServer) downloadHead(w http.ResponseWriter, r *http.Request) {
	_, ext, ok := downloadRef(r)
	if !ok {
		http.Error(w, "invalid book reference", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", mimeForExtension(ext))
}

func (s *opdsServer) download(w http.ResponseWriter, r *http.Request) {
	// Any web page can embed a download link as an image, and the browser
	// would send it with a loopback Host that passes the guard, spending quota
	// the page can never read. Browsers label such requests; reader apps send no
	// Sec-Fetch-Site at all, so an unlabelled request goes through.
	if site := r.Header.Get("Sec-Fetch-Site"); site == "cross-site" || site == "same-site" {
		http.Error(w, "downloads cannot be started from a web page", http.StatusForbidden)
		return
	}
	ref, _, ok := downloadRef(r)
	if !ok {
		http.Error(w, "invalid book reference", http.StatusBadRequest)
		return
	}
	c, err := s.client()
	if err != nil {
		s.fail(w, http.StatusBadGateway, err)
		return
	}
	book, err := c.FetchBookContext(r.Context(), ref)
	if err != nil {
		s.fail(w, http.StatusBadGateway, err)
		return
	}
	if book.DownloadURL == "" {
		s.fail(w, http.StatusNotFound, errors.New("no download link for this book"))
		return
	}
	stream, err := c.OpenDownload(r.Context(), book.DownloadURL)
	if err != nil {
		s.fail(w, http.StatusBadGateway, err)
		return
	}
	defer stream.Body.Close()

	h := w.Header()
	contentType := mimeForExtension(fileExtension(stream.Filename))
	h.Set("Content-Type", contentType)
	if cd := mime.FormatMediaType("attachment", map[string]string{"filename": stream.Filename}); cd != "" {
		h.Set("Content-Disposition", cd)
	}
	if stream.ContentLength >= 0 {
		h.Set("Content-Length", strconv.FormatInt(stream.ContentLength, 10))
	}
	if _, err := io.Copy(w, stream.Body); err != nil {
		// Headers are out; the client sees a truncated body. Nothing more to send.
		s.logger.Warn("opds download interrupted", "error", redactURLs(safeText(err.Error())))
	}
}
