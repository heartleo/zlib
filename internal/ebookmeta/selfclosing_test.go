package ebookmeta

import (
	"encoding/xml"
	"io"
	"os"
	"strings"
	"testing"
)

func readFileBytes(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func wellFormed(t *testing.T, doc string) {
	t.Helper()
	dec := xml.NewDecoder(strings.NewReader(doc))
	dec.Strict = true
	for {
		if _, err := dec.Token(); err == io.EOF {
			return
		} else if err != nil {
			t.Fatalf("not well-formed XML: %v\n%s", err, doc)
		}
	}
}

// A book written by a tool that leaves nothing in <metadata/> is still a
// book the user can add a title to. The new elements go inside the element,
// which then needs a closing tag; writing them after the "/>" corrupts the file.
func TestWriteEPUBFillsASelfClosingMetadata(t *testing.T) {
	opf := `<?xml version="1.0" encoding="UTF-8"?>
<package xmlns="http://www.idpf.org/2007/opf" version="2.0" unique-identifier="bookid">
  <metadata xmlns:dc="http://purl.org/dc/elements/1.1/"/>
  <manifest>
    <item id="ch1" href="Text/ch%201.xhtml" media-type="application/xhtml+xml"/>
  </manifest>
  <spine><itemref idref="ch1"/></spine>
</package>
`
	p := writeTemp(t, "b.epub", buildEPUB(t, opf, nil))
	title := "New Title"
	if err := WriteFile(p, &Changes{Title: &title}); err != nil {
		t.Fatal(err)
	}
	m, _, err := ReadFile(p)
	if err != nil || m.Title != title {
		t.Fatalf("title after write = %q, %v", m.Title, err)
	}
	data := zipEntries(t, readFileBytes(t, p))["OEBPS/content.opf"]
	wellFormed(t, entryText(t, data))
}

func TestWriteFB2FillsSelfClosingSections(t *testing.T) {
	doc := `<?xml version="1.0" encoding="utf-8"?>
<FictionBook xmlns="http://www.gribuser.ru/xml/fictionbook/2.0">
  <description>
    <title-info/>
    <document-info><id>doc-1</id></document-info>
    <publish-info/>
  </description>
  ` + fb2Body + `
</FictionBook>
`
	p := writeTemp(t, "b.fb2", []byte(doc))
	title, publisher := "New Title", "New House"
	if err := WriteFile(p, &Changes{Title: &title, Publisher: &publisher}); err != nil {
		t.Fatal(err)
	}
	wellFormed(t, string(readFileBytes(t, p)))
	m, _, err := ReadFile(p)
	if err != nil || m.Title != title || m.Publisher != publisher {
		t.Fatalf("after write: %+v, %v", m, err)
	}
}
