package winbind

import (
	"sync"
	"time"
)

// closeRetry is how long an ask may stay unanswered. A page that never calls SetHeld or
// CloseNow after the ask is hung or lacks the ask function, and the next close passes, so
// a held change never traps the window (RP.5 F8).
const closeRetry = 3 * time.Second

// CloseGuard decides what the close button of the window does while the page holds a change that
// is not saved. The page reports the held state with SetHeld; the native window calls OnClose on
// every close request. A held change swallows the close and asks the page, which shows its own
// Save, Discard or Keep editing check; Save and Discard end in CloseNow.
type CloseGuard struct {
	// Ask shows the page's check. Without it the guard never swallows a close.
	Ask func()
	// Post sends the close request to the native window again; set by InstallCloseGuard.
	Post func()
	// Now is the clock; nil means time.Now. A test sets it.
	Now func() time.Time

	mu    sync.Mutex
	held  bool
	allow bool
	asked time.Time // when the ask went out and the page has not answered yet
}

// SetHeld records whether the page holds a change that is not saved.
func (g *CloseGuard) SetHeld(held bool) {
	g.mu.Lock()
	g.held = held
	g.asked = time.Time{} // the page answered the ask
	g.mu.Unlock()
}

// OnClose reports whether a close request is swallowed. When it is, the page is asked.
func (g *CloseGuard) OnClose() bool {
	g.mu.Lock()
	now := time.Now()
	if g.Now != nil {
		now = g.Now()
	}
	swallow := g.held && !g.allow && g.Ask != nil
	if swallow && !g.asked.IsZero() && now.Sub(g.asked) >= closeRetry {
		swallow = false // the last ask got no answer: do not trap the window
	}
	if swallow && g.asked.IsZero() {
		g.asked = now
	}
	g.mu.Unlock()
	if swallow {
		g.Ask()
	}
	return swallow
}

// CloseNow lets the next close request through and posts it. The page calls it after Save or Discard.
func (g *CloseGuard) CloseNow() {
	g.mu.Lock()
	g.allow = true
	post := g.Post
	g.mu.Unlock()
	if post != nil {
		post()
	}
}
