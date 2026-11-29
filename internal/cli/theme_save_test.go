package cli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/heartleo/zlib/internal/config"
)

// Choosing a theme must not turn an unreadable config.json into a fresh one
// that holds only the theme: that drops the user's trusted mirrors.
func TestSavingAThemeKeepsAnUnreadableConfig(t *testing.T) {
	isolateConfigHome(t)
	t.Setenv(themeEnvVar, "")
	previous := currentTheme
	t.Cleanup(func() { currentTheme = previous })

	corrupt := []byte(`{"user_mirrors": ["https://mirror.example"`)
	if err := os.MkdirAll(filepath.Dir(config.ConfigPath()), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(config.ConfigPath(), corrupt, 0o600); err != nil {
		t.Fatal(err)
	}

	if err := themeCmd.RunE(themeCmd, []string{"solarized-dark"}); err == nil {
		t.Fatal("theme command succeeded on an unreadable config")
	}
	if err := saveTheme("solarized-dark"); err == nil {
		t.Fatal("saveTheme succeeded on an unreadable config")
	}
	if after, _ := os.ReadFile(config.ConfigPath()); string(after) != string(corrupt) {
		t.Fatalf("config.json was rewritten: %q", after)
	}
}
