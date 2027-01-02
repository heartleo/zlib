package zlib

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net"
	"net/smtp"
	"net/textproto"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/heartleo/zlib/internal/ebookmeta"
)

type KindleConfig struct {
	CheckContent bool           `json:"check_content,omitempty"`
	To           string         `json:"to"`
	Devices      []KindleDevice `json:"devices,omitempty"`
	selected     bool           // Only SelectDevices may populate both To and Devices.
	From         string         `json:"from"`
	SMTPHost     string         `json:"smtp_host"`
	SMTPPort     int            `json:"smtp_port"`
	// SMTPSecurity is SMTPSecurityTLS or SMTPSecuritySTARTTLS. Empty picks the
	// port's standard mode; see Security.
	SMTPSecurity string `json:"smtp_security,omitempty"`
}

// SMTP connection security modes, as mail clients label them.
const (
	// SMTPSecurityTLS starts TLS as soon as the connection opens: implicit
	// TLS (RFC 8314), often labelled "SSL/TLS". The standard port is 465.
	SMTPSecurityTLS = "tls"
	// SMTPSecuritySTARTTLS connects in plain text and must upgrade with
	// STARTTLS before anything else is sent. The standard port is 587.
	SMTPSecuritySTARTTLS = "starttls"
)

const (
	kindleMaxFileSizeBytes     = 200 * 1024 * 1024
	gmailMaxMessageSizeBytes   = 25 * 1024 * 1024
	base64LineLength           = 76
	base64LineBreakLength      = 2
	kindleEstimatedHeaderBytes = 2048
)

// Security returns the connection mode to use. Without an explicit setting it
// follows the port's IANA assignment: 465 is submissions (implicit TLS), and
// every other port uses STARTTLS. Providers that document another implicit-TLS
// port, such as smtp.163.com on 994, need SMTPSecurity set to "tls".
func (c KindleConfig) Security() string {
	if s := strings.ToLower(strings.TrimSpace(c.SMTPSecurity)); s != "" {
		return s
	}
	if c.SMTPPort == 465 {
		return SMTPSecurityTLS
	}
	return SMTPSecuritySTARTTLS
}

func (c KindleConfig) Validate() error {
	devices, err := c.DeviceList()
	if err != nil {
		return err
	}
	if len(devices) == 0 {
		return fmt.Errorf("kindle to address is required")
	}
	return c.validateSMTP()
}

func (c KindleConfig) validateSMTP() error {
	if strings.TrimSpace(c.From) == "" {
		return fmt.Errorf("kindle from address is required")
	}
	if !kindleMailbox(c.From) {
		return errors.New("kindle from address must be one valid email address")
	}
	if !safeKindleField(c.SMTPHost) || strings.TrimSpace(c.SMTPHost) == "" {
		return fmt.Errorf("kindle smtp host is required")
	}
	if c.SMTPPort <= 0 {
		return fmt.Errorf("kindle smtp port must be greater than 0")
	}
	if s := c.Security(); s != SMTPSecurityTLS && s != SMTPSecuritySTARTTLS {
		return fmt.Errorf("kindle smtp security must be %q or %q, not %q", SMTPSecurityTLS, SMTPSecuritySTARTTLS, c.SMTPSecurity)
	}
	return nil
}

func SendToKindle(filePath string, cfg KindleConfig, smtpPassword string) error {
	return SendToKindleContext(context.Background(), filePath, cfg, smtpPassword)
}

// SendToKindleContext sends an attachment and stops local work when ctx is
// cancelled. Cancellation cannot retract a message already accepted by SMTP.
func SendToKindleContext(ctx context.Context, filePath string, cfg KindleConfig, smtpPassword string) error {
	delivery, err := PrepareKindleDelivery(ctx, filePath, cfg, smtpPassword)
	if err != nil {
		return err
	}
	return delivery.Send(ctx)
}

// KindleDelivery holds the inspected attachment and selected envelope. The
// final To header depends on which recipients the SMTP server accepts.
type KindleDelivery struct {
	cfg     KindleConfig
	auth    smtp.Auth
	message []byte
}

