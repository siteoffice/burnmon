package pricing

import (
	"testing"

	"burnmon/internal/schema"
)

// E11-4: a 1-hour cache write is priced at the 1-hour rate, the rest of the
// cache writes of the event at the 5-minute rate.
func TestCacheWrite1hPricedAtOwnRate(t *testing.T) {
	cfg := Defaults()
	// Sonnet 5.5: 5m 2.50, 1h 4.0 USD per million. 1M written, 400k of it 1h.
	e := schema.Event{Vendor: "anthropic", Model: "claude-sonnet-5-5",
		CacheWrite: int64p(1_000_000), CacheWrite1h: int64p(400_000)}
	usd, _, ok := cfg.anthropicEventCostUSD(e)
	if !ok {
		t.Fatal("no book entry")
	}
	if want := 0.6*2.50 + 0.4*4.0; !near(usd, want) {
		t.Fatalf("usd = %v, want %v", usd, want)
	}
	// No 1-hour field: every write stays at the 5-minute rate (L15, no backfill).
	e.CacheWrite1h = nil
	usd, _, _ = cfg.anthropicEventCostUSD(e)
	if !near(usd, 2.50) {
		t.Fatalf("5m only usd = %v, want 2.50", usd)
	}
}

// A 1-hour share above the cache-write total cannot price negative 5-minute tokens.
func TestCacheWrite1hClampedToTotal(t *testing.T) {
	cfg := Defaults()
	e := schema.Event{Vendor: "anthropic", Model: "claude-sonnet-5-5",
		CacheWrite: int64p(100), CacheWrite1h: int64p(500)}
	usd, _, _ := cfg.anthropicEventCostUSD(e)
	if want := 100 * 4.0 / 1e6; !near(usd, want) {
		t.Fatalf("usd = %v, want %v", usd, want)
	}
}

// A long Haiku 5.5 request pays the over-100k 1-hour rate for its 1-hour writes.
func TestCacheWrite1hHaiku55LongTier(t *testing.T) {
	cfg := Defaults()
	e := schema.Event{Vendor: "anthropic", Model: "claude-haiku-5-5",
		CacheWrite: int64p(200_000), CacheWrite1h: int64p(200_000)}
	usd, _, _ := cfg.anthropicEventCostUSD(e)
	if want := 200_000 * 1.0 / 1e6; !near(usd, want) {
		t.Fatalf("usd = %v, want %v", usd, want)
	}
}

// E11-1: the subscription share of a long Haiku 5.5 request uses the high in
// and out rates, times the output cost factor.
func TestHaiku55SubShareLongPromptUsesHighRates(t *testing.T) {
	cfg := Defaults()
	cfg.Subscription.OutputCostFactor = 2.0
	e := schema.Event{Vendor: "anthropic", Model: "claude-haiku-5-5", Input: 100_001, Output: 1000}
	got := cfg.anthropicEventSubCostUSD(e)
	want := (100_001*0.50 + 1000*2.50) / 1e6 * 2.0
	if !near(got, want) {
		t.Fatalf("sub = %v, want %v (high rates)", got, want)
	}
	e.Input = 100_000
	got = cfg.anthropicEventSubCostUSD(e)
	want = (100_000*0.10 + 1000*0.50) / 1e6 * 2.0
	if !near(got, want) {
		t.Fatalf("sub at 100,000 = %v, want %v (low rates)", got, want)
	}
}
