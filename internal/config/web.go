package config

import (
	"encoding/json"
	"errors"
	"os"
)

func webPath(name string) (string, error) {
	if name != "admin" && name != "preferences" && name != "favorites" {
		return "", os.ErrInvalid
	}
	return file("web-" + name + ".json")
}

func ReadWeb(name string, v any) error {
	path, err := webPath(name)
	if err != nil {
		return err
	}
	data, err := readFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

func SaveWeb(name string, v any) error {
	path, err := webPath(name)
	if err != nil {
		return err
	}
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return writeFileAtomic(path, b)
}
