package snapshot

import (
	"testing"
	"time"

	"burnmon/internal/live"
)

// Run B27, turn B27.2, scope step 9: Burn counts the last 30 minutes, as BurnMon Dev does.

func listRow(id, project string, tokens int64, usd float64, last time.Time) live.ListRow {
	return live.ListRow{Vendor: "anthropic", SessionID: id, Agent: "claude-code", Project: project, State: live.StateEnded,
		LastTurn: last.UTC().Format(time.RFC3339), Tokens: tokens, CostUSD: usd}
}

// window_sessions: a session whose last turn was 20 minutes ago counts in the units, one of 40 minutes
// ago does not, and a session that is also live is counted once.
func TestBurnUnitsCountTheLast30Minutes(t *testing.T) {
	live1 := unitSession("app", "coding", 100, 1.0, 0.5, t0.Add(-2*time.Minute))
	live1.ID = "live-1"
	rows := []live.ListRow{
		listRow("live-1", "app", 100, 1.0, t0.Add(-2*time.Minute)),
		listRow("old-20", "lib", 40, 0.4, t0.Add(-20*time.Minute)),
		listRow("old-40", "gone", 999, 9.0, t0.Add(-40*time.Minute)),
	}
	units := BurnUnitsWindow([]Session{live1}, rows, t0, 1.0)
	if len(units) != 2 {
		t.Fatalf("want the units app and lib, got %+v", units)
	}
	app := unitByProject(t, units, "app")
	if app.SessionCount != 1 || app.Tokens != 100 {
		t.Errorf("a live session must count once: %+v", app)
	}
	lib := unitByProject(t, units, "lib")
	if lib.Tokens != 40 || lib.Cost.USD != 0.4 || lib.State != "dormant" || lib.AgeSeconds != 20*60 {
		t.Errorf("a session of 20 minutes ago counts, as dormant: %+v", lib)
	}
	for _, u := range units {
		if u.Project == "gone" {
			t.Errorf("a session of 40 minutes ago must not count: %+v", u)
		}
	}
}

func TestBurnUnitsWindowKeepsNoPriceAndTheFXRate(t *testing.T) {
	r := listRow("s", "lib", 5, 0, t0.Add(-10*time.Minute))
	r.NoPrice = true
	units := BurnUnitsWindow(nil, []live.ListRow{r}, t0, 2.0)
	if len(units) != 1 || !units[0].NoPrice {
		t.Fatalf("no_price must carry over: %+v", units)
	}
	r2 := listRow("s2", "lib", 5, 1.5, t0.Add(-10*time.Minute))
	if u := BurnUnitsWindow(nil, []live.ListRow{r2}, t0, 2.0); u[0].Cost.EUR != 3.0 {
		t.Errorf("eur = usd x fx: %+v", u[0].Cost)
	}
}

// The Build call uses the window: the snapshot units hold the 20 minute row and not the 40 minute row,
// and the burn block names its 30 minute figures next to the 5 minute fields it keeps.
func TestBuildBurnUnitsAndBurnUse30Minutes(t *testing.T) {
	in := Input{Now: t0, TickSeconds: 5, FXUSDEUR: 1.0,
		SessionsList: []live.ListRow{
			listRow("a", "lib", 40, 0.4, t0.Add(-20*time.Minute)),
			listRow("b", "gone", 999, 9, t0.Add(-40*time.Minute)),
		},
		Live: live.Snapshot{GeneratedAt: t0.UTC().Format(time.RFC3339), BucketSeconds: 60,
			Chart: []live.Bucket{
				{At: t0.Add(-20 * time.Minute).UTC().Format(time.RFC3339), BySession: map[string]live.ClassCounts{"a": {Fresh: 600}}, Cost: 0.6},
				{At: t0.Add(-2 * time.Minute).UTC().Format(time.RFC3339), BySession: map[string]live.ClassCounts{"a": {Fresh: 300}}, Cost: 0.3},
			}},
	}
	s := Build(in)
	if len(s.BurnUnits) != 1 || s.BurnUnits[0].Project != "lib" {
		t.Fatalf("units %+v", s.BurnUnits)
	}
	b := s.Burn
	if b.WindowMinutes != 30 || b.TokensLast30Min != 900 || b.TokensPerMinute30 != 30 || b.Cost30.USD < 0.89 || b.Cost30.USD > 0.91 {
		t.Errorf("30 minute burn %+v", b)
	}
	if b.TokensLast5Min != 300 {
		t.Errorf("the 5 minute fields stay as they were: %+v", b)
	}
}
