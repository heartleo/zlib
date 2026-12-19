// Package service coordinates the account client with private server storage.
package service

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/heartleo/zlib/internal/config"
	"github.com/heartleo/zlib/internal/metasource"
	"github.com/heartleo/zlib/internal/zlib"
)

func Ref(b zlib.Book) string {
	if b.Hash == "" || strings.Contains(b.ID, ":") {
		return b.ID
	}
	return b.ID + ":" + b.Hash
}

func History(h zlib.DownloadHistoryItem) zlib.Book {
	return zlib.Book{ID: h.ID, Hash: h.Hash, Name: h.Name, Authors: h.Authors, Cover: h.Cover, Year: h.Year, Extension: h.Extension, Size: h.Size, ISBN: h.ISBN, ISBN10: h.ISBN10, ISBN13: h.ISBN13}
}

// The upstream saved feed is read-only. Keep additions and hidden entries
// scoped to the account, without persisting signed URLs or credentials.
type Favorites struct {
	mu       sync.Mutex
	accounts map[string]shelf
}

type shelf struct {
	Books  []zlib.Book
	Hidden map[string]bool
}

func (f *Favorites) Load() error {
	if err := config.ReadWeb("favorites", &f.accounts); err != nil {
		return err
	}
	// Book.MarshalJSON writes the command reference. OPDS expects the raw ID.
	for _, s := range f.accounts {
		for i, b := range s.Books {
			if b.Hash != "" {
				s.Books[i].ID = strings.TrimSuffix(b.ID, ":"+b.Hash)
			}
		}
	}
	return nil
}

func (f *Favorites) Set(account string, b zlib.Book, add bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	s := f.accounts[account]
	ref := Ref(b)
	next := shelf{Hidden: map[string]bool{}}
	for k, v := range s.Hidden {
		next.Hidden[k] = v
	}
	if add {
		delete(next.Hidden, ref)
		b.URL = ""
		b.DownloadURL = ""
		b.Cover = ""
		next.Books = append(next.Books, b)
	} else {
		next.Hidden[ref] = true
	}
	for _, old := range s.Books {
		if Ref(old) != ref {
			next.Books = append(next.Books, old)
		}
	}
	if f.accounts == nil {
		f.accounts = map[string]shelf{}
	}
	f.accounts[account] = next
	if err := config.SaveWeb("favorites", f.accounts); err != nil {
		f.accounts[account] = s
		return err
	}
	return nil
}

func (f *Favorites) Merge(account string, remote []zlib.Book, page int) []zlib.Book {
	f.mu.Lock()
	defer f.mu.Unlock()
	s := f.accounts[account]
	out := []zlib.Book{}
	if page == 1 {
		out = slices.Clone(s.Books)
	}
	seen := map[string]bool{}
	for _, b := range s.Books {
		seen[Ref(b)] = true
	}
	for _, b := range remote {
		ref := Ref(b)
		if !seen[ref] && !s.Hidden[ref] {
			out = append(out, b)
		}
	}
	return out
}

func (f *Favorites) Refs(account string) (added []string, hidden []string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	s := f.accounts[account]
	added = make([]string, 0, len(s.Books))
	for _, b := range s.Books {
		if ref := Ref(b); ref != "" {
			added = append(added, ref)
		}
	}
	slices.Sort(added)
	hidden = make([]string, 0, len(s.Hidden))
	for k, ok := range s.Hidden {
		if ok && k != "" {
			hidden = append(hidden, k)
		}
	}
	slices.Sort(hidden)
	return added, hidden
}

type ServerFile struct {
	Path      string    `json:"path"`
	Name      string    `json:"name"`
	Extension string    `json:"extension,omitempty"`
	Size      int64     `json:"size"`
	ModTime   time.Time `json:"mod_time"`
}

// ValidateServerPath ensures a caller-supplied relative path stays inside the
// download root and never addresses dotfiles or temporary delivery directories.
func ValidateServerPath(rel string) (string, error) {
	if rel == "" || strings.ContainsAny(rel, "\\:\x00") || strings.HasPrefix(rel, "/") {
		return "", os.ErrInvalid
	}
	for seg := range strings.SplitSeq(rel, "/") {
		if seg == "" || seg == "." || seg == ".." || strings.HasPrefix(seg, ".") {
			return "", os.ErrInvalid
		}
	}
	clean := path.Clean(rel)
	if clean == "." || clean == "" || strings.HasPrefix(clean, "/") || strings.HasPrefix(clean, "..") {
		return "", os.ErrInvalid
	}
	if !filepath.IsLocal(filepath.FromSlash(clean)) {
		return "", os.ErrInvalid
	}
	return clean, nil
}

