package livecmd

import (
	"encoding/json"
	"testing"
)

// burn_spark in the collector document: tokens per session over the last 5 h,
// 30 buckets of 600 s, oldest first, for the sparkline of the Burn full view.
// A session appears only when it has a turn in the window. The snapshot file
// does not hold it (the Groundwork Fleet contract stays as it is).
func TestLiveHoldsBurnSpark(t *testing.T) {
	doc, _ := runJSON(t, fixtureStore(t), "--json")
	raw, ok := doc["burn_spark"]
	if !ok {
		t.Fatalf("burn_spark missing; have %v", keysOf(doc))
	}
	var bs struct {
		BucketSeconds int                `json:"bucket_seconds"`
		WindowStart   string             `json:"window_start"`
		BySession     map[string][]int64 `json:"sessions"`
	}
	if err := json.Unmarshal(raw, &bs); err != nil {
		t.Fatal(err)
	}
	if bs.BucketSeconds != 600 {
		t.Errorf("bucket_seconds %d, want 600", bs.BucketSeconds)
	}
	if bs.WindowStart == "" {
		t.Error("window_start is empty")
	}
	if len(bs.BySession) != 3 {
		t.Fatalf("sessions has %d sessions, want the 3 of the fixture: %v", len(bs.BySession), bs.BySession)
	}
	// s1: input 500 + output 50, in the newest bucket (turn 40 s before now).
	s1 := bs.BySession["s1"]
	if len(s1) != 30 {
		t.Fatalf("s1 has %d buckets, want 30", len(s1))
	}
	if s1[29] != 550 {
		t.Errorf("s1 newest bucket %d, want 550", s1[29])
	}
	var rest int64
	for _, n := range s1[:29] {
		rest += n
	}
	if rest != 0 {
		t.Errorf("s1 older buckets hold %d tokens, want 0", rest)
	}
}

// The schema stays 1: burn_spark is an additive field of the collector document.
func TestLiveBurnSparkKeepsSchema(t *testing.T) {
	doc, _ := runJSON(t, fixtureStore(t), "--json")
	var v int
	json.Unmarshal(doc["schema_version"], &v)
	if v != 1 {
		t.Errorf("schema_version %d, want 1", v)
	}
}
