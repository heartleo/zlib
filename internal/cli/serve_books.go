package cli

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"image/jpeg"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/heartleo/zlib/internal/config"
	"github.com/heartleo/zlib/internal/server"
	"github.com/heartleo/zlib/internal/service"
	"github.com/heartleo/zlib/internal/weread"
	"github.com/heartleo/zlib/internal/zlib"
)

func webRef(w http.ResponseWriter, r *http.Request) string {
	ref := r.PathValue("ref")
	id, h, _ := strings.Cut(ref, ":")
	if !validOPDSSegment(id) || !validOPDSSegment(h) {
		server.Fail(w, 400, "invalid_input")
		return ""
	}
	return ref
}

// Only expose local image IDs. Remote links can contain signed parameters.
func (a *webApp) public(b zlib.Book) zlib.Book {
	b.URL = ""
	b.DownloadURL = ""
	b.Name = bookLabel(b.Name)
	b.Authors = slices.Clone(b.Authors)
	for i, author := range b.Authors {
		b.Authors[i] = bookLabel(author)
	}
	b.Publisher = bookLabel(b.Publisher)
	b.Categories = bookLabel(b.Categories)
	b.Edition = bookLabel(b.Edition)
	if b.Cover != "" {
		id := fmt.Sprintf("%x", sha256.Sum256([]byte(b.Cover)))
		a.coverMu.Lock()
		if a.covers == nil || len(a.covers) >= 4096 {
			a.covers = make(map[string]string)
		}
		a.covers[id] = b.Cover
		a.coverMu.Unlock()
		b.Cover = "/api/v1/cover/" + id
	}
	return b
}

func (a *webApp) cacheBookCover(ref, raw string) {
	if raw == "" {
		return
	}
	a.coverMu.Lock()
	if a.bookCovers == nil || len(a.bookCovers) >= 4096 {
		a.bookCovers = make(map[string]string)
	}
	a.bookCovers[ref] = raw
	a.coverMu.Unlock()
}

func (a *webApp) acquireCoverSlot(ctx context.Context) (func(), bool) {
	a.coverSemOnce.Do(func() {
		a.coverSem = make(chan struct{}, 4)
	})
	select {
	case a.coverSem <- struct{}{}:
		return func() { <-a.coverSem }, true
	case <-ctx.Done():
		return nil, false
	}
}

func tryServeCover(w http.ResponseWriter, r *http.Request, c *zlib.Client, raw string) bool {
	img, err := c.FetchCover(r.Context(), raw)
	if err != nil {
		return false
	}
	w.Header().Set("Content-Type", "image/jpeg")
	_ = jpeg.Encode(w, img, nil)
	return true
}

func (a *webApp) cover(w http.ResponseWriter, r *http.Request) {
	a.coverMu.Lock()
	raw, ok := a.covers[r.PathValue("id")]
	a.coverMu.Unlock()
	if !ok {
		http.NotFound(w, r)
		return
	}
	c, _, err := a.client()
	if err != nil {
		webError(w, err)
		return
	}
	defer c.CloseIdleConnections()
	if !tryServeCover(w, r, c, raw) {
		http.NotFound(w, r)
	}
}

func (a *webApp) bookCover(w http.ResponseWriter, r *http.Request) {
	ref := webRef(w, r)
	if ref == "" {
		return
	}
	a.coverMu.Lock()
	raw, ok := a.bookCovers[ref]
	a.coverMu.Unlock()
	c, _, err := a.client()
	if err != nil {
		webError(w, err)
		return
	}
	defer c.CloseIdleConnections()
	if ok {
		if tryServeCover(w, r, c, raw) {
			return
		}
		// A signed detail URL can expire. Keep any concurrent refresh.
		a.coverMu.Lock()
		if a.bookCovers[ref] == raw {
			delete(a.bookCovers, ref)
		}
		a.coverMu.Unlock()
	}
	release, acquired := a.acquireCoverSlot(r.Context())
	if !acquired {
		return
	}
	b, err := c.FetchBookContext(r.Context(), ref)
	release()
	if err != nil {
		webError(w, err)
		return
	}
	if b.Cover == "" || b.Cover == raw || !tryServeCover(w, r, c, b.Cover) {
		http.NotFound(w, r)
		return
	}
	a.cacheBookCover(ref, b.Cover)
}

