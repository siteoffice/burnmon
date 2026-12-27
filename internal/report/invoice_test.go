package report_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"burnmon/internal/agg"
	"burnmon/internal/dataset"
	"burnmon/internal/pricing"
	"burnmon/internal/report"
	"burnmon/internal/scan"
)

// overviewPage renders one month with a list price of 10 USD and a
// subscription share of 1 USD.
func overviewPage(t *testing.T, cfg *pricing.Config) string {
	t.Helper()
	day := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	months := map[string]*agg.Bucket{"2026-12": {Calls: 2, Tokens: 1000, Cost: 10, CostSub: 1, Sessions: 1}}
	p := dataset.BuildPayload(cfg, "Standard", day, day, months, nil, map[string]*agg.Bucket{}, []*scan.Session{})
	blob, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	page, err := report.Render(blob)
	if err != nil {
		t.Fatal(err)
	}
	return pageAfterScripts(t, page)
}

func TestOverviewWithoutSubscriptionHasNoInvoice(t *testing.T) {
	d := pricing.Defaults()
	page := overviewPage(t, &d)
	if i := strings.Index(strings.ToLower(page), "invoice"); i >= 0 {
		t.Errorf("the page names an invoice: ...%s...", page[max(i-150, 0):min(i+100, len(page))])
	}
	if !strings.Contains(page, "€9.20") {
		t.Error("the Overview does not open on the list price (€9.20)")
	}
	for _, gone := range []string{`id="basis"`, `id="card_seat"`, `id="basis_detail"`, "Subscription, what we pay"} {
		if strings.Contains(page, gone) {
			t.Errorf("the page still has %s", gone)
		}
	}
}

func TestOverviewWithSubscriptionIsAsBefore(t *testing.T) {
	d := pricing.Defaults()
	cfg := &d
	cfg.Subscription.CalibratedOn = "2026-12-01"
	page := overviewPage(t, cfg)
	for _, want := range []string{`id="basis"`, `id="card_seat"`, `id="basis_detail"`,
		"Subscription, what we pay", "one invoice the organisation already pays", "€0.92"} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s", want)
		}
	}
}
