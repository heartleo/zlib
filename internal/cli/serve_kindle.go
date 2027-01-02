package cli

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/heartleo/zlib/internal/zlib"
)

// Keep deployment credentials separate from browser-editable preferences.
// In particular, never pair an inherited password with a Web-supplied host.
type webKindleEnv struct {
	config   zlib.KindleConfig
	password string
}

// Execute has already loaded the working-directory and data-directory .env
// files without overwriting process variables. The CLI file supplies defaults.
func loadWebKindleEnv(k zlib.KindleConfig) *webKindleEnv {
	password := os.Getenv(kindleSMTPPasswordEnv)
	managed := password != ""
	for name, dest := range map[string]*string{
		"ZLIB_KINDLE_FROM": &k.From,
		"ZLIB_SMTP_HOST":   &k.SMTPHost, "ZLIB_SMTP_SECURITY": &k.SMTPSecurity,
	} {
		if value := os.Getenv(name); value != "" {
			managed = true
			*dest = strings.TrimSpace(value)
		}
	}
	// An explicit deployment address replaces the entire local recipient set.
	to, raw := os.Getenv("ZLIB_KINDLE_TO"), os.Getenv("ZLIB_KINDLE_DEVICES")
	if to != "" || raw != "" {
		managed = true
		k.To, k.Devices = strings.TrimSpace(to), nil
		if raw != "" {
			ds, ok := webEnvDevices(raw)
			if to != "" || !ok {
				k.To = ""
			} else {
				k.Devices = ds
			}
		}
	}
	if value := os.Getenv("ZLIB_SMTP_PORT"); value != "" {
		managed = true
		port, err := strconv.ParseUint(strings.TrimSpace(value), 10, 16)
		if err != nil {
			port = 0
		}
		k.SMTPPort = int(port)
	}
	if !managed {
		return nil
	}
	if strings.TrimSpace(password) == "" {
		password = ""
	}
	return &webKindleEnv{config: k, password: password}
}

func (p webPreferences) kindleReady() bool {
	return strings.TrimSpace(p.SMTP) != "" && p.Kindle.SMTPPort <= 65535 && p.Kindle.Validate() == nil
}

// Omitted IDs in a deployment must survive restarts and reordering. Explicit
// IDs also survive changes to the destination mailbox.
func webEnvDevices(raw string) ([]zlib.KindleDevice, bool) {
	var ds []zlib.KindleDevice
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.DisallowUnknownFields()
	if dec.Decode(&ds) != nil || dec.Decode(new(any)) != io.EOF || len(ds) == 0 {
		return nil, false
	}
	for i, d := range ds {
		if d.ID == "" {
			sum := sha256.Sum256([]byte(d.Email))
			ds[i].ID = fmt.Sprintf("env_%x", sum[:12])
		}
	}
	_, err := (zlib.KindleConfig{Devices: ds}).DeviceList()
	return ds, err == nil
}