type webBook struct {
	Book zlib.Book
	Date string
}

func (b webBook) MarshalJSON() ([]byte, error) {
	type plain struct {
		ID          string   `json:"id"`
		Hash        string   `json:"hash,omitempty"`
		ISBN        string   `json:"isbn,omitempty"`
		ISBN10      string   `json:"isbn_10,omitempty"`
		ISBN13      string   `json:"isbn_13,omitempty"`
		URL         string   `json:"url"`
		Cover       string   `json:"cover,omitempty"`
		Name        string   `json:"name"`
		Authors     []string `json:"authors,omitempty"`
		Publisher   string   `json:"publisher,omitempty"`
		Year        string   `json:"year,omitempty"`
		Language    string   `json:"language,omitempty"`
		Extension   string   `json:"extension,omitempty"`
		Size        string   `json:"size,omitempty"`
		Rating      string   `json:"rating,omitempty"`
		Quality     string   `json:"quality,omitempty"`
		Description string   `json:"description,omitempty"`
		Categories  string   `json:"categories,omitempty"`
		Edition     string   `json:"edition,omitempty"`
		Pages       string   `json:"pages,omitempty"`
		DownloadURL string   `json:"download_url,omitempty"`
		Date        string   `json:"date,omitempty"`
	}
	v := b.Book
	v.ID = service.Ref(v)
	v.URL = ""
	v.DownloadURL = ""
	return json.Marshal(plain{
		ID:          v.ID,
		Hash:        v.Hash,
		ISBN:        v.ISBN,
		ISBN10:      v.ISBN10,
		ISBN13:      v.ISBN13,
		URL:         v.URL,
		Cover:       v.Cover,
		Name:        v.Name,
		Authors:     v.Authors,
		Publisher:   v.Publisher,
		Year:        v.Year,
		Language:    v.Language,
		Extension:   v.Extension,
		Size:        v.Size,
		Rating:      v.Rating,
		Quality:     v.Quality,
		Description: v.Description,
		Categories:  v.Categories,
		Edition:     v.Edition,
		Pages:       v.Pages,
		DownloadURL: v.DownloadURL,
		Date:        b.Date,
	})
}

type webFeed struct {
	Partial    bool      `json:"partial,omitempty"`
	Books      []webBook `json:"books"`
	Page       int       `json:"page"`
	TotalPages int       `json:"total_pages"`
}

func (a *webApp) books(w http.ResponseWriter, r *http.Request) {
	c, user, err := a.client()
	if err != nil {
		webError(w, err)
		return
	}
	defer c.CloseIdleConnections()
	ctx := r.Context()
	q := r.URL.Query()
	page := pageParam(r)
	result := zlib.SearchResult{Page: page, TotalPages: 1}
	var dates []string
	partial := false
	feed := r.PathValue("feed")
	switch feed {
	case "search":
		from, e1 := strconv.Atoi(firstNonEmpty(q.Get("from"), "0"))
		to, e2 := strconv.Atoi(firstNonEmpty(q.Get("to"), "0"))
		count, e3 := strconv.Atoi(cmp.Or(q.Get("count"), "24"))
		opts, e := searchOptions(searchFilterValues{FromYear: from, ToYear: to, Languages: strings.Split(q.Get("language"), ","), Extensions: strings.Split(q.Get("format"), ","), Order: q.Get("order"), Exact: q.Get("exact") == "true"})
		if e != nil || e1 != nil || e2 != nil || e3 != nil || count < 1 || count > 50 || strings.TrimSpace(q.Get("q")) == "" || page > 10000 {
			server.Fail(w, 400, "invalid_input")
			return
		}
		result, err = c.SearchContext(ctx, q.Get("q"), page, count, opts)
	case "popular":
		result.Books, err = c.MostPopularBooksContext(ctx)
	case "recommended":
		result.Books, err = c.RecommendedBooksContext(ctx)
	case "favorites":
		result, err = c.SavedBooksContext(ctx, page)
		result.Books = a.favorites.Merge(user, result.Books, page)
		if len(result.Books) > 0 {
			partial = err != nil
			err = nil
		}
	case "history":
		var h zlib.DownloadHistoryResult
		h, err = c.DownloadHistoryContext(ctx, page)
		result.TotalPages = h.TotalPages
		for _, item := range h.Items {
			result.Books = append(result.Books, service.History(item))
			dates = append(dates, item.Date)
		}
	default:
		server.Fail(w, 404, "not_found")
		return
	}
	if err != nil {
		webError(w, err)
		return
	}
	out := make([]webBook, len(result.Books))
	for i, b := range result.Books {
		date := ""
		if i < len(dates) {
			date = dates[i]
		}
		out[i] = webBook{Book: a.publicFeedBook(feed, b), Date: date}
	}
	server.JSON(w, webFeed{Partial: partial, Books: out, Page: result.Page, TotalPages: result.TotalPages})
}

