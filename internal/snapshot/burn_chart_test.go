package snapshot

import (
	"encoding/json"
	"testing"
	"time"

	"burnmon/internal/live"
)

// burn_chart: the file carries the 30 minute history as one token total per
// slot, so the Herdr burn strip draws bars from BurnMon's numbers and adds up
// nothing itself (UI rule 16). A slot with no turn is 0, which the strip draws
// as a gap.
func TestBurnChartTokensPerSlot(t *testing.T) {
	now := time.Date(2026, 12, 6, 10, 0, 30, 0, time.UTC)
	start := "2026-12-06T09:31:00Z"
	chart := []live.Bucket{
		{At: "2026-12-06T09:31:00Z"},
		{At: "2026-12-06T09:32:00Z", BySession: map[string]live.ClassCounts{
			"a": {Fresh: 10, CacheWrite: 20, CacheRead: 30, Output: 40},
			"b": {Fresh: 1, Output: 2},
		}},
		{At: "2026-12-06T09:33:00Z"},
	}
	s := Build(Input{Now: now, TickSeconds: 5, Live: live.Snapshot{
		GeneratedAt: "2026-12-06T10:00:30Z", WindowStart: start, BucketSeconds: 60, Chart: chart,
	}})
	bc := s.BurnChart
	if bc.BucketSeconds != 60 || bc.WindowStart != start {
		t.Fatalf("burn_chart header = %+v", bc)
	}
	want := []int64{0, 103, 0}
	if len(bc.Tokens) != len(want) {
		t.Fatalf("tokens = %v, want %v", bc.Tokens, want)
	}
	for i := range want {
		if bc.Tokens[i] != want[i] {
			t.Errorf("tokens[%d] = %d, want %d", i, bc.Tokens[i], want[i])
		}
	}
}

// With no chart the field is an empty list, never null, and still in the file.
func TestBurnChartEmptyIsAList(t *testing.T) {
	s := Build(Input{Now: time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC), TickSeconds: 5})
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	raw, ok := m["burn_chart"]
	if !ok {
		t.Fatal("the file has no burn_chart")
	}
	var bc struct {
		Tokens []int64 `json:"tokens"`
	}
	if err := json.Unmarshal(raw, &bc); err != nil || bc.Tokens == nil {
		t.Fatalf("burn_chart.tokens = %s, want a list", raw)
	}
}
