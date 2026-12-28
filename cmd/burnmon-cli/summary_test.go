package main

import (
	"strings"
	"testing"

	"burnmon/internal/agg"
	"burnmon/internal/dataset"
	"burnmon/internal/pricing"
)

// The summary prints subscription columns only with a configured subscription.
func TestPrintSummarySubscriptionColumns(t *testing.T) {
	p := dataset.Payload{
		Months: map[string]*agg.Bucket{"2026-12": {Cost: 10, CostSub: 1}},
	}
	p.Totals.Cost, p.Totals.CostSub = 10, 1
	d := pricing.Defaults()
	cfg := &d

	out := captureStdout(t, func() { printSummary(cfg, p, "r.html", false) })
	for _, gone := range []string{"subscription", "sub EUR", "invoice"} {
		if strings.Contains(out, gone) {
			t.Errorf("without a subscription the summary says %q:\n%s", gone, out)
		}
	}
	if !strings.Contains(out, "10.00") {
		t.Errorf("no list price in:\n%s", out)
	}

	cfg.Subscription.CalibratedOn = "2026-12-01"
	out = captureStdout(t, func() { printSummary(cfg, p, "r.html", false) })
	for _, want := range []string{"subscription cost EUR", "sub EUR", "invoice"} {
		if !strings.Contains(out, want) {
			t.Errorf("with a subscription the summary lacks %q:\n%s", want, out)
		}
	}
}

// Tokens without a price are named. A month, or a whole window, with only such
// tokens shows no 0.00.
func TestPrintSummaryNamesTokensWithoutAPrice(t *testing.T) {
	d := pricing.Defaults()
	for _, sub := range []string{"", "2026-12-01"} {
		cfg := d
		cfg.Subscription.CalibratedOn = sub
		p := dataset.Payload{Months: map[string]*agg.Bucket{
			"2026-11": {Tokens: 4000, Unpriced: 4000},
			"2026-12": {Tokens: 5000, Unpriced: 1000, Cost: 10, CostSub: 1},
		}}
		p.Totals.Tokens, p.Totals.UnpricedTokens = 9000, 5000
		p.Totals.Cost, p.Totals.CostSub = 10, 1
		out := captureStdout(t, func() { printSummary(&cfg, p, "r.html", false) })
		if !strings.Contains(out, "5000 tokens without a price") {
			t.Errorf("subscription %q: no total of unpriced tokens:\n%s", sub, out)
		}
		for _, line := range strings.Split(out, "\n") {
			if strings.HasPrefix(line, "  2026-11") && (strings.Contains(strings.ReplaceAll(line, "0.00B", ""), "0.00") || !strings.Contains(line, "4000 tokens without a price")) {
				t.Errorf("subscription %q: unpriced month reads %q", sub, line)
			}
			if strings.HasPrefix(line, "  2026-12") && (!strings.Contains(line, "10.00") || !strings.Contains(line, "1000 tokens without a price")) {
				t.Errorf("subscription %q: mixed month reads %q", sub, line)
			}
		}

		p.Months = map[string]*agg.Bucket{"2026-11": {Tokens: 4000, Unpriced: 4000}}
		p.Totals.Tokens, p.Totals.UnpricedTokens, p.Totals.Cost, p.Totals.CostSub = 4000, 4000, 0, 0
		out = captureStdout(t, func() { printSummary(&cfg, p, "r.html", false) })
		if strings.Contains(out, "0.00 ") || strings.Contains(out, "0.00\n") || strings.Contains(out, "0.00)") {
			t.Errorf("subscription %q: a window without a price shows 0.00:\n%s", sub, out)
		}
	}
}