func (a *webApp) publicFeedBook(feed string, b zlib.Book) zlib.Book {
	// History often returns stale covers. Resolve a fresh URL only when requested.
	if feed == "history" || (feed == "favorites" && b.Cover == "") {
		ref := service.Ref(b)
		if id, h, ok := strings.Cut(ref, ":"); ok && validOPDSSegment(id) && validOPDSSegment(h) {
			b.Cover = ""
			pub := a.public(b)
			pub.Cover = "/api/v1/book/" + ref + "/cover"
			return pub
		}
	}
	return a.public(b)
}

func (a *webApp) book(w http.ResponseWriter, r *http.Request) {
	ref := webRef(w, r)
	if ref == "" {
		return
	}
	c, _, err := a.client()
	if err != nil {
		webError(w, err)
		return
	}
	defer c.CloseIdleConnections()
	b, err := c.FetchBookContext(r.Context(), ref)
	if err != nil {
		webError(w, err)
		return
	}
	a.cacheBookCover(ref, b.Cover)
	server.JSON(w, a.public(b))
}

func (a *webApp) favorite(w http.ResponseWriter, r *http.Request) {
	ref := webRef(w, r)
	if ref == "" {
		return
	}
	var v struct{ Add bool }
	if !server.Read(w, r, &v) {
		return
	}
	c, user, err := a.client()
	if err != nil {
		webError(w, err)
		return
	}
	defer c.CloseIdleConnections()
	b := zlib.Book{ID: ref}
	if v.Add {
		b, err = c.FetchBookContext(r.Context(), ref)
		if err != nil {
			webError(w, err)
			return
		}
	}
	if a.favorites.Set(user, b, v.Add) != nil {
		server.Fail(w, 500, "save_failed")
		return
	}
	server.JSON(w, true)
}

func (a *webApp) favoriteIDs(w http.ResponseWriter, r *http.Request) {
	c, user, err := a.client()
	if err != nil {
		webError(w, err)
		return
	}
	c.CloseIdleConnections()
	added, hidden := a.favorites.Refs(user)
	server.JSON(w, map[string][]string{"added": added, "hidden": hidden})
}

func (a *webApp) deleteHistory(w http.ResponseWriter, r *http.Request) {
	ref := r.PathValue("ref")
	id, h, hasColon := strings.Cut(ref, ":")
	if id == "" || strings.Trim(id, "0123456789") != "" || !validOPDSSegment(id) || (hasColon && !validOPDSSegment(h)) {
		server.Fail(w, 400, "invalid_input")
		return
	}
	c, _, err := a.client()
	if err != nil {
		webError(w, err)
		return
	}
	defer c.CloseIdleConnections()
	if err := c.DeleteDownloadHistoryContext(r.Context(), ref); err != nil {
		webError(w, err)
		return
	}
	server.JSON(w, true)
}

func (a *webApp) files(w http.ResponseWriter, r *http.Request) {
	files, err := service.ListFiles(a.root)
	if err != nil {
		server.Fail(w, 500, "save_failed")
		return
	}
	server.JSON(w, map[string]any{"files": files, "root": a.root})
}

func savedFileError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, os.ErrInvalid):
		server.Fail(w, 400, "invalid_input")
	case errors.Is(err, os.ErrNotExist):
		server.Fail(w, 404, "not_found")
	default:
		server.Fail(w, 500, "save_failed")
	}
}

