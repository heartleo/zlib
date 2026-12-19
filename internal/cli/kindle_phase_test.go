package cli

import (
	"errors"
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
		{"warning", "bad\x92", "Invalid UTF-8"},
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
				if result.err != nil || result.delivery == nil || time.Since(start) < 500*time.Millisecond {
					t.Fatalf("check duration %s, error %v", time.Since(start), result.err)
				}
			})
			// Inspect the scheduled send without making an SMTP connection.
			next, send := m.Update(result)
			m = next.(kindleSendModel)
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

func TestKindleWarningsLeaveRoomForDeliveryState(t *testing.T) {
	m := kindleSendModel{width: 80, height: 10, checked: true, warnings: []string{"one", "two", "three", "four"}}
	view := ansi.Strip(m.View().Content)
	if !strings.Contains(view, "Sending to Kindle...") || !strings.Contains(view, "4 warnings") {
		t.Errorf("send hidden: %s", view)
	}
	m.err = errors.New("SMTP failed")
	page := m.failurePage()
	page.width, page.height = m.width, m.height
	view = ansi.Strip(page.View().Content)
	for _, text := range []string{"Kindle send failed", "SMTP failed", "4 warnings"} {
		if !strings.Contains(view, text) {
			t.Fatalf("failure hidden: %s", view)
		}
	}
	page.height = 24
	if !strings.Contains(ansi.Strip(page.View().Content), "Warning: four") {
		t.Fatal("resize did not restore full warnings")
	}
}
