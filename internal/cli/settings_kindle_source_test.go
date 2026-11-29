package cli

import "testing"

// Resetting the SMTP host or port saves the defaults so the file stays usable.
// A value equal to the default is still the default: labelling it as saved
// configuration says the reset did nothing.
func TestResettingKindleHostAndPortShowsTheDefaultSource(t *testing.T) {
	isolateConfigHome(t)
	m, err := newSettingsModel(t.Context(), testSettingsStore(t), "kindle")
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{kindleHostKey, kindlePortKey} {
		m.key = key
		m.save("")
		if got := m.value(key); got.Source != "Default" {
			t.Errorf("%s after a reset: source %q, value %q; want the default source", key, got.Source, got.Value)
		}
	}

	m.key = kindleHostKey
	m.save("smtp.example")
	if got := m.value(kindleHostKey); got.Source != "Kindle configuration" {
		t.Errorf("a custom host is labelled %q", got.Source)
	}
}
