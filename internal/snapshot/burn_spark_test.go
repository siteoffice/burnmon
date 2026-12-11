package snapshot

import (
	"encoding/json"
	"testing"
	"time"

	"burnmon/internal/live"
	"burnmon/internal/schema"
)

// Run B43, item (b): the snapshot file carries burn_spark, the 5 h token series per session (the shape of
// "znd live --json"), as an optional field. Readers that do not know it ignore it.
func sparkEvents(now time.Time) []schema.Event {
	return []schema.Event{
		{SessionID: "s1", At: now.Add(-40 * time.Second), Model: "m", Input: 500, Output: 50},
		{SessionID: "s1", At: now.Add(-4*time.Hour - 55*time.Minute), Model: "m", Input: 7},
		{SessionID: "s2", At: now.Add(-3 * time.Hour), Model: "m", Input: 10, Output: 1},
		{SessionID: "old", At: now.Add(-6 * time.Hour), Model: "m", Input: 99},
	}
}

func TestBuildBurnSparkSumsPerSessionAndBucket(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	bs := BuildBurnSpark(sparkEvents(now), now)
	if bs.BucketSeconds != 600 || len(bs.BySession) != 2 {
		t.Fatalf("bucket_seconds %d, sessions %v", bs.BucketSeconds, bs.BySession)
	}
	s1 := bs.BySession["s1"]
	if len(s1) != 30 || s1[29] != 550 || s1[0] != 7 {
		t.Errorf("s1 = %v", s1)
	}
	if _, ok := bs.BySession["old"]; ok {
		t.Error("a session with no turn in the window must not be listed")
	}
}

func TestSnapshotCarriesBurnSparkAndAReaderWithoutItDecodes(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	s := Build(Input{Now: now, TickSeconds: 5, Live: live.Snapshot{}, SparkEvents: sparkEvents(now)})
	if s.SchemaVersion != 1 {
		t.Fatalf("schema_version %d, want 1", s.SchemaVersion)
	}
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var back Snapshot
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatal(err)
	}
	if back.BurnSpark == nil || len(back.BurnSpark.BySession["s2"]) != 30 || back.BurnSpark.BySession["s2"][12] != 11 {
		t.Errorf("burn_spark did not round-trip: %+v", back.BurnSpark)
	}
	// A reader written before this field decodes the same bytes and ignores it.
	var old struct {
		SchemaVersion int        `json:"schema_version"`
		BurnUnits     []BurnUnit `json:"burn_units"`
	}
	if err := json.Unmarshal(b, &old); err != nil || old.SchemaVersion != 1 {
		t.Errorf("an old reader failed: %v %+v", err, old)
	}
}

func TestSnapshotWithoutSparkEventsLeavesTheKeyOut(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	b, _ := json.Marshal(Build(Input{Now: now, TickSeconds: 5, Live: live.Snapshot{}}))
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	if _, ok := m["burn_spark"]; ok {
		t.Error("burn_spark is in a snapshot built without spark events")
	}
}
