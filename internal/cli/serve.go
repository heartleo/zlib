package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/heartleo/zlib/internal/server"
	"github.com/heartleo/zlib/internal/service"
	"github.com/heartleo/zlib/internal/zlib"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(newServeCommand())
}

func newServeCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "serve", Short: "Serve the web app, API and OPDS catalog", Args: cobra.NoArgs, RunE: runServe}
	cmd.Flags().String("addr", "", "Listen on `host:port` instead of using --port or ZLIB_SERVE_PORT")
	cmd.Flags().String("port", "18766", "HTTP `port` on 127.0.0.1 (0 picks a free port, overrides ZLIB_SERVE_PORT)")
	return cmd
}

func serveAddr(cmd *cobra.Command) (string, error) {
	flags := cmd.Flags()
	if flags.Changed("addr") {
		if flags.Changed("port") {
			return "", &usageError{errors.New("use either --addr or --port")}
		}
		addr, _ := flags.GetString("addr")
		if addr == "" {
			return "", &usageError{errors.New("--addr requires host:port")}
		}
		return addr, nil
	}
	port, _ := flags.GetString("port")
	source := "--port"
	if env := strings.TrimSpace(os.Getenv("ZLIB_SERVE_PORT")); !flags.Changed("port") && env != "" {
		port, source = env, "ZLIB_SERVE_PORT"
	}
	n, err := strconv.ParseUint(port, 10, 16)
	if err != nil {
		return "", &usageError{fmt.Errorf("%s must be an integer from 0 to 65535", source)}
	}
	return net.JoinHostPort("127.0.0.1", strconv.FormatUint(n, 10)), nil
}

func runServe(cmd *cobra.Command, _ []string) error {
	addr, err := serveAddr(cmd)
	if err != nil {
		return err
	}
	if !server.HasUI() {
		return errors.New("web assets missing: run make build or install a release binary")
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		if errors.Is(err, syscall.EADDRINUSE) {
			return fmt.Errorf("%w. Try zlib serve --port 0 to pick a free local port", err)
		}
		return err
	}
	defer ln.Close()
	root := os.Getenv("ZLIB_DOWNLOAD_DIR")
	if root == "" {
		root = "downloads"
	}
	root, err = filepath.Abs(root)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(root, 0700); err != nil {
		return err
	}
	h, err := newWeb(root, cmd.ErrOrStderr())
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	srv := &http.Server{Handler: h, ReadHeaderTimeout: 8 * time.Second, ReadTimeout: 30 * time.Second, IdleTimeout: 90 * time.Second, MaxHeaderBytes: 32 << 10}
	fmt.Fprintf(cmd.ErrOrStderr(), "Web UI: http://%s/\n", ln.Addr())
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ln) }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdown); err != nil {
		_ = srv.Close()
		return err
	}
	if err := <-done; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

type webApp struct {
	client       func() (*zlib.Client, string, error)
	mu           sync.RWMutex
	prefs        webPreferences
	proxyEnv     string
	kindleEnv    *webKindleEnv
	root         string
	favorites    service.Favorites
	coverMu      sync.Mutex
	covers       map[string]string
	bookCovers   map[string]string
	coverSemOnce sync.Once
	coverSem     chan struct{}
	libraryMu    sync.Mutex
	qrMu         sync.Mutex
	qr           *webQR
}

func newWeb(root string, out io.Writer) (http.Handler, error) {
	a := &webApp{root: root}
	a.client = a.sessionClient
	if err := a.load(); err != nil {
		return nil, err
	}
	if err := a.favorites.Load(); err != nil {
		return nil, err
	}
	m := http.NewServeMux()
	m.HandleFunc("GET /settings", a.settings)
	m.HandleFunc("PUT /settings", a.save)
	m.HandleFunc("PATCH /settings/theme", a.patchTheme)
	m.HandleFunc("GET /metadata", a.metadataSettings)
	m.HandleFunc("PUT /metadata", a.metadataSettings)
	m.HandleFunc("POST /login", a.login)
	m.HandleFunc("POST /logout", a.logout)
	m.HandleFunc("GET /doctor", a.doctor)
	m.HandleFunc("GET /profile", a.profile)
	m.HandleFunc("GET /books/{feed}", a.books)
	m.HandleFunc("GET /book/{ref}", a.book)
	m.HandleFunc("GET /book/{ref}/cover", a.bookCover)
	m.HandleFunc("GET /cover/{id}", a.cover)
	m.HandleFunc("GET /favorites/ids", a.favoriteIDs)
	m.HandleFunc("POST /favorite/{ref}", a.favorite)
	m.HandleFunc("DELETE /history/{ref}", a.deleteHistory)
	m.HandleFunc("POST /download/{ref}", a.download)
	m.HandleFunc("GET /files", a.files)
	m.HandleFunc("GET /files/download", a.downloadFile)
	m.HandleFunc("POST /files/deliver", a.deliverFile)
	m.HandleFunc("DELETE /files", a.deleteFile)
	m.HandleFunc("POST /weread/{action}", a.weRead)
	return server.New(out, m, a.catalog)
}

func (a *webApp) catalog() server.Catalog {
	p := a.snapshot()
	if !p.OPDS {
		return server.Catalog{}
	}
	cfg := opdsConfig{
		prefix:         "/opds",
		baseURL:        p.Origin,
		savedBooks:     a.favorites.Merge,
		searchDefaults: p.searchDefaults,
		pageSize:       p.PageSize,
		clientFactory: func() (*zlib.Client, error) {
			c, _, err := a.client()
			return c, err
		},
	}
	return server.Catalog{User: p.User, Password: p.Reader, Handler: newOPDSHandler(cfg, slog.New(slog.DiscardHandler), nil)}
}
