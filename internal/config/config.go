package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"
)

// Config stores global CLI preferences.
type Config struct {
	Theme          string `json:"theme,omitempty"`
	LastLoginEmail string `json:"last_login_email,omitempty"`
	// UserMirrors are HTTPS origins the user trusts with their login in
	// addition to the built-in Z-Library domains.
	UserMirrors []string `json:"user_mirrors,omitempty"`
}

// ConfigPath is where config.json lives, for messages. Loading and saving
// report a missing home directory instead of using this path.
func ConfigPath() string { return shownPath("config.json") }

func LoadConfig() (Config, error) {
	path, err := file("config.json")
	if err != nil {
		return Config{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	var c Config
	return c, json.Unmarshal(data, &c)
}

var configMu sync.Mutex

// UpdateConfig rewrites config.json with change applied, keeping every other
// field. A missing file starts empty. A file that exists but cannot be read is
// an error and is left alone: writing back only the changed field would erase
// the trusted mirrors and the rest of what the file holds.
func UpdateConfig(change func(*Config)) error {
	configMu.Lock()
	defer configMu.Unlock()
	c, err := LoadConfig()
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("could not read %s: %w", ConfigPath(), err)
	}
	change(&c)
	return SaveConfig(c)
}

func SaveConfig(c Config) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	path, err := file("config.json")
	if err != nil {
		return err
	}
	return writeFileAtomic(path, data)
}
