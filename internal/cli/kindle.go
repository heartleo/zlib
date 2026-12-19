package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/heartleo/zlib/internal/config"
	"github.com/heartleo/zlib/internal/zlib"
	"github.com/spf13/cobra"
)

const kindleSMTPPasswordEnv = "ZLIB_SMTP_PWD"
const defaultKindleSMTPHost = "smtp.gmail.com"
const defaultKindleSMTPPort = 587

// Kindle-supported file extensions for the file picker.
var kindleAllowedTypes = []string{".epub", ".pdf", ".txt", ".doc", ".docx", ".html", ".htm", ".rtf", ".jpg", ".jpeg", ".png", ".bmp", ".gif"}

var kindleCmd = &cobra.Command{
	Use:   "kindle",
	Short: "Pick a file and send it to Kindle",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runStandaloneShellCommand("/kindle")
	},
}

var kindleConfigCmd = &cobra.Command{
	Use:   "config",
	Short: "Set up Kindle delivery",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runStandaloneShellCommand("/kindle config")
	},
}

var kindleSendCmd = &cobra.Command{
	Use:   "send [file]",
	Short: "Send a file to Kindle",
	Long:  "Send a local file to Kindle. Without a file, open the file picker.",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if isInteractive() {
			if len(args) == 0 {
				return runStandaloneShellCommand("/kindle send")
			}
			path, err := expandTilde(args[0])
			if err != nil {
				return err
			}
			return runStandaloneShellCommand("/kindle send " + path)
		}
		var filePath string
		if len(args) > 0 {
			expanded, err := expandTilde(args[0])
			if err != nil {
				return err
			}
			filePath = expanded
		} else {
			selected, accepted, err := chooseKindleFile()
			if err != nil {
				return err
			}
			if !accepted {
				return nil
			}
			filePath = selected
		}
		_, err := sendDownloadedFileToKindle(filePath, true)
		return err
	},
}

func init() {
	kindleCmd.AddCommand(kindleConfigCmd, kindleSendCmd)
}

// sendDownloadedFileToKindle emails filePath to the configured Kindle address
// and returns that address. With report it shows the spinner on a terminal
// and prints the outcome on stdout; without it (--json) stdout stays free for
// the caller's document and progress and errors go to stderr.
func sendDownloadedFileToKindle(filePath string, report bool) (string, error) {
	cfg, password, err := kindleDeliverySettings()
	if err != nil {
		return "", err
	}

	// Run the spinner UI on a terminal; send directly otherwise so the
	// command still works (and exits) when driven by a script or pipe.
	if report && isInteractive() {
		result, err := tea.NewProgram(newKindleSendModel(filePath, cfg, password)).Run()
		if err != nil {
			return "", err
		}
		sm := result.(kindleSendModel)
		if sm.checked {
			fmt.Fprintln(os.Stderr, kindleCheckPassed)
		}
		if sm.err != nil {
			return "", sm.err
		}
	} else {
		ctx := context.Background()
		check := cfg.ChecksEPUB(filePath)
		if check {
			lipgloss.Fprintln(os.Stderr, kindleChecking)
		}
		delivery, err := zlib.PrepareKindleDelivery(ctx, filePath, cfg, password)
		if err != nil {
			return "", err
		}
		if check {
			fmt.Fprintln(os.Stderr, kindleCheckPassed)
		}
		lipgloss.Fprintln(os.Stderr, kindleSending)
		if err := delivery.Send(ctx); err != nil {
			return "", err
		}
	}

	if report {
		lipgloss.Fprintln(os.Stdout)
		lipgloss.Fprintf(os.Stdout, "%s Email sent to Kindle address: %s\n", colorGreen(symbolSuccess), colorCyan(cfg.To))
		lipgloss.Fprintf(os.Stdout, "%s Final delivery depends on Amazon approval and file compatibility.\n", colorFaint(symbolInfo))
	}
	return cfg.To, nil
}

const (
	kindleChecking    = "Checking EPUB content..."
	kindleCheckPassed = "EPUB content check passed"
	kindleSending     = "Sending to Kindle..."
)

