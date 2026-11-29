package cli

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/heartleo/zlib/internal/ebookmeta"
	"github.com/heartleo/zlib/internal/metasource"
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

// A planned change shows at most 600 characters of a long description, ending
// in an ellipsis. edit_metadata takes a description verbatim, so an agent that
// copied the cut text would write a damaged description into the book. The
// change has to say it was cut.
func TestMCPPlannedDescriptionSaysWhenItWasCut(t *testing.T) {
	match := dune()
	match.Title = "Dune"
	match.Description = strings.Repeat("A long sentence about sand. ", 80)
	useMetaSources(t, &fakeMetaSource{name: "Fake", cands: []metasource.Candidate{match}})
	p := namedEPUB(t, "Whatever (Nobody).epub")
	session := connectMCPTestSession(t, mcpServerOptions{}, nil)

	var out mcpLookupMetadataResult
	decodeToolJSON(t, callMetaTool(t, session, "lookup_metadata", map[string]any{"file_path": p, "title": "Dune", "authors": []string{"Frank Herbert"}}), &out)
	for _, c := range out.Candidates[0].Changes {
		if c.Field != "description" {
			continue
		}
		if !strings.HasSuffix(c.New, "…") || !c.NewTruncated {
			t.Fatalf("description change: truncated text %v, new_truncated %v", strings.HasSuffix(c.New, "…"), c.NewTruncated)
		}
		return
	}
	t.Fatalf("no description change was offered: %+v", out.Candidates[0].Changes)
}

// Cutting descriptions keeps a lookup small, but then an agent has no way to
// write the real one. Asking for full descriptions returns the whole text, which
// edit_metadata writes as given.
func TestMCPLookupCanReturnTheFullDescriptionToWrite(t *testing.T) {
	full := strings.TrimSpace(strings.Repeat("A long sentence about sand. ", 90))
	match := dune()
	match.Title = "Dune"
	match.Description = full
	useMetaSources(t, &fakeMetaSource{name: "Fake", cands: []metasource.Candidate{match}})
	p := namedEPUB(t, "Whatever (Nobody).epub")
	session := connectMCPTestSession(t, mcpServerOptions{}, nil)
	args := map[string]any{"file_path": p, "title": "Dune", "authors": []string{"Frank Herbert"}}

	descriptionOf := func(out mcpLookupMetadataResult) mcpPlannedChange {
		for _, c := range out.Candidates[0].Changes {
			if c.Field == "description" {
				return c
			}
		}
		t.Fatalf("no description change: %+v", out.Candidates[0].Changes)
		return mcpPlannedChange{}
	}
	var short mcpLookupMetadataResult
	decodeToolJSON(t, callMetaTool(t, session, "lookup_metadata", args), &short)
	if !descriptionOf(short).NewTruncated {
		t.Fatal("the default lookup no longer caps descriptions")
	}

	args["full_descriptions"] = true
	var whole mcpLookupMetadataResult
	decodeToolJSON(t, callMetaTool(t, session, "lookup_metadata", args), &whole)
	change := descriptionOf(whole)
	if change.NewTruncated || change.New != full || whole.Candidates[0].DescriptionTruncated {
		t.Fatalf("full_descriptions still cut the text: new_truncated %v, %d of %d characters",
			change.NewTruncated, len([]rune(change.New)), len([]rune(full)))
	}

	var done mcpEditMetadataResult
	decodeToolJSON(t, callMetaTool(t, session, "edit_metadata", map[string]any{"file_path": p, "description": change.New}), &done)
	if m, _, err := ebookmeta.ReadFile(p); err != nil || m.Description != full {
		t.Fatalf("the file holds %d characters of description, want %d (%v)", len([]rune(m.Description)), len([]rune(full)), err)
	}
}
