package live

import (
	"testing"
	"time"

	"burnmon/internal/schema"
)

// Run B28, scope step 2: a chart bucket names the cost of each session in it, from the same turnCost
// that sums into the bucket cost, so a unit cost and the 30 minute rate share one source.
func TestChartBucketHoldsCostPerSession(t *testing.T) {
	now := time.Now().UTC()
	events := []schema.Event{
		{Vendor: "anthropic", Agent: "claude-code", SessionID: "a", RequestID: "r1",
			Model: "claude-sonnet-5", At: now.Add(-2 * time.Minute), Input: 1000, Output: 500},
		{Vendor: "anthropic", Agent: "claude-code", SessionID: "b", RequestID: "r2",
			Model: "claude-sonnet-5", At: now.Add(-2 * time.Minute), Input: 3000, Output: 100},
	}
	snap := BuildSnapshot(events, testConfig(), now)
	var found bool
	for _, b := range snap.Chart {
		if len(b.BySession) == 0 {
			continue
		}
		found = true
		ca, cb := b.CostBySession["a"], b.CostBySession["b"]
		if ca <= 0 || cb <= 0 {
			t.Fatalf("each session needs its own cost: %+v", b.CostBySession)
		}
		if d := ca + cb - b.Cost; d > 1e-12 || d < -1e-12 {
			t.Errorf("the session costs %v + %v must add up to the bucket cost %v", ca, cb, b.Cost)
		}
	}
	if !found {
		t.Fatal("no occupied bucket")
	}
}
