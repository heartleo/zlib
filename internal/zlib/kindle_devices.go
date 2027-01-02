package zlib

import (
	"crypto/rand"
	"errors"
	"fmt"
	"net/mail"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const MaxKindleDevices = 15

type KindleDevice struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Email   string `json:"email"`
	Default bool   `json:"default"`
}

func NewKindleDeviceID() string { return rand.Text() }

func (c KindleConfig) Clone() KindleConfig {
	c.Devices = slices.Clone(c.Devices)
	return c
}

func (c KindleConfig) Equal(other KindleConfig) bool {
	return c.CheckContent == other.CheckContent && c.To == other.To &&
		c.From == other.From && c.SMTPHost == other.SMTPHost &&
		c.SMTPPort == other.SMTPPort && c.SMTPSecurity == other.SMTPSecurity &&
		c.selected == other.selected && slices.Equal(c.Devices, other.Devices)
}

func (c KindleConfig) IsZero() bool { return c.Equal(KindleConfig{}) }

var kindleDeviceID = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)

func safeKindleField(s string) bool {
	return utf8.ValidString(s) && strings.IndexFunc(s, func(r rune) bool {
		return unicode.IsControl(r) || isBidiControl(r) || r == '\u2028' || r == '\u2029'
	}) < 0
}

// The same bare mailbox goes into an SMTP envelope and a message header.
func kindleMailbox(s string) bool {
	if len(s) > 254 || !safeKindleField(s) {
		return false
	}
	a, err := mail.ParseAddress(s)
	return err == nil && a.Address == s && a.Name == ""
}

// DeviceDraft gives editors a private copy even when a hand-edited record
// needs repair. Reading a legacy address never migrates the file.
func (c KindleConfig) DeviceDraft() []KindleDevice {
	if c.To != "" && !c.selected && len(c.Devices) == 0 {
		return []KindleDevice{{ID: "legacy", Name: "Kindle", Email: c.To, Default: true}}
	}
	return append([]KindleDevice{}, c.Devices...)
}

// KindleDeviceIDNeedsRepair restricts ID changes to unusable identifiers.
// A rename or address edit must preserve valid IDs used by scripts.
func KindleDeviceIDNeedsRepair(devices []KindleDevice, index int) bool {
	id := devices[index].ID
	if !kindleDeviceID.MatchString(id) {
		return true
	}
	for i, d := range devices {
		if i != index && d.ID == id {
			return true
		}
	}
	return false
}

// DeviceList validates recipients before saving or selecting for delivery.
func (c KindleConfig) DeviceList() ([]KindleDevice, error) {
	if c.To != "" && !c.selected && len(c.Devices) > 0 {
		return nil, errors.New("kindle settings cannot contain both to and devices")
	}
	devices := c.DeviceDraft()
	if len(devices) == 0 && !c.selected {
		return devices, nil
	}
	if len(devices) > MaxKindleDevices {
		return nil, fmt.Errorf("kindle supports up to %d devices", MaxKindleDevices)
	}
	hasDefault := false
	for i, d := range devices {
		switch {
		case !kindleDeviceID.MatchString(d.ID):
			return nil, fmt.Errorf("invalid ID for Kindle device %d", i+1)
		case d.Name == "" || d.Name != strings.TrimSpace(d.Name) || utf8.RuneCountInString(d.Name) > 64 || !safeKindleField(d.Name):
			return nil, fmt.Errorf("Kindle device %d needs a single-line name of 1 to 64 characters without surrounding spaces", i+1)
		case !kindleMailbox(d.Email):
			return nil, fmt.Errorf("Kindle device %d needs one valid email address", i+1)
		}
		for _, prev := range devices[:i] {
			switch {
			case prev.ID == d.ID:
				return nil, errors.New("duplicate Kindle device ID")
			case strings.EqualFold(prev.Name, d.Name):
				return nil, errors.New("duplicate Kindle device name")
			case strings.EqualFold(prev.Email, d.Email):
				return nil, errors.New("duplicate Kindle device email address")
			}
		}
		hasDefault = hasDefault || d.Default
	}
	if c.selected {
		if c.To != kindleAddresses(devices) {
			return nil, errors.New("Kindle selection does not match recipient addresses")
		}
	} else if !hasDefault {
		return nil, errors.New("choose at least one default Kindle device")
	}
	return devices, nil
}

func kindleAddresses(devices []KindleDevice) string {
	addresses := make([]string, len(devices))
	for i, d := range devices {
		addresses[i] = d.Email
	}
	return strings.Join(addresses, ", ")
}

// SelectDevices freezes a send-only copy in settings order. Nil IDs mean the
// saved defaults or an already selected set. An explicit empty list is unsafe
// to treat as defaults because the user may have deselected every device.
func (c KindleConfig) SelectDevices(ids []string) (KindleConfig, error) {
	devices, err := c.DeviceList()
	if err != nil {
		return KindleConfig{}, err
	}
	selected := devices[:0]
	for _, d := range devices {
		if (ids == nil && (c.selected || d.Default)) || slices.Contains(ids, d.ID) {
			selected = append(selected, d)
		}
	}
	if ids != nil && len(selected) != len(ids) {
		return KindleConfig{}, errors.New("unknown or duplicate Kindle device ID")
	}
	if len(selected) == 0 {
		return KindleConfig{}, errors.New("select at least one Kindle device")
	}
	c.Devices = selected
	c.To = kindleAddresses(selected)
	c.selected = true
	return c, nil
}

// KindleRecipientError records a completed SMTP outcome. Accepted includes
// only devices for which the server also accepted the message body.
type KindleRecipientError struct {
	Accepted []KindleDevice
	Rejected []KindleDevice
}

func (e *KindleRecipientError) Error() string {
	names := func(devices []KindleDevice) string {
		list := make([]string, len(devices))
		for i, d := range devices {
			list[i] = fmt.Sprintf("%q", d.Name)
		}
		return strings.Join(list, ", ")
	}
	if len(e.Accepted) == 0 {
		return "SMTP server rejected all Kindle devices: " + names(e.Rejected)
	}
	return fmt.Sprintf("SMTP server accepted the message for %s and rejected %s", names(e.Accepted), names(e.Rejected))
}
