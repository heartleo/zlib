package cli

import (
	"encoding/xml"
	"fmt"
	"maps"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"

	zlib "github.com/heartleo/zlib/internal/zlib"
)

// OPDS 1.2 media types and link relations.
const (
	opdsNavigationType  = "application/atom+xml;profile=opds-catalog;kind=navigation"
	opdsAcquisitionType = "application/atom+xml;profile=opds-catalog;kind=acquisition"
	opdsSearchType      = "application/opensearchdescription+xml"

	relAcquisition = "http://opds-spec.org/acquisition"
	relImage       = "http://opds-spec.org/image"
	relThumbnail   = "http://opds-spec.org/image/thumbnail"
)

// Feeds are marshalled with encoding/xml, never templated, so book text from a
// mirror is escaped and characters XML forbids are replaced.
type atomFeed struct {
	XMLName xml.Name `xml:"feed"`
	Xmlns   string   `xml:"xmlns,attr"`
	XmlnsDC string   `xml:"xmlns:dcterms,attr"`
	ID      string   `xml:"id"`
	Title   string   `xml:"title"`
	Updated string   `xml:"updated"`
	// Authors is set on every feed: RFC 4287 requires an author on the feed
	// unless every entry has one, and navigation entries and history rows
	// without authors do not.
	Authors []atomAuthor `xml:"author"`
	Links   []atomLink   `xml:"link"`
	Entries []atomEntry  `xml:"entry"`
}

// opdsFeedAuthor is the feed-level atom:author of every feed.
var opdsFeedAuthor = []atomAuthor{{Name: "Z-Library"}}

type atomEntry struct {
	Title      string       `xml:"title"`
	ID         string       `xml:"id"`
	Updated    string       `xml:"updated"`
	Authors    []atomAuthor `xml:"author"`
	Language   string       `xml:"dcterms:language,omitempty"`
	Publisher  string       `xml:"dcterms:publisher,omitempty"`
	Issued     string       `xml:"dcterms:issued,omitempty"`
	Identifier string       `xml:"dcterms:identifier,omitempty"`
	Content    *atomText    `xml:"content"`
	Links      []atomLink   `xml:"link"`
}

type atomAuthor struct {
	Name string `xml:"name"`
}

type atomText struct {
	Type string `xml:"type,attr"`
	Text string `xml:",chardata"`
}

type atomLink struct {
	Rel  string `xml:"rel,attr,omitempty"`
	Href string `xml:"href,attr"`
	Type string `xml:"type,attr,omitempty"`
	// Title names the target, mostly for navigation links.
	Title string `xml:"title,attr,omitempty"`
}

type opensearchDescription struct {
	XMLName        xml.Name        `xml:"OpenSearchDescription"`
	Xmlns          string          `xml:"xmlns,attr"`
	ShortName      string          `xml:"ShortName"`
	Description    string          `xml:"Description"`
	InputEncoding  string          `xml:"InputEncoding"`
	OutputEncoding string          `xml:"OutputEncoding"`
	URLs           []opensearchURL `xml:"Url"`
}

type opensearchURL struct {
	Type     string `xml:"type,attr"`
	Template string `xml:"template,attr"`
}

// opdsLinks builds absolute hrefs from one origin, so a reader never has to
// resolve a relative link.
type opdsLinks struct{ base string }

func (l opdsLinks) abs(p string) string { return l.base + p }

// feedPage is the path of a feed's page: pages after the first carry ?page=.
func feedPage(p string, page int, extra url.Values) string {
	q := url.Values{}
	maps.Copy(q, extra)
	if page > 1 {
		q.Set("page", strconv.Itoa(page))
	}
	if len(q) == 0 {
		return p
	}
	return p + "?" + q.Encode()
}

// opdsCatalog describes one navigation target on the root feed.
type opdsCatalog struct {
	path, title, summary, rel string
}

var opdsCatalogs = []opdsCatalog{
	{"/recommended", "Recommended", "Books Z-Library recommends for this account.", "http://opds-spec.org/recommended"},
	{"/popular", "Most popular", "The most popular books right now.", "http://opds-spec.org/sort/popular"},
	{"/favorites", "Favorites", "Books saved to this account.", "http://opds-spec.org/shelf"},
	{"/history", "Download history", "Books this account downloaded before.", "subsection"},
}

