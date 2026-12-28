package devexport

import (
	"math"
	"testing"
	"time"

	"burnmon/internal/schema"
	"burnmon/internal/sysmon"
)

// The export's cost is the same list price the live view shows, cache
// included, for every vendor with a price book. A vendor without one costs
// nothing here, never a Claude price.
func TestExportCostIsListPrice(t *testing.T) {
	base := time.Date(2026, 9, 24, 10, 0, 0, 0, time.UTC)
	cfg := testConfig()
	claude := testEvent("s1", "claude-opus-5-6", base, 1000, ptr(2000), ptr(100_000), 300)
	other := schema.Event{Vendor: "nous", Agent: "hermes", SessionID: "h", RequestID: "h", Model: "some-model",
		At: base, Input: 1000, Output: 300}
	b := Assemble([]schema.Event{claude, other}, cfg, nil, nil, sysmon.MachineProfile{}, base, base.Add(time.Hour), base, nil)
	if len(b.Turns) != 2 {
		t.Fatalf("turns = %d, want 2", len(b.Turns))
	}
	want := (1000*4.0 + 2000*5.0 + 100_000*0.20 + 300*20.0) / 1e6
	for _, turn := range b.Turns {
		w := want
		if turn.Vendor == "nous" {
			w = 0
		}
		if math.Abs(turn.CostUSD-w) > 1e-9 {
			t.Errorf("%s cost = %v, want %v", turn.Vendor, turn.CostUSD, w)
		}
	}
}
