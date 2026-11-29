package config

import (
	"encoding/json"
	"os"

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
	data, err := os.ReadFile(path)
	if err != nil {
		return zlib.KindleConfig{}, err
	}
	var cfg zlib.KindleConfig
	return cfg, json.Unmarshal(data, &cfg)
}

func SaveKindleConfig(cfg zlib.KindleConfig) error {
	path, err := file("kindle.json")
	if err != nil {
		return err
	}
	return SaveKindleConfigTo(path, cfg)
}

func SaveKindleConfigTo(path string, cfg zlib.KindleConfig) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(path, data)
}
