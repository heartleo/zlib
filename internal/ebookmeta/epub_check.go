package ebookmeta

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
)

// CheckEPUBContent reports potential delivery issues without changing the book.
// Only reading-order documents are relevant, not every link in the navigation.
func CheckEPUBContent(src io.ReaderAt, size int64) []string {
	b, err := openEPUB(src, size)
	if err != nil {
		return []string{"Could not read the EPUB package to check its contents."}
	}
	if len(b.opf.spine) == 0 {
		return []string{"EPUB has no chapters in its reading order."}
	}
	items := make(map[string]*opfElem)
	for _, item := range b.opf.items {
		if id := item.attr["id"]; id != "" {
			items[id] = item
		}
	}
	files := make(map[string]*zip.File)
	for _, f := range b.zr.File {
		files[f.Name] = f
	}

	// Bound total inflation as well as individual chapter size and output.
	const chapterLimit = 8 << 20
	remaining := int64(64 << 20)
	seen := make(map[string]bool)
	var warnings []string
	for i, id := range b.opf.spine {
		if len(warnings) >= 4 || i >= 10000 {
			return append(warnings, "EPUB check stopped early. Some chapters were not checked.")
		}
		item := items[id]
		if item == nil || item.attr["href"] == "" {
			warnings = append(warnings, fmt.Sprintf("EPUB spine entry %d has no matching chapter in the manifest.", i+1))
			continue
		}
		if len(item.attr["href"]) > 4096 {
			warnings = append(warnings, fmt.Sprintf("EPUB spine entry %d has a chapter path too long to check.", i+1))
			continue
		}
		name, err := b.resolve(item.attr["href"])
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("EPUB spine entry %d has an invalid chapter path.", i+1))
			continue
		}
		if seen[name] {
			continue
		}
		seen[name] = true
		f := files[name]
		if f == nil {
			warnings = append(warnings, fmt.Sprintf("Missing EPUB chapter %.80q. Kindle may reject the book (E999).", name))
			continue
		}
		if item.attr["media-type"] != "application/xhtml+xml" {
			continue
		}
		if f.UncompressedSize64 > chapterLimit {
			warnings = append(warnings, fmt.Sprintf("EPUB chapter %.80q is too large to check.", name))
			continue
		}
		if f.UncompressedSize64 > uint64(remaining) {
			return append(warnings, "EPUB content exceeds the check size limit. Some chapters were not checked.")
		}
		remaining -= int64(f.UncompressedSize64)
		data, err := readZipFile(f, int64(f.UncompressedSize64))
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("Could not read EPUB chapter %.80q.", name))
			continue
		}
		if !utf8.Valid(data) && expectsUTF8(data) {
			warnings = append(warnings, fmt.Sprintf("Invalid UTF-8 in EPUB chapter %.80q. Text may appear garbled.", name))
		}
	}
	return warnings
}

// XML defaults to UTF-8 unless a declaration or byte order mark says otherwise.
func expectsUTF8(data []byte) bool {
	if bytes.HasPrefix(data, []byte{0xff, 0xfe}) || bytes.HasPrefix(data, []byte{0xfe, 0xff}) {
		return false
	}
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	match := xmlEncodingRe.FindSubmatch(data[:min(len(data), 512)])
	return match == nil || strings.EqualFold(string(match[1]), "UTF-8") || strings.EqualFold(string(match[1]), "UTF8")
}
