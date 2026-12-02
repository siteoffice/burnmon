package winbind

import (
	"testing"
	"time"
)

// RP.3 Q12: closing the window with a change held asks first. The guard swallows the close,
// asks the page, and lets the next close through once the page says so.
func TestCloseGuardNothingHeldClosesAtOnce(t *testing.T) {
	asked := 0
	g := &CloseGuard{Ask: func() { asked++ }}
	if g.OnClose() {
		t.Error("nothing held: the close must pass")
	}
	if asked != 0 {
		t.Errorf("asked %d times with nothing held", asked)
	}
}

func TestCloseGuardHeldSwallowsAndAsks(t *testing.T) {
	asked := 0
	g := &CloseGuard{Ask: func() { asked++ }}
	g.SetHeld(true)
	if !g.OnClose() {
		t.Error("a change held: the close must be swallowed")
	}
	if asked != 1 {
		t.Errorf("asked %d times, want 1", asked)
	}
	g.SetHeld(false)
	if g.OnClose() {
		t.Error("after Save or Discard the close must pass")
	}
}

func TestCloseGuardCloseNowPassesOnceAndPosts(t *testing.T) {
	posted := 0
	g := &CloseGuard{Ask: func() {}}
	g.Post = func() {
		posted++
		if g.OnClose() {
			t.Error("the close posted by CloseNow was swallowed again")
		}
	}
	g.SetHeld(true)
	g.CloseNow()
	if posted != 1 {
		t.Errorf("posted %d times, want 1", posted)
	}
}

// A guard that cannot ask must not trap the person in the window.
func TestCloseGuardWithoutAskLetsTheCloseThrough(t *testing.T) {
	g := &CloseGuard{}
	g.SetHeld(true)
	if g.OnClose() {
		t.Error("no Ask: the close must pass")
	}
}

// RP.5 F8: a page that never answers the ask (hung, or no ask function) must not trap the
// window. The page answers by calling SetHeld or CloseNow. A second close that arrives
// closeRetry after an ask nobody answered goes through; a first close or a quick second
// one does not.
func TestCloseGuardUnansweredAskDoesNotTrap(t *testing.T) {
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	g := &CloseGuard{Ask: func() {}, Now: func() time.Time { return now }}
	g.SetHeld(true)
	if !g.OnClose() {
		t.Fatal("first close with a change held must be swallowed")
	}
	now = now.Add(closeRetry / 2)
	if !g.OnClose() {
		t.Error("a second close before the retry time must still be swallowed")
	}
	now = now.Add(closeRetry)
	if g.OnClose() {
		t.Error("a second close after the retry time, with the ask unanswered, must pass")
	}
}

// An ask the page answered (it called SetHeld again) keeps swallowing: the check is on screen.
func TestCloseGuardAnsweredAskKeepsSwallowing(t *testing.T) {
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	g := &CloseGuard{Ask: func() {}, Now: func() time.Time { return now }}
	g.SetHeld(true)
	g.OnClose()
	g.SetHeld(true) // the page's answer: the check is shown
	now = now.Add(10 * closeRetry)
	if !g.OnClose() {
		t.Error("an answered ask must keep swallowing the close")
	}
}
