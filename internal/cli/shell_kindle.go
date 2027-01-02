package cli

import (
	"errors"
	"fmt"
	"net/textproto"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/heartleo/zlib/internal/config"
	"github.com/heartleo/zlib/internal/zlib"
)

func (m *shellModel) openKindle(arg string) tea.Cmd {
	if arg == "config" {
		cfg, err := config.LoadKindleDraft()
		if err != nil && !os.IsNotExist(err) {
			m.setError(err.Error())
			return nil
		}
		if len(cfg.Devices) > 0 {
			return m.dispatch("/config kindle")
		}
		if cfg.SMTPHost == "" {
			cfg.SMTPHost = defaultKindleSMTPHost
		}
		if cfg.SMTPPort == 0 {
			cfg.SMTPPort = defaultKindleSMTPPort
		}
		m.kindleConfig = cfg
		form := newInlineForm("Kindle settings · Ctrl+D devices", "Save", []formField{
			{label: "Kindle address", value: cfg.To},
			{label: "From address", value: cfg.From},
			{label: "SMTP host", value: cfg.SMTPHost},
			{label: "SMTP port", value: strconv.Itoa(cfg.SMTPPort)},
			{label: "SMTP security", value: cfg.SMTPSecurity, hint: "tls (SSL/TLS) or starttls; empty follows the port"},
			{label: settingLabels[kindleCheckKey], checkbox: true, checked: cfg.CheckContent},
		})
		form.validate = func(fields []formField) error {
			draft, err := shellKindleConfig(fields)
			if err != nil {
				return err
			}
			return draft.Validate()
		}
		return m.open("kindle-config", form)
	}
	if path, ok := strings.CutPrefix(arg, "send "); ok {
		path = strings.TrimSpace(path)
		if strings.HasPrefix(path, "\"") {
			if !strings.HasSuffix(path, "\"") || len(path) < 2 {
				m.setError("Close the quoted file path")
				return nil
			}
			path = path[1 : len(path)-1]
		}
		if path == "" {
			m.setError("Use /kindle send <file>")
			return nil
		}
		if info, err := os.Stat(path); err != nil || info.IsDir() {
			m.setError("File not found: " + path)
			return nil
		}
		return m.confirmKindle(path)
	}
	if arg != "" && arg != "send" {
		m.setError("Use /kindle send <file> or /kindle config")
		return nil
	}
	dir := filePickerStartDir()
	picker := newKindleFileModel(dir)
	cfg, err := config.LoadKindleConfig()
	picker.confirmAfterSelection = err == nil && len(cfg.Devices) > 0
	return m.open("kindle-file", picker)
}

func (m *shellModel) manageKindleDevices() tea.Cmd {
	form := m.page.(inlineForm)
	draft, err := shellKindleConfig(form.fields)
	if err != nil || !draft.Equal(m.kindleConfig) {
		form.message = "Save or discard these edits before managing devices"
		m.page = form
		return nil
	}
	cmd := m.dispatch("/config kindle")
	if settings, ok := m.page.(settingsModel); ok {
		settings.openKindleDevices()
		m.page = settings
	}
	return cmd
}

func kindleConfirmationNote(path string) string {
	if cfg, err := config.LoadKindleConfig(); err == nil && cfg.ChecksEPUB(path) {
		return "EPUB content check enabled"
	}
	return "Send this file using your saved Kindle settings."
}

func (m *shellModel) confirmKindle(path string) tea.Cmd {
	return m.chooseKindle(path, true)
}

// The quick-send shortcut and the file picker already authorize legacy
// delivery. Multiple recipients always need an explicit selection.
func (m *shellModel) sendKindle(path string) tea.Cmd {
	return m.chooseKindle(path, false)
}

func (m *shellModel) chooseKindle(path string, confirm bool) tea.Cmd {
	m.kindlePath = path
	cfg, err := config.LoadKindleConfig()
	m.kindleSetupErr = err
	if err == nil && len(cfg.Devices) > 1 {
		return m.open("kindle-recipients", newKindleRecipientPicker(cfg, path))
	}
	m.kindleConfig = cfg
	if err == nil && (cfg.To != "" || len(cfg.Devices) > 0) {
		m.kindleConfig, m.kindleSetupErr = cfg.SelectDevices(nil)
	}
	if confirm {
		return m.openKindleConfirmation()
	}
	return m.startKindleSend()
}

func (m *shellModel) openKindleConfirmation() tea.Cmd {
	cfg := m.kindleConfig
	note := "Send this file using your saved Kindle settings."
	if len(cfg.Devices) > 0 {
		note = "To " + kindleNameList(cfg.Devices)
	}
	if cfg.ChecksEPUB(m.kindlePath) {
		note = "EPUB content check enabled · " + note
	}
	title := "Send to Kindle?"
	if len(cfg.Devices) > 1 {
		title = fmt.Sprintf("Send to %d Kindle devices?", len(cfg.Devices))
	}
	return m.open("kindle-confirm", shellConfirm{title: title, detail: filepath.Base(m.kindlePath), action: "Send", note: note})
}

