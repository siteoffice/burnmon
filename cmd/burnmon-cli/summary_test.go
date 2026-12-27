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
