package snapshot

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
	"time"

	"burnmon/internal/live"
)

// Run B29, scope steps 1 and 2: each burn unit carries its own session list, built in the same pass as its
// row, so the foot strip of the Burn panel and the unit row cannot drift. The list shows the last 30
// minutes; the lifetime total travels beside it for the hover.

func b29Item(t *testing.T, u BurnUnit, id string) BurnSession {
	t.Helper()
	for _, it := range u.Sessions {
		if it.ID == id {
			return it
		}
	}
	t.Fatalf("no session %q in unit %+v", id, u)
	return BurnSession{}
}

// A live session idle for 40 minutes: the row counts it with 0 tokens and the strip lists it.
func TestLiveIdleSessionCountsInRowAndStrip(t *testing.T) {
	idle := unitSession(`C:\work\app`, "coding", 5000, 2.0, 4.0, t0.Add(-40*time.Minute))
	idle.ID = "idle"
	idle.Model = "claude-opus-5-5"
	units := BurnUnitsWindow([]Session{idle}, nil, t0, 2.0)
	units = BurnUnitsFromChart(units, []Session{idle}, nil, live.Snapshot{BucketSeconds: 60}, t0, 2.0)
	app := unitByProject(t, units, "app")
	if app.SessionCount != 1 || app.Tokens != 0 || app.Cost.USD != 0 {
		t.Errorf("app unit %+v, want 1 session, 0 tokens, 0 cost", app)
	}
	if len(app.Sessions) != 1 {
		t.Fatalf("strip list %+v, want the idle session", app.Sessions)
	}
	it := b29Item(t, app, "idle")
	if it.Tokens != 0 || it.Cost.USD != 0 || it.Model != "claude-opus-5-5" || it.State != "coding" {
		t.Errorf("idle item %+v", it)
	}
	if it.TokensSinceStart != 5000 || it.CostSinceStart == nil || it.CostSinceStart.USD != 2.0 || it.CostSinceStart.EUR != 4.0 {
		t.Errorf("idle item since start %+v", it)
	}
}

// A session with tokens 3 h 10 min ago and 10 min ago: the item holds the 10 minute figures, the lifetime
// total sits in the since-start fields.
func TestStripItemHoldsTheWindowAndTheLifetimeTotal(t *testing.T) {
	s := Build(b28Input())
	app := unitByProject(t, s.BurnUnits, "app")
	it := b29Item(t, app, "long")
	if it.Tokens != 200 || math.Abs(it.Cost.USD-0.2) > 1e-9 || math.Abs(it.Cost.EUR-0.4) > 1e-9 {
		t.Errorf("item window figures %+v, want 200 tokens and USD 0.2", it)
	}
	if it.TokensSinceStart != 900000 || it.CostSinceStart == nil || it.CostSinceStart.USD != 9.0 {
		t.Errorf("item since start %+v, want the lifetime 900000 tokens and USD 9", it)
	}
}

// A session known only to the chart has no lifetime figure (L4): the since-start fields are absent.
func TestChartOnlySessionHasNoSinceStart(t *testing.T) {
	snap := live.Snapshot{BucketSeconds: 60, ChartProjects: map[string]string{"c": "lib"},
		Chart: []live.Bucket{{At: t0.Add(-5 * time.Minute).UTC().Format(time.RFC3339),
			BySession: map[string]live.ClassCounts{"c": {Fresh: 10}}, CostBySession: map[string]float64{"c": 0.1}}}}
	units := BurnUnitsFromChart(nil, nil, nil, snap, t0, 1.0)
	lib := unitByProject(t, units, "lib")
	it := b29Item(t, lib, "c")
	if it.Tokens != 10 || it.TokensSinceStart != 0 || it.CostSinceStart != nil {
		t.Errorf("chart-only item %+v", it)
	}
	raw, _ := json.Marshal(it)
	if strings.Contains(string(raw), "since_start") {
		t.Errorf("a chart-only item writes no since-start key: %s", raw)
	}
}

