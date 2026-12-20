package cli

import (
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
		"ZLIB_KINDLE_TO": &k.To, "ZLIB_KINDLE_FROM": &k.From,
		"ZLIB_SMTP_HOST": &k.SMTPHost, "ZLIB_SMTP_SECURITY": &k.SMTPSecurity,
	} {
		if value := os.Getenv(name); value != "" {
			managed = true
			*dest = strings.TrimSpace(value)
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