func (m *shellModel) kindleDone(page kindleSendModel) tea.Cmd {
	if page.err != nil {
		m.commandErr = page.err
		return m.open("kindle-error", page.failurePage())
	}
	if m.deliveryReturn != nil {
		m.deliveryReturn.completeOffset = 0
		message := page.successMessage()
		if len(page.cfg.Devices) > 0 {
			message += " · " + kindleNameList(page.cfg.Devices)
		}
		return m.returnToDownloadCompletion(noticeSuccess, message)
	}
	path, _ := filepath.Abs(page.filePath)
	to := bookCell(page.cfg.To)
	if len(page.cfg.Devices) > 0 {
		var lines []string
		for _, d := range page.cfg.Devices {
			lines = append(lines, bookCell(d.Name+" · "+d.Email))
		}
		to = strings.Join(lines, "\n")
	}
	m.openInfo(page.successMessage(), "File\n"+bookCell(path)+"\n\nTo\n"+to)
	return nil
}

func (m kindleSendModel) failurePage() shellErrorModel {
	page := shellErrorModel{
		title:          "Kindle send failed",
		subtitle:       bookCell(m.filePath),
		detail:         m.err.Error(),
		kindleProgress: m.checkResult(),
	}
	var smtpErr *textproto.Error
	var recipients *zlib.KindleRecipientError
	switch {
	case errors.As(m.err, &recipients):
		page.heading = "Send to Kindle"
		if len(recipients.Accepted) > 0 {
			page.title = "Kindle email partially accepted"
			page.note = "Only resend to rejected devices."
		}
	case errors.Is(m.err, zlib.ErrKindleContent):
		page.heading = "Send to Kindle"
		page.title = "EPUB content check failed. Email not sent."
		page.detail = strings.TrimPrefix(page.detail, zlib.ErrKindleContent.Error()+" ")
	case errors.Is(m.err, errKindleCheckCanceled):
		page.heading = "Send to Kindle"
		page.title = "EPUB check canceled"
		page.detail = "Email not sent."
	case errors.Is(m.err, zlib.ErrSMTPProxy):
		page.heading = "Send to Kindle"
		page.note = "Email not sent. Check proxy settings and access to the SMTP port."
	case zlib.IsSMTPDialError(m.err):
		page.heading = "Send to Kindle"
		page.note = "Email not sent. Check the SMTP host, port and network connection."
	case errors.As(m.err, &smtpErr) && smtpErr.Code == 535:
		page.heading = "Send to Kindle"
		page.note = "Email not sent. Check the sender address and SMTP password."
	case m.cfg.ChecksEPUB(m.filePath) && !m.checked:
		page.heading = "Send to Kindle"
		page.note = "Email not sent."
	}
	return page
}

func shellKindleConfig(fields []formField) (zlib.KindleConfig, error) {
	port, err := strconv.Atoi(strings.TrimSpace(fields[3].value))
	if err != nil {
		return zlib.KindleConfig{}, fmt.Errorf("invalid SMTP port")
	}
	security := strings.ToLower(strings.TrimSpace(fields[4].value))
	return zlib.KindleConfig{To: fields[0].value, From: fields[1].value, SMTPHost: fields[2].value, SMTPPort: port, SMTPSecurity: security, CheckContent: fields[5].checked}, nil
}
func (m *shellModel) saveKindle(fields []formField) tea.Cmd {
	cfg, err := shellKindleConfig(fields)
	if err == nil {
		err = cfg.Validate()
	}
	if err == nil {
		err = config.SaveKindleConfig(cfg)
	}
	if err != nil {
		if form, ok := m.page.(inlineForm); ok {
			form.accepted = false
			form.message = "Could not save Kindle settings: " + err.Error()
			m.page = form
		}
	} else {
		m.openInfo("Kindle settings saved", "Saved to\n"+bookCell(config.KindleConfigPath()))
	}
	return nil
}
func (m *shellModel) startKindleSend() tea.Cmd {
	cfg, path := m.kindleConfig, m.kindlePath
	err := m.kindleSetupErr
	if err == nil {
		err = cfg.Validate()
	}
	if err != nil {
		if m.deliveryReturn != nil {
			return m.returnToDownloadCompletion(noticeInfo, "Set up Kindle in /config kindle")
		}
		m.commandErr = err
		m.openInfo("Kindle setup required", "Set up delivery with zlib kindle config or /kindle config.")
		return nil
	}
	password := os.Getenv(kindleSMTPPasswordEnv)
	if strings.TrimSpace(password) == "" {
		form := newInlineForm("SMTP password", "Save and send", []formField{{
			label: "SMTP password", hint: "Saved to ~/.config/zlib/.env", secret: true,
		}})
		form.validate = func(fields []formField) error {
			_, err := validateSetting(kindleSMTPPasswordEnv, fields[0].value)
			return err
		}
		return m.open("kindle-password", form)
	}
	return m.open("kindle-send", newKindleSendModel(path, cfg, password))
}

func saveKindleSMTPPassword(password string) error {
	store, err := newSettingsStore()
	if err != nil {
		return err
	}
	if err := store.save(kindleSMTPPasswordEnv, password); err != nil {
		return err
	}
	return os.Setenv(kindleSMTPPasswordEnv, password)
}
