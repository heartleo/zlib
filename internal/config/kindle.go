package config

import (
	"encoding/json"
	"errors"

	"github.com/heartleo/zlib/internal/zlib"
)

// KindleConfigPath is where kindle.json lives, for messages and for callers
// that pass it on. Loading and saving through the default location report a
// missing home directory instead of using this path.
func KindleConfigPath() string { return shownPath("kindle.json") }

func LoadKindleConfig() (zlib.KindleConfig, error) {
	path, err := file("kindle.json")
	if err != nil {
		return zlib.KindleConfig{}, err
	}
	return LoadKindleConfigFrom(path)
}

func LoadKindleConfigFrom(path string) (zlib.KindleConfig, error) {
	cfg, err := LoadKindleDraftFrom(path)
	if err != nil {
		return zlib.KindleConfig{}, err
	}
	if _, err := cfg.DeviceList(); err != nil {
		return zlib.KindleConfig{}, err
	}
	return cfg, nil
}

// LoadKindleDraft preserves invalid recipients for local repair. Delivery
// and integrations must use LoadKindleConfig instead.
func LoadKindleDraft() (zlib.KindleConfig, error) {
	path, err := file("kindle.json")
	if err != nil {
		return zlib.KindleConfig{}, err
	}
	return LoadKindleDraftFrom(path)
}

func LoadKindleDraftFrom(path string) (zlib.KindleConfig, error) {
	data, err := readFile(path)
	if err != nil {
		return zlib.KindleConfig{}, err
	}
	var cfg zlib.KindleConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return zlib.KindleConfig{}, err
	}
	// Editing either source would silently discard the other.
	if cfg.To != "" && len(cfg.Devices) > 0 {
		return zlib.KindleConfig{}, errors.New("kindle settings cannot contain both to and devices")
	}
	return cfg, nil
}

func SaveKindleConfig(cfg zlib.KindleConfig) error {
	path, err := file("kindle.json")
	if err != nil {
		return err
	}
	return SaveKindleConfigTo(path, cfg)
}

func SaveKindleConfigTo(path string, cfg zlib.KindleConfig) error {
	// A one-time selection must never overwrite the full device list.
	if cfg.To != "" && len(cfg.Devices) != 0 {
		return errors.New("cannot save both Kindle to and devices")
	}
	if _, err := cfg.DeviceList(); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(path, data)
}
