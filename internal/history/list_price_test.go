package history_test

import (
	"math"
	"testing"
	"time"

	"burnmon/internal/history"
	"burnmon/internal/pricing"
	"burnmon/internal/schema"
)

// With a subscription History shows the API list price too, the amount the live
// view and the session list show for the same calls.
func TestHistoryShowsListPriceWithSubscription(t *testing.T) {
	cfg := pricing.Defaults()
	cfg.Subscription.CalibratedOn = "2026-12-01"
	e := schema.Event{Vendor: "anthropic", Agent: "claude-code", SessionID: "a", RequestID: "1", Model: "claude-opus-5-6",
		Client: "c", At: time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC), Input: 1000, Output: 1500}
	want, _, _, unpriced := cfg.EventCost(e)
	if unpriced || want <= 0 {
		t.Fatalf("list price %v, unpriced %v", want, unpriced)
	}
	p := history.Build([]schema.Event{e}, &cfg, history.Filter{Period: "day"})
	for name, got := range map[string]*float64{"total": p.Totals.CostUSD, "row": p.Rows[0].CostUSD,
		"vendor": p.Rows[0].ByVendor["claude-code"].CostUSD, "client": p.ClientRows[0].CostUSD} {
		if got == nil || math.Abs(*got-want) > 1e-12 {
			t.Errorf("%s cost %v, want the list price %v", name, got, want)
		}
	}
}
