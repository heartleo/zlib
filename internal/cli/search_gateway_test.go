package cli

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/heartleo/zlib/internal/zlib"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"
)

// A failed query in a batch must not cause the other searches to run again.
func TestMCPConcurrentSearchGatewayFailure(t *testing.T) {
	var successful, failed atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("message") == "failed-query" {
			failed.Add(1)
			http.Error(w, "gateway fixture", http.StatusBadGateway)
			return
		}
		successful.Add(1)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"success":1,"books":[],"pagination":{"current":1,"total_pages":1}}`)
	}))
	defer server.Close()
	useMCPFixtureClient(t, server.URL)
	session := connectMCPTestSession(t, mcpServerOptions{}, nil)
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			query := fmt.Sprintf("fixture%d", i)
			if i == 0 {
				query = "failed-query"
			}
			result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: "search_books", Arguments: map[string]any{"query": query}})
			if err != nil {
				t.Error(err)
				return
			}
			if i != 0 {
				if result.IsError || result.StructuredContent == nil {
					t.Error("empty search was not a successful result")
				}
				return
			}
			if !result.IsError || len(result.Content) == 0 {
				t.Error("failed search must be a tool error")
				return
			}
			msg, ok := result.Content[0].(*mcp.TextContent)
			if !ok {
				t.Error("missing tool error text")
				return
			}
			assertSearchGatewayHint(t, msg.Text)
		})
	}
	wg.Wait()
	if successful.Load() != 7 || failed.Load() != 3 {
		t.Errorf("requests for successful queries = %d, for failed query = %d", successful.Load(), failed.Load())
	}
}

func assertSearchGatewayHint(t *testing.T, text string) {
	t.Helper()
	for _, want := range []string{"502", "3 attempts", "retry this search later"} {
		if !strings.Contains(strings.ToLower(text), want) {
			t.Errorf("missing %q in %q", want, text)
		}
	}
	for _, private := range []string{"failed-query", "gateway fixture", "/eapi/"} {
		if strings.Contains(text, private) {
			t.Errorf("unexpected diagnostic content %q", text)
		}
	}
}

func TestSearchGatewayHintAcrossInterfaces(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "gateway fixture", http.StatusBadGateway)
	}))
	defer server.Close()
	useMCPFixtureClient(t, server.URL)
	cmd := &cobra.Command{}
	cmd.Flags().Bool("json", true, "")
	cmd.Flags().AddFlagSet(searchCmd.Flags())
	cmd.SetContext(t.Context())
	err := searchCmd.RunE(cmd, []string{"failed-query"})
	var status *zlib.HTTPStatusError
	if !errors.As(err, &status) || status.StatusCode != 502 || exitCode(err) != exitError {
		t.Fatalf("unexpected search error %v", err)
	}
	assertSearchGatewayHint(t, formatCLIError(err))
	m := newSearchSelectModel("fixture", nil, nil, false)
	m.width, m.height = 80, 24
	next, _ := m.Update(listLoadError{err: err, page: 2})
	assertSearchGatewayHint(t, ansi.Strip(next.View().Content))
}

func TestLeavingSearchCancelsGatewayRetries(t *testing.T) {
	var calls atomic.Int32
	started := make(chan struct{})
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			close(started)
			<-release
		}
		http.Error(w, "gateway fixture", http.StatusBadGateway)
	}))
	defer srv.Close()
	useMCPFixtureClient(t, srv.URL)
	client, err := loadClient()
	if err != nil {
		t.Fatal(err)
	}
	m := newSearchSelectModel("fixture", client, nil, false)
	done := make(chan tea.Msg, 1)
	go func() { done <- m.fetchPage(1)() }()
	select {
	case <-started:
	case msg := <-done:
		t.Fatalf("search returned before first request: %v", msg)
	}
	m.Update(key("esc"))
	close(release)
	result, ok := (<-done).(listLoadError)
	if !ok || !errors.Is(result.err, context.Canceled) || calls.Load() != 1 {
		t.Fatalf("leaving search made %d requests, err=%v", calls.Load(), result.err)
	}
}

func TestShellRestartsInterruptedSearchPage(t *testing.T) {
	isolateShellSession(t)
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.FormValue("message") != "fixture" || r.FormValue("page") != "2" || r.FormValue("e") != "1" {
			t.Error("restored search lost its query, page or filters")
		}
		fmt.Fprint(w, `{"success":1,"books":[]}`)
	}))
	defer srv.Close()
	useMCPFixtureClient(t, srv.URL)
	client, err := loadClient()
	if err != nil {
		t.Fatal(err)
	}
	list := newSearchSelectModel("fixture", client, &zlib.SearchOptions{Exact: true}, false)
	list.reducedMotion = true
	m := newShellModel()
	m.open("list", list)
	m, _ = shellStep(m, shellEvent{m.generation, searchResultMsg{page: 1, totalPages: 2}})
	m, pending := shellStep(m, key("right"))
	if pending == nil {
		t.Fatal("expected next-page search")
	}
	m.dispatch("/profile")
	stale := pending().(shellEvent)
	failure, ok := stale.msg.(listLoadError)
	if !ok || !errors.Is(failure.err, context.Canceled) || calls.Load() != 0 {
		t.Fatal("opening another page left the search running")
	}
	m, resume := shellStep(m, shellEvent{m.generation, tea.QuitMsg{}})
	if resume == nil {
		t.Fatal("returning to search did not restart the interrupted page")
	}
	m, _ = shellStep(m, resume())
	m, _ = shellStep(m, stale)
	got := m.page.(searchSelectModel)
	if got.state != searchStateResults || got.page != 2 || got.err != nil || calls.Load() != 1 {
		t.Fatalf("restored search page=%d requests=%d err=%v", got.page, calls.Load(), got.err)
	}
}
