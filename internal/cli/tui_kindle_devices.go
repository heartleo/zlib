package cli

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/heartleo/zlib/internal/zlib"
)

func kindleNameList(devices []zlib.KindleDevice) string {
	return bookCell(strings.Join(deviceNames(devices), ", "))
}

// A nil selection shows the saved defaults in Settings. An empty non-nil
// selection means that the user cleared every recipient for this send.
func kindleDeviceRows(list []zlib.KindleDevice, ids []string, cursor, w, h int) string {
	rows := max(1, h-6)
	start := max(0, cursor-rows+1)
	var lines []string
	for i := start; i < min(len(list), start+rows); i++ {
		d := list[i]
		checked := d.Default
		if ids != nil {
			checked = slices.Contains(ids, d.ID)
		}
		name := ansi.Truncate(bookCell(d.Name), max(8, (w-8)/2), "…")
		lines = append(lines, selectionRow(checkboxMark(checked)+" "+name+" · "+bookCell(d.Email), i == cursor, w))
	}
	return strings.Join(lines, "\n")
}

type kindleRecipientPicker struct {
	cfg                   zlib.KindleConfig
	path                  string
	ids                   []string
	cursor, width, height int
	message               string
	accepted, cancelled   bool
}

func newKindleRecipientPicker(cfg zlib.KindleConfig, path string) kindleRecipientPicker {
	p := kindleRecipientPicker{cfg: cfg, path: path, width: 80, height: 24}
	p.ids = make([]string, 0, len(cfg.Devices))
	for _, d := range cfg.Devices {
		if d.Default {
			p.ids = append(p.ids, d.ID)
		}
	}
	return p
}

func (p kindleRecipientPicker) Init() tea.Cmd { return nil }
func (p kindleRecipientPicker) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		p.width, p.height = msg.Width, msg.Height
	case tea.KeyPressMsg:
		// The shell may deliver more keys before it handles tea.Quit.
		// Once accepted, cfg only contains the selected devices.
		if p.accepted || p.cancelled {
			return p, nil
		}
		p.message = ""
		switch key := msg.String(); key {
		case "esc", "ctrl+c", "q":
			p.cancelled = true
			return p, tea.Quit
		case "space":
			id := p.cfg.Devices[p.cursor].ID
			p.ids = slices.Clone(p.ids)
			if i := slices.Index(p.ids, id); i >= 0 {
				p.ids = slices.Delete(p.ids, i, i+1)
			} else {
				p.ids = append(p.ids, id)
			}
		case "ctrl+a":
			all := len(p.ids) == len(p.cfg.Devices)
			p.ids = make([]string, 0, len(p.cfg.Devices))
			if !all {
				for _, d := range p.cfg.Devices {
					p.ids = append(p.ids, d.ID)
				}
			}
		case "enter":
			cfg, err := p.cfg.SelectDevices(p.ids)
			if err != nil {
				p.message = bookCell(err.Error())
				return p, nil
			}
			p.cfg, p.accepted = cfg, true
			return p, tea.Quit
		default:
			p.cursor = listCursor(key, p.cursor, len(p.cfg.Devices), max(1, p.height-6))
		}
	}
	return p, nil
}

func (p kindleRecipientPicker) View() tea.View {
	status := p.message
	if status == "" {
		status = fmt.Sprintf("%d of %d selected", len(p.ids), len(p.cfg.Devices))
		if p.cfg.ChecksEPUB(p.path) {
			status += " · EPUB content check enabled"
		}
	}
	body := kindleDeviceRows(p.cfg.Devices, p.ids, p.cursor, p.width, p.height)
	return screenView(p.width, p.height, "Send to Kindle · Choose devices", bookCell(filepath.Base(p.path)), body, status,
		uiKey("esc", "cancel"), uiKey("space", "toggle"), uiKey("enter", "continue"), uiKey("ctrl+a", "all / none"), uiKey("↑↓", "move"))
}
