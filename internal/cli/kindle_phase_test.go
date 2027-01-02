package cli

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/heartleo/zlib/internal/zlib"
)

func TestKindleCheckBeforeSending(t *testing.T) {
	cfg := zlib.KindleConfig{CheckContent: true, To: "reader@kindle.com", From: "sender@example.com", SMTPHost: "smtp.example.com", SMTPPort: 587}
	for _, tc := range []struct{ name, page, want string }{
		{"pass", "text", "EPUB content check passed"},
		{"blocked", "bad\x92", "Invalid UTF-8"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := writeEPUB(t, "Book", tc.page)
			m := newKindleSendModel(path, cfg, "fixture")
			m.width, m.height = 80, 24
			if view := ansi.Strip(m.View().Content); !strings.Contains(view, "Checking EPUB content...") || strings.Contains(view, "Sending to Kindle...") {
				t.Fatal(view)
			}
			var result kindleCheckedMsg
			synctest.Test(t, func(t *testing.T) {
				start := time.Now()
				result = m.sendCmd()().(kindleCheckedMsg)
				if time.Since(start) < 500*time.Millisecond {
					t.Fatalf("check duration %s, error %v", time.Since(start), result.err)
				}
			})
			// Inspect the scheduled send without making an SMTP connection.
			next, send := m.Update(result)
			m = next.(kindleSendModel)
			if tc.name == "blocked" {
				if !errors.Is(result.err, zlib.ErrKindleContent) || result.delivery != nil || send == nil {
					t.Fatalf("expected content rejection: %v", result.err)
				}
				if _, ok := send().(tea.QuitMsg); !ok {
					t.Fatal("unexpected send")
				}
				m.width, m.height = 80, 10
				view := ansi.Strip(m.View().Content)
				if !strings.Contains(view, tc.want) || !strings.Contains(view, "Email not sent") || strings.Contains(view, "inbox") || strings.Contains(view, "Sending to Kindle") {
					t.Fatal(view)
				}
				return
			}
			if result.err != nil || result.delivery == nil {
				t.Fatal("valid book rejected")
			}
			view := ansi.Strip(m.View().Content)
			if send == nil || !strings.Contains(view, tc.want) || !strings.Contains(view, "Sending to Kindle...") || strings.Contains(view, "Checking EPUB content...") {
				t.Fatal(view)
			}
			if _, cmd := m.Update(result); cmd != nil {
				t.Fatal("duplicate check started another delivery")
			}
			failure := errors.New("SMTP failed")
			next, _ = m.Update(kindleSendDoneMsg{err: failure})
			done := next.(kindleSendModel)
			if !errors.Is(done.err, failure) || !strings.Contains(done.checkResult(), tc.want) {
				t.Fatal("lost check result after send failure")
			}
		})
	}
}

func TestKindleCheckCancellationAndFailure(t *testing.T) {
	m := newKindleSendModel("book.epub", zlib.KindleConfig{CheckContent: true}, "fixture")
	for _, msg := range []tea.Msg{key("ctrl+c"), kindleCheckedMsg{err: errors.New("invalid attachment")}} {
		next, cmd := m.Update(msg)
		stopped := next.(kindleSendModel)
		if stopped.err == nil || stopped.checked || cmd == nil {
			t.Fatal("check did not stop")
		}
		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Fatal("expected quit")
		}
		if _, cmd := stopped.Update(kindleCheckedMsg{}); cmd != nil {
			t.Fatal("late check started delivery")
		}
	}
}

func TestKindleCheckSkipped(t *testing.T) {
	for _, tc := range []struct {
		path    string
		enabled bool
	}{{"book.epub", false}, {"book.pdf", true}} {
		m := newKindleSendModel(tc.path, zlib.KindleConfig{CheckContent: tc.enabled}, "fixture")
		if m.checking || m.checkResult() != "" || !strings.Contains(m.viewContent(), "Sending to Kindle...") {
			t.Fatal(m.viewContent())
		}
	}
}

func TestKindleSMTPTimeoutGuidance(t *testing.T) {
	for _, op := range []string{"dial", "read", "write"} {
		t.Run(op, func(t *testing.T) {
			timeout := &net.OpError{Op: op, Net: "tcp", Err: os.ErrDeadlineExceeded}
			m := kindleSendModel{filePath: "book.epub", checked: true, width: 80, height: 24,
				err: fmt.Errorf("%w: smtp.example.com:587 (smtp_security starttls): %w", zlib.ErrSMTPSend, timeout)}
			view := ansi.Strip(m.View().Content)
			if !strings.Contains(view, "EPUB content check passed") || !strings.Contains(view, timeout.Error()) {
				t.Fatal(view)
			}
			if op == "dial" {
				if !strings.Contains(view, "Email not sent") || !strings.Contains(view, "network") || strings.Contains(view, "inbox") {
					t.Fatal(view)
				}
			} else if !strings.Contains(view, "Check your Kindle inbox") || strings.Contains(view, "Email not sent") {
				t.Fatal(view)
			}
		})
	}
}

func TestKindleSMTPFailureSurvivesResize(t *testing.T) {
	m := kindleSendModel{filePath: "book.epub", checked: true,
		err: errors.New("smtp send failed: smtp.example.com:587 (smtp_security starttls): 451 temporary failure while processing message")}
	page := m.failurePage()
	for _, height := range []int{24, 10, 9, 8, 24} {
		next, _ := page.Update(tea.WindowSizeMsg{Width: 80, Height: height})
		page = next.(shellErrorModel)
		view := ansi.Strip(page.View().Content)
		for _, want := range []string{"EPUB content check passed", "Kindle send failed", "451", "processing message", "Check your Kindle inbox"} {
			if !strings.Contains(view, want) {
				t.Errorf("80x%d missing %q: %s", height, want, view)
				break
			}
		}
	}
}