func kindleDeliverySettings() (zlib.KindleConfig, string, error) {
	cfg, err := config.LoadKindleConfig()
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, "", fmt.Errorf("kindle config not found; run: zlib kindle config")
		}
		return cfg, "", fmt.Errorf("failed to load kindle config: %w", err)
	}
	password := os.Getenv(kindleSMTPPasswordEnv)
	if strings.TrimSpace(password) == "" {
		return cfg, "", fmt.Errorf("kindle smtp password not set; export %s", kindleSMTPPasswordEnv)
	}
	return cfg, password, nil
}

// sendFileToKindlePlain sends filePath via SMTP without writing to stdout or
// stderr, keeping stdio clean for MCP JSON-RPC frames.
func sendFileToKindlePlain(ctx context.Context, filePath string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	cfg, password, err := kindleDeliverySettings()
	if err != nil {
		return "", err
	}
	return cfg.To, zlib.SendToKindleContext(ctx, filePath, cfg, password)
}

// — Kindle attachment check and SMTP send —

var errKindleCheckCanceled = errors.New("EPUB check canceled before sending")

type kindleSendModel struct {
	width, height     int
	filePath          string
	cfg               zlib.KindleConfig
	password          string
	spinner           spinner.Model
	err               error
	done              bool
	checking, checked bool
}

type kindleCheckedMsg struct {
	delivery *zlib.KindleDelivery
	err      error
}

type kindleSendDoneMsg struct {
	err error
}

func newKindleSendModel(filePath string, cfg zlib.KindleConfig, password string) kindleSendModel {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(currentTheme.Accent)
	return kindleSendModel{
		filePath: filePath,
		cfg:      cfg,
		password: password,
		spinner:  s,
		checking: cfg.ChecksEPUB(filePath),
	}
}

func (m kindleSendModel) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, m.sendCmd())
}

func (m kindleSendModel) sendCmd() tea.Cmd {
	return func() tea.Msg {
		if m.checking {
			started := time.Now()
			delivery, err := zlib.PrepareKindleDelivery(context.Background(), m.filePath, m.cfg, m.password)
			// Keep fast checks visible without delaying scripts or blocking input.
			time.Sleep(500*time.Millisecond - time.Since(started))
			return kindleCheckedMsg{delivery: delivery, err: err}
		}
		err := zlib.SendToKindleContext(context.Background(), m.filePath, m.cfg, m.password)
		return kindleSendDoneMsg{err: err}
	}
}

func (m kindleSendModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil
	case errMsg:
		m.err = msg.err
		return m, tea.Quit
	case kindleCheckedMsg:
		// A check can finish after Ctrl+C, before the shell consumes tea.Quit.
		if !m.checking || m.err != nil {
			return m, nil
		}
		m.checking = false
		if msg.err != nil {
			m.err = msg.err
			return m, tea.Quit
		}
		m.checked = true
		return m, func() tea.Msg {
			return kindleSendDoneMsg{err: msg.delivery.Send(context.Background())}
		}
	case kindleSendDoneMsg:
		m.done, m.err = msg.err == nil, msg.err
		return m, tea.Quit
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			if m.checking {
				m.err = errKindleCheckCanceled
				return m, tea.Quit
			}
			m.err = fmt.Errorf("stopped waiting; email delivery may still complete")
			return m, tea.Quit
		}
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m kindleSendModel) View() tea.View {
	if m.err != nil {
		page := m.failurePage()
		page.width, page.height = m.width, m.height
		return page.View()
	}
	action := "stop waiting"
	if m.checking {
		action = "cancel"
	}
	return screenView(m.width, m.height, "Send to Kindle", bookCell(m.filePath), m.viewContent(), "To: "+bookCell(m.cfg.To), uiKey("ctrl+c", action))
}

func (m kindleSendModel) viewContent() string {
	if m.checking {
		return fmt.Sprintf("  %s %s\n", m.spinner.View(), kindleChecking)
	}
	sending := fmt.Sprintf("  %s %s\n", m.spinner.View(), kindleSending)
	if m.checked && (m.height == 0 || m.height >= 8) {
		return "  " + m.checkResult() + "\n" + sending
	}
	return sending
}

func (m kindleSendModel) checkResult() string {
	if !m.checked {
		return ""
	}
	return colorGreen(symbolSuccess) + " " + kindleCheckPassed
}

func (m kindleSendModel) successMessage() string {
	if m.checked {
		return "Email sent to Kindle · " + kindleCheckPassed
	}
	return "Email sent to Kindle"
}
