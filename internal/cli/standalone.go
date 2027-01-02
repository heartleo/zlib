package cli

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/heartleo/zlib/internal/zlib"
)

// Standalone commands share shell pages and transitions, then exit on return.
func newStandaloneShellCommand(command string) (shellModel, error) {
	m := newShellModel()
	m.standalone = true
	m.standaloneTitle = "Kindle"
	if strings.HasPrefix(command, "/weread") {
		m.standaloneTitle = "WeRead"
	}
	if strings.HasPrefix(command, "/meta") {
		m.standaloneTitle = "Metadata"
	}
	m.dispatch(command)
	if m.page == nil && m.kind == "" {
		return m, fmt.Errorf("%s", m.status)
	}
	return m, nil
}

func runStandaloneShellCommand(command string) error {
	if !isInteractive() {
		// Only the Kindle commands have a plain form to suggest.
		if strings.HasPrefix(command, "/kindle") {
			return fmt.Errorf("this command requires a terminal; use zlib kindle send <file> for non-interactive delivery")
		}
		return fmt.Errorf("this command requires a terminal")
	}
	m, err := newStandaloneShellCommand(command)
	if err != nil {
		return err
	}
	return runStandaloneModel(m, strings.HasPrefix(command, "/meta"))
}

func standaloneKindlePicker(cfg zlib.KindleConfig, path string) shellModel {
	m := newShellModel()
	m.standalone, m.standaloneTitle = true, "Kindle"
	m.kindlePath = path
	m.open("kindle-recipients", newKindleRecipientPicker(cfg, path))
	return m
}

func runStandaloneModel(m shellModel, covers bool) error {
	var result tea.Model
	var err error
	if covers {
		result, err = runCoverProgram(m)
	} else {
		result, err = tea.NewProgram(m).Run()
	}
	if err != nil {
		return err
	}
	return result.(shellModel).commandErr
}
