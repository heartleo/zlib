package cli

import (
	"path/filepath"
	"strings"
	"testing"
)

// rename names the file from the title and authors the call leaves in it. A call
// that only clears the authors writes neither field, so it used to fall back to
// the authors the file had before, and the filename kept the ones just removed.
func TestMCPRenameAfterClearingAuthorsDropsThem(t *testing.T) {
	p := namedEPUB(t, "book.epub")
	session := connectMCPTestSession(t, mcpServerOptions{}, nil)
	var set mcpEditMetadataResult
	decodeToolJSON(t, callMetaTool(t, session, "edit_metadata", map[string]any{
		"file_path": p, "title": "Dune", "authors": []string{"Frank Herbert"}}), &set)

	var preview mcpEditMetadataResult
	decodeToolJSON(t, callMetaTool(t, session, "edit_metadata", map[string]any{
		"file_path": p, "clear": []string{"authors"}, "rename": true, "dry_run": true}), &preview)
	if name := filepath.Base(preview.File); strings.Contains(name, "Herbert") {
		t.Fatalf("the new name %q still carries the cleared author", name)
	}
}

// The EPUB package names one identifier as its unique id and must keep it, so
// the writer leaves it in place. Reporting it as cleared would tell the agent a
// change happened that did not; the editor refuses the same request.
func TestMCPCannotClearTheUniqueIdentifier(t *testing.T) {
	p := namedEPUB(t, "book.epub")
	session := connectMCPTestSession(t, mcpServerOptions{}, nil)

	msg := toolErrorText(t, session, "edit_metadata", map[string]any{"file_path": p, "clear": []string{"identifier:uuid"}})
	if !strings.Contains(msg, "unique identifier") {
		t.Fatalf("clearing the unique identifier was not refused: %q", msg)
	}
}
