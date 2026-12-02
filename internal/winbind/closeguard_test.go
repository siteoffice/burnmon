package winbind

import "testing"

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
