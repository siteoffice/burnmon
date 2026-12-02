package live

import (
	"os"
	"strings"
	"testing"
	"time"

	"burnmon/internal/schema"
)

// D-H2: the BurnMon history list and the BurnMon Dev list of recent runs read
// their rows through one function over store.UnattendedSessions.
func TestOneUnattendedSource(t *testing.T) {
	now := time.Date(2026, 11, 30, 20, 0, 0, 0, time.UTC)
	cfg := testConfig()
	window := time.Duration(cfg.RunningWindowSeconds()) * time.Second
	st := recentStore(t, []schema.Event{
		headlessEvent("newer", now.Add(-window-time.Minute), ""),
		headlessEvent("older", now.Add(-2*time.Hour), ""),
		headlessEvent("child", now.Add(-time.Hour), "older"),
	})
	from, to := now.Add(-24*time.Hour), now.Add(-window)
	viaRuns, err := UnattendedRuns(st, cfg, from, to)
	if err != nil {
		t.Fatal(err)
	}
	viaRecent, err := BuildRecentUnattended(st, cfg, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(viaRuns) != 2 || len(viaRuns) != len(viaRecent) {
		t.Fatalf("runs %+v, recent %+v", viaRuns, viaRecent)
	}
	for i := range viaRuns {
		if viaRuns[i] != viaRecent[i] {
			t.Errorf("row %d differs: %+v vs %+v", i, viaRuns[i], viaRecent[i])
		}
	}
	src, err := os.ReadFile("recent_unattended.go")
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(src), "UnattendedSessions("); n != 1 {
		t.Errorf("recent_unattended.go calls store.UnattendedSessions %d times, want once (in UnattendedRuns)", n)
	}
}

// E11-4: the run row prices a 1-hour cache write at the 1-hour rate.
func TestUnattendedRunsPrice1hCacheWrite(t *testing.T) {
	now := time.Date(2026, 11, 30, 20, 0, 0, 0, time.UTC)
	cfg := testConfig()
	one := func(oneHour *int64) float64 {
		e := headlessEvent("c1", now.Add(-time.Hour), "")
		e.Model = "claude-sonnet-5-5"
		w := int64(1_000_000)
		e.CacheWrite = &w
		e.CacheWrite1h = oneHour
		rows, err := UnattendedRuns(recentStore(t, []schema.Event{e}), cfg, now.Add(-2*time.Hour), now)
		if err != nil || len(rows) != 1 {
			t.Fatalf("rows %v err %v", rows, err)
		}
		return rows[0].CostUSD
	}
	h := int64(1_000_000)
	if five, hour := one(nil), one(&h); hour <= five {
		t.Fatalf("1-hour write cost %v must exceed the 5-minute cost %v", hour, five)
	}
}