func (l opdsLinks) common(self, selfType string, up bool) []atomLink {
	links := []atomLink{
		{Rel: "self", Href: l.abs(self), Type: selfType},
		{Rel: "start", Href: l.abs("/"), Type: opdsNavigationType},
		{Rel: "search", Href: l.abs("/opensearch.xml"), Type: opdsSearchType, Title: "Search Z-Library"},
	}
	if up {
		links = append(links, atomLink{Rel: "up", Href: l.abs("/"), Type: opdsNavigationType})
	}
	return links
}

func (l opdsLinks) root(now time.Time) atomFeed {
	feed := atomFeed{
		Xmlns: "http://www.w3.org/2005/Atom", XmlnsDC: "http://purl.org/dc/terms/",
		ID: "urn:zlib:opds:root", Title: "Z-Library", Updated: now.UTC().Format(time.RFC3339),
		Authors: opdsFeedAuthor,
		Links:   l.common("/", opdsNavigationType, false),
	}
	for _, c := range opdsCatalogs {
		feed.Entries = append(feed.Entries, atomEntry{
			Title: c.title, ID: "urn:zlib:opds:" + strings.TrimPrefix(c.path, "/"), Updated: feed.Updated,
			Content: &atomText{Type: "text", Text: c.summary},
			Links:   []atomLink{{Rel: c.rel, Href: l.abs(c.path), Type: opdsAcquisitionType, Title: c.title}},
		})
	}
	return feed
}

func (l opdsLinks) search() opensearchDescription {
	return opensearchDescription{
		Xmlns: "http://a9.com/-/spec/opensearch/1.1/", ShortName: "Z-Library",
		Description: "Search Z-Library books", InputEncoding: "UTF-8", OutputEncoding: "UTF-8",
		URLs: []opensearchURL{{Type: opdsAcquisitionType, Template: l.abs("/search?q={searchTerms}")}},
	}
}

// acquisitionFeed lists books. selfPath is the feed's own path without the page
// parameter, extra holds query parameters every page repeats (the search terms).
func (l opdsLinks) acquisitionFeed(id, title, selfPath string, extra url.Values, page, totalPages int, entries []atomEntry, now time.Time) atomFeed {
	feed := atomFeed{
		Xmlns: "http://www.w3.org/2005/Atom", XmlnsDC: "http://purl.org/dc/terms/",
		ID: id, Title: title, Updated: now.UTC().Format(time.RFC3339),
		Authors: opdsFeedAuthor,
		Links:   l.common(feedPage(selfPath, page, extra), opdsAcquisitionType, true),
		Entries: entries,
	}
	if page > 1 {
		feed.Links = append(feed.Links, atomLink{Rel: "previous", Href: l.abs(feedPage(selfPath, page-1, extra)), Type: opdsAcquisitionType})
	}
	if page < totalPages {
		feed.Links = append(feed.Links, atomLink{Rel: "next", Href: l.abs(feedPage(selfPath, page+1, extra)), Type: opdsAcquisitionType})
	}
	return feed
}

// bookEntry renders one book. ref is the composite id:hash; without one the
// entry has no acquisition link, because a download needs both parts.
func (l opdsLinks) bookEntry(ref, title string, authors []string, b opdsBookFields, now time.Time) atomEntry {
	e := atomEntry{
		Title: title, Updated: now.UTC().Format(time.RFC3339),
		Language: b.language, Publisher: b.publisher, Issued: b.year,
		Content: &atomText{Type: "text", Text: b.summary()},
	}
	if e.Title == "" {
		e.Title = "Untitled"
	}
	for _, a := range authors {
		if a = strings.TrimSpace(a); a != "" {
			e.Authors = append(e.Authors, atomAuthor{Name: a})
		}
	}
	if isbn := firstNonEmpty(b.isbn13, b.isbn10, b.isbn); isbn != "" {
		e.Identifier = "urn:isbn:" + isbn
	}
	if cover := httpURL(b.cover); cover != "" {
		e.Links = append(e.Links, atomLink{Rel: relImage, Href: cover}, atomLink{Rel: relThumbnail, Href: cover})
	}
	id, hash, ok := strings.Cut(ref, ":")
	if !ok || !validOPDSSegment(id) || !validOPDSSegment(hash) {
		e.ID = "urn:zlib:book:" + url.PathEscape(strings.NewReplacer(":", "-").Replace(title))
		return e
	}
	e.ID = "urn:zlib:book:" + id + ":" + hash
	ext := strings.ToLower(strings.TrimPrefix(b.extension, "."))
	if !validOPDSSegment(ext) {
		ext = ""
	}
	file := hash
	if ext != "" {
		file += "." + ext
	}
	e.Links = append(e.Links, atomLink{Rel: relAcquisition, Href: l.abs("/download/" + id + "/" + file), Type: mimeForExtension(ext)})
	return e
}

