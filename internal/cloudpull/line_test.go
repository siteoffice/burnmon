package cloudpull

import (
	"strings"
	"testing"
	"time"
)

// The one line of the Cowork (Cloud) block: who delivers the numbers and when
// it did last, or why they are not measured.
func TestCloudLine(t *testing.T) {
	now := time.Date(2026, 12, 29, 14, 0, 0, 0, time.Local)
	at := time.Date(2026, 12, 29, 12, 7, 0, 0, time.Local)
	old := at.AddDate(0, 0, -3)
	cases := []struct {
		name   string
		plugin time.Time
		on     bool
		s      Status
		want   string
	}{
		{"plugin", at, false, Status{}, "Cowork (Cloud): works, delivered by the plugin, last at 12:07"},
		{"plugin wins over the copy", at, true, Status{OK: true, LastPulledAt: now}, "Cowork (Cloud): works, delivered by the plugin, last at 12:07"},
		{"plugin, another day", old, false, Status{}, "Cowork (Cloud): works, delivered by the plugin, last on 2026-12-26 at 12:07"},
		{"copy", time.Time{}, true, Status{OK: true, LastPulledAt: at}, "Cowork (Cloud): works, copied with Claude Code, last at 12:07"},
		{"copy, partly", time.Time{}, true, Status{OK: true, LastPulledAt: at, Unread: 1, UnreadReason: "sign in again"},
			"Cowork (Cloud): works, copied with Claude Code, last at 12:07. 1 session is not read: sign in again"},
		{"copy, not yet", time.Time{}, true, Status{OK: true}, "Cowork (Cloud): not measured, the first copy has not run yet"},
		{"neither", time.Time{}, false, Status{}, "Cowork (Cloud): not measured, install the plugin or turn on the copy"},
	}
	for _, c := range cases {
		if got := Line(now, c.plugin, c.on, c.s); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	bad := Line(now, time.Time{}, true, Status{Reason: "claude: not found"})
	for _, w := range []string{"not measured", "claude: not found", "Claude Code is installed and signed in"} {
		if !strings.Contains(bad, w) {
			t.Errorf("failed copy: %q lacks %q", bad, w)
		}
	}
	if CopyLabel != "Copy cloud sessions with Claude Code (only when the plugin is missing)" {
		t.Errorf("CopyLabel = %q", CopyLabel)
	}
}
