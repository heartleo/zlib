package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/heartleo/zlib/internal/config"
	"github.com/heartleo/zlib/internal/zlib"
)

func kindleTUIFixture(t *testing.T) zlib.KindleConfig {
	t.Helper()
	isolateConfigHome(t)
	cfg := zlib.KindleConfig{From: "sender@example.com", SMTPHost: "smtp.example.com", SMTPPort: 587, CheckContent: true, Devices: []zlib.KindleDevice{
		{ID: "one", Name: "Desk", Email: "desk@example.com", Default: true},
		{ID: "two", Name: "Travel", Email: "travel@example.com"},
		{ID: "three", Name: "Study", Email: "study@example.com", Default: true},
	}}
	if err := config.SaveKindleConfig(cfg); err != nil {
		t.Fatal(err)
	}
	return cfg
}

func TestKindleDeviceManager(t *testing.T) {
	isolateConfigHome(t)
	m, err := newStandaloneShellCommand("/kindle config")
	if err != nil {
		t.Fatal(err)
	}
	step := func(msg tea.Msg) { m, _ = shellStep(m, msg) }
	step(tea.WindowSizeMsg{Width: 80, Height: 24})
	step(key("ctrl+d"))
	if view := ansi.Strip(m.View().Content); !strings.Contains(view, "Add device") || len(strings.Split(view, "\n")) != 24 {
		t.Fatalf("device list at 80x24:\n%s", view)
	}
	add := func(name, email string) {
		step(key("a"))
		step(tea.PasteMsg{Content: name})
		step(key("enter"))
		step(tea.PasteMsg{Content: email})
		step(key("ctrl+s"))
	}
	read := func() zlib.KindleConfig {
		t.Helper()
		cfg, err := config.LoadKindleConfig()
		if err != nil {
			t.Fatal(err)
		}
		return cfg
	}
	add("Desk", "desk@example.com")
	add("Travel", "travel@example.com")
	cfg := read()
	if len(cfg.Devices) != 2 || !cfg.Devices[0].Default || cfg.Devices[1].Default || cfg.To != "" {
		t.Fatalf("wrong device defaults: %v", cfg.Devices)
	}
	add("DESK", "other@example.com")
	if !strings.Contains(ansi.Strip(m.View().Content), "duplicate") || !read().Equal(cfg) {
		t.Fatal("invalid edit changed the saved devices or lost the error")
	}
	step(key("esc"))
	step(key("enter"))
	step(tea.PasteMsg{Content: " kit"})
	step(key("ctrl+s"))
	step(key("space"))
	step(key("up"))
	step(key("space"))
	step(key("down"))
	step(key("space"))
	got := read()
	if got.Devices[1].ID != cfg.Devices[1].ID || got.Devices[1].Name != "Travel kit" || !got.Devices[1].Default || got.Devices[0].Default || !strings.Contains(ansi.Strip(m.View().Content), "at least one default") {
		t.Fatalf("edit or last-default guard failed: %v\n%s", got.Devices, ansi.Strip(m.View().Content))
	}
	step(key("up"))
	step(key("d"))
	step(key("enter"))
	if !read().Equal(got) {
		t.Fatal("delete confirmation defaulted to delete")
	}
	step(key("d"))
	step(key("right"))
	step(key("enter"))
	step(key("d"))
	want := got.Devices[1:]
	got = read()
	if !slices.Equal(got.Devices, want) || !strings.Contains(ansi.Strip(m.View().Content), "Keep at least one") {
		t.Fatalf("delete changed wrong device: %v", got.Devices)
	}
	step(key("esc"))
	if !strings.Contains(ansi.Strip(m.View().Content), "Kindle devices") {
		t.Fatal("did not return to settings")
	}
	step(key("down"))
	step(key("enter"))
	step(tea.PasteMsg{Content: "sender@example.com"})
	step(key("enter"))
	if saved := read(); saved.From != "sender@example.com" || !slices.Equal(saved.Devices, got.Devices) {
		t.Fatal("sender save lost the devices")
	}
}