// PrepareKindleDelivery validates and builds an attachment without contacting
// SMTP. An enabled content check must pass before a message can be built.
func PrepareKindleDelivery(ctx context.Context, filePath string, cfg KindleConfig, smtpPassword string) (*KindleDelivery, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSMTPSend, err)
	}
	cfg, err := cfg.SelectDevices(nil)
	if err != nil {
		return nil, err
	}
	if err := cfg.validateSMTP(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(smtpPassword) == "" {
		return nil, fmt.Errorf("smtp password is required")
	}
	if err := validateKindleAttachment(filePath, cfg); err != nil {
		return nil, err
	}

	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSMTPSend, err)
	}
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	if cfg.ChecksEPUB(filePath) {
		issues := ebookmeta.CheckEPUBContent(bytes.NewReader(data), int64(len(data)))
		if len(issues) > 0 {
			return nil, fmt.Errorf("%w %s", ErrKindleContent, strings.Join(issues, " "))
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSMTPSend, err)
	}
	return &KindleDelivery{
		cfg:     cfg,
		auth:    smtp.PlainAuth("", cfg.From, smtpPassword, cfg.SMTPHost),
		message: buildKindleMessage(filepath.Base(filePath), cfg, data),
	}, nil
}

// Send submits the prepared message without reopening the attachment.
func (d *KindleDelivery) Send(ctx context.Context) error {
	return d.SendVia(ctx, os.Getenv(EnvProxy))
}

// SendVia uses a resolved proxy setting, including an explicit empty value
// when the Web user has opted out of the deployment proxy.
func (d *KindleDelivery) SendVia(ctx context.Context, proxyURL string) error {
	cfg := d.cfg
	security := cfg.Security()
	if err := sendMailContext(ctx, cfg, d.auth, d.message, proxyURL); err != nil {
		addr := net.JoinHostPort(cfg.SMTPHost, strconv.Itoa(cfg.SMTPPort))
		return fmt.Errorf("%w: %s (smtp_security %s): %w%s", ErrSMTPSend, addr, security, err, smtpModeHint(security, err))
	}
	return nil
}

// IsSMTPDialError reports whether an SMTP attempt failed before TCP connected.
// A timeout after connecting can leave delivery uncertain.
func IsSMTPDialError(err error) bool {
	var op *net.OpError
	return errors.As(err, &op) && op.Op == "dial"
}

// smtpModeHint suggests the other security mode when the failure looks like a
// mode mismatch: a plain client waiting on an implicit-TLS server sees a
// timeout or EOF, and a TLS client talking to a plain server reads a record
// that is not a TLS handshake.
func smtpModeHint(security string, err error) string {
	if IsSMTPDialError(err) || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return ""
	}
	var netErr net.Error
	var recordErr tls.RecordHeaderError
	switch {
	case security == SMTPSecuritySTARTTLS && (errors.Is(err, io.EOF) || errors.As(err, &netErr) && netErr.Timeout()):
		return `. If your provider lists this port as SSL/TLS, set smtp_security to "tls"`
	case security == SMTPSecurityTLS && errors.As(err, &recordErr):
		return `. This port does not start TLS on connect; if your provider lists it as STARTTLS, set smtp_security to "starttls"`
	}
	return ""
}

// errNoSTARTTLS is returned when a STARTTLS-mode server does not offer the
// upgrade. Continuing would send the credentials and the book in plain text,
// and a missing STARTTLS is also what a downgrade attack looks like.
var errNoSTARTTLS = errors.New("server does not offer STARTTLS; refusing to continue without TLS")

var (
	smtpDialTimeout = 30 * time.Second
	// smtpIdleTimeout ends a send when the server stops reading or answering.
	// It restarts on every read and write, so a slow upload of a large
	// attachment survives while a silent server does not hang the command.
	smtpIdleTimeout = 2 * time.Minute
	// smtpRootCAs is nil in production (system roots); tests set it.
	smtpRootCAs *x509.CertPool
)

