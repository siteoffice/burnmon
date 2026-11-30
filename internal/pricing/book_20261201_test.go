package pricing

import (
	"math"
	"testing"

	"burnmon/internal/schema"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

// perMTok prices one event whose only non-zero class is the given one, 1M
// tokens of it, so the USD figure equals the rate in USD per million tokens.
func perMTok(t *testing.T, model, class string, tokens int64) float64 {
	t.Helper()
	cfg := Defaults()
	e := schema.Event{Vendor: "anthropic", Model: model}
	switch class {
	case "in":
		e.Input = tokens
	case "cw":
		e.CacheWrite = int64p(tokens)
	case "cr":
		e.CacheRead = int64p(tokens)
	case "out":
		e.Output = tokens
	}
	usd, _, ok := cfg.anthropicEventCostUSD(e)
	if !ok {
		t.Fatalf("model %s has no book entry", model)
	}
	return usd
}

func TestBook20261201Date(t *testing.T) {
	if d := Defaults().AnthropicBook.Date; d != "2026-12-01" {
		t.Fatalf("book date = %q, want 2026-12-01", d)
	}
}

// Every changed or added rate of the 2026-12-01 pricing page, one assertion
// each. The cache-write 1h rate is read from the book directly because the
// event cost uses the 5-minute write rate.
func TestBook20261201Rates(t *testing.T) {
	m := Defaults().AnthropicBook.Models
	type r struct{ in, w5, w1, cr, out float64 }
	cases := map[string]r{
		"claude-haiku-5-5": {0.10, 0.125, 0.20, 0.01, 0.50},
		"claude-fable-5-2": {8, 10, 16, 0.20, 40},
		"claude-sonnet-5-5": {2.0, 2.50, 4.0, 0.10, 10.0},
	}
	for id, want := range cases {
		got, ok := m[id]
		if !ok {
			t.Fatalf("%s missing from the book", id)
		}
		if !near(got.In, want.in) || !near(got.CacheWrite5m, want.w5) || !near(got.CacheWrite1h, want.w1) ||
			!near(got.CacheRead, want.cr) || !near(got.Out, want.out) {
			t.Errorf("%s rates = %+v, want %+v", id, got, want)
		}
	}
	over := m["claude-haiku-5-5"].Over
	if over == nil {
		t.Fatal("claude-haiku-5-5 has no over-100k rates")
	}
	if !near(over.In, 0.50) || !near(over.CacheWrite5m, 0.625) || !near(over.CacheWrite1h, 1) ||
		!near(over.CacheRead, 0.05) || !near(over.Out, 2.50) {
		t.Errorf("haiku 5.5 over-100k rates = %+v", *over)
	}
	if m["claude-fable-5-2"].Over != nil || m["claude-sonnet-5-5"].Over != nil {
		t.Error("only Haiku 5.5 has a long-prompt tier")
	}
}

// Rows the turn leaves alone.
func TestBook20261201LeavesOtherRows(t *testing.T) {
	m := Defaults().AnthropicBook.Models
	if g := m["claude-opus-5-5"]; !near(g.In, 4) || !near(g.CacheRead, 0.20) || !near(g.Out, 20) {
		t.Errorf("opus 5.5 changed: %+v", g)
	}
	if g := m["claude-fable-5-1"]; !near(g.In, 10) || !near(g.CacheRead, 0.25) || !near(g.Out, 50) {
		t.Errorf("fable 5.1 changed: %+v", g)
	}
	if g := m["claude-haiku-4-5-20251001"]; !near(g.In, 1) || !near(g.CacheRead, 0.10) || g.Over != nil {
		t.Errorf("haiku 4.5 changed: %+v", g)
	}
	if g := m["claude-sonnet-5"]; !near(g.CacheRead, 0.20) {
		t.Errorf("sonnet 5 cache read changed: %+v", g)
	}
}

func TestSonnet55CacheReadIsOneDime(t *testing.T) {
	if got := perMTok(t, "claude-sonnet-5-5", "cr", 1_000_000); !near(got, 0.10) {
		t.Fatalf("sonnet 5.5 1M cache read = %v, want 0.10", got)
	}
}

func TestFable52Cost(t *testing.T) {
	cfg := Defaults()
	got := cfg.CostForEvents([]schema.Event{anthropicEvent("claude-fable-5-2")})
	b := findBasis(t, findVendor(t, got, "anthropic"), BasisAPIList)
	if want := 8.0 + 10 + 0.20 + 40; !near(b.USD, want) {
		t.Fatalf("fable 5.2 USD = %v, want %v", b.USD, want)
	}
}

// Haiku 5.5, prompts up to 100,000 tokens: the low tier, per class.
func TestHaiku55ShortPromptRates(t *testing.T) {
	for class, want := range map[string]float64{"in": 0.10, "cw": 0.125, "cr": 0.01, "out": 0.50} {
		if got := perMTok(t, "claude-haiku-5-5", class, 1_000_000); class == "out" {
			// Output is not part of the prompt, so 1M output on a zero prompt is short.
			if !near(got, want) {
				t.Errorf("%s short = %v, want %v", class, got, want)
			}
		} else {
			// 1M of a prompt class is over the threshold by itself: price 100k of it.
			got = perMTok(t, "claude-haiku-5-5", class, 100_000) * 10
			if !near(got, want) {
				t.Errorf("%s short = %v, want %v", class, got, want)
			}
		}
	}
}

// Haiku 5.5, prompts over 100,000 tokens: every token of the request pays the
// higher rates, per class.
func TestHaiku55LongPromptRates(t *testing.T) {
	cfg := Defaults()
	for class, want := range map[string]float64{"in": 0.50, "cw": 0.625, "cr": 0.05} {
		e := schema.Event{Vendor: "anthropic", Model: "claude-haiku-5-5"}
		switch class {
		case "in":
			e.Input = 1_000_000
		case "cw":
			e.CacheWrite = int64p(1_000_000)
		case "cr":
			e.CacheRead = int64p(1_000_000)
		}
		usd, _, _ := cfg.anthropicEventCostUSD(e)
		if !near(usd, want) {
			t.Errorf("%s long = %v, want %v", class, usd, want)
		}
	}
	e := schema.Event{Vendor: "anthropic", Model: "claude-haiku-5-5", Input: 100_001, Output: 1_000_000}
	usd, _, _ := cfg.anthropicEventCostUSD(e)
	if want := (100_001*0.50 + 1_000_000*2.50) / 1e6; !near(usd, want) {
		t.Errorf("output of a long request = %v, want %v", usd, want)
	}
}

// One test each side of the threshold and one exactly at it.
func TestHaiku55Threshold(t *testing.T) {
	cfg := Defaults()
	price := func(prompt int64) float64 {
		usd, _, _ := cfg.anthropicEventCostUSD(schema.Event{Vendor: "anthropic", Model: "claude-haiku-5-5", Input: prompt})
		return usd
	}
	if got, want := price(99_999), 99_999*0.10/1e6; !near(got, want) {
		t.Errorf("99,999 = %v, want %v (low tier)", got, want)
	}
	if got, want := price(100_000), 100_000*0.10/1e6; !near(got, want) {
		t.Errorf("exactly 100,000 = %v, want %v (low tier)", got, want)
	}
	if got, want := price(100_001), 100_001*0.50/1e6; !near(got, want) {
		t.Errorf("100,001 = %v, want %v (high tier)", got, want)
	}
}

// The prompt length counts input, cache writes and cache reads together.
func TestHaiku55PromptCountsCache(t *testing.T) {
	cfg := Defaults()
	e := schema.Event{Vendor: "anthropic", Model: "claude-haiku-5-5",
		Input: 1_000, CacheWrite: int64p(20_000), CacheRead: int64p(80_001)}
	usd, _, _ := cfg.anthropicEventCostUSD(e)
	want := (1_000*0.50 + 20_000*0.625 + 80_001*0.05) / 1e6
	if !near(usd, want) {
		t.Fatalf("cache-heavy request = %v, want %v (high tier, prompt 101,001)", usd, want)
	}
	e.CacheRead = int64p(79_000)
	usd, _, _ = cfg.anthropicEventCostUSD(e)
	want = (1_000*0.10 + 20_000*0.125 + 79_000*0.01) / 1e6
	if !near(usd, want) {
		t.Fatalf("prompt exactly 100,000 = %v, want %v (low tier)", usd, want)
	}
}

// Each request is priced on its own: a short and a long request are not
// merged into one long one.
func TestHaiku55EachRequestOnItsOwn(t *testing.T) {
	cfg := Defaults()
	a := schema.Event{Vendor: "anthropic", Model: "claude-haiku-5-5", RequestID: "a", Input: 60_000}
	b := schema.Event{Vendor: "anthropic", Model: "claude-haiku-5-5", RequestID: "b", Input: 60_000}
	got := findBasis(t, findVendor(t, cfg.CostForEvents([]schema.Event{a, b}), "anthropic"), BasisAPIList).USD
	if want := 2 * 60_000 * 0.10 / 1e6; !near(got, want) {
		t.Fatalf("two 60k requests = %v, want %v", got, want)
	}
}

// An aggregate row (the Sessions list sums many requests) carries the tier its
// group was split by, so its total is not pushed over the threshold by the sum.
func TestHaiku55AggregateCarriesItsTier(t *testing.T) {
	cfg := Defaults()
	no, yes := false, true
	short := schema.Event{Vendor: "anthropic", Model: "claude-haiku-5-5", Input: 900_000, LongPrompt: &no}
	long := schema.Event{Vendor: "anthropic", Model: "claude-haiku-5-5", Input: 900_000, LongPrompt: &yes}
	if usd, _, _ := cfg.anthropicEventCostUSD(short); !near(usd, 900_000*0.10/1e6) {
		t.Errorf("short aggregate = %v", usd)
	}
	if usd, _, _ := cfg.anthropicEventCostUSD(long); !near(usd, 900_000*0.50/1e6) {
		t.Errorf("long aggregate = %v", usd)
	}
}

func TestHaiku55IsPriced(t *testing.T) {
	cfg := Defaults()
	_, _, label, unpriced := cfg.EventCost(schema.Event{Vendor: "anthropic", Model: "claude-haiku-5-5", Input: 10})
	if unpriced || label != "Claude Haiku 5.5" {
		t.Fatalf("haiku 5.5 unpriced=%v label=%q", unpriced, label)
	}
}
