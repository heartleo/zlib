package cli

import (
	"fmt"
	"slices"
	"testing"
)

// navPage is where the metadata page is, as far as Esc is concerned.
type navPage string

const (
	navPrepare navPage = "prepare"
	navLooking navPage = "looking"
	navResults navPage = "results"
	navManual  navPage = "manual"
	navQuit    navPage = "quit"
)

// navState is the page and the pages Esc steps back through, nearest last.
// metaPageModel keeps the stack in prev, one snapshot over another.
type navState struct {
	page navPage
	back []navPage
}

type navEvent string

const (
	navEsc    navEvent = "esc"
	navS      navEvent = "s"      // sources: from the results to the prepare page, keeping the results
	navM      navEvent = "m"      // manual: from the prepare page to the workbench
	navEnter  navEvent = "enter"  // search from the prepare page
	navAnswer navEvent = "answer" // the running search answers
	navStale  navEvent = "stale"  // an answer from a search the user already left arrives
)

// navEvents are the events each page is modelled for. Keys that edit, rename
// or open the fields page change state this model does not describe, so
// sequences never press them.
var navEvents = map[navPage][]navEvent{
	navPrepare: {navEsc, navM, navEnter, navStale},
	navLooking: {navEsc, navAnswer, navStale},
	navResults: {navEsc, navS, navStale},
	navManual:  {navEsc, navStale},
}

// navRule is the back navigation of the metadata page as a plain function.
//
//   - Esc on the results goes back to the prepare page and keeps nothing to
//     return to; s goes there too but keeps the results.
//   - Esc on the prepare page, while a search runs, or on the workbench steps
//     back one page. With nothing to step back to, on the prepare page it
//     leaves.
//   - Searching and opening the workbench keep the prepare page to return to.
//   - An answer ends the search and the way back with it. An answer for a
//     search the user already left changes nothing.
func navRule(s navState, ev navEvent) navState {
	pop := func() navState {
		top := s.back[len(s.back)-1]
		return navState{top, slices.Clone(s.back[:len(s.back)-1])}
	}
	push := func(to navPage, kept navPage) navState {
		return navState{to, append(slices.Clone(s.back), kept)}
	}
	switch s.page {
	case navPrepare:
		switch ev {
		case navEsc:
			if len(s.back) == 0 {
				return navState{page: navQuit}
			}
			return pop()
		case navM:
			return push(navManual, navPrepare)
		case navEnter:
			return push(navLooking, navPrepare)
		}
	case navLooking:
		switch ev {
		case navEsc:
			if len(s.back) == 0 {
				return navState{page: navQuit}
			}
			return pop()
		case navAnswer:
			return navState{page: navResults}
		}
	case navResults:
		switch ev {
		case navEsc:
			return navState{page: navPrepare}
		case navS:
			return push(navPrepare, navResults)
		}
	case navManual:
		if ev == navEsc {
			return pop()
		}
	}
	return s
}

func navPageOf(m metaPageModel) navPage {
	switch {
	case m.cancelled:
		return navQuit
	case m.stage == metaPrepare:
		return navPrepare
	case m.stage == metaLooking:
		return navLooking
	case m.stage == metaCandidates:
		return navResults
	case m.stage == metaFields && m.manual:
		return navManual
	}
	return navPage(fmt.Sprintf("unmodelled stage %d", m.stage))
}

// navBack reads the stack out of the page: prev is the nearest page to return
// to and each snapshot's outer the one before it.
func navBack(t *testing.T, m metaPageModel) []navPage {
	t.Helper()
	var back []navPage
	for p := m.prev; p != nil; p = p.outer {
		switch p.stage {
		case metaPrepare:
			back = append(back, navPrepare)
		case metaCandidates:
			back = append(back, navResults)
		default:
			t.Fatalf("a snapshot of stage %d is kept to return to", p.stage)
		}
	}
	slices.Reverse(back) // nearest last, as in navState
	return back
}

func navMsg(t *testing.T, m metaPageModel, ev navEvent) any {
	t.Helper()
	switch ev {
	case navAnswer:
		return metaLookupDone{gen: m.gen, res: twoCandidates()}
	case navStale:
		return metaLookupDone{gen: m.gen - 1, res: twoCandidates()}
	}
	return key(string(ev))
}

// Every sequence of the modelled keys and answers, from the first open of the
// prepare page, leaves the page where the model says and with the same pages to
// step back through. The model says Esc during a search returns to where the
// search began, an answer drops the way back, and a late answer to an
// abandoned search is ignored.
func TestMetaBackNavigationFollowsTheModelForEverySequence(t *testing.T) {
	// Each search starts a goroutine that runs the lookup, so the lookup must
	// not write anything the sequences share.
	factory := func([]string) metaLookupFunc { return answerWith(twoCandidates(), nil, nil) }
	start, err := newMetaPageModel(writeTestEPUB(t), answerWith(twoCandidates(), nil, nil), nil, withMetaSources(fakeSourceChoices(), factory))
	if err != nil {
		t.Fatal(err)
	}
	if navPageOf(start) != navPrepare || start.prev != nil {
		t.Fatalf("the page does not open on the prepare page with nothing to return to")
	}

	const depth = 6
	var walk func(m metaPageModel, want navState, trace []navEvent)
	walk = func(m metaPageModel, want navState, trace []navEvent) {
		if len(trace) == depth || want.page == navQuit {
			return
		}
		for _, ev := range navEvents[want.page] {
			next, _ := m.Update(navMsg(t, m, ev))
			got := next.(metaPageModel)
			wantNext := navRule(want, ev)
			trace := append(slices.Clone(trace), ev)
			if page, back := navPageOf(got), navBack(t, got); page != wantNext.page || !slices.Equal(back, wantNext.back) {
				t.Fatalf("after %v: page %s, back %v; the model says page %s, back %v", trace, page, back, wantNext.page, wantNext.back)
			}
			walk(got, wantNext, trace)
		}
	}
	walk(start, navState{page: navPrepare}, nil)
}