func TestSettingsKindleDevicesPreserveLegacyAddress(t *testing.T) {
	isolateConfigHome(t)
	before := zlib.KindleConfig{To: "reader@kindle.com", From: "sender@example.com", SMTPHost: "smtp.example.com", SMTPPort: 465, CheckContent: true}
	if err := config.SaveKindleConfig(before); err != nil {
		t.Fatal(err)
	}
	m := newShellModel()
	m.dispatch("/config kindle")
	step := func(msg tea.Msg) { m, _ = shellStep(m, msg) }
	step(key("ctrl+d"))
	step(key("a"))
	step(tea.PasteMsg{Content: "Study"})
	step(key("enter"))
	step(tea.PasteMsg{Content: "study@example.com"})
	step(key("ctrl+s"))
	after, err := config.LoadKindleConfig()
	if err != nil || len(after.Devices) != 2 || after.Devices[0].Email != before.To || !after.Devices[0].Default || after.Devices[1].Default {
		t.Fatalf("legacy migration: %v, %v", after.Devices, err)
	}
	after.Devices, after.To = nil, before.To
	if !before.Equal(after) {
		t.Fatal("migration changed SMTP or EPUB settings")
	}
	m.openKindle("config")
	step(key("enter"))
	if settings, ok := m.page.(settingsModel); !ok || settings.page != "kindle-devices" {
		t.Fatal("named settings opened the legacy address form")
	}
}

func TestKindleNamedSelectionSurvivesPasswordAndReportsRecipients(t *testing.T) {
	cfg := kindleTUIFixture(t)
	t.Setenv(kindleSMTPPasswordEnv, "")
	path := filepath.Join(bookDir(t, "book.epub"), "book.epub")
	m, err := newStandaloneShellCommand("/kindle send " + path)
	if err != nil {
		t.Fatal(err)
	}
	step := func(msg tea.Msg) { m, _ = shellStep(m, msg) }
	complete := func(k string) {
		t.Helper()
		n, cmd := shellStep(m, key(k))
		m = finishListTransition(t, n, cmd)
	}
	step(tea.WindowSizeMsg{Width: 80, Height: 24})
	view := ansi.Strip(m.View().Content)
	for _, want := range []string{"[✓] Desk", "[ ] Travel", "[✓] Study", "2 of 3 selected", "ctrl+a", "esc", "enter"} {
		if !strings.Contains(view, want) {
			t.Fatalf("missing %q at 80x24:\n%s", want, view)
		}
	}
	step(key("ctrl+a"))
	step(key("ctrl+a"))
	step(key("enter"))
	if m.kind != "kindle-recipients" || !strings.Contains(ansi.Strip(m.View().Content), "at least one") {
		t.Fatal("empty selection proceeded")
	}
	step(key("space"))
	step(key("down"))
	step(key("space"))
	complete("enter")
	view = ansi.Strip(m.View().Content)
	if m.kind != "kindle-confirm" || !strings.Contains(view, "Desk, Travel") || strings.Contains(view, "Study") {
		t.Fatalf("unexpected confirmation:\n%s", view)
	}
	step(key("right"))
	complete("enter")
	if m.kind != "kindle-password" {
		t.Fatal("missing password form")
	}
	if err := config.SaveKindleConfig(zlib.KindleConfig{To: "other@example.com"}); err != nil {
		t.Fatal(err)
	}
	step(tea.PasteMsg{Content: "fixture-password"})
	complete("ctrl+s")
	send := m.page.(kindleSendModel)
	if !slices.Equal(send.cfg.Devices, cfg.Devices[:2]) || os.Getenv(kindleSMTPPasswordEnv) != "fixture-password" {
		t.Fatal("saved password changed selection")
	}
	// Inject outcomes. Never run the SMTP command.
	step(shellEvent{generation: m.generation, msg: tea.QuitMsg{}})
	view = ansi.Strip(m.View().Content)
	if !strings.Contains(view, "Desk") || !strings.Contains(view, "Travel") || strings.Contains(view, "Study") {
		t.Fatal("wrong names in send result")
	}
	partial := &zlib.KindleRecipientError{Accepted: cfg.Devices[:1], Rejected: cfg.Devices[1:2]}
	send.err = partial
	m.open("kindle-send", send)
	step(shellEvent{generation: m.generation, msg: tea.QuitMsg{}})
	view = ansi.Strip(m.View().Content)
	if !errors.Is(m.commandErr, partial) || !strings.Contains(view, "Desk") || !strings.Contains(view, "Travel") || !strings.Contains(view, "partially accepted") || m.page.(shellErrorModel).retry {
		t.Fatalf("partial result:\n%s", view)
	}
}

