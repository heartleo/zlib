package cli

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/heartleo/zlib/internal/zlib"
	"github.com/spf13/cobra"
)

func TestArticleFlags(t *testing.T) {
	t.Setenv(searchExtensionsEnv, "epub")
	cmd := &cobra.Command{}
	cmd.Flags().String("type", "article", "")
	cmd.Flags().StringArray("ext", nil, "")
	opts, err := searchOptsFromFlags(cmd)
	if err != nil || opts == nil || opts.ContentType != zlib.ContentArticle || len(opts.Extensions) != 0 {
		t.Fatalf("article defaults: %+v %v", opts, err)
	}
	if err := cmd.Flags().Set("ext", "pdf"); err != nil {
		t.Fatal(err)
	}
	opts, err = searchOptsFromFlags(cmd)
	if err != nil || !slices.Equal(opts.Extensions, []zlib.Extension{zlib.ExtPDF}) {
		t.Fatalf("explicit: %+v %v", opts, err)
	}
	if err := cmd.Flags().Set("type", "articles"); err != nil {
		t.Fatal(err)
	}
	if _, err := searchOptsFromFlags(cmd); err == nil {
		t.Fatal("invalid type accepted")
	}
}

func TestArticleFormCatalogRoundTrip(t *testing.T) {
	m := newSearchFilterForm("topic", &zlib.SearchOptions{Extensions: []zlib.Extension{zlib.ExtEPUB}, Languages: []zlib.Language{zlib.LangEnglish}, FromYear: 2000, Exact: true, Order: zlib.OrderDate})
	if !m.editing || m.cursor != fieldQuery || m.articles {
		t.Fatal("initial focus")
	}
	m = searchFormStep(m, tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
	m = searchFormStep(m, tea.KeyPressMsg{Code: tea.KeyRight})
	if !m.articles || len(m.extensions) != 0 || m.query != "topic" {
		t.Fatalf("switch: %v %v", m.articles, m.extensions)
	}
	m = searchFormStep(m, tea.KeyPressMsg{Code: tea.KeyTab})
	if m.input.Placeholder != "Title, author, or DOI" {
		t.Fatal(m.input.Placeholder)
	}
	for range fieldFormats - fieldQuery {
		m = searchFormStep(m, tea.KeyPressMsg{Code: tea.KeyTab})
	}
	for _, k := range []tea.KeyPressMsg{key("enter"), {Code: tea.KeyDown}, {Code: tea.KeySpace}, key("esc"), {Code: 's', Mod: tea.ModCtrl}} {
		m = searchFormStep(m, k)
	}
	if !m.accepted {
		t.Fatal(m.message)
	}
	list := m.results(nil, false)
	list.state = searchStateResults
	list.page = 2
	if !list.articles() || !slices.Equal(list.opts.Extensions, []zlib.Extension{zlib.ExtPDF}) {
		t.Fatalf("article: %+v", list.opts)
	}
	list = step(list, key("/"))
	list = step(list, tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
	list = step(list, tea.KeyPressMsg{Code: tea.KeyLeft})
	f := list.filter.searchOptions()
	if f.ContentType == zlib.ContentArticle || !slices.Equal(f.Extensions, []zlib.Extension{zlib.ExtEPUB}) || !f.Exact || f.Order != zlib.OrderDate || f.FromYear != 2000 || !slices.Equal(f.Languages, []zlib.Language{zlib.LangEnglish}) {
		t.Fatalf("book: %+v", f)
	}
	list = step(list, key("esc"))
	if !list.articles() || list.page != 2 {
		t.Fatal("cancel changed results")
	}
	list = step(list, key("/"))
	list = step(list, tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
	list = step(list, tea.KeyPressMsg{Code: tea.KeySpace})
	list = step(list, tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	if list.articles() || list.page != 1 {
		t.Fatal("did not submit books from page 1")
	}
	if !slices.Equal(list.otherFormats, []zlib.Extension{zlib.ExtPDF}) {
		t.Fatal("lost article formats")
	}
}

func TestArticleDownloadKeepsOriginalBytes(t *testing.T) {
	file := epubBytes(t, "Example", "<p>sample</p>")
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/eapi/book/42/abc":
			fmt.Fprint(w, `{"success":1,"book":{"id":42,"hash":"abc","content_type":"article","title":"Example","identifier":"10.1234/example","extension":"epub"}}`)
		case "/eapi/book/42/abc/file":
			fmt.Fprintf(w, `{"success":1,"file":{"downloadLink":%q}}`, srv.URL+"/file")
		case "/file":
			w.Header().Set("Content-Disposition", `attachment; filename="article.epub"`)
			w.Write(file)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	result, _, _ := runEmbedDownload(t, srv, false)
	got, err := os.ReadFile(result.Path)
	if err != nil || !bytes.Equal(got, file) || result.ISBN != nil {
		t.Fatalf("article file changed: %v", err)
	}
}

func TestArticleCardAndDetails(t *testing.T) {
	b := zlib.Book{ID: "42", Hash: "abc", Name: "Example", ContentType: zlib.ContentArticle, DOI: "10.1234/" + strings.Repeat("a", 48)}
	m := newSearchSelectModel("topic", nil, &zlib.SearchOptions{ContentType: zlib.ContentArticle}, false)
	m.state = searchStateResults
	m.width, m.height = 80, 24
	if v := ansi.Strip(m.View().Content); !strings.Contains(v, "No articles") || strings.Contains(v, "ISBN") {
		t.Fatal(v)
	}
	m.books = []zlib.Book{b}
	for _, size := range [][2]int{{80, 24}, {50, 24}, {38, 16}} {
		m.width, m.height = size[0], size[1]
		v := ansi.Strip(m.View().Content)
		if !strings.Contains(v, "DOI:") || strings.Contains(v, "ISBN") || !strings.Contains(v, "Article 1 of 1") {
			t.Fatal(v)
		}
		m.detailOpen = true
		v = ansi.Strip(m.View().Content)
		if !strings.Contains(strings.Join(strings.Fields(v), ""), b.DOI) {
			t.Fatalf("missing DOI: %s", v)
		}
		m.detailOpen = false
	}
}

func TestLongArticleDOIScrolls(t *testing.T) {
	list := newSearchSelectModel("topic", nil, &zlib.SearchOptions{ContentType: zlib.ContentArticle}, false)
	list.width, list.height, list.state = 30, 14, searchStateResults
	list.books = []zlib.Book{{ID: "42", Hash: "abc", ContentType: zlib.ContentArticle, DOI: "10.1234/" + strings.Repeat("a", 160) + "END"}}
	list = step(list, key("i"))
	for range 8 {
		list = step(list, tea.KeyPressMsg{Code: tea.KeyDown})
	}
	if v := ansi.Strip(list.View().Content); !strings.Contains(v, "END") {
		t.Fatalf("missing end of DOI: %s", v)
	}
}

func TestSearchCatalogsSurviveDomainSwitch(t *testing.T) {
	for _, catalog := range []zlib.ContentType{zlib.ContentBook, zlib.ContentArticle} {
		t.Run(string(catalog), func(t *testing.T) {
			path := isolateShellSession(t)
			session := `{"cookies":{"remix_userid":"1","remix_userkey":"fixture"},"domain":"https://z-lib.gd"}`
			if err := os.WriteFile(path, []byte(session), 0600); err != nil {
				t.Fatal(err)
			}
			t.Setenv(zlib.EnvDomain, "")
			m := newShellModel()
			m.signedIn = true
			m.width, m.height = 80, 24
			list := newSearchSelectModel("topic", nil, &zlib.SearchOptions{ContentType: catalog, FromYear: 2000, Extensions: []zlib.Extension{zlib.ExtPDF}}, false)
			list.state, list.err, list.switchDomain = searchStateResults, historyTLSError(), true
			list.otherFormats = []zlib.Extension{zlib.ExtEPUB}
			m.open("list", list)
			m.completed()
			if m.kind != "config" {
				t.Fatal("missing domain picker")
			}
			m.completed()
			got, ok := m.page.(searchSelectModel)
			if !ok || got.opts == nil || got.articles() != (catalog == zlib.ContentArticle) || !slices.Equal(got.opts.Extensions, list.opts.Extensions) || got.query != "topic" || got.opts.FromYear != 2000 || !slices.Equal(got.otherFormats, list.otherFormats) {
				t.Fatal("lost catalog or filters")
			}
		})
	}
}

func TestEnteringQueryAllowsTypingAndPaste(t *testing.T) {
	for _, k := range []tea.KeyPressMsg{{Code: tea.KeyTab}, key("enter"), {Code: tea.KeyDown}} {
		t.Run(k.String(), func(t *testing.T) {
			m := newSearchFilterForm("topic", nil)
			m = searchFormStep(m, tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
			m = searchFormStep(m, tea.KeyPressMsg{Code: tea.KeyRight})
			m = searchFormStep(m, k)
			m = searchFormStep(m, tea.KeyPressMsg{Code: 'x', Text: "x"})
			m = searchFormStep(m, tea.PasteMsg{Content: " 文献"})
			if m.input.Value() != "topicx 文献" || m.cursor != fieldQuery || !m.editing || !m.input.Focused() {
				t.Fatalf("query=%q focus=%d editing=%v", m.input.Value(), m.cursor, m.editing)
			}
			view := ansi.Strip(m.View().Content)
			for _, want := range []string{"Editing", "Ctrl+Y", "Ctrl+V"} {
				if !strings.Contains(view, want) {
					t.Fatal(view)
				}
			}
		})
	}
}

func TestRefineQueryClipboardCommands(t *testing.T) {
	list := newSearchSelectModel("topic", nil, &zlib.SearchOptions{ContentType: zlib.ContentArticle}, false)
	list.state = searchStateResults
	list = step(list, key("/"))
	for _, code := range []rune{'v', 'y'} {
		_, cmd := list.Update(tea.KeyPressMsg{Code: code, Mod: tea.ModCtrl})
		if cmd == nil {
			t.Errorf("Ctrl+%c command dropped", code)
		}
	}
}

func TestQueryCopyFeedback(t *testing.T) {
	m := newSearchFilterForm("old", nil)
	m = searchFormStep(m, tea.PasteMsg{Content: " 文献"})
	var copied string
	done := copyQuery(m.input.Value(), func(s string) error { copied = s; return nil })()
	m = searchFormStep(m, done)
	if copied != "old 文献" || !strings.Contains(ansi.Strip(m.View().Content), "Copied") {
		t.Fatal("live query not copied")
	}
	m = searchFormStep(m, tea.PasteMsg{Content: "!"})
	m = searchFormStep(m, done)
	if m.copyNotice != "" {
		t.Fatal("stale copy notice")
	}
	m = searchFormStep(m, copyQuery(m.input.Value(), func(string) error { return errors.New("clipboard unavailable") })())
	if !strings.Contains(ansi.Strip(m.View().Content), "Copy failed") || m.input.Value() != "old 文献!" {
		t.Fatal("missing clipboard error or lost input")
	}
	empty := searchFormStep(newSearchFilterForm("", nil), key("enter"))
	next, cmd := empty.Update(tea.KeyPressMsg{Code: 'y', Mod: tea.ModCtrl})
	if cmd != nil || next.(searchFilterForm).copyNotice != "Nothing to copy" {
		t.Fatal("empty query must not clear clipboard")
	}
}

func TestNewSearchStartsOnBooks(t *testing.T) {
	initial := newSearchFilterForm("", nil)
	if initial.cursor != fieldCatalog || initial.articles || initial.editing || initial.input.Focused() || initial.Init() != nil {
		t.Fatal("expected Type focused on Books with Query inactive")
	}
	if view := ansi.Strip(initial.View().Content); !strings.Contains(view, "> Type") || strings.Contains(view, "Editing") {
		t.Fatal(view)
	}
	for _, tc := range []struct {
		k        tea.KeyPressMsg
		articles bool
	}{
		{key("enter"), false}, {tea.KeyPressMsg{Code: tea.KeyTab}, false}, {tea.KeyPressMsg{Code: tea.KeyRight}, true}, {tea.KeyPressMsg{Code: tea.KeySpace}, true},
	} {
		form := searchFormStep(initial, tc.k)
		form = searchFormStep(form, tea.KeyPressMsg{Code: 'x', Text: "x"})
		if form.articles != tc.articles || form.cursor != fieldQuery || form.input.Value() != "x" {
			t.Fatalf("%s: articles=%v input=%q", tc.k.String(), form.articles, form.input.Value())
		}
	}
	for _, msg := range []tea.Msg{tea.KeyPressMsg{Code: 'x', Text: "x"}, tea.PasteMsg{Content: "x"}} {
		form := searchFormStep(initial, msg)
		if form.articles || !form.editing || form.input.Value() != "x" {
			t.Fatal("lost first input on Books")
		}
	}
	preset := newSearchFilterForm("", &zlib.SearchOptions{ContentType: zlib.ContentArticle})
	if !preset.articles || !preset.editing || preset.cursor != fieldQuery {
		t.Fatal("explicit article search lost query focus")
	}
}

func TestSearchCatalogNavigationAndTabCycle(t *testing.T) {
	m := newSearchFilterForm("", nil)
	for _, k := range []rune{tea.KeyRight, tea.KeyLeft, tea.KeyRight, tea.KeySpace, tea.KeySpace} {
		want := !m.articles
		m = searchFormStep(m, tea.KeyPressMsg{Code: k})
		if m.cursor != fieldCatalog || m.editing || m.articles != want || m.input.Focused() {
			t.Fatalf("key %v changed focus to %d, articles=%v", k, m.cursor, m.articles)
		}
	}
	fields := []int{fieldCatalog, fieldQuery, fieldFromYear, fieldToYear, fieldLanguages, fieldFormats, fieldExact, fieldSort, fieldSubmit}
	for _, direction := range []int{1, -1} {
		tab := tea.KeyPressMsg{Code: tea.KeyTab}
		if direction < 0 {
			tab.Mod = tea.ModShift
		}
		for i := 1; i <= len(fields); i++ {
			m = searchFormStep(m, tab)
			want := fields[(len(fields)+direction*i)%len(fields)]
			editing := want == fieldQuery || want == fieldFromYear || want == fieldToYear
			if m.cursor != want || m.editing != editing || m.input.Focused() != editing || !m.articles {
				t.Fatalf("%s step %d: focus=%d want=%d editing=%v", tab.String(), i, m.cursor, want, m.editing)
			}
			if want == fieldQuery && direction == 1 {
				m = searchFormStep(m, tea.PasteMsg{Content: "10.1234/example"})
			}
		}
	}
	if m.query != "10.1234/example" {
		t.Fatalf("lost query after cycling: %q", m.query)
	}
}

func TestSearchLoginRestoresArticleDraft(t *testing.T) {
	isolateShellSession(t)
	shell := newShellModel()
	shell.signedIn = true
	f := newSearchFilterForm("topic", &zlib.SearchOptions{ContentType: zlib.ContentArticle, FromYear: 2000, Extensions: []zlib.Extension{zlib.ExtPDF}})
	f.otherFormats = []zlib.Extension{zlib.ExtEPUB}
	f = searchFormStep(f, tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	shell.open("search-form", f)
	shell.completed()
	if shell.signedIn || shell.pending != "" {
		t.Fatal("missing session left an active login or a book command")
	}
	shell.kind = "login-wait"
	shell, _ = shellStep(shell, shellEvent{generation: shell.generation, msg: shellText{text: "Logged in"}})
	draft, ok := shell.page.(searchFilterForm)
	if !ok || draft.accepted || !draft.articles || draft.input.Value() != "topic" || !draft.editing || draft.yearFrom != "2000" || !slices.Equal(draft.extensions, f.extensions) || !slices.Equal(draft.otherFormats, f.otherFormats) {
		t.Fatal("login lost the article draft or submitted it without confirmation")
	}
}
