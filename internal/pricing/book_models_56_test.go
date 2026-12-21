package pricing

import "testing"

// Opus 5.6 and Sonnet 5.6, read from the Anthropic pricing page on 2026-12-21.
func TestBookModels56(t *testing.T) {
	cfg := Defaults()
	for id, want := range map[string][5]float64{
		"claude-opus-5-6":   {4.0, 5.0, 8.0, 0.20, 20.0},
		"claude-sonnet-5-6": {2.0, 2.50, 4.0, 0.10, 10.0},
	} {
		m := cfg.AnthropicBook.Models[id]
		got := [5]float64{m.In, m.CacheWrite5m, m.CacheWrite1h, m.CacheRead, m.Out}
		if got != want {
			t.Errorf("%s rates = %v, want %v", id, got, want)
		}
		if cfg.ContextWindows[id] != 1_000_000 {
			t.Errorf("%s window = %d, want 1000000", id, cfg.ContextWindows[id])
		}
	}
}
