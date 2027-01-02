package cli

import (
	"context"
	"errors"
	"fmt"
	"net/textproto"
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
var kindleAllowedTypes = zlib.KindleFormats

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
		selection := kindleFlags(cmd, "device", "all")
		jsonOut, _ := cmd.Flags().GetBool("json")
		if (selection.specified() || jsonOut) && len(args) == 0 {
			return &usageError{errors.New("a file path is required when using --device, --all or --json")}
		}
		if isInteractive() && !selection.specified() && !jsonOut {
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
		plan, err := planKindle(selection)
		if err == nil {
			err = plan.sendCLI(filePath, !jsonOut)
		}
		if jsonOut {
			if e := printJSON(plan.result(err)); e != nil {
				return e
			}
		}
		return err
	},
}

func init() {
	kindleSendCmd.Flags().StringArray("device", nil, "Send to a configured device name or ID (repeatable)")
	kindleSendCmd.Flags().Bool("all", false, "Send to all configured Kindle devices")
	kindleSendCmd.MarkFlagsMutuallyExclusive("device", "all")
	kindleSendCmd.Flags().Bool("json", false, "Report delivery as JSON")
	kindleCmd.AddCommand(kindleConfigCmd, kindleSendCmd, newKindleDevicesCommand())
}

// Freeze the recipients before a download so later settings edits cannot
// silently change where the book goes.
type kindlePlan struct {
	chooseFrom    *zlib.KindleConfig
	legacyAddress bool
	cfg           zlib.KindleConfig
	password      string
}

func planKindle(selection kindleSelection) (kindlePlan, error) {
	return planKindleDelivery(selection, false)
}

func planKindleDelivery(selection kindleSelection, shortcut bool) (kindlePlan, error) {
	cfg, err := config.LoadKindleConfig()
	if err != nil {
		if os.IsNotExist(err) {
			return kindlePlan{}, fmt.Errorf("kindle config not found; run: zlib kindle config")
		}
		return kindlePlan{}, fmt.Errorf("failed to load kindle config: %w", err)
	}
	// Interactive shortcuts must offer all devices, even when only one
	// is a default. The shell prompts for the password after confirmation.
	if shortcut && !selection.specified() && len(cfg.Devices) > 1 {
		return kindlePlan{chooseFrom: &cfg}, nil
	}
	password := os.Getenv(kindleSMTPPasswordEnv)
	if strings.TrimSpace(password) == "" {
		return kindlePlan{}, fmt.Errorf("kindle smtp password not set; export %s", kindleSMTPPasswordEnv)
	}
	selected, err := selection.resolve(cfg)
	if err != nil {
		return kindlePlan{}, err
	}
	return kindlePlan{cfg: selected, password: password, legacyAddress: cfg.To != ""}, selected.Validate()
}

func (p kindlePlan) result(err error) *kindleResult {
	return p.deliveryResult(err, error.Error)
}

func (p kindlePlan) deliveryResult(err error, formatError func(error) string) *kindleResult {
	r := &kindleResult{Sent: err == nil}
	var outcome *zlib.KindleRecipientError
	var reply *textproto.Error
	switch {
	case err == nil:
		// Older single-address clients use "to". Named sends report names only.
		if p.legacyAddress {
			r.To = p.cfg.To
		}
		r.Accepted = deviceNames(p.cfg.Devices)
	case errors.As(err, &outcome):
		r.Error = formatError(outcome)
		r.Accepted = deviceNames(outcome.Accepted)
		r.Rejected = deviceNames(outcome.Rejected)
		r.Partial = len(r.Accepted) > 0
	case errors.As(err, &reply):
		// SMTP replies can echo private addresses, even after RCPT succeeded.
		r.Error = fmt.Sprintf("Kindle SMTP delivery failed (code %d)", reply.Code)
	default:
		r.Error = formatError(err)
	}
	return r
}

func (p kindlePlan) sendCLI(filePath string, report bool) error {
	cfg, password := p.cfg, p.password
	// Run the spinner UI on a terminal; send directly otherwise so the
	// command still works (and exits) when driven by a script or pipe.
	if report && isInteractive() {
		result, err := tea.NewProgram(newKindleSendModel(filePath, cfg, password)).Run()
		if err != nil {
			return err
		}
		sm := result.(kindleSendModel)
		if sm.checked {
			fmt.Fprintln(os.Stderr, kindleCheckPassed)
		}
		if sm.err != nil {
			return sm.err
		}
	} else {
		ctx := context.Background()
		check := cfg.ChecksEPUB(filePath)
		if check {
			lipgloss.Fprintln(os.Stderr, kindleChecking)
		}
		delivery, err := zlib.PrepareKindleDelivery(ctx, filePath, cfg, password)
		if err != nil {
			return err
		}
		if check {
			fmt.Fprintln(os.Stderr, kindleCheckPassed)
		}
		lipgloss.Fprintln(os.Stderr, kindleSending)
		if err := delivery.Send(ctx); err != nil {
			return err
		}
	}

	if report {
		lipgloss.Fprintln(os.Stdout)
		lipgloss.Fprintf(os.Stdout, "%s SMTP accepted for %s\n", colorGreen(symbolSuccess), colorCyan(strings.Join(deviceNames(cfg.Devices), ", ")))
		lipgloss.Fprintf(os.Stdout, "%s Final delivery depends on Amazon approval and file compatibility.\n", colorFaint(symbolInfo))
	}
	return nil
}

const (
	kindleChecking    = "Checking EPUB content..."
	kindleCheckPassed = "EPUB content check passed"
	kindleSending     = "Sending to Kindle..."
)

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