// A session known only to the chart (likely a subagent of an ended session) reads state "dormant", never an
// empty state word (blind check F1 of run B29). A live session keeps its own state.
func TestChartOnlySessionIsDormant(t *testing.T) {
	snap := live.Snapshot{BucketSeconds: 60, ChartProjects: map[string]string{"c": "lib"},
		Chart: []live.Bucket{{At: t0.Add(-5 * time.Minute).UTC().Format(time.RFC3339),
			BySession: map[string]live.ClassCounts{"c": {Fresh: 10}}, CostBySession: map[string]float64{"c": 0.1}}}}
	units := BurnUnitsFromChart(nil, nil, nil, snap, t0, 1.0)
	it := b29Item(t, unitByProject(t, units, "lib"), "c")
	if it.State != "dormant" {
		t.Errorf("chart-only item state %q, want dormant", it.State)
	}
}

// For every unit the list has session_count items, and the items add up to the unit row.
func TestStripItemsAddUpToTheUnitRow(t *testing.T) {
	idle := unitSession("app", "coding", 70, 0.7, 1.4, t0.Add(-50*time.Minute))
	idle.ID = "idle"
	sub := unitSession("app", "coding", 5, 0.05, 0.1, t0.Add(-1*time.Minute))
	sub.ID, sub.ParentID = "sub", "live"
	liveP := unitSession("app", "coding", 400, 4.0, 8.0, t0.Add(-1*time.Minute))
	liveP.ID = "live"
	in := b28Input()
	in.SessionsList = append(in.SessionsList, listRow("live", "app", 400, 4.0, t0.Add(-1*time.Minute)))
	in.Live.Chart = append(in.Live.Chart, live.Bucket{At: t0.Add(-2 * time.Minute).UTC().Format(time.RFC3339),
		BySession:     map[string]live.ClassCounts{"live": {Fresh: 40}, "sub": {Output: 5}},
		CostBySession: map[string]float64{"live": 0.4, "sub": 0.05}})
	in.Live.ChartProjects["live"], in.Live.ChartProjects["sub"] = "app", "app"
	units := BurnUnitsFromChart(
		BurnUnitsWindow([]Session{idle, sub, liveP}, in.SessionsList, in.Now, in.FXUSDEUR),
		[]Session{idle, sub, liveP}, in.SessionsList, in.Live, in.Now, in.FXUSDEUR)
	for _, u := range units {
		if len(u.Sessions) != u.SessionCount {
			t.Errorf("unit %s: %d strip items, session_count %d", u.Project, len(u.Sessions), u.SessionCount)
		}
		var tok int64
		var usd, eur float64
		for _, it := range u.Sessions {
			tok += it.Tokens
			usd += it.Cost.USD
			eur += it.Cost.EUR
		}
		if tok != u.Tokens || math.Abs(usd-u.Cost.USD) > 1e-9 || math.Abs(eur-u.Cost.EUR) > 1e-9 {
			t.Errorf("unit %s: items %d tokens USD %v EUR %v, row %d tokens %+v", u.Project, tok, usd, eur, u.Tokens, u.Cost)
		}
	}
	app := unitByProject(t, units, "app")
	// idle (live, no turn in the window), sub (its own row), live and long: four sessions.
	if app.SessionCount != 4 {
		t.Errorf("app session_count %d, want 4 (idle, sub, live, long)", app.SessionCount)
	}
	if got := b29Item(t, app, "idle"); got.Tokens != 0 {
		t.Errorf("idle item %+v", got)
	}
}

// The field is additive on the unit: the JSON key is sessions, and a unit with no session writes [].
func TestBurnUnitWritesSessionsKey(t *testing.T) {
	s := Build(b28Input())
	raw, err := json.Marshal(s.BurnUnits)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"sessions":[{"id":"long"`) && !strings.Contains(string(raw), `"sessions":[{"id":"other"`) {
		t.Errorf("burn_units[].sessions missing in %s", raw)
	}
}
