package cli

import (
	"os"
	"path/filepath"
	"testing"
)

// The folder read starts with the screen. Pressing / to type a path before it
// finishes used to hand the answer to the text box, which ignores it, so the
// list stayed on "Reading folder…" even after the user cancelled the edit.
func TestFolderReadFinishingWhileEditingThePathIsNotLost(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "book.epub"), []byte("fixture"), 0o600); err != nil {
		t.Fatal(err)
	}
	m := newKindleFileModel(dir)
	read := m.Init() // the read is in flight

	next, _ := m.Update(key("/"))
	m = next.(sendFileModel)
	if !m.editing {
		t.Fatal("/ did not start editing the path")
	}
	next, _ = m.Update(read())
	m = next.(sendFileModel)
	if !m.files.loaded {
		t.Fatal("the folder listing was dropped while the path was being edited")
	}

	next, _ = m.Update(key("esc"))
	m = next.(sendFileModel)
	if m.editing || len(m.files.entries) != 1 {
		t.Fatalf("after Esc: editing %v, %d entries", m.editing, len(m.files.entries))
	}
}
