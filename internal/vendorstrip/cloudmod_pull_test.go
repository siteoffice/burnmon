package vendorstrip

import (
	"testing"
	"time"

	"burnmon/internal/cloudpull"
	"burnmon/internal/pricing"
)

// modPullFixture is pullStripFixture with a burnmon-cloud mod that delivered
// today: its newest row is the fixture's own usage of 17 Nov, 08:00 UTC.
func modPullFixture(t *testing.T, status cloudpull.Status) Payload {
	t.Helper()
	at := time.Date(2026, 11, 17, 8, 0, 0, 0, time.UTC)
	old := cloudModNewest
	cloudModNewest = func() (time.Time, bool) { return at, true }
	defer func() { cloudModNewest = old }()
	return pullStripFixtureLast(t, &pricing.Config{CloudPull: true}, status, time.Date(2026, 11, 17, 9, 0, 0, 0, time.UTC), at)
}

// The mod's rows are in the store, so a pull that fails for some or for all
// sessions must not hide them behind "not measured": every period that holds
// the mod's newest row keeps its number with the +, in the row and the total.
func TestCloudModDeliveryCountsWhileThePullFails(t *testing.T) {
	for name, status := range map[string]cloudpull.Status{
		"some sessions fail": {OK: true, Unread: 142, UnreadReason: "x", LastMeasured: time.Date(2026, 11, 15, 12, 0, 0, 0, time.UTC)},
		"the pull fails":     {Reason: "Claude Code is not signed in"},
	} {
		p := modPullFixture(t, status)
		for _, r := range []Row{rowOf(p, "cowork-cloud"), p.Total} {
			if r.TodayNote != NotePartial || r.WeekNote != NotePartial || r.MonthNote != NotePartial {
				t.Errorf("%s: %s notes %q %q %q, want partial on all", name, r.AgentLabel, r.TodayNote, r.WeekNote, r.MonthNote)
			}
		}
	}
	p := modPullFixture(t, cloudpull.Status{Reason: "Claude Code is not signed in"})
	if want := "Cowork (Cloud) partly measured, by the cloud mod. The pull fails: Claude Code is not signed in"; p.CloudTip != want {
		t.Errorf("tip = %q, want %q", p.CloudTip, want)
	}
}
