package config

import (
	"encoding/json"
	"errors"
	"os"
	"sync"

	"github.com/heartleo/zlib/internal/weread"
)

var wereadMu sync.Mutex

// WeReadPath is where WeRead credentials are saved.
func WeReadPath() string { return shownPath("weread.json") }

// LoadWeRead returns the saved WeRead credentials. A missing file reports
// weread.ErrNotLoggedIn.
func LoadWeRead() (weread.Credentials, error) {
	path, err := file("weread.json")
	if err != nil {
		return weread.Credentials{}, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return weread.Credentials{}, weread.ErrNotLoggedIn
	}
	if err != nil {
		return weread.Credentials{}, err
	}
	var creds weread.Credentials
	if err := json.Unmarshal(data, &creds); err != nil {
		return weread.Credentials{}, err
	}
	if !creds.Valid() {
		return weread.Credentials{}, weread.ErrNotLoggedIn
	}
	return creds, nil
}

// SaveWeRead writes creds through a temporary file and a rename, so a
// concurrent reader (such as another MCP call) never sees a partial file.
func SaveWeRead(creds weread.Credentials) error {
	wereadMu.Lock()
	defer wereadMu.Unlock()
	return saveWeRead(creds)
}

// WeReadSaver only updates the login it loaded. Logout and replacement logins
// invalidate pending updates in this process.
func WeReadSaver(expected weread.Credentials) func(weread.Credentials) error {
	return func(next weread.Credentials) error {
		wereadMu.Lock()
		defer wereadMu.Unlock()
		current, err := LoadWeRead()
		if err != nil {
			return err
		}
		// The nickname is display text another command may refresh at any
		// time. Comparing it would reject a token refresh whose tokens are the
		// only valid ones, so the account and its tokens are what must match.
		sameLogin := current
		sameLogin.Name = expected.Name
		if sameLogin != expected {
			return errors.New("WeRead login changed; retry with the current account")
		}
		if next.Name == expected.Name {
			next.Name = current.Name // this save did not touch it: keep the newer one
		}
		if err := saveWeRead(next); err != nil {
			return err
		}
		expected = next
		return nil
	}
}

func saveWeRead(creds weread.Credentials) error {
	data, err := json.MarshalIndent(creds, "", "  ")
	if err != nil {
		return err
	}
	path, err := file("weread.json")
	if err != nil {
		return err
	}
	return writeFileAtomic(path, data)
}

// RemoveWeRead deletes the saved credentials and reports whether a file
// existed.
func RemoveWeRead() (bool, error) {
	wereadMu.Lock()
	defer wereadMu.Unlock()
	path, err := file("weread.json")
	if err != nil {
		return false, err
	}
	err = os.Remove(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}
