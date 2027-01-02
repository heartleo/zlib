package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http/httptest"
	"net/textproto"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/heartleo/zlib/internal/config"
	"github.com/heartleo/zlib/internal/zlib"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func namedKindles() zlib.KindleConfig {
	return zlib.KindleConfig{Devices: []zlib.KindleDevice{
		{ID: "first", Name: "Home", Email: "home@example.org", Default: true},
		{ID: "second", Name: "Travel", Email: "travel@example.org"},
	}, From: "sender@example.org", SMTPHost: "smtp.example.org", SMTPPort: 465}
}

func runDeviceCommand(t *testing.T, wantOK bool, args ...string) string {
	t.Helper()
	var out bytes.Buffer
	c := newKindleDevicesCommand()
	c.SetArgs(args)
	c.SetOut(&out)
	c.SetErr(&out)
	err := c.Execute()
	if (err == nil) != wantOK {
		t.Fatalf("%v: %v %s", args, err, &out)
	}
	return out.String()
}

func TestKindleDeviceCommands(t *testing.T) {
	t.Setenv("ZLIB_DATA_DIR", t.TempDir())
	run := func(wantOK bool, args ...string) string { t.Helper(); return runDeviceCommand(t, wantOK, args...) }
	list := func() []zlib.KindleDevice {
		t.Helper()
		var ds []zlib.KindleDevice
		if err := json.Unmarshal([]byte(run(true, "--json")), &ds); err != nil {
			t.Fatal(err)
		}
		return ds
	}
	run(true, "add", "--name", "Home", "--email", "home@example.org")
	run(true, "add", "--name", "Travel bag", "--email", "travel@example.org")
	ds := list()
	if len(ds) != 2 || !ds[0].Default || ds[1].Default || ds[0].ID == ds[1].ID || ds[1].ID == "" {
		t.Fatal(ds)
	}
	run(false, "edit", "Home", "--reset-id")
	run(false, "remove", "Home")
	run(false, "edit", "Travel bag", "--name", "home")
	run(false, "edit", "Home", "--default=false")
	run(false, "add", "--name", "Work", "--email", "travel@example.org")
	if !slices.Equal(ds, list()) {
		t.Fatal("failed change persisted")
	}
	run(true, "edit", "Travel bag", "--name", "Office", "--default", "--email", "office@example.org")
	if got := list(); got[1].ID != ds[1].ID || got[1].Email != "office@example.org" || got[1].Name != "Office" || !got[1].Default {
		t.Fatal(got)
	}
	run(true, "remove", ds[0].ID)
	run(false, "remove", "Office")
	if got := list(); len(got) != 1 || got[0].ID != ds[1].ID {
		t.Fatal(got)
	}
}

func TestKindlePlanFreezesSelection(t *testing.T) {
	t.Setenv("ZLIB_DATA_DIR", t.TempDir())
	t.Setenv(kindleSMTPPasswordEnv, "fixture")
	cfg := namedKindles()
	if err := config.SaveKindleConfig(cfg); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		s    kindleSelection
		want string
	}{
		{kindleSelection{}, "home@example.org"},
		{kindleSelection{keys: []string{"Travel"}}, "travel@example.org"},
		{kindleSelection{keys: []string{"second", "Home"}}, "home@example.org, travel@example.org"},
		{kindleSelection{all: true}, "home@example.org, travel@example.org"},
		{kindleSelection{ids: []string{}}, ""},
		{kindleSelection{ids: []string{"Travel"}}, ""},
		{kindleSelection{keys: []string{"other@example.org"}}, ""},
		{kindleSelection{keys: []string{"first", "Home"}}, ""},
	} {
		p, err := planKindle(tc.s)
		if (err != nil) != (tc.want == "") || p.cfg.To != tc.want {
			t.Errorf("%v: %q, %v", tc.s, p.cfg.To, err)
		}
	}
	p, err := planKindle(kindleSelection{ids: []string{"second"}})
	if err != nil {
		t.Fatal(err)
	}
	cfg.Devices[1].Email = "changed@example.org"
	if err := config.SaveKindleConfig(cfg); err != nil {
		t.Fatal(err)
	}
	if p.cfg.To != "travel@example.org" {
		t.Fatal("selection changed")
	}
}

