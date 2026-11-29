package cli

import (
	"errors"
	"fmt"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/heartleo/zlib/internal/zlib"
)

type downloadEvent int

const (
	eventEsc downloadEvent = iota
	eventFetched
	eventDone
	eventFailed
)

func (e downloadEvent) String() string {
	return [...]string{"esc", "fetched", "done", "failed"}[e]
}

type downloadModelState struct {
	state   downloadState
	failed  bool // err is set
	started bool // the transfer goroutine was started
}

// downloadRule is what the download page must do with each event, as a plain
// function. Cancelled and Complete are final: a message or key that was
// already in flight must not undo them, because the callers read the state
// after the program quits and would report a download that was cancelled as
// failed, or a saved file as cancelled.
//
// Done after Cancelled is the one exception: the file is on disk, so the page
// reports that rather than hiding it.
func downloadRule(s downloadModelState, ev downloadEvent) downloadModelState {
	live := s.state == stateFetching || s.state == stateDownloading
	switch ev {
	case eventEsc:
		if live {
			s.state = stateCancelled
		}
	case eventFetched:
		if s.state == stateFetching {
			s.state, s.started = stateDownloading, true
		}
	case eventDone:
		s.state = stateComplete
	case eventFailed:
		if live {
			s.failed = true
		}
	}
	return s
}

func downloadEventMsg(ev downloadEvent) tea.Msg {
	switch ev {
	case eventEsc:
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	case eventFetched:
		return fetchDoneMsg{book: zlib.Book{DownloadURL: "https://example.test/book.epub", Name: "Book"}}
	case eventDone:
		return downloadDoneMsg{path: "book.epub", size: 1}
	default:
		return errMsg{errors.New("boom")}
	}
}

func TestDownloadPageFinalStatesSurviveLateEvents(t *testing.T) {
	events := []downloadEvent{eventEsc, eventFetched, eventDone, eventFailed}
	var walk func(prefix []downloadEvent)
	walk = func(prefix []downloadEvent) {
		if len(prefix) > 0 {
			checkDownloadSequence(t, prefix)
		}
		if len(prefix) == 4 {
			return
		}
		for _, ev := range events {
			walk(append(prefix[:len(prefix):len(prefix)], ev))
		}
	}
	walk(nil)
}

func checkDownloadSequence(t *testing.T, seq []downloadEvent) {
	t.Helper()
	// A client that is not logged in fails the transfer at once, so a
	// started goroutine never touches the network.
	m := newDownloadModel("42", t.TempDir(), zlib.NewClient())
	want := downloadModelState{state: stateFetching}
	defer func() {
		if m.cancel != nil {
			m.cancel()
		}
	}()
	for i, ev := range seq {
		next, _ := m.Update(downloadEventMsg(ev))
		m = next.(downloadModel)
		want = downloadRule(want, ev)
		got := downloadModelState{state: m.state, failed: m.err != nil, started: m.downloadCh != nil}
		if got != want {
			t.Fatalf("after %v: state = %+v, want %+v", seq[:i+1], got, want)
		}
	}
}

func TestDownloadPageNeverHoldsCancelledAndFailed(t *testing.T) {
	m := newDownloadModel("42", t.TempDir(), nil)
	m.state = stateDownloading
	next, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	next, _ = next.Update(errMsg{fmt.Errorf("download: %w", errors.New("context canceled"))})
	got := next.(downloadModel)
	if got.state != stateCancelled || got.err != nil {
		t.Fatalf("cancelled page = state %v, err %v", got.state, got.err)
	}
}