func TestKindleDevicePickerRoutesAndCancellation(t *testing.T) {
	cfg := kindleTUIFixture(t)
	t.Setenv(kindleSMTPPasswordEnv, "fixture-password")
	dir := bookDir(t, "book.epub")
	t.Setenv(downloadDirEnvVar, dir)
	m := newShellModel()
	cmd := m.openKindle("")
	m, _ = shellStep(m, cmd())
	m, cmd = shellStep(m, key("enter"))
	m = finishListTransition(t, m, cmd)
	if m.kind != "kindle-recipients" {
		t.Fatalf("picker opened %s", m.kind)
	}
	m, cmd = shellStep(m, key("esc"))
	m = finishListTransition(t, m, cmd)
	if m.page != nil {
		t.Fatal("picker cancel did not leave")
	}
	for _, shortcut := range []bool{false, true} {
		download := newDownloadModel("1:abc", dir, nil)
		download.state, download.savedPath = stateComplete, filepath.Join(dir, "book.epub")
		download.sendToKindle, download.autoKindle = true, shortcut
		m.open("download", download)
		m.completed()
		if m.kind != "kindle-recipients" {
			t.Fatalf("download opened %s", m.kind)
		}
		m, cmd = shellStep(m, key("esc"))
		m = finishListTransition(t, m, cmd)
		if m.kind != "download" || m.page.(downloadModel).savedPath != download.savedPath {
			t.Fatal("cancel did not return to saved file")
		}
	}
	cfg.Devices = cfg.Devices[:1]
	if err := config.SaveKindleConfig(cfg); err != nil {
		t.Fatal(err)
	}
	m.confirmKindle("book.epub")
	if m.kind != "kindle-confirm" || !strings.Contains(ansi.Strip(m.View().Content), "Desk") {
		t.Fatal("single named device should go to confirmation")
	}
}

func TestKindlePickerIgnoresKeysWhileLeaving(t *testing.T) {
	cfg := kindleTUIFixture(t)
	cfg.Devices = cfg.Devices[:2]
	if err := config.SaveKindleConfig(cfg); err != nil {
		t.Fatal(err)
	}
	for _, exit := range []string{"enter", "esc"} {
		t.Run(exit, func(t *testing.T) {
			m := newShellModel()
			m.confirmKindle("book.epub")
			m, _ = shellStep(m, key("down"))
			m, quit := shellStep(m, key(exit))
			// More keys can arrive before the shell handles the queued QuitMsg.
			for _, k := range []string{"space", "enter", "ctrl+a"} {
				next, cmd := shellStep(m, key(k))
				if cmd != nil {
					t.Fatalf("extra transition on %s after %s", k, exit)
				}
				m = next
			}
			m = finishListTransition(t, m, quit)
			if exit == "esc" {
				if m.page != nil {
					t.Fatal("a late key reversed cancellation")
				}
			} else if m.kind != "kindle-confirm" || !slices.Equal(m.kindleConfig.Devices, cfg.Devices[:1]) {
				t.Fatal("a late key changed the confirmed recipients")
			}
		})
	}
}

func TestKindleDeviceManagerRepairsDraft(t *testing.T) {
	for _, tc := range []struct {
		name      string
		breakList func([]zlib.KindleDevice)
		keys      []string
	}{
		{"defaults", func(ds []zlib.KindleDevice) { ds[0].Default = false }, []string{"space"}},
		{"duplicate ID", func(ds []zlib.KindleDevice) { ds[1].ID = ds[0].ID }, []string{"down", "enter", "tab", "tab", "tab", "space", "ctrl+s"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ZLIB_DATA_DIR", t.TempDir())
			bad := namedKindles()
			tc.breakList(bad.Devices)
			data, err := json.Marshal(bad)
			if err != nil {
				t.Fatal(err)
			}
			path := config.KindleConfigPath()
			if err = os.WriteFile(path, data, 0600); err != nil {
				t.Fatal(err)
			}
			m, err := newStandaloneShellCommand("/kindle config")
			if err != nil {
				t.Fatal(err)
			}
			step := func(k string) { m, _ = shellStep(m, key(k)) }
			step("ctrl+d")
			if page, ok := m.page.(settingsModel); !ok || page.page != "kindle-devices" || page.message == "" {
				t.Fatal("missing editable list or validation message")
			}
			if b, err := os.ReadFile(path); err != nil || !bytes.Equal(data, b) {
				t.Fatal("opening editor modified settings")
			}
			for _, k := range tc.keys {
				step(k)
			}
			got, err := config.LoadKindleConfig()
			if err != nil || got.Validate() != nil || len(got.Devices) != 2 {
				t.Fatalf("repair failed: %v", err)
			}
			want := namedKindles()
			if tc.name == "duplicate ID" {
				want.Devices[1].ID = got.Devices[1].ID
			}
			if !got.Equal(want) {
				t.Fatal("repair changed other settings")
			}
		})
	}
}
