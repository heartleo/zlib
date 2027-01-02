package cli

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/heartleo/zlib/internal/zlib"
)

type kindleDeviceManager struct {
	list                      []zlib.KindleDevice
	editor                    *inlineForm
	adding, deleting, focused bool
}

func (m *settingsModel) openKindleDevices() {
	if m.kindleBlocked() {
		return
	}
	devices := m.kindle.DeviceDraft()
	m.returnPage, m.returnCursor = m.page, m.cursor
	m.devices = kindleDeviceManager{list: devices}
	m.page, m.cursor, m.message = "kindle-devices", 0, ""
	if _, err := m.kindle.DeviceList(); err != nil {
		m.message = bookCell(err.Error())
	}
}

func (m *settingsModel) saveDevices(devices []zlib.KindleDevice, cursor int) {
	cfg := m.kindle
	cfg.Devices, cfg.To = devices, ""
	if m.persistKindle(cfg) {
		m.devices = kindleDeviceManager{list: devices}
		m.cursor = cursor
	}
}

func (m settingsModel) updateKindleDevices(msg tea.Msg) (tea.Model, tea.Cmd) {
	if size, ok := msg.(tea.WindowSizeMsg); ok {
		m.width, m.height = size.Width, size.Height
	}
	k, keyed := msg.(tea.KeyPressMsg)
	if m.devices.editor != nil {
		return m.updateDeviceEditor(msg)
	}
	if !keyed {
		return m, nil
	}
	key := k.String()
	list := m.devices.list
	m.message = ""
	if m.devices.deleting {
		switch key {
		case "left", "right", "tab", "shift+tab":
			m.devices.focused = !m.devices.focused
		case "esc", "ctrl+c", "n", "enter":
			m.devices.deleting = false
			if key == "enter" && m.devices.focused && m.width >= 32 && m.height >= 14 {
				next := slices.Delete(slices.Clone(list), m.cursor, m.cursor+1)
				m.saveDevices(next, min(m.cursor, len(next)-1))
			}
		}
		return m, nil
	}
	switch key {
	case "esc", "q":
		m.devices = kindleDeviceManager{}
		m.back()
	case "ctrl+c":
		return m, tea.Quit
	case "a", "enter", "e":
		m.devices.adding = key == "a" || len(list) == 0
		title, device := "Add Kindle device", zlib.KindleDevice{Default: len(list) == 0}
		if !m.devices.adding {
			title, device = "Edit Kindle device", list[m.cursor]
		}
		fields := []formField{
			{label: "Device name", value: device.Name},
			{label: "Kindle address", value: device.Email},
			{label: "Select by default", checkbox: true, checked: device.Default},
		}
		if !m.devices.adding && zlib.KindleDeviceIDNeedsRepair(list, m.cursor) {
			fields = append(fields, formField{label: "Replace invalid or duplicate ID", checkbox: true})
		}
		form := newInlineForm(title, "Save", fields)
		m.devices.editor = &form
		return m.updateDeviceEditor(tea.WindowSizeMsg{Width: m.width, Height: m.height})
	case "space":
		if len(list) > 0 {
			next := slices.Clone(list)
			next[m.cursor].Default = !next[m.cursor].Default
			m.saveDevices(next, m.cursor)
		}
	case "d", "delete":
		if len(list) < 2 {
			m.message = "Keep at least one Kindle device"
		} else {
			m.devices.deleting, m.devices.focused = true, false
		}
	default:
		m.cursor = listCursor(key, m.cursor, len(list), max(1, m.height-6))
	}
	return m, nil
}

func (m settingsModel) updateDeviceEditor(msg tea.Msg) (tea.Model, tea.Cmd) {
	if k, ok := msg.(tea.KeyPressMsg); ok && (k.String() == "esc" || k.String() == "ctrl+c") {
		m.devices.editor = nil
		m.message = ""
		return m, nil
	}
	next, cmd := m.devices.editor.Update(msg)
	form := next.(inlineForm)
	m.devices.editor = &form
	if !form.accepted {
		return m, cmd
	}
	list := slices.Clone(m.devices.list)
	index := m.cursor
	if m.devices.adding {
		index = len(list)
		list = append(list, zlib.KindleDevice{ID: zlib.NewKindleDeviceID()})
	}
	list[index].Name = strings.TrimSpace(form.fields[0].value)
	list[index].Email = strings.TrimSpace(form.fields[1].value)
	list[index].Default = form.fields[2].checked
	if len(form.fields) > 3 && form.fields[3].checked {
		list[index].ID = zlib.NewKindleDeviceID()
	}
	m.saveDevices(list, index)
	form.message, form.accepted = m.message, false
	return m, nil
}

func (m settingsModel) kindleDevicesView(w, h int) tea.View {
	if m.devices.editor != nil {
		return m.devices.editor.View()
	}
	list := m.devices.list
	status := m.message
	if status == "" {
		status = "Checked devices are selected by default."
	}
	body := kindleDeviceRows(list, nil, m.cursor, w, h)
	if len(list) == 0 {
		body = renderActionButton("Add device", true, false)
	}
	view := screenView(w, h, "Kindle devices", "Settings / Kindle", body, status,
		uiKey("esc", "back"), uiKey("a", "add"), uiKey("enter", "edit"), uiKey("space", "default"), uiKey("d", "delete"), uiKey("↑↓", "move"))
	if m.devices.deleting {
		device := list[m.cursor]
		view.Content = confirmationDialog(view.Content, w, h, "Delete Kindle device?", device.Name, "", device.Email, "Delete", m.devices.focused, true)
	}
	return view
}