// sendMailContext delivers msg like smtp.SendMail, but also speaks implicit TLS,
// requires TLS before AUTH, MAIL or DATA, and bounds every network step with a
// timeout. net/smtp.SendMail only supports STARTTLS, silently continues in
// plain text when the server does not offer it, and has no timeouts, so an
// implicit-TLS server left it waiting for a greeting that never comes.
func sendMailContext(ctx context.Context, cfg KindleConfig, auth smtp.Auth, msg []byte, proxyURL string) (err error) {
	host, port := cfg.SMTPHost, cfg.SMTPPort
	implicitTLS := cfg.Security() == SMTPSecurityTLS
	if err := ctx.Err(); err != nil {
		return err
	}
	// Closing the connection interrupts net/smtp operations, including its
	// STARTTLS handshake. Keep both the context and transport errors inspectable.
	defer func() {
		// Replies can echo recipient addresses. Keep the status code for
		// callers that distinguish authentication and delivery failures.
		var reply *textproto.Error
		if errors.As(err, &reply) {
			err = &textproto.Error{Code: reply.Code, Msg: "SMTP command failed"}
		}
		if err != nil && ctx.Err() != nil && !errors.Is(err, ctx.Err()) {
			err = fmt.Errorf("%w: %w", ctx.Err(), err)
		}
	}()
	addr := net.JoinHostPort(host, strconv.Itoa(port))
	raw, err := dialSMTP(ctx, addr, proxyURL)
	if err != nil {
		return err
	}
	defer raw.Close()
	cancelled := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		_ = raw.Close()
		close(cancelled)
	})
	defer func() {
		if !stop() {
			<-cancelled
		}
	}()

	tlsConfig := &tls.Config{ServerName: host, RootCAs: smtpRootCAs, MinVersion: tls.VersionTLS12}
	conn := net.Conn(&idleTimeoutConn{Conn: raw, timeout: smtpIdleTimeout})
	if implicitTLS {
		tlsConn := tls.Client(conn, tlsConfig)
		if err := tlsConn.HandshakeContext(ctx); err != nil {
			return err
		}
		conn = tlsConn
	}
	c, err := smtp.NewClient(conn, host)
	if err != nil {
		return err
	}
	defer c.Close()

	if !implicitTLS {
		if ok, _ := c.Extension("STARTTLS"); !ok {
			return errNoSTARTTLS
		}
		if err := c.StartTLS(tlsConfig); err != nil {
			return err
		}
	}
	if err := c.Auth(auth); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := c.Mail(cfg.From); err != nil {
		return err
	}
	var outcome KindleRecipientError
	for _, d := range cfg.Devices {
		if err := c.Rcpt(d.Email); err != nil {
			var response *textproto.Error
			if !errors.As(err, &response) || response.Code < 400 || response.Code >= 600 || response.Code == 421 {
				return err
			}
			outcome.Rejected = append(outcome.Rejected, d)
			continue
		}
		outcome.Accepted = append(outcome.Accepted, d)
	}
	if len(outcome.Accepted) == 0 {
		_ = c.Quit() // A lost reply cannot change the recipient rejections.
		return &outcome
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	// The envelope decides which addresses belong in the shared To header.
	to := kindleAddresses(outcome.Accepted)
	if len(to) > 74 {
		to = strings.ReplaceAll(to, ", ", ",\r\n ")
	}
	if _, err := fmt.Fprintf(w, "To: %s\r\n", to); err != nil {
		return err
	}
	if _, err := w.Write(msg); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	// The server has answered 250 to the message, so it is queued. A QUIT that
	// then fails says nothing about delivery, and reporting it as a failed send
	// sends the user back to send the same book again.
	_ = c.Quit()
	if len(outcome.Rejected) != 0 {
		return &outcome
	}
	return nil
}

// idleTimeoutConn pushes the deadline forward before every read and write.
type idleTimeoutConn struct {
	net.Conn
	timeout time.Duration
}

func (c *idleTimeoutConn) Read(b []byte) (int, error) {
	_ = c.Conn.SetReadDeadline(time.Now().Add(c.timeout))
	return c.Conn.Read(b)
}

func (c *idleTimeoutConn) Write(b []byte) (int, error) {
	_ = c.Conn.SetWriteDeadline(time.Now().Add(c.timeout))
	return c.Conn.Write(b)
}

// KindleFormats lists the file extensions accepted by Send to Kindle.
var KindleFormats = []string{".epub", ".pdf", ".txt", ".doc", ".docx", ".html", ".htm", ".rtf", ".jpg", ".jpeg", ".png", ".bmp", ".gif"}

