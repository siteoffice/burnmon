package pricing

import (
	"testing"

	"burnmon/internal/schema"
)

// The models added from the two price pages, read on 2026-12-27.
func TestBook20261227AddedModels(t *testing.T) {
	cfg := Defaults()
	for id, want := range map[string][5]float64{
		"claude-fable-5":             {10, 12.50, 20, 1, 50},
		"claude-opus-4-8":            {5, 6.25, 10, 0.50, 25},
		"claude-opus-4-7":            {5, 6.25, 10, 0.50, 25},
		"claude-opus-4-6":            {5, 6.25, 10, 0.50, 25},
		"claude-opus-4-5-20251101":   {5, 6.25, 10, 0.50, 25},
		"claude-opus-4-1-20250805":   {15, 18.75, 30, 1.50, 75},
		"claude-opus-4-20250514":     {15, 18.75, 30, 1.50, 75},
		"claude-sonnet-4-6":          {3, 3.75, 6, 0.30, 15},
		"claude-sonnet-4-5-20250929": {3, 3.75, 6, 0.30, 15},
		"claude-sonnet-4-20250514":   {3, 3.75, 6, 0.30, 15},
	} {
		m := cfg.AnthropicBook.Models[id]
		if got := [5]float64{m.In, m.CacheWrite5m, m.CacheWrite1h, m.CacheRead, m.Out}; got != want {
			t.Errorf("%s rates = %v, want %v", id, got, want)
		}
	}
	for id, want := range map[string][4]float64{
		"claude-sonnet-5-5": {2, 0.10, 2.50, 10},
		"claude-sonnet-5-6": {2, 0.10, 2.50, 10},
		"claude-opus-5-6":   {4, 0.20, 5, 20},
		"claude-fable-5-2":  {8, 0.20, 10, 40},
		"claude-haiku-5-5":  {0.10, 0.01, 0.125, 0.50},
		"claude-sonnet-4-6": {3, 0.30, 3.75, 15},
		"claude-opus-4-8":   {5, 0.50, 6.25, 25},
		"gpt-5.4-nano":      {0.20, 0.02, 0, 1.25},
		"gpt-5.6-sol":       {4, 0.40, 5, 20},
		"gpt-6.1-sol":       {2, 0.10, 2.50, 10},
		"gpt-6.3-astra":     {8, 0.40, 10, 40},
		"gemini-4-carbon":   {4, 0.20, 0, 20},
		"mai-code-2":        {0.50, 0.025, 0, 2.50},
		"grok-4.7":          {2, 0.50, 0, 6},
		"kimi-k3.1-pro":     {2, 0.20, 0, 10},
	} {
		m := cfg.CopilotCredits.Models[id]
		if got := [4]float64{m.In, m.CachedIn, m.CacheWrite, m.Out}; got != want {
			t.Errorf("copilot %s rates = %v, want %v", id, got, want)
		}
	}
	for name, date := range map[string]string{"anthropic": cfg.AnthropicBook.Date, "copilot": cfg.CopilotCredits.Date} {
		if date != "2026-12-27" {
			t.Errorf("%s book date %q, want 2026-12-27", name, date)
		}
	}
}

// A Copilot Haiku 5.5 call with a prompt over 100,000 tokens pays the long
// prompt rates.
func TestCopilotHaiku55LongPrompt(t *testing.T) {
	cfg := Defaults()
	usd, _, _, unpriced := cfg.EventCost(schema.Event{Vendor: "github", Model: "claude-haiku-5-5",
		Input: 1_000, CacheWrite: int64p(20_000), CacheRead: int64p(80_001), Output: 1_000})
	want := (1_000*0.50 + 20_000*0.625 + 80_001*0.05 + 1_000*2.50) / 1e6
	if unpriced || !near(usd, want) {
		t.Fatalf("usd %v unpriced %v, want %v", usd, unpriced, want)
	}
}