func TestKindleRecipientReports(t *testing.T) {
	cfg := namedKindles()
	p := kindlePlan{cfg: cfg}
	for _, n := range []int{0, 1} {
		err := fmt.Errorf("wrapped: %w", &zlib.KindleRecipientError{Accepted: cfg.Devices[:n], Rejected: cfg.Devices[n:]})
		r := p.result(err)
		if r.Sent || r.Partial != (n > 0) || len(r.Accepted) != n || len(r.Rejected) != 2-n || r.To != "" {
			t.Fatalf("%+v", r)
		}
		w := httptest.NewRecorder()
		send := webDelivery(func(context.Context, string) error { return err })
		send.deliver(w, httptest.NewRequest("POST", "/", nil), "fixture")
		if n == 0 {
			if w.Code != 502 || !strings.Contains(w.Body.String(), "kindle_rejected") {
				t.Fatal(w.Body.String())
			}
		} else {
			var actual kindleResult
			if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &actual) != nil || !actual.Partial || !slices.Equal(actual.Accepted, []string{"Home"}) || !slices.Equal(actual.Rejected, []string{"Travel"}) || strings.Contains(w.Body.String(), "@") {
				t.Fatal(w.Body.String())
			}
		}
	}
	if r := p.result(errors.New("connection lost")); r.Sent || r.Partial || len(r.Accepted) > 0 {
		t.Fatalf("unconfirmed: %+v", r)
	}
}

func TestMCPKindleDevices(t *testing.T) {
	t.Setenv("ZLIB_DATA_DIR", t.TempDir())
	t.Setenv(kindleSMTPPasswordEnv, "fixture")
	if err := config.SaveKindleConfig(namedKindles()); err != nil {
		t.Fatal(err)
	}
	session := connectMCPTestSession(t, mcpServerOptions{ReadOnly: true}, nil)
	res, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: "list_kindle_devices", Arguments: map[string]any{}})
	if err != nil || res.IsError {
		t.Fatalf("list devices: %v %v", res, err)
	}
	var result mcpKindleDevices
	decodeToolJSON(t, res, &result)
	raw, _ := json.Marshal(res)
	if len(result.Devices) != 2 || result.Devices[0].ID != "first" || !result.Devices[0].Default || result.Devices[1].Default || bytes.Contains(raw, []byte("@")) || bytes.Contains(raw, []byte("smtp.example.org")) {
		t.Fatalf("unexpected list: %s", raw)
	}
	ctx := context.WithValue(t.Context(), mcpOptionsKey{}, mcpServerOptions{DisableKindle: true})
	if _, _, err := handleMCPListKindleDevices(ctx, nil, mcpEmptyInput{}); err == nil {
		t.Error("disabled lookup")
	}
	for _, ids := range [][]string{{}, {"Travel"}, {"unknown"}, {"first", "first"}} {
		_, _, err := handleMCPDownloadBook(t.Context(), nil, mcpDownloadBookInput{ID: "1:abc", SendToKindle: true, KindleDeviceIDs: ids})
		if err == nil || !strings.Contains(err.Error(), "device") {
			t.Errorf("invalid selection reached download: %v", err)
		}
	}
}

func TestMCPConvertedKindleAddressStaysPrivate(t *testing.T) {
	t.Setenv("ZLIB_DATA_DIR", t.TempDir())
	t.Setenv(kindleSMTPPasswordEnv, "fixture")
	cfg := namedKindles()
	cfg.Devices = nil
	cfg.To = "reader@kindle.com"
	if err := config.SaveKindleConfig(cfg); err != nil {
		t.Fatal(err)
	}
	legacy, err := planKindle(kindleSelection{})
	if err != nil || legacy.result(nil).To != cfg.To || legacy.mcpResult(nil).To != cfg.To {
		t.Fatalf("legacy compatibility: %v", err)
	}
	cfg.Devices, err = cfg.DeviceList()
	if err != nil {
		t.Fatal(err)
	}
	cfg.To = ""
	cfg.Devices[0].Name = "Renamed"
	if err := config.SaveKindleConfig(cfg); err != nil {
		t.Fatal(err)
	}
	named, err := planKindle(kindleSelection{ids: []string{"legacy"}})
	if err != nil {
		t.Fatal(err)
	}
	r := named.mcpResult(nil)
	if r.To != "" || named.result(nil).To != "" || !slices.Equal(r.Accepted, []string{"Renamed"}) {
		t.Fatal("named device returned its address instead of only its name")
	}
}