func (a *webApp) downloadFile(w http.ResponseWriter, r *http.Request) {
	rel := r.URL.Query().Get("path")
	f, info, err := service.OpenSavedFile(a.root, rel)
	if err != nil {
		savedFileError(w, err)
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": info.Name()}))
	http.ServeContent(w, r, info.Name(), info.ModTime(), f)
}

var deliveryFormats = map[string]service.DeliveryFormats{
	"kindle": webFormats(zlib.KindleFormats),
	"weread": webFormats(weread.ImportFormats),
}

func webFormats(extensions []string) service.DeliveryFormats {
	formats := make(service.DeliveryFormats, len(extensions))
	for i, ext := range extensions {
		formats[i] = strings.TrimPrefix(strings.ToLower(ext), ".")
	}
	return formats
}

type webDelivery func(context.Context, string) error

// Check the destination before opening a stream, which spends download quota.
func (p webPreferences) prepareDelivery(target string, ids []string) (webDelivery, string) {
	switch target {
	case "kindle":
		if !p.kindleReady() {
			return nil, "kindle_settings"
		}
		cfg, err := p.Kindle.SelectDevices(ids)
		if err != nil {
			return nil, "kindle_devices"
		}
		return func(ctx context.Context, file string) error {
			delivery, err := zlib.PrepareKindleDelivery(ctx, file, cfg, p.SMTP)
			if err != nil {
				return err
			}
			return delivery.SendVia(ctx, p.Proxy)
		}, ""
	case "weread":
		creds, err := config.LoadWeRead()
		if err != nil || !creds.Valid() {
			return nil, "weread_settings"
		}
		reader := p.weReadClient(weread.WithCredentials(creds), weread.WithCredentialsSaver(config.WeReadSaver(creds)))
		return func(ctx context.Context, file string) error {
			_, err := reader.ImportBook(ctx, file, nil)
			return err
		}, ""
	default:
		return nil, "invalid_input"
	}
}

func (send webDelivery) deliver(w http.ResponseWriter, r *http.Request, file string) {
	if err := send(r.Context(), file); err != nil {
		var rejected *zlib.KindleRecipientError
		if errors.As(err, &rejected) {
			if len(rejected.Accepted) == 0 {
				server.Fail(w, 502, "kindle_rejected")
				return
			}
			server.JSON(w, map[string]any{"partial": true, "accepted": deviceNames(rejected.Accepted), "rejected": deviceNames(rejected.Rejected)})
			return
		}
		if errors.Is(err, weread.ErrImportUnconfirmed) {
			server.Fail(w, 502, "weread_unconfirmed")
			return
		}
		server.Fail(w, 502, "delivery_failed")
		return
	}
	server.JSON(w, true)
}

// A missing selection means defaults. An explicit null must not broaden a send.
type webDeviceIDs []string

func (ids *webDeviceIDs) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return errors.New("device_ids must be an array")
	}
	return json.Unmarshal(data, (*[]string)(ids))
}

func (a *webApp) deliverFile(w http.ResponseWriter, r *http.Request) {
	var v struct {
		Path, Target string
		IDs          webDeviceIDs `json:"device_ids"`
	}
	if !server.Read(w, r, &v) {
		return
	}
	if v.Target != "kindle" && v.IDs != nil {
		server.Fail(w, 400, "invalid_input")
		return
	}
	send, code := a.snapshot().prepareDelivery(v.Target, v.IDs)
	if code != "" {
		server.Fail(w, 400, code)
		return
	}
	file, err := service.ResolveSavedFile(a.root, v.Path)
	if err != nil {
		savedFileError(w, err)
		return
	}
	if !deliveryFormats[v.Target].Allows(filepath.Ext(file)) {
		webError(w, service.ErrUnsupportedFormat)
		return
	}
	send.deliver(w, r, file)
}

func (a *webApp) deleteFile(w http.ResponseWriter, r *http.Request) {
	var v struct{ Path string }
	if !server.Read(w, r, &v) {
		return
	}
	if err := service.DeleteSavedFile(a.root, v.Path); err != nil {
		savedFileError(w, err)
		return
	}
	server.JSON(w, true)
}

