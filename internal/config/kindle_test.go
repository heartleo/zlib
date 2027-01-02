package config

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/heartleo/zlib/internal/zlib"
)

func TestKindleLegacyFileStaysIntactUntilEdited(t *testing.T) {
	path := filepath.Join(t.TempDir(), "kindle.json")
	const legacy = `{"to":"reader@kindle.com","from":"user@example.com","smtp_host":"smtp.example.com","smtp_port":465,"check_content":true}`
	if err := os.WriteFile(path, []byte(legacy), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadKindleConfigFrom(path)
	if err != nil {
		t.Fatal(err)
	}
	want := zlib.KindleDevice{ID: "legacy", Name: "Kindle", Email: "reader@kindle.com", Default: true}
	devices, err := cfg.DeviceList()
	if err != nil || !slices.Equal(devices, []zlib.KindleDevice{want}) || cfg.To != want.Email || len(cfg.Devices) != 0 {
		t.Fatalf("legacy settings: %v, %v, %v", cfg, devices, err)
	}
	selected, err := cfg.SelectDevices(nil)
	if err != nil || selected.To != want.Email || selected.Validate() != nil {
		t.Fatalf("legacy delivery: %v, %v", selected, err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != legacy {
		t.Fatalf("legacy file changed: %s, %v", data, err)
	}
	cfg.To = ""
	cfg.Devices = append(devices, zlib.KindleDevice{ID: zlib.NewKindleDeviceID(), Name: "Office", Email: "office@example.com"})
	if err := SaveKindleConfigTo(path, cfg); err != nil {
		t.Fatal(err)
	}
	selected, err = cfg.SelectDevices([]string{cfg.Devices[1].ID})
	if err != nil {
		t.Fatal(err)
	}
	if err := SaveKindleConfigTo(path, selected); err == nil {
		t.Fatal("one-time selection persisted")
	}
	bad := cfg.Clone()
	bad.Devices[1].Name = bad.Devices[0].Name
	if err := SaveKindleConfigTo(path, bad); err == nil {
		t.Fatal("invalid devices persisted")
	}
	got, err := LoadKindleConfigFrom(path)
	if err != nil || !got.Equal(cfg) || !got.CheckContent {
		t.Fatalf("saved settings: %v, %v", got, err)
	}
}

func TestKindleRejectsConflictingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "kindle.json")
	const data = `{"to":"reader@kindle.com","devices":[{"id":"one","name":"Office","email":"office@example.com","default":true}]}`
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	if cfg, err := LoadKindleConfigFrom(path); err == nil || !cfg.IsZero() {
		t.Fatalf("conflicting sources: %v, %v", cfg, err)
	}
}
