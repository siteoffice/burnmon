package live

import (
	"math"
	"testing"
	"time"

	"burnmon/internal/schema"
)

func haikuRequest(sess, req string, at time.Time, input int64) schema.Event {
	e := headlessEvent(sess, at, "")
	e.RequestID = req
	e.Model = "claude-haiku-5-5"
	e.Input, e.Output = input, 1000
	return e
}

// The run row of a Haiku 5.5 run shows a price above zero, not "no price".
func TestRecentUnattendedHaiku55HasPrice(t *testing.T) {
	now := time.Date(2026, 12, 1, 20, 0, 0, 0, time.UTC)
	st := recentStore(t, []schema.Event{haikuRequest("h", "r1", now.Add(-2*time.Hour), 50_000)})
	got, err := BuildRecentUnattended(st, testConfig(), now)
	if err != nil || len(got) != 1 {
		t.Fatalf("rows %+v err %v", got, err)
	}
	if got[0].NoPrice || got[0].CostUSD <= 0 {
		t.Fatalf("haiku 5.5 row has no price: %+v", got[0])
	}
}

// Two requests of one Haiku 5.5 run, one at 50,000 prompt tokens and one at
// 150,000, are priced each on its own tier. The sum of their prompts is over
// 100,000, but the run is not one long request.
func TestHaiku55SessionTotalsPriceEachRequest(t *testing.T) {
	now := time.Date(2026, 12, 1, 20, 0, 0, 0, time.UTC)
	at := now.Add(-2 * time.Hour)
	events := []schema.Event{
		haikuRequest("h", "r1", at, 50_000),
		haikuRequest("h", "r2", at.Add(time.Minute), 150_000),
	}
	cfg := testConfig()
	var want float64
	for _, e := range events {
		usd, _, _, _ := cfg.EventCost(e)
		want += usd
	}
	// Hand check: (50k*0.10 + 1k*0.50 + 150k*0.50 + 1k*2.50) / 1e6.
	if hand := (50_000*0.10 + 1_000*0.50 + 150_000*0.50 + 1_000*2.50) / 1e6; math.Abs(hand-want) > 1e-9 {
		t.Fatalf("per-request figure %v differs from hand figure %v", want, hand)
	}
	st := recentStore(t, events)

	s := &Session{Vendor: "anthropic", SessionID: "h"}
	if err := ApplySessionTotals([]*Session{s}, st, cfg); err != nil {
		t.Fatal(err)
	}
	if s.BusinessCost == nil || math.Abs(s.BusinessCost.USD-want) > 1e-9 {
		t.Fatalf("Sessions list cost = %+v, want %v", s.BusinessCost, want)
	}

	rows, err := BuildRecentUnattended(st, cfg, now)
	if err != nil || len(rows) != 1 {
		t.Fatalf("rows %+v err %v", rows, err)
	}
	if math.Abs(rows[0].CostUSD-want) > 1e-9 || rows[0].CostUSD != s.BusinessCost.USD {
		t.Fatalf("run row cost = %v, Sessions list %v, want %v", rows[0].CostUSD, s.BusinessCost.USD, want)
	}
}
