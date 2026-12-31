package cloudpull

import (
	"fmt"
	"time"
)

// CopyLabel names the switch where the settings put it under Advanced: the copy
// is the second way, for a computer without the plugin.
const CopyLabel = "Copy cloud sessions with Claude Code (only when the plugin is missing)"

// Line is the one line of the Cowork (Cloud) block in the settings. plugin is
// the newest request the burnmon-cloud plugin delivered, zero when it delivered
// none; on and s are the copy switch and its last pass.
func Line(now, plugin time.Time, on bool, s Status) string {
	const head = "Cowork (Cloud): "
	switch {
	case !plugin.IsZero():
		return head + "works, delivered by the plugin, last " + lastAt(now, plugin)
	case !on:
		return head + "not measured, install the plugin or turn on the copy"
	case !s.OK:
		reason := s.Reason
		if reason == "" {
			reason = "no reason was recorded"
		}
		return head + "not measured, the copy fails: " + reason + ". Check that Claude Code is installed and signed in on this laptop"
	case s.LastPulledAt.IsZero():
		return head + "not measured, the first copy has not run yet"
	}
	line := head + "works, copied with Claude Code, last " + lastAt(now, s.LastPulledAt)
	if s.Unread > 0 {
		noun := "sessions are"
		if s.Unread == 1 {
			noun = "session is"
		}
		line += fmt.Sprintf(". %d %s not read: %s", s.Unread, noun, s.UnreadReason)
	}
	return line
}

// lastAt is "at 12:07" for today, else with the date.
func lastAt(now, t time.Time) string {
	now, t = now.In(time.Local), t.In(time.Local)
	if t.Format("2006-01-02") == now.Format("2006-01-02") {
		return "at " + t.Format("15:04")
	}
	return "on " + t.Format("2006-01-02") + " at " + t.Format("15:04")
}
