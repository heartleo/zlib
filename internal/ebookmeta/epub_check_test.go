package ebookmeta

import (
	"bytes"
	"strings"
	"testing"
)

func TestCheckEPUBContent(t *testing.T) {
	const opf = `<package><metadata/><manifest>
 <item id="one" href="Text/ch%201.xhtml#start" media-type="application/xhtml+xml"/>
 <item id="two" href="chapter.xhtml" media-type="application/xhtml+xml"/>
 <item id="nav" href="nav.xhtml" media-type="application/xhtml+xml"/>
 </manifest><spine><itemref idref="one"/><itemref idref="two"/></spine></package>`
	for _, tc := range []struct{ name, chapter, want string }{
		{"valid", "<p>café</p>", ""},
		{"declared UTF-8", `<?xml version="1.0" encoding="utf-8"?>` + "<p>\x92</p>", "Invalid UTF-8"},
		{"default UTF-8", "<p>\x92</p>", "Invalid UTF-8"},
		{"other encoding", `<?xml version="1.0" encoding="windows-1252"?>` + "<p>\x92</p>", ""},
		{"UTF-16 BOM", "\xff\xfe<\x00", ""},
		{"missing chapter", "", "Missing EPUB chapter"},
		{"oversized chapter", strings.Repeat("x", (8<<20)+1), "too large"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string][]byte{}
			if tc.chapter != "" {
				files["OEBPS/chapter.xhtml"] = []byte(tc.chapter)
			}
			data := buildEPUB(t, opf, files)
			got := CheckEPUBContent(bytes.NewReader(data), int64(len(data)))
			if tc.want == "" {
				if len(got) != 0 {
					t.Fatalf("unexpected warnings: %q", got)
				}
			} else if len(got) != 1 || !strings.Contains(got[0], tc.want) || !strings.Contains(got[0], "chapter.xhtml") {
				t.Fatalf("want %q with chapter path, got %q", tc.want, got)
			}
		})
	}
}

func TestCheckEPUBContentLimitsDiagnostics(t *testing.T) {
	opf := `<package><metadata/><manifest><item id="ch" href="%1B%0A.xhtml"/></manifest><spine><itemref idref="ch"/>` +
		strings.Repeat(`<itemref idref="missing"/>`, 30) + `</spine></package>`
	data := buildEPUB(t, opf, nil)
	got := CheckEPUBContent(bytes.NewReader(data), int64(len(data)))
	if len(got) != 5 || strings.ContainsAny(got[0], "\x1b\n") || !strings.Contains(got[1], "manifest") || !strings.Contains(got[4], "stopped early") {
		t.Fatalf("expected escaped path, missing manifest entries and truncation notice, got %q", got)
	}
}

func TestCheckEPUBContentUnreadable(t *testing.T) {
	if got := CheckEPUBContent(strings.NewReader("bad"), 3); len(got) != 1 || !strings.Contains(got[0], "Could not read") {
		t.Fatalf("got %q", got)
	}
}
