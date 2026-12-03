package lamp

import (
	"strings"
	"testing"

	"burnmon/internal/snapshot"
)

// Rule 20, row BD24 (run B20): the off lamp names snapshot.json, tells a
// stale or unreadable file from a missing one, and gives an action.
func TestOffWordsByStatus(t *testing.T) {
	for _, status := range []string{snapshot.StatusMissing, snapshot.StatusStale, snapshot.StatusUnreadable, snapshot.StatusUnsupported} {
		st := Compute(Input{Now: t0, Settings: DefaultSettings(), Status: status})
		if st.Mood != MoodOff {
			t.Errorf("%s: mood %q, want off", status, st.Mood)
		}
		if !strings.Contains(st.Headline, "snapshot.json") {
			t.Errorf("%s: headline %q does not name snapshot.json", status, st.Headline)
		}
		if !strings.Contains(st.Line, "BurnMon Dev") {
			t.Errorf("%s: line %q gives no action naming BurnMon Dev", status, st.Line)
		}
	}
	stale := Compute(Input{Now: t0, Settings: DefaultSettings(), Status: snapshot.StatusStale})
	missing := Compute(Input{Now: t0, Settings: DefaultSettings(), Status: snapshot.StatusMissing})
	if stale.Headline == missing.Headline {
		t.Errorf("stale and missing share the headline %q", stale.Headline)
	}
	if strings.Contains(stale.Headline, "not running") {
		t.Errorf("a stale file must not read as not running: %q", stale.Headline)
	}
	// No status given (older callers, demo): the old words stay.
	if got := Compute(Input{Now: t0, Settings: DefaultSettings()}).Headline; got != "BurnMon is not running" {
		t.Errorf("no status: headline %q", got)
	}
}
