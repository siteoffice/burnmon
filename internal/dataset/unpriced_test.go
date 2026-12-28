package dataset_test

import (
	"testing"
	"time"

	"burnmon/internal/agg"
	"burnmon/internal/dataset"
	"burnmon/internal/pricing"
	"burnmon/internal/schema"
)

// The Overview's buckets carry the tokens without a price next to the money.
func TestBucketsCarryUnpricedTokens(t *testing.T) {
	cfg := pricing.Defaults()
	at := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	events := []schema.Event{
		{Vendor: "openai", Agent: "codex", Surface: "cli", SessionID: "b", RequestID: "2",
			At: at, Model: "no-such-model", Input: 700, Output: 300},
	}
	months, _, days, _ := agg.Build(dataset.SessionsFromEvents(events, &cfg), at.AddDate(0, 0, -1))
	for name, b := range map[string]*agg.Bucket{"month": months["2026-12"], "day": days["2026-12-10"]} {
		if b == nil {
			t.Fatalf("no %s bucket", name)
		}
		if b.Unpriced != 1000 || b.BySurface["cli"].Unpriced != 1000 {
			t.Errorf("%s: %d and by surface %d tokens without a price, want 1000", name, b.Unpriced, b.BySurface["cli"].Unpriced)
		}
	}
	for label, m := range months["2026-12"].ByModel {
		if m.Unpriced != 1000 {
			t.Errorf("model %s: %d tokens without a price, want 1000", label, m.Unpriced)
		}
	}
}
