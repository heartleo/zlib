package zlib

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestArticleQueryOnlyInExplicitCatalog(t *testing.T) {
	const link = "https://doi.org/10.1234/a%2Fb+c?source=test#section"
	for _, tc := range []struct {
		query string
		kind  ContentType
		want  string
	}{
		{link, "", link},
		{"10.1234/a", ContentBook, "10.1234/a"},
		{link, ContentArticle, "10.1234/a/b+c"},
		{"https://dx.doi.org/10.1234/example", ContentArticle, "10.1234/example"},
		{"https://doi.org.example/10.1234/example", ContentArticle, "https://doi.org.example/10.1234/example"},
		{"10.1234/a%2Fb", ContentArticle, "10.1234/a%2Fb"},
		{"topic", ContentArticle, "topic"},
	} {
		t.Run(tc.query, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Error(err)
					return
				}
				f := r.PostForm
				if f.Get("message") != tc.want || f.Get("page") != "2" || f.Get("extensions[]") != "pdf" || f.Get("languages[]") != "english" || f.Get("yearFrom") != "2000" || f.Get("e") != "1" {
					t.Errorf("query: %v", f)
				}
				if tc.kind == ContentArticle {
					if f.Get("content_type") != "article" {
						t.Errorf("catalog: %v", f)
					}
				} else if f.Has("content_type") {
					t.Errorf("book search changed: %v", f)
				}
				fmt.Fprint(w, `{"success":1,"books":[],"pagination":{"current":2,"total_pages":2}}`)
			}))
			defer srv.Close()
			_, err := newLoggedInEAPITestClient(srv.URL).Search(tc.query, 2, 10, &SearchOptions{ContentType: tc.kind, Extensions: []Extension{ExtPDF}, Languages: []Language{LangEnglish}, FromYear: 2000, Exact: true})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestArticleHistoryAndIdentifiers(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"success":1,"books":[{"id":1,"content_type":"book","identifier":"9787536692930"},{"id":2,"content_type":"article","identifier":"10.1234/example","author":"First, A; Second, B"}]}`)
	}))
	defer srv.Close()
	c := newLoggedInEAPITestClient(srv.URL)
	result, err := c.DownloadHistory(1)
	if err != nil || len(result.Items) != 2 || result.Items[0].ISBN13 != "9787536692930" {
		t.Fatalf("history: %+v %v", result, err)
	}
	a := result.Items[1]
	if a.ContentType != ContentArticle || a.DOI != "10.1234/example" || a.ISBN != "" || a.ISBN10 != "" || a.ISBN13 != "" || len(a.Authors) != 2 || a.Authors[1] != "Second, B" {
		t.Fatalf("article: %+v", a)
	}
	if b := c.mapEAPIBook(eapiBook{Identifier: "10.1234/example"}); b.ISBN != "" || b.DOI == "" {
		t.Fatalf("missing type: %+v", b)
	}
	if b := c.mapEAPIBook(eapiBook{ContentType: ContentArticle, Identifier: "other"}); b.ISBN != "" || b.DOI != "" {
		t.Fatalf("unknown identifier: %+v", b)
	}
}
