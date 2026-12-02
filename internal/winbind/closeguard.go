package winbind

import "sync"

// CloseGuard decides what the close button of the window does while the page holds a change that
// is not saved. The page reports the held state with SetHeld; the native window calls OnClose on
// every close request. A held change swallows the close and asks the page, which shows its own
// Save, Discard or Keep editing check; Save and Discard end in CloseNow.
type CloseGuard struct {
	// Ask shows the page's check. Without it the guard never swallows a close.
	Ask func()
	// Post sends the close request to the native window again; set by InstallCloseGuard.
	Post func()

	mu    sync.Mutex
	held  bool
	allow bool
}

// SetHeld records whether the page holds a change that is not saved.
func (g *CloseGuard) SetHeld(held bool) {
	g.mu.Lock()
	g.held = held
	g.mu.Unlock()
}

// OnClose reports whether a close request is swallowed. When it is, the page is asked.
func (g *CloseGuard) OnClose() bool {
	g.mu.Lock()
	swallow := g.held && !g.allow && g.Ask != nil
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
