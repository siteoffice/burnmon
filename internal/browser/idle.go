package browser

import "time"

// Idle decides the idle stop of contract section 4: 30 minutes with no attached page, or no herdr-app process
// for 2 minutes. The clock and both facts come in from outside.
type Idle struct {
	now          func() time.Time
	lastAttached time.Time
	lastHerdr    time.Time
}

func NewIdle(now func() time.Time) *Idle {
	t := now()
	return &Idle{now: now, lastAttached: t, lastHerdr: t}
}

func (i *Idle) Check(attachedPages int, herdrRunning bool) (bool, string) {
	t := i.now()
	if attachedPages > 0 {
		i.lastAttached = t
	}
	if herdrRunning {
		i.lastHerdr = t
	}
	if t.Sub(i.lastHerdr) > 2*time.Minute {
		return true, "no herdr-app process for 2 minutes"
	}
	if t.Sub(i.lastAttached) >= 30*time.Minute {
		return true, "no attached page for 30 minutes"
	}
	return false, ""
}
