package livecmd

import (
	"encoding/json"
	"testing"
)

// burn_chart in the collector document: the same list the file holds, one
// token total per chart slot, so the burn strip reads either source the same way.
// MEASURED shape of the collector document: window_start, bucket_seconds (60),
// chart with one slot per minute of the last 30 minutes (30 slots).
func TestLiveHoldsBurnChart(t *testing.T) {
	doc, _ := runJSON(t, fixtureStore(t), "--json")
	raw, ok := doc["burn_chart"]
	if !ok {
		t.Fatalf("burn_chart missing; have %v", keysOf(doc))
	}
	var bc struct {
		BucketSeconds int     `json:"bucket_seconds"`
		WindowStart   string  `json:"window_start"`
		Tokens        []int64 `json:"tokens"`
	}
	if err := json.Unmarshal(raw, &bc); err != nil {
		t.Fatal(err)
	}
	var chart []json.RawMessage
	json.Unmarshal(doc["chart"], &chart)
	var bs int
	json.Unmarshal(doc["bucket_seconds"], &bs)
	var ws string
	json.Unmarshal(doc["window_start"], &ws)
	if bc.BucketSeconds != bs || bc.WindowStart != ws {
		t.Errorf("burn_chart header %d %s differs from the document %d %s", bc.BucketSeconds, bc.WindowStart, bs, ws)
	}
	if len(bc.Tokens) != len(chart) || len(chart) != 30 {
		t.Fatalf("burn_chart has %d slots, chart %d, want 30 and 30", len(bc.Tokens), len(chart))
	}
	var sum int64
	for _, n := range bc.Tokens {
		sum += n
	}
	if sum <= 0 {
		t.Error("the fixture has turns in the last 30 minutes, burn_chart holds no tokens")
	}
}