func validateKindleAttachment(filePath string, cfg KindleConfig) error {
	ext := strings.ToLower(filepath.Ext(filePath))
	if ext == "" {
		return fmt.Errorf("send to kindle failed: file has no extension")
	}
	if !slices.Contains(KindleFormats, ext) {
		return fmt.Errorf("send to kindle failed: unsupported Send-to-Kindle file type %s", ext)
	}

	info, err := os.Stat(filePath)
	if err != nil {
		return fmt.Errorf("send to kindle failed: %w", err)
	}
	if info.Size() > kindleMaxFileSizeBytes {
		return fmt.Errorf("send to kindle failed: file size %.2f MB exceeds Amazon's 200 MB limit", float64(info.Size())/1024.0/1024.0)
	}
	if isGmailSMTPHost(cfg.SMTPHost) {
		estimatedMessageSize := estimateBase64MessageSize(info.Size()) + kindleEstimatedHeaderBytes
		if estimatedMessageSize > gmailMaxMessageSizeBytes {
			return fmt.Errorf("send to kindle failed: file size %.2f MB exceeds Gmail's practical 25 MB message limit for attachments", float64(info.Size())/1024.0/1024.0)
		}
	}

	return nil
}

func isGmailSMTPHost(host string) bool {
	host = strings.TrimSpace(strings.ToLower(host))
	return host == "smtp.gmail.com" || host == "smtp.googlemail.com"
}

func estimateBase64MessageSize(fileSize int64) int64 {
	if fileSize <= 0 {
		return 0
	}
	encodedLen := ((fileSize + 2) / 3) * 4
	lineCount := (encodedLen + base64LineLength - 1) / base64LineLength
	return encodedLen + lineCount*base64LineBreakLength
}

// ChecksEPUB reports whether the attachment gets the optional content check.
func (c KindleConfig) ChecksEPUB(path string) bool {
	return c.CheckContent && strings.EqualFold(filepath.Ext(path), ".epub")
}

func buildKindleMessage(filename string, cfg KindleConfig, data []byte) []byte {
	const boundary = "zlib-kindle-boundary"

	var buf bytes.Buffer
	fmt.Fprintf(&buf, "From: %s\r\n", cfg.From)
	fmt.Fprintf(&buf, "Subject: Send to Kindle\r\n")
	fmt.Fprintf(&buf, "Date: %s\r\n", time.Now().Format(time.RFC1123Z))
	fmt.Fprintf(&buf, "MIME-Version: 1.0\r\n")
	fmt.Fprintf(&buf, "Content-Type: multipart/mixed; boundary=%q\r\n\r\n", boundary)

	fmt.Fprintf(&buf, "--%s\r\n", boundary)
	fmt.Fprintf(&buf, "Content-Type: text/plain; charset=UTF-8\r\n\r\n")
	fmt.Fprintf(&buf, "Sent by zlib-cli.\r\n\r\n")

	attachmentHeader := buildAttachmentHeader(filename)

	fmt.Fprintf(&buf, "--%s\r\n", boundary)
	fmt.Fprintf(&buf, "Content-Type: application/octet-stream; %s\r\n", attachmentHeader)
	fmt.Fprintf(&buf, "Content-Transfer-Encoding: base64\r\n")
	fmt.Fprintf(&buf, "Content-Disposition: attachment; %s\r\n\r\n", attachmentHeader)

	encoded := base64.StdEncoding.EncodeToString(data)
	for i := 0; i < len(encoded); i += 76 {
		end := i + 76
		if end > len(encoded) {
			end = len(encoded)
		}
		fmt.Fprintf(&buf, "%s\r\n", encoded[i:end])
	}

	fmt.Fprintf(&buf, "--%s--\r\n", boundary)
	return buf.Bytes()
}

func buildAttachmentHeader(filename string) string {
	if isASCII(filename) {
		return fmt.Sprintf("filename=%q", filename)
	}

	fallback := asciiFilenameFallback(filename)
	encoded := url.PathEscape(filename)
	return fmt.Sprintf("filename=%q; filename*=UTF-8''%s", fallback, encoded)
}

func isASCII(s string) bool {
	for _, r := range s {
		if r > unicode.MaxASCII {
			return false
		}
	}
	return true
}

func asciiFilenameFallback(filename string) string {
	ext := filepath.Ext(filename)
	base := strings.TrimSuffix(filename, ext)

	var b strings.Builder
	for _, r := range base {
		switch {
		case r <= unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)):
			b.WriteRune(r)
		case r <= unicode.MaxASCII && (r == '-' || r == '_' || r == '.'):
			b.WriteRune(r)
		case unicode.IsSpace(r):
			b.WriteByte('_')
		default:
			b.WriteByte('_')
		}
	}

	fallback := strings.Trim(b.String(), "._")
	if fallback == "" {
		fallback = "attachment"
	}

	if ext == "" {
		return fallback
	}
	return fallback + ext
}
