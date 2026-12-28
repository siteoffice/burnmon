package pricing

import (
	"testing"

	"burnmon/internal/schema"
)

// A Claude model name with a dot, as Copilot writes it, finds the price of the
// same model with a dash, and of its dated id. A book takes no price from
// another book.
func TestDotModelNamesFindThePrice(t *testing.T) {
	cfg := Defaults()
	cost := func(vendor, model string) (float64, float64, bool) {
		read, write := int64(1000), int64(1000)
		usd, sub, _, unpriced := cfg.EventCost(schema.Event{
			Vendor: vendor, Model: model, Input: 1000, Output: 1000, CacheRead: &read, CacheWrite: &write,
		})
		return usd, sub, unpriced
	}
	for _, c := range []struct{ vendor, dot, dash string }{
		{"anthropic", "claude-sonnet-5.5", "claude-sonnet-5-5"},
		{"github", "claude-sonnet-5.5", "claude-sonnet-5-5"},
		{"anthropic", "claude-sonnet-4.5", "claude-sonnet-4-5-20250929"},
		{"github", "claude-haiku-4.5", "claude-haiku-4-5-20251001"},
	} {
		usd, sub, unpriced := cost(c.vendor, c.dot)
		wantUSD, wantSub, missing := cost(c.vendor, c.dash)
		if missing || unpriced || usd != wantUSD || sub != wantSub || usd == 0 {
			t.Errorf("%s %s: %v/%v unpriced=%v, want %v/%v of %s", c.vendor, c.dot, usd, sub, unpriced, wantUSD, wantSub, c.dash)
		}
	}
	for _, c := range []struct{ vendor, model string }{
		{"github", "claude-sonnet-4.5"}, // only the Anthropic book has it
		{"anthropic", "claude-sonnet"},  // a date is the only suffix that counts
		{"openai", "gpt-5-6-sol"},       // dots are part of other names
	} {
		if usd, _, unpriced := cost(c.vendor, c.model); !unpriced {
			t.Errorf("%s %s: priced at %v, want no price", c.vendor, c.model, usd)
		}
	}
}