func (a *webApp) download(w http.ResponseWriter, r *http.Request) {
	ref := webRef(w, r)
	if ref == "" {
		return
	}
	var v struct {
		Target string
		IDs    webDeviceIDs `json:"device_ids"`
	}
	if !server.Read(w, r, &v) {
		return
	}
	if v.Target != "kindle" && v.IDs != nil {
		server.Fail(w, 400, "invalid_input")
		return
	}
	p := a.snapshot()
	var send webDelivery
	folder := "."
	switch v.Target {
	case "browser":
	case "server":
		folder = firstNonEmpty(p.Folder, ".")
		if _, err := service.ValidateServerPath(folder); folder != "." && err != nil {
			server.Fail(w, 400, "invalid_settings")
			return
		}
	default:
		var code string
		send, code = p.prepareDelivery(v.Target, v.IDs)
		if code != "" {
			server.Fail(w, 400, code)
			return
		}
	}
	c, _, err := a.client()
	if err != nil {
		webError(w, err)
		return
	}
	defer c.CloseIdleConnections()
	s, err := service.Open(r.Context(), c, ref, deliveryFormats[v.Target])
	if err != nil {
		webError(w, err)
		return
	}
	defer s.Body.Close()
	if v.Target == "browser" {
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": s.Filename}))
		w.Header().Set("X-Zlib-Filename", url.PathEscape(s.Filename))
		if s.ContentLength > 0 {
			w.Header().Set("Content-Length", strconv.FormatInt(s.ContentLength, 10))
		}
		n, err := io.Copy(w, s.Body)
		if n == 0 {
			w.Header().Del("Content-Length")
			w.Header().Del("Content-Disposition")
			w.Header().Del("X-Zlib-Filename")
			server.Fail(w, http.StatusBadGateway, "empty_download")
			return
		}
		if err != nil || (s.ContentLength > 0 && n != s.ContentLength) {
			// Headers are committed. Ending a chunked response normally here
			// would make the browser save a partial book as a complete file.
			panic(http.ErrAbortHandler)
		}
		return
	}
	dir := a.root
	if v.Target != "server" {
		dir, err = os.MkdirTemp(a.root, ".delivery-")
		if err != nil {
			server.Fail(w, 500, "save_failed")
			return
		}
		defer os.Remove(dir)
	}
	path, err := s.Save(dir, folder, p.Layout)
	if errors.Is(err, io.ErrUnexpectedEOF) {
		server.Fail(w, http.StatusBadGateway, "download_incomplete")
		return
	}
	if err != nil {
		server.Fail(w, 500, "save_failed")
		return
	}
	if v.Target == "server" {
		server.JSON(w, map[string]string{"path": path, "filename": s.Filename})
		return
	}
	file := filepath.Join(dir, path)
	defer os.Remove(file)
	send.deliver(w, r, file)
}

type webQR struct {
	client *weread.Client
	code   weread.QRCode
}

func (p webPreferences) weReadClient(opts ...weread.Option) *weread.Client {
	if rt := wereadTransport(p.WeReadProxy); rt != nil {
		opts = append(opts, weread.WithTransport(rt))
	}
	return weread.NewClient(opts...)
}

func (a *webApp) weRead(w http.ResponseWriter, r *http.Request) {
	a.qrMu.Lock()
	defer a.qrMu.Unlock()
	switch r.PathValue("action") {
	case "start":
		c := a.snapshot().weReadClient()
		qr, err := c.RequestQRCode(r.Context())
		if err != nil {
			server.Fail(w, 502, "weread_login_failed")
			return
		}
		a.qr = &webQR{c, qr}
		server.JSON(w, map[string]string{"url": qr.URL})
	case "confirm":
		var input struct{ OTP string }
		if !server.Read(w, r, &input) {
			return
		}
		q := a.qr
		a.qr = nil
		if q == nil {
			server.Fail(w, 410, "weread_expired")
			return
		}
		if _, err := finishWeReadLogin(r.Context(), q.client, q.code, input.OTP); err != nil {
			switch {
			case errors.Is(err, weread.ErrOTPRequired):
				a.qr = q
				result := map[string]bool{"needsCode": true}
				if errors.Is(err, weread.ErrOTPMismatch) {
					result["incorrect"] = true
				}
				server.JSON(w, result)
			case errors.Is(err, weread.ErrQRExpired):
				server.Fail(w, 410, "weread_expired")
			case errors.Is(err, weread.ErrQRDeclined):
				server.Fail(w, 409, "weread_declined")
			default:
				server.Fail(w, 502, "weread_login_failed")
			}
			return
		}
		server.JSON(w, true)
	case "logout":
		a.qr = nil
		if _, err := config.RemoveWeRead(); err != nil {
			server.Fail(w, 500, "save_failed")
			return
		}
		server.JSON(w, true)
	default:
		server.Fail(w, 404, "not_found")
	}
}
