package live

import (
	"math"
	"strconv"
	"testing"
	"time"

	"burnmon/internal/schema"
)

// The live cost says "API price equivalent": it is the list price, cache
// included, with and without a subscription, and the session list shows the
// same amount.
func TestLiveCostIsListPrice(t *testing.T) {
	now := time.Date(2026, 12, 1, 20, 0, 0, 0, time.UTC)
	var events []schema.Event
	for i := 0; i < 20; i++ {
		e := headlessEvent("s", now.Add(-time.Duration(20-i)*30*time.Second), "")
		e.RequestID = "r" + strconv.Itoa(i)
		e.Entrypoint, e.Model = "cli", "claude-opus-5-6"
		cw, cw1, cr := int64(2000), int64(500), int64(100_000)
		e.Input, e.Output, e.CacheWrite, e.CacheWrite1h, e.CacheRead = 1000, 300, &cw, &cw1, &cr
		events = append(events, e)
	}
	// By hand, per turn, in dollars per million tokens: input 4, 5 minute write
	// 5, 1 hour write 8, cache read 0.20, output 20.
	turn := (1000*4.0 + 1500*5.0 + 500*8.0 + 100_000*0.20 + 300*20.0) / 1e6
	want := 20 * turn

	for _, calibrated := range []string{"", "2026-11-01"} {
		cfg := testConfig()
		cfg.Subscription.CalibratedOn = calibrated
		cfg.Subscription.OutputCostFactor = 0.1
		st := recentStore(t, events)
		snap := BuildSnapshot(events, cfg, now)
		if len(snap.Sessions) != 1 {
			t.Fatalf("sessions = %d, want 1", len(snap.Sessions))
		}
		near := func(what string, got, want float64) {
			t.Helper()
			if math.Abs(got-want) > 1e-9 {
				t.Errorf("calibrated %q: %s = %v, want %v", calibrated, what, got, want)
			}
		}
		near("window cost", snap.Sessions[0].Cost, want)
		var chart float64
		for _, b := range snap.Chart {
			chart += b.Cost
		}
		near("chart cost", chart, want)
		if err := ApplySessionTotals(snap.Sessions, st, cfg); err != nil {
			t.Fatal(err)
		}
		near("lifetime cost", snap.Sessions[0].Cost, want)
		rows, err := BuildSessionsList(events, snap, st, cfg, now)
		if err != nil || len(rows) != 1 {
			t.Fatalf("rows %+v err %v", rows, err)
		}
		near("session list cost_usd", rows[0].CostUSD, want)
		runs, err := BuildRecentUnattended(st, cfg, now.Add(2*time.Hour))
		if err != nil {
			t.Fatal(err)
		}
		if len(runs) != 0 {
			near("run row cost", runs[0].CostUSD, want)
		}
		d, err := BuildTurnDetail(st, cfg, "s", 1)
		if err != nil {
			t.Fatal(err)
		}
		near("turn cost", d.Cost, turn)
	}
}

// A headless run shows the list price too, also with a subscription.
func TestRunRowCostIsListPriceWithSubscription(t *testing.T) {
	now := time.Date(2026, 12, 1, 20, 0, 0, 0, time.UTC)
	e := headlessEvent("h", now.Add(-2*time.Hour), "")
	e.Model = "claude-opus-5-6"
	cr := int64(1_000_000)
	e.Input, e.Output, e.CacheRead = 0, 1000, &cr
	cfg := testConfig()
	cfg.Subscription.CalibratedOn, cfg.Subscription.OutputCostFactor = "2026-11-01", 0.1
	rows, err := BuildRecentUnattended(recentStore(t, []schema.Event{e}), cfg, now)
	if err != nil || len(rows) != 1 {
		t.Fatalf("rows %+v err %v", rows, err)
	}
	if want := (1_000_000*0.20 + 1000*20.0) / 1e6; math.Abs(rows[0].CostUSD-want) > 1e-9 {
		t.Errorf("run row cost = %v, want %v", rows[0].CostUSD, want)
	}
}
