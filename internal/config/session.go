package config

import (
	"encoding/json"
	"errors"
	"os"
)

type Session struct {
	Cookies map[string]string `json:"cookies"`
	Domain  string            `json:"domain"`
	Mode    string            `json:"mode,omitempty"`
}

// SessionPath is where session.json lives, for messages. Loading, saving and
// removing report a missing home directory instead of using this path.
func SessionPath() string { return shownPath("session.json") }

func LoadSession() (Session, error) {
	path, err := file("session.json")
	if err != nil {
		return Session{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Session{}, err
	}
	var s Session
	return s, json.Unmarshal(data, &s)
}

// RemoveSession deletes the saved session and reports whether a file existed.
func RemoveSession() (bool, error) {
	path, err := file("session.json")
	if err != nil {
		return false, err
	}
	err = os.Remove(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

func SaveSession(s Session) error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	path, err := file("session.json")
	if err != nil {
		return err
	}
	return writeFileAtomic(path, data)
}
