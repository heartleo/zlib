package ebookmeta

import (
	"errors"
	"os"
	"testing"
)

// A MOBI in the Windows-1252 code page cannot hold Chinese text. Writing "?" in
// its place told the user the title was saved while the file held "??", and the
// original was already replaced.
func TestWriteMOBIRefusesTextItsCodePageCannotHold(t *testing.T) {
	p := writeTemp(t, "b.mobi", buildMOBI(mobiSpec{encoding: 1252, title: "Old"}))
	before, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}

	title := "三体"
	err = WriteFile(p, &Changes{Title: &title})
	if !errors.Is(err, ErrUnrepresentable) {
		t.Fatalf("WriteFile() = %v, want ErrUnrepresentable", err)
	}
	if after, _ := os.ReadFile(p); string(after) != string(before) {
		t.Fatal("a refused write changed the file")
	}

	// Text the code page does hold is still written, accents included.
	ok := "Café ‘quoted’"
	if err := WriteFile(p, &Changes{Title: &ok}); err != nil {
		t.Fatalf("WriteFile() = %v for text Windows-1252 can hold", err)
	}
	if m, _, err := ReadFile(p); err != nil || m.Title != ok {
		t.Fatalf("title after write = %q, %v", m.Title, err)
	}
}
