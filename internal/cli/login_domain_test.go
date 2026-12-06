package cli

import (
	"errors"
	"os"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/heartleo/zlib/internal/zlib"
)

// noLoginDomain isolates the session and config and leaves no domain set, as on
// a first run.
func noLoginDomain(t *testing.T) {
	t.Helper()
	isolateShellSession(t)
	unsetLoginDomain(t)
}

// unsetLoginDomain removes ZLIB_DOMAIN for the test. Setting it to "" would
// count as a process override of the saved domain, which an unset one is not.
func unsetLoginDomain(t *testing.T) {
	t.Helper()
	t.Setenv(zlib.EnvDomain, "") // registers the restore
	if err := os.Unsetenv(zlib.EnvDomain); err != nil {
		t.Fatal(err)
	}
}

func domainGuide(t *testing.T, m shellModel) settingsModel {
	t.Helper()
	page, ok := m.page.(settingsModel)
	if !ok || m.kind != "config" || page.page != "domain" || !page.loginGuide {
		t.Fatalf("not the login domain picker: kind %q, page %T, status %q", m.kind, m.page, m.status)
	}
	return page
}

func TestLoginDomainErrorCanBeTold(t *testing.T) {
	unsetLoginDomain(t)
	_, err := resolveLoginDomain("")
	if !errors.Is(err, errLoginDomainMissing) || !strings.Contains(err.Error(), "pass --domain") {
		t.Fatalf("err = %v", err)
	}
	t.Setenv(zlib.EnvDomain, "https://example.com")
	if _, err := resolveLoginDomain(""); errors.Is(err, errLoginDomainMissing) {
		t.Fatalf("a domain that is set but not allowed is not a missing one: %v", err)
	}
	if loginDomainMissing() {
		t.Fatal("a set domain counts as missing")
	}
}

// With no domain, /login opens the domain picker first instead of a form whose
// submit can only fail with "domain is not configured".
func TestLoginWithoutDomainOpensTheDomainPickerFirst(t *testing.T) {
	noLoginDomain(t)
	m := newShellModel()
	m, _ = shellStep(m, tea.WindowSizeMsg{Width: 100, Height: 30})
	m.dispatch("/login")
	domainGuide(t, m)
	if m.resume != "/login" {
		t.Errorf("resume = %q, the login would not continue", m.resume)
	}
	screen := ansi.Strip(m.View().Content)
	if !strings.Contains(screen, "Choose a domain to log in with") || strings.Contains(screen, "not configured") {
		t.Errorf("the picker does not explain itself:\n%s", screen)
	}
	if !strings.Contains(screen, "use and log in") {
		t.Errorf("no hint for what Enter does:\n%s", screen)
	}
}

func TestSignedOutStartupWithoutDomainOpensTheDomainPicker(t *testing.T) {
	noLoginDomain(t)
	domainGuide(t, newShellStartupModel())
}

// Choosing a domain closes the picker and goes straight on to the login form.
func TestChoosingTheLoginDomainContinuesToTheLoginForm(t *testing.T) {
	noLoginDomain(t)
	m := newShellModel()
	m.dispatch("/login")
	page := domainGuide(t, m)
	domain := page.domains[page.cursor]
	page.checks = map[string]zlib.DomainCheck{domain: {Status: zlib.DomainStatusHealthy, ZLibEAPI: true, FinalURL: domain}}
	m.page = page
	m, cmd := shellStep(m, key("enter"))
	if cmd == nil {
		t.Fatal("choosing a domain did not close the picker")
	}
	if loginDomainMissing() {
		t.Fatal("the chosen domain was not saved for this run")
	}
	m, _ = shellStep(m, shellEvent{generation: m.generation, msg: tea.QuitMsg{}})
	if m.kind != "login" {
		t.Fatalf("after choosing, kind = %q, want the login form", m.kind)
	}
}

// Leaving the picker without choosing ends the login for now. It must not open
// the picker again, which would trap the user in it.
func TestBackingOutOfTheLoginDomainPickerDoesNotLoop(t *testing.T) {
	noLoginDomain(t)
	m := newShellModel()
	m.dispatch("/login")
	domainGuide(t, m)
	m, cmd := shellStep(m, key("esc"))
	if cmd == nil {
		t.Fatal("Esc did not close the picker")
	}
	m, _ = shellStep(m, shellEvent{generation: m.generation, msg: tea.QuitMsg{}})
	if m.kind == "config" || m.kind == "login" || m.page != nil {
		t.Fatalf("after Esc, kind = %q page %T: the user is sent back into the flow", m.kind, m.page)
	}
	if !strings.Contains(m.status, "No domain chosen") {
		t.Errorf("status = %q", m.status)
	}
}

// A domain that is configured keeps the old path: straight to the form.
func TestLoginWithADomainOpensTheFormDirectly(t *testing.T) {
	isolateShellSession(t)
	withLoginDomain(t)
	m := newShellModel()
	m.dispatch("/login")
	if m.kind != "login" {
		t.Fatalf("kind = %q", m.kind)
	}
}

// A blank ZLIB_DOMAIN in the environment (docker -e ZLIB_DOMAIN=, or an empty
// line in a .env) is "not configured" to a login, yet the settings store counts
// it as an override and keeps it. Choosing a domain in the login picker must
// still let the login go on.
func TestChoosingTheLoginDomainBeatsABlankEnvironmentValue(t *testing.T) {
	isolateShellSession(t)
	t.Setenv(zlib.EnvDomain, "") // set, but blank
	if !loginDomainMissing() {
		t.Fatal("a blank domain should count as missing")
	}
	m := newShellModel()
	m.dispatch("/login")
	page := domainGuide(t, m)
	domain := page.domains[page.cursor]
	page.checks = map[string]zlib.DomainCheck{domain: {Status: zlib.DomainStatusHealthy, ZLibEAPI: true, FinalURL: domain}}
	m.page = page
	m, cmd := shellStep(m, key("enter"))
	if cmd == nil || loginDomainMissing() {
		t.Fatalf("the chosen domain did not reach the login: closed %v, still missing %v", cmd != nil, loginDomainMissing())
	}
	m, _ = shellStep(m, shellEvent{generation: m.generation, msg: tea.QuitMsg{}})
	if m.kind != "login" {
		t.Fatalf("after choosing, kind = %q, want the login form", m.kind)
	}
}

// If the choice could not be saved, nothing is put in the environment and the
// user stays on the list.
func TestFailedLoginDomainSaveStaysOnTheList(t *testing.T) {
	noLoginDomain(t)
	m := newShellModel()
	m.dispatch("/login")
	page := domainGuide(t, m)
	domain := page.domains[page.cursor]
	page.checks = map[string]zlib.DomainCheck{domain: {Status: zlib.DomainStatusHealthy, ZLibEAPI: true, FinalURL: domain}}
	// A directory where the .env file belongs makes every save fail.
	page.store.global = t.TempDir()
	m.page = page
	m, cmd := shellStep(m, key("enter"))
	if cmd != nil || !loginDomainMissing() {
		t.Fatalf("a failed save closed the list (cmd %v) or set a domain (missing %v)", cmd != nil, loginDomainMissing())
	}
}