func ListFiles(root string) ([]ServerFile, error) {
	dir, err := os.OpenRoot(root)
	if err != nil {
		return nil, err
	}
	defer dir.Close()
	files := make([]ServerFile, 0)
	err = fs.WalkDir(dir.FS(), ".", func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if p == "." {
			return nil
		}
		if strings.HasPrefix(d.Name(), ".") {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 {
			return nil
		}
		info, err := d.Info()
		if err != nil || !info.Mode().IsRegular() {
			return nil
		}
		ext := strings.ToUpper(strings.TrimPrefix(path.Ext(d.Name()), "."))
		files = append(files, ServerFile{
			Path:      p,
			Name:      d.Name(),
			Extension: ext,
			Size:      info.Size(),
			ModTime:   info.ModTime().UTC(),
		})
		if len(files) >= 500 {
			return fs.SkipAll
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	slices.SortFunc(files, func(a, b ServerFile) int {
		if c := b.ModTime.Compare(a.ModTime); c != 0 {
			return c
		}
		return cmp.Compare(a.Path, b.Path)
	})
	return files, nil
}

func OpenSavedFile(root, rel string) (*os.File, os.FileInfo, error) {
	clean, err := ValidateServerPath(rel)
	if err != nil {
		return nil, nil, err
	}
	dir, err := os.OpenRoot(root)
	if err != nil {
		return nil, nil, err
	}
	defer dir.Close()
	native := filepath.FromSlash(clean)
	f, err := dir.Open(native)
	if err != nil {
		return nil, nil, err
	}
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		_ = f.Close()
		if err == nil {
			err = os.ErrInvalid
		}
		return nil, nil, err
	}
	return f, info, nil
}

func DeleteSavedFile(root, rel string) error {
	clean, err := ValidateServerPath(rel)
	if err != nil {
		return err
	}
	dir, err := os.OpenRoot(root)
	if err != nil {
		return err
	}
	defer dir.Close()
	native := filepath.FromSlash(clean)
	info, err := dir.Stat(native)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return os.ErrInvalid
	}
	return dir.Remove(native)
}

func ResolveSavedFile(root, rel string) (string, error) {
	clean, err := ValidateServerPath(rel)
	if err != nil {
		return "", err
	}
	dir, err := os.OpenRoot(root)
	if err != nil {
		return "", err
	}
	defer dir.Close()
	native := filepath.FromSlash(clean)
	info, err := dir.Stat(native)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", os.ErrInvalid
	}
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}
	full := filepath.Join(root, native)
	realFile, err := filepath.EvalSymlinks(full)
	if err != nil {
		return "", err
	}
	relReal, err := filepath.Rel(realRoot, realFile)
	if err != nil || !filepath.IsLocal(relReal) || relReal == "." {
		return "", os.ErrInvalid
	}
	return realFile, nil
}

func Open(ctx context.Context, c *zlib.Client, ref, layout string) (*zlib.DownloadStream, error) {
	b, err := c.FetchBookContext(ctx, ref)
	if err != nil {
		return nil, err
	}
	if b.DownloadURL == "" {
		return nil, errors.New("no download")
	}
	stream, err := c.OpenDownload(ctx, b.DownloadURL)
	if err != nil {
		return nil, err
	}
	if layout != "" {
		name := metasource.FileNameWith(metasource.NameLayout(layout), b.Name, b.Authors, filepath.Ext(stream.Filename))
		if name != "" && filepath.IsLocal(name) && filepath.Base(name) == name {
			stream.Filename = name
		}
	}
	return stream, nil
}

// Save never follows a caller-supplied absolute path or overwrites a file.
func Save(root, folder string, s *zlib.DownloadStream) (string, error) {
	if !filepath.IsLocal(folder) || !filepath.IsLocal(s.Filename) || filepath.Base(s.Filename) != s.Filename || strings.ContainsAny(s.Filename, "/\\:") {
		return "", os.ErrInvalid
	}
	dir, err := os.OpenRoot(root)
	if err != nil {
		return "", err
	}
	defer dir.Close()
	if err = dir.MkdirAll(folder, 0700); err != nil {
		return "", err
	}
	ext := filepath.Ext(s.Filename)
	for i := 0; i < 100; i++ {
		name := s.Filename
		if i > 0 {
			name = fmt.Sprintf("%s (%d)%s", strings.TrimSuffix(name, ext), i, ext)
		}
		path := filepath.Join(folder, name)
		file, err := dir.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		n, err := io.Copy(file, s.Body)
		closeErr := file.Close()
		if err == nil {
			err = closeErr
		}
		if err == nil && s.ContentLength > 0 && n != s.ContentLength {
			err = io.ErrUnexpectedEOF
		}
		if err != nil {
			_ = dir.Remove(path)
			return "", err
		}
		return path, nil
	}
	return "", os.ErrExist
}
