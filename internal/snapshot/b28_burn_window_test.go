package snapshot

import (
	"math"
	"testing"
	"time"

	"burnmon/internal/live"
)

// Run B28, scope step 2: the unit rows and the header count the last 30 minutes only, from the same
// chart buckets as the 30 minute rate. A session with tokens 3 hours ago and 10 minutes ago counts
// only the tokens of 10 minutes ago.
func b28Input() Input {
	at := func(d time.Duration) string { return t0.Add(d).UTC().Format(time.RFC3339) }
	long := listRow("long", `C:\work\app`, 900000, 9.0, t0.Add(-10*time.Minute)) // lifetime totals: 3 hours of work
	other := listRow("other", `C:\work\lib`, 50, 0.5, t0.Add(-5*time.Minute))
	return Input{Now: t0, TickSeconds: 5, FXUSDEUR: 2.0,
		SessionsList: []live.ListRow{long, other},
		Live: live.Snapshot{GeneratedAt: at(0), BucketSeconds: 60,
			ChartProjects: map[string]string{"long": "app", "other": "lib"},
			Chart: []live.Bucket{
				// 3 hours ago is outside the 30 minute window of the rate and of the units.
				{At: at(-3 * time.Hour), BySession: map[string]live.ClassCounts{"long": {Fresh: 5000}}, Cost: 5, CostBySession: map[string]float64{"long": 5}},
				{At: at(-10 * time.Minute), BySession: map[string]live.ClassCounts{"long": {Fresh: 200}}, Cost: 0.2, CostBySession: map[string]float64{"long": 0.2}},
				{At: at(-5 * time.Minute), BySession: map[string]live.ClassCounts{"other": {Fresh: 30, Output: 20}}, Cost: 0.5, CostBySession: map[string]float64{"other": 0.5}},
			}},
	}
}

func TestBurnUnitsCountOnlyTheLast30MinutesOfASession(t *testing.T) {
	s := Build(b28Input())
	app := unitByProject(t, s.BurnUnits, "app")
	if app.Tokens != 200 {
		t.Errorf("app tokens %d, want 200 (the 3 hour old tokens and the lifetime total do not count)", app.Tokens)
	}
	if math.Abs(app.Cost.USD-0.2) > 1e-9 || math.Abs(app.Cost.EUR-0.4) > 1e-9 {
		t.Errorf("app cost %+v, want USD 0.2 and EUR 0.4", app.Cost)
	}
	if app.SessionCount != 1 {
		t.Errorf("app session_count %d, want 1", app.SessionCount)
	}
	lib := unitByProject(t, s.BurnUnits, "lib")
	if lib.Tokens != 50 || math.Abs(lib.Cost.USD-0.5) > 1e-9 {
		t.Errorf("lib unit %+v, want 50 tokens and USD 0.5", lib)
	}
}

func TestBurnRowsAddUpToTheHeaderAndTheRate(t *testing.T) {
	s := Build(b28Input())
	var tok int64
	var usd float64
	for _, u := range s.BurnUnits {
		tok += u.Tokens
		usd += u.Cost.USD
	}
	if tok != s.BurnUnitsTotal.Tokens || math.Abs(usd-s.BurnUnitsTotal.Cost.USD) > 1e-9 {
		t.Errorf("rows %d tokens, USD %v; header %+v", tok, usd, s.BurnUnitsTotal)
	}
	if s.BurnUnitsTotal.Tokens != s.Burn.TokensLast30Min {
		t.Errorf("header tokens %d, rate window tokens %d", s.BurnUnitsTotal.Tokens, s.Burn.TokensLast30Min)
	}
	if math.Abs(s.BurnUnitsTotal.Cost.USD-s.Burn.Cost30.USD) > 1e-9 {
		t.Errorf("header cost %v, rate window cost %v", s.BurnUnitsTotal.Cost.USD, s.Burn.Cost30.USD)
	}
}
