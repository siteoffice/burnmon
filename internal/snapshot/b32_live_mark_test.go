package snapshot

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"burnmon/internal/live"
)

// Run B32: burn_units[].sessions[].live is true for a session of the live list, also one with no turn in the
// window and one that is silent ("dormant" stage). A list row or a session only the chart knows has no mark, so
// the foot strip can put live idle sessions before ended ones. The field is additive: schema_version stays 1.
func TestBurnSessionsMarkLiveOnes(t *testing.T) {
	idle := unitSession("app", "dormant", 500, 0.5, 1.0, t0.Add(-25*time.Minute))
	idle.ID = "idle-live"
	rows := []live.ListRow{listRow("ended-row", `C:\work\app`, 900, 9.0, t0.Add(-20*time.Minute))}
	snap := live.Snapshot{BucketSeconds: 60, ChartProjects: map[string]string{"chart-only": "app"}, Chart: []live.Bucket{
		{At: t0.Add(-5 * time.Minute).UTC().Format(time.RFC3339), BySession: map[string]live.ClassCounts{"chart-only": {Fresh: 70}, "ended-row": {Fresh: 40}}, CostBySession: map[string]float64{"chart-only": 0.1, "ended-row": 0.1}},
	}}
	units := BurnUnitsWindow([]Session{idle}, rows, t0, 2.0)
	out := BurnUnitsFromChart(units, []Session{idle}, rows, snap, t0, 2.0)
	app := unitByProject(t, out, "app")
	byID := map[string]BurnSession{}
	for _, s := range app.Sessions {
		byID[s.ID] = s
	}
	if len(byID) != 3 {
		t.Fatalf("want 3 sessions in app, got %+v", app.Sessions)
	}
	if !byID["idle-live"].Live || byID["idle-live"].Tokens != 0 {
		t.Errorf("live idle session = %+v, want live true and 0 tokens in the window", byID["idle-live"])
	}
	if byID["ended-row"].Live || byID["chart-only"].Live {
		t.Errorf("list row %+v and chart-only session %+v must not be live", byID["ended-row"], byID["chart-only"])
	}
	// omitempty: a not-live session writes no "live" key, so an older reader sees the same JSON as before.
	b, _ := json.Marshal(byID["ended-row"])
	if strings.Contains(string(b), `"live"`) {
		t.Errorf("not-live session JSON holds a live key: %s", b)
	}
	b, _ = json.Marshal(byID["idle-live"])
	if !strings.Contains(string(b), `"live":true`) {
		t.Errorf("live session JSON lacks live:true: %s", b)
	}
}
