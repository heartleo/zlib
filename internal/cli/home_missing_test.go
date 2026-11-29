package cli

import (
	"os"
	"testing"
)

// With no home directory every saved file used to resolve to a path relative
// to the working directory. Custom themes are read and written under it, so
// the failure must be an error, not a "~" directory in a project checkout.
func TestNothingIsWrittenToTheWorkingDirectoryWithoutAHome(t *testing.T) {
	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "")
	t.Chdir(t.TempDir())

	if err := saveCustomTheme("reading-light", "github", themes["github"]); err == nil {
		t.Error("a custom theme was saved without a home directory")
	}
	if err := validateCustomThemeName("reading-light"); err == nil {
		t.Error("a custom theme name was accepted without a home directory")
	}
	if _, err := newSettingsStore(); err == nil {
		t.Error("the settings store opened without a home directory")
	}
	if removed, err := clearSavedSession(); err == nil || removed {
		t.Errorf("logout without a home directory: removed %v, err %v", removed, err)
	}

	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		t.Errorf("%q was created in the working directory", e.Name())
	}
}