// opdsBookFields is what the feeds show of a zlib.Book or a history item.
type opdsBookFields struct {
	language, publisher, year, extension, size, rating, cover string
	isbn, isbn10, isbn13                                      string
}

func bookFields(b zlib.Book) opdsBookFields {
	year := b.Year
	if year == "0" {
		year = ""
	}
	return opdsBookFields{b.Language, b.Publisher, year, b.Extension, b.Size, b.Rating, b.Cover, b.ISBN, b.ISBN10, b.ISBN13}
}

func historyFields(h zlib.DownloadHistoryItem) opdsBookFields {
	year := h.Year
	if year == "0" {
		year = ""
	}
	return opdsBookFields{year: year, extension: h.Extension, size: h.Size, cover: h.Cover, isbn: h.ISBN, isbn10: h.ISBN10, isbn13: h.ISBN13}
}

func (b opdsBookFields) summary() string {
	var parts []string
	for _, p := range []string{strings.ToUpper(b.extension), b.size, b.language, b.year} {
		if p = strings.TrimSpace(p); p != "" {
			parts = append(parts, p)
		}
	}
	if r := strings.TrimSpace(b.rating); r != "" && r != "0" && r != "0.0" {
		parts = append(parts, fmt.Sprintf("rating %s", r))
	}
	return strings.Join(parts, " · ")
}

func (l opdsLinks) bookEntries(books []zlib.Book, now time.Time) []atomEntry {
	entries := make([]atomEntry, 0, len(books))
	for _, b := range books {
		entries = append(entries, l.bookEntry(bookCommandID(b), b.Name, b.Authors, bookFields(b), now))
	}
	return uniqueEntryIDs(entries)
}

func (l opdsLinks) historyEntries(items []zlib.DownloadHistoryItem, now time.Time) []atomEntry {
	entries := make([]atomEntry, 0, len(items))
	for _, it := range items {
		entries = append(entries, l.bookEntry(historyCommandID(it), it.Name, it.Authors, historyFields(it), now))
	}
	return uniqueEntryIDs(entries)
}

// uniqueEntryIDs makes every atom:id in a feed distinct, as RFC 4287 requires.
// Two history rows for one download share an id, and so do two books without a
// usable reference that have the same title; the later ones get a #n suffix.
func uniqueEntryIDs(entries []atomEntry) []atomEntry {
	seen := make(map[string]bool, len(entries))
	for i := range entries {
		id := entries[i].ID
		for n := 2; seen[entries[i].ID]; n++ {
			entries[i].ID = fmt.Sprintf("%s#%d", id, n)
		}
		seen[entries[i].ID] = true
	}
	return entries
}

// validOPDSSegment reports whether s can sit in a download path as is: ids and
// hashes are alphanumeric, and so are the file extensions the feeds emit.
func validOPDSSegment(s string) bool {
	if s == "" || len(s) > 64 {
		return false
	}
	for _, r := range s {
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z') {
			return false
		}
	}
	return true
}

// httpURL returns raw when it is an absolute http(s) URL, else "".
func httpURL(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return ""
	}
	return u.String()
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

func mimeForExtension(ext string) string {
	switch strings.ToLower(ext) {
	case "epub":
		return "application/epub+zip"
	case "pdf":
		return "application/pdf"
	case "mobi":
		return "application/x-mobipocket-ebook"
	case "azw3", "azw":
		return "application/vnd.amazon.ebook"
	case "fb2":
		return "application/x-fictionbook+xml"
	case "txt":
		return "text/plain"
	case "rtf":
		return "application/rtf"
	case "djvu":
		return "image/vnd.djvu"
	case "cbz":
		return "application/vnd.comicbook+zip"
	case "cbr":
		return "application/vnd.comicbook-rar"
	}
	return "application/octet-stream"
}

// fileExtension returns the extension of a download file name, lower case and
// without the dot.
func fileExtension(name string) string {
	return strings.ToLower(strings.TrimPrefix(path.Ext(name), "."))
}