func TestKindleLegacyTypoDoesNotBlockSettings(t *testing.T) {
	t.Setenv("ZLIB_DATA_DIR", t.TempDir())
	path := config.KindleConfigPath()
	const original = `{"to":"reader","from":"sender@example.org","smtp_host":"smtp.example.org","smtp_port":465}`
	if err := os.WriteFile(path, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	store, err := newSettingsStore()
	if err != nil {
		t.Fatal(err)
	}
	for _, page := range []string{"network", "domain", "kindle"} {
		m, err := newSettingsModel(t.Context(), store, page)
		if err != nil || m.kindle.To != "reader" {
			t.Fatalf("%s: %q, %v", page, m.kindle.To, err)
		}
		if _, err = m.kindle.SelectDevices(nil); err == nil {
			t.Fatal("invalid address allowed for delivery")
		}
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != original {
		t.Fatal("loading rewrote settings")
	}
	m, err := newStandaloneShellCommand("/kindle config")
	if err != nil {
		t.Fatal(err)
	}
	fields := m.page.(inlineForm).fields
	fields[0].value = "reader@kindle.com"
	m.saveKindle(fields)
	got, err := config.LoadKindleConfig()
	if err != nil || got.To != fields[0].value || got.Validate() != nil {
		t.Fatalf("repair failed: %v, %v", got, err)
	}
}

func TestStandaloneListShortcutDefersMultiDeviceDelivery(t *testing.T) {
	t.Setenv("ZLIB_DATA_DIR", t.TempDir())
	t.Setenv(kindleSMTPPasswordEnv, "fixture")
	cfg := namedKindles()
	cfg.Devices[1].Default = true
	if err := config.SaveKindleConfig(cfg); err != nil {
		t.Fatal(err)
	}
	p, err := planKindleDelivery(kindleSelection{}, true)
	if err != nil || p.chooseFrom == nil || !p.cfg.IsZero() || !cfg.Equal(*p.chooseFrom) {
		t.Fatalf("shortcut bypassed picker, selected %d recipients, err %v", len(p.cfg.Devices), err)
	}
	path := t.TempDir() + "/book.epub"
	if err := os.WriteFile(path, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	picker := standaloneKindlePicker(*p.chooseFrom, path)
	confirm, cmd := shellStep(picker, key("enter"))
	confirm, _ = shellStep(confirm, cmd())
	if confirm.kind != "kindle-confirm" || confirm.kindlePath != path || len(confirm.kindleConfig.Devices) != 2 {
		t.Fatal("missing confirmation")
	}
	cancel, cmd := shellStep(picker, key("esc"))
	cancel, quit := shellStep(cancel, cmd())
	if cancel.kind != "" || quit == nil || cancel.commandErr != nil {
		t.Fatal("shortcut did not cancel")
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != "fixture" {
		t.Fatal("cancel lost download")
	}
	explicit, err := planKindleDelivery(kindleSelection{keys: []string{"Home"}}, true)
	if err != nil || explicit.chooseFrom != nil || len(explicit.cfg.Devices) != 1 {
		t.Fatal("explicit selection changed")
	}
	plain, err := planKindle(kindleSelection{})
	if err != nil || plain.chooseFrom != nil || len(plain.cfg.Devices) != 2 {
		t.Fatal("batch defaults changed")
	}
}

func TestMCPKindleSMTPReplyStaysPrivate(t *testing.T) {
	p := kindlePlan{cfg: namedKindles()}
	for _, code := range []int{421, 535, 554} {
		reply := &textproto.Error{Code: code, Msg: "failure for " + p.cfg.Devices[0].Email}
		err := fmt.Errorf("%w: %s: %w", zlib.ErrSMTPSend, p.cfg.SMTPHost, reply)
		for _, r := range []*kindleResult{p.mcpResult(err), p.result(err)} {
			if r.Sent || r.Partial || !strings.Contains(r.Error, fmt.Sprint(code)) || strings.Contains(r.Error, "@") || strings.Contains(r.Error, p.cfg.SMTPHost) {
				t.Errorf("exposed private server reply or lost SMTP code %d", code)
			}
		}
	}
}

func TestNamedKindleResultOmitsAddresses(t *testing.T) {
	t.Setenv("ZLIB_DATA_DIR", t.TempDir())
	t.Setenv(kindleSMTPPasswordEnv, "fixture")
	if err := config.SaveKindleConfig(namedKindles()); err != nil {
		t.Fatal(err)
	}
	for _, sel := range []kindleSelection{{keys: []string{"Travel"}}, {all: true}} {
		p, err := planKindle(sel)
		if err != nil {
			t.Fatal(err)
		}
		r := p.result(nil)
		for _, value := range []any{r, downloadResult{Kindle: r}, p.mcpResult(nil)} {
			data, err := json.Marshal(value)
			if err != nil || bytes.Contains(data, []byte("@")) || bytes.Contains(data, []byte(`"to":`)) || !bytes.Contains(data, []byte(`"accepted":`)) {
				t.Errorf("%T: want names only for %d devices, err %v", value, len(p.cfg.Devices), err)
			}
		}
	}
}

func TestKindleDeviceRepair(t *testing.T) {
	for _, tc := range []struct {
		name    string
		corrupt func([]zlib.KindleDevice)
		fix     []string
	}{
		{"no default", func(ds []zlib.KindleDevice) { ds[0].Default = false }, []string{"edit", "Home", "--default"}},
		{"duplicate email", func(ds []zlib.KindleDevice) { ds[1].Email = ds[0].Email }, []string{"edit", "second", "--email", "travel@example.org"}},
		{"duplicate name", func(ds []zlib.KindleDevice) { ds[1].Name = ds[0].Name }, []string{"edit", "second", "--name", "Travel"}},
		{"duplicate ID", func(ds []zlib.KindleDevice) { ds[1].ID = ds[0].ID }, []string{"edit", "Travel", "--reset-id"}},
		{"invalid ID", func(ds []zlib.KindleDevice) { ds[1].ID = "" }, []string{"edit", "Travel", "--reset-id"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ZLIB_DATA_DIR", t.TempDir())
			t.Setenv(kindleSMTPPasswordEnv, "fixture")
			cfg := namedKindles()
			tc.corrupt(cfg.Devices)
			original, err := json.Marshal(cfg)
			if err != nil {
				t.Fatal(err)
			}
			path := config.KindleConfigPath()
			if err = os.WriteFile(path, original, 0600); err != nil {
				t.Fatal(err)
			}
			store, err := newSettingsStore()
			if err != nil {
				t.Fatal(err)
			}
			for _, page := range []string{"network", "download", "domain", "kindle"} {
				m, err := newSettingsModel(t.Context(), store, page)
				if err != nil || !m.kindle.Equal(cfg) {
					t.Errorf("%s: unreadable draft: %v", page, err)
				}
			}
			if _, err := planKindle(kindleSelection{}); err == nil {
				t.Fatal("invalid draft enabled a send")
			}
			if _, _, err := handleMCPListKindleDevices(t.Context(), nil, mcpEmptyInput{}); err == nil {
				t.Fatal("invalid devices advertised to MCP")
			}
			if config.SaveKindleConfig(cfg) == nil {
				t.Fatal("invalid draft saved")
			}
			var ds []zlib.KindleDevice
			if err := json.Unmarshal([]byte(runDeviceCommand(t, true, "--json")), &ds); err != nil || !slices.Equal(ds, cfg.Devices) {
				t.Fatal("draft not available for repair")
			}
			if tc.name == "duplicate ID" {
				if got := runDeviceCommand(t, false, "remove", "first"); !strings.Contains(got, "ambiguous") {
					t.Fatal(got)
				}
			}
			runDeviceCommand(t, false, "edit", "second", "--name", "Home")
			if data, err := os.ReadFile(path); err != nil || !bytes.Equal(data, original) {
				t.Fatal("read or failed repair rewrote the file")
			}
			runDeviceCommand(t, true, tc.fix...)
			got, err := config.LoadKindleConfig()
			if err != nil || got.Validate() != nil || len(got.Devices) != 2 {
				t.Fatalf("repair failed: %v", err)
			}
			want := namedKindles()
			if tc.fix[2] == "--reset-id" {
				want.Devices[1].ID = got.Devices[1].ID
			}
			if !got.Equal(want) {
				t.Fatal("repair changed unrelated fields")
			}
		})
	}
}

func TestKindleUnreadableSettingsDoNotBlockOtherPages(t *testing.T) {
	t.Setenv("ZLIB_DATA_DIR", t.TempDir())
	store, err := newSettingsStore()
	if err != nil {
		t.Fatal(err)
	}
	for _, original := range []string{`{"devices":`, `{"to":"reader@kindle.com","devices":[{"id":"one"}]}`} {
		if err := os.WriteFile(store.kindle, []byte(original), 0600); err != nil {
			t.Fatal(err)
		}
		for _, page := range []string{"home", "network", "download", "domain"} {
			m, err := newSettingsModel(t.Context(), store, page)
			if err != nil {
				t.Fatal(err)
			}
			m.openKindleDevices()
			if m.page != page || m.message == "" || m.persistKindle(namedKindles()) {
				t.Fatal("allowed overwriting unreadable settings")
			}
		}
		runDeviceCommand(t, false, "add", "--name", "Other", "--email", "other@example.org")
		if b, err := os.ReadFile(store.kindle); err != nil || string(b) != original {
			t.Fatal("lost unreadable configuration")
		}
	}
}
