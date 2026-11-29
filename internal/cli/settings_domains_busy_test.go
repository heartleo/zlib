package cli

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/heartleo/zlib/internal/zlib"
)

// While the check runs, the status line shows its progress. A reply to a key
// the user just pressed has to show too, or the key looks ignored.
func TestDomainPageShowsFeedbackWhileTheCheckRuns(t *testing.T) {
	m := domainPage(t, "https://mirror.example")
	m, _ = settingsStep(t, m, settingsStartProbeMsg{})
	if !m.busy {
		t.Fatal("the check did not start")
	}
	m.cursor = len(m.domains) - 1 // a built-in row
	m, _ = settingsStep(t, m, key("d"))

	view := ansi.Strip(m.View().Content)
	if !strings.Contains(view, "Built-in domains cannot be removed") {
		t.Fatalf("the reply to d is hidden while checking:\n%s", view)
	}
	if !strings.Contains(view, "Checking domains") {
		t.Fatalf("the progress disappeared:\n%s", view)
	}
}

// Removing a mirror during the check leaves its result in the final message.
// The count must stay within the rows that are listed.
func TestDomainCountNeverExceedsTheListedRows(t *testing.T) {
	m := domainPage(t, "https://mirror.example", "https://gone.example")
	checks := map[string]zlib.DomainCheck{}
	for _, d := range m.domains {
		checks[d] = healthy(d)
	}
	// The user removes a mirror after its check started.
	m.domains = slices.DeleteFunc(m.domains, func(d string) bool { return d == "https://gone.example" })
	m, _ = settingsStep(t, m, settingsProbeMsg{generation: m.generation, checks: checks})
	want := fmt.Sprintf("%d of %d domains available", len(m.domains), len(m.domains))
	if m.message != want {
		t.Fatalf("message = %q, want %q", m.message, want)
	}
}
