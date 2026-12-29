// "Will it last": the moment a plan limit is empty at the average pace of its
// window so far, against its reset. No file access; the reading comes from
// internal/meter.

package forecast

import (
	"time"

	"burnmon/internal/meter"
)

// Window is one kind of plan limit: its length, and how far into it a pace
// says something (chosen by lane A, for the gate).
type Window struct{ Len, TooEarly time.Duration }

var (
	WeekWindow     = Window{7 * 24 * time.Hour, 12 * time.Hour}
	FiveHourWindow = Window{5 * time.Hour, 30 * time.Minute}
)

// The states of a LimitResult.
const (
	LimitUnknown = "unknown" // no usable reading, or the reset has passed
	LimitEarly   = "early"   // too early to say
	LimitUnused  = "unused"  // nothing used yet
	LimitEmpty   = "empty"   // empty before the reset
	LimitLasts   = "lasts"   // lasts until the reset
	LimitPassed  = "passed"  // at the pace of the reading it is empty by now
)

// LimitResult is what LimitEnd says about one window.
type LimitResult struct {
	State   string  `json:"state"`
	Start   int64   `json:"start,omitempty"`    // unix, reset minus the window
	EmptyAt int64   `json:"empty_at,omitempty"` // unix, set for LimitEmpty and LimitPassed
	LeftPct float64 `json:"left_pct,omitempty"` // left at the reset, set for LimitLasts
}

// LimitEnd says when the limit l is empty at its average pace: the percent used
// over the time from the start of the window to the reading.
func LimitEnd(l meter.Limit, w Window, now time.Time) LimitResult {
	read, err := time.Parse(time.RFC3339, l.WrittenAt)
	if err != nil || l.ResetsAt <= now.Unix() {
		return LimitResult{State: LimitUnknown}
	}
	start := time.Unix(l.ResetsAt, 0).Add(-w.Len)
	elapsed := read.Sub(start)
	r := LimitResult{Start: start.Unix()}
	switch {
	case elapsed < w.TooEarly:
		r.State = LimitEarly
	case l.Pct <= 0:
		r.State = LimitUnused
	default:
		full := time.Duration(float64(elapsed) * 100 / l.Pct)
		switch {
		case l.Pct >= 100:
			r.State, r.EmptyAt = LimitEmpty, read.Unix()
		case full < w.Len:
			r.State, r.EmptyAt = LimitEmpty, start.Add(full).Unix()
			if r.EmptyAt <= now.Unix() {
				r.State = LimitPassed
			}
		default:
			r.State, r.LeftPct = LimitLasts, 100-l.Pct*float64(w.Len)/float64(elapsed)
		}
	}
	return r
}
