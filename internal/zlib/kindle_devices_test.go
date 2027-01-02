package zlib

import (
	"fmt"
	"strings"
	"testing"
)

func kindleDevicesConfig(port int) KindleConfig {
	cfg := kindleTestConfig(port, SMTPSecurityTLS)
	cfg.To = ""
	cfg.Devices = []KindleDevice{
		{ID: "d1", Name: "Paper", Email: "paper@example.com", Default: true},
		{ID: "d2", Name: "Travel", Email: "travel@example.com"},
		{ID: "d3", Name: "Office", Email: "office@example.com", Default: true},
	}
	return cfg
}

func TestKindleDeviceSelection(t *testing.T) {
	cfg := kindleDevicesConfig(465)
	original := cfg.Clone()
	if cfg.IsZero() || !original.Equal(cfg) || !(KindleConfig{Devices: []KindleDevice{}}).IsZero() {
		t.Fatal("incorrect empty or cloned settings comparison")
	}
	if devices, err := (KindleConfig{}).DeviceList(); err != nil || len(devices) != 0 {
		t.Fatalf("empty settings: %v, %v", devices, err)
	}
	if _, err := (KindleConfig{}).SelectDevices(nil); err == nil {
		t.Fatal("empty settings can send")
	}
	for _, tc := range []struct {
		ids  []string
		want string
	}{
		{nil, "paper@example.com, office@example.com"},
		{[]string{"d2"}, "travel@example.com"},
		{[]string{"d3", "d2"}, "travel@example.com, office@example.com"},
	} {
		selected, err := cfg.SelectDevices(tc.ids)
		if err != nil || selected.To != tc.want || selected.Validate() != nil {
			t.Fatalf("selection %v: %v, %v", tc.ids, selected, err)
		}
		again, err := selected.SelectDevices(nil)
		if err != nil || !selected.Equal(again) {
			t.Fatalf("selection lost on send: %v, %v", again, err)
		}
		selected.Devices[0].Name = "Different"
		if !cfg.Equal(original) || selected.Equal(again) {
			t.Fatal("selection aliases saved settings or another selection")
		}
		selected.Devices[0].Email = "changed@example.com"
		if selected.Validate() == nil {
			t.Fatal("selection with stale To was accepted")
		}
	}
	for _, ids := range [][]string{{}, {"D1"}, {"d1", "d1"}, {"d1", "missing"}, {" d1"}} {
		if _, err := cfg.SelectDevices(ids); err == nil {
			t.Errorf("accepted selection %q", ids)
		}
	}
	cfg.Devices[1].Name = "Changed"
	if cfg.Equal(original) || original.Devices[1].Name != "Travel" {
		t.Fatal("clone aliases saved settings")
	}
}

func TestKindleDeviceValidation(t *testing.T) {
	cfg := kindleDevicesConfig(465)
	for _, tc := range []struct {
		name   string
		change func(*KindleConfig)
	}{
		{"both", func(c *KindleConfig) { c.To = "reader@kindle.com" }},
		{"missing ID", func(c *KindleConfig) { c.Devices[1].ID = "" }},
		{"bad ID", func(c *KindleConfig) { c.Devices[1].ID = "d 1" }},
		{"duplicate ID", func(c *KindleConfig) { c.Devices[1].ID = "d1" }},
		{"duplicate name", func(c *KindleConfig) { c.Devices[1].Name = "PAPER" }},
		{"duplicate email", func(c *KindleConfig) { c.Devices[1].Email = "PAPER@example.com" }},
		{"empty name", func(c *KindleConfig) { c.Devices[1].Name = " " }},
		{"long name", func(c *KindleConfig) { c.Devices[1].Name = strings.Repeat("ä", 65) }},
		{"unsafe name", func(c *KindleConfig) { c.Devices[1].Name = "X\x1b[2J" }},
		{"bidi", func(c *KindleConfig) { c.Devices[1].Name = "X\u202ey" }},
		{"display address", func(c *KindleConfig) { c.Devices[1].Email = "X <test@example.com>" }},
		{"address list", func(c *KindleConfig) { c.Devices[1].Email = "test@example.com,user@example.com" }},
		{"empty email", func(c *KindleConfig) { c.Devices[1].Email = "" }},
		{"no default", func(c *KindleConfig) { c.Devices[0].Default, c.Devices[2].Default = false, false }},
		{"legacy injection", func(c *KindleConfig) { c.Devices = nil; c.To = "reader@kindle.com\r\nBcc: user@example.com" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bad := cfg.Clone()
			tc.change(&bad)
			if _, err := bad.DeviceList(); err == nil || bad.Validate() == nil {
				t.Fatal("invalid settings accepted")
			}
			if _, err := bad.SelectDevices(nil); err == nil {
				t.Fatal("invalid settings allowed selection")
			}
		})
	}
	cfg.From = "sender@example.com\r\nBcc: user@example.com"
	if err := cfg.Validate(); err == nil {
		t.Fatal("sender header injection accepted")
	}
}

func TestKindleMaxDevices(t *testing.T) {
	cfg := kindleDevicesConfig(465)
	cfg.Devices = nil
	for i := 0; i <= 15; i++ {
		cfg.Devices = append(cfg.Devices, KindleDevice{ID: NewKindleDeviceID(), Name: fmt.Sprintf("Reader %d", i), Email: fmt.Sprintf("reader%d@example.com", i), Default: true})
		if err := cfg.Validate(); (err == nil) != (i < 15) {
			t.Fatalf("%d devices: %v", len(cfg.Devices), err)
		}
	}
}
