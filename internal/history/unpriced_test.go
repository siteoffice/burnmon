package history_test

import (
	"testing"
	"time"

	"burnmon/internal/history"
	"burnmon/internal/pricing"
	"burnmon/internal/schema"
)

// One priced and one unpriced model: the money of the priced tokens and the
// number of tokens without a price are both there. With nothing priced there
// is no amount at all, not 0.
func TestHistoryShowsUnpricedTokens(t *testing.T) {
	cfg := pricing.Defaults()
	at := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	priced := schema.Event{Vendor: "anthropic", Agent: "claude-code", SessionID: "a", RequestID: "1",
		At: at, Model: "claude-opus-5-6", Input: 1_000_000}
	unpriced := schema.Event{Vendor: "openai", Agent: "codex", SessionID: "b", RequestID: "2",
		At: at, Model: "no-such-model", Input: 700, Output: 300}

	p := history.Build([]schema.Event{priced, unpriced}, &cfg, history.Filter{Period: "day"})
	if p.Totals.CostUSD == nil || *p.Totals.CostUSD != 4 {
		t.Errorf("total cost %v, want 4", p.Totals.CostUSD)
	}
	if p.Totals.UnpricedTokens != 1000 || p.Rows[0].UnpricedTokens != 1000 {
		t.Errorf("tokens without a price: total %d, row %d, want 1000", p.Totals.UnpricedTokens, p.Rows[0].UnpricedTokens)
	}

	p = history.Build([]schema.Event{unpriced}, &cfg, history.Filter{Period: "day"})
	if p.Totals.CostUSD != nil || p.Rows[0].CostUSD != nil || p.Rows[0].ByVendor["codex"].CostUSD != nil {
		t.Errorf("nothing priced, yet an amount: %v %v", p.Totals.CostUSD, p.Rows[0].CostUSD)
	}
	if p.Totals.UnpricedTokens != 1000 {
		t.Errorf("tokens without a price %d, want 1000", p.Totals.UnpricedTokens)
	}
}
