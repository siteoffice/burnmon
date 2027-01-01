package snapshotwriter_test

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"burnmon/internal/pricing"
	"burnmon/internal/schema"
	"burnmon/internal/snapshot"
	"burnmon/internal/snapshotwriter"
	"burnmon/internal/snapshotwriter/writertest"
)

func writeOnce(t *testing.T, w *snapshotwriter.Writer) snapshot.Snapshot {
	t.Helper()
	if err := w.Once(); err != nil {
		t.Fatal(err)
	}
	s, err := snapshot.Read(w.Path)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// TestEndedRuns: a "claude -p" run that ended 7 hours ago stands in ended_runs;
// the 30 minute list keeps its rule, and a tool that is off takes its runs out.
func TestEndedRuns(t *testing.T) {
	st := writertest.Store(t)
	now := writertest.FixedNow
	if err := st.UpsertEvents([]schema.Event{
		{Vendor: "anthropic", Agent: "claude-code", SessionID: "night", RequestID: "n1", At: now.Add(-7 * time.Hour),
			Model: "claude-sonnet-5", Input: 500, Output: 50, Entrypoint: "sdk-cli", Project: `C:\demo\night`},
		{Vendor: "anthropic", Agent: "claude-code", SessionID: "old", RequestID: "o1", At: now.Add(-30 * time.Hour),
			Model: "claude-sonnet-5", Input: 1, Output: 1, Entrypoint: "sdk-cli"},
	}); err != nil {
		t.Fatal(err)
	}
	w := &snapshotwriter.Writer{Store: st, Path: filepath.Join(t.TempDir(), "snapshot.json"), Tick: snapshotwriter.Tick, Config: pricing.Defaults}
	writertest.Fake(w)
	s := writeOnce(t, w)
	if len(s.EndedRuns) != 1 || s.EndedRuns[0].SessionID != "night" || s.EndedRuns[0].Project != "night" {
		t.Fatalf("ended_runs = %+v", s.EndedRuns)
	}
	for _, r := range s.SessionsList {
		if r.SessionID == "night" {
			t.Fatal("the 30 minute list holds a run of 7 hours ago")
		}
	}
	st.SetHidden([]string{"claude-code"})
	s = writeOnce(t, w)
	if len(s.EndedRuns) != 0 || len(s.SessionsList) != 0 || s.OffLine != "Not counted: Claude Code" {
		t.Fatalf("off: runs %+v, list %+v, line %q", s.EndedRuns, s.SessionsList, s.OffLine)
	}
}

// TestMeterPassedInSnapshot: a window whose reset is over is named in the file.
func TestMeterPassedInSnapshot(t *testing.T) {
	dir := t.TempDir()
	past := strconv.FormatInt(writertest.FixedNow.Add(-time.Hour).Unix(), 10)
	body := `{"session_id":"s1","five_hour_pct":49,"five_hour_resets_at":` + past + `,"seven_day_pct":13,"seven_day_resets_at":` + past +
		`,"written_at":"` + writertest.FixedNow.Add(-5*time.Hour).Format(time.RFC3339) + `"}`
	if err := os.WriteFile(filepath.Join(dir, "s1.json"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	w := &snapshotwriter.Writer{Store: writertest.Store(t), Path: filepath.Join(t.TempDir(), "snapshot.json"), Tick: snapshotwriter.Tick, Config: pricing.Defaults, MeterDir: dir}
	writertest.Fake(w)
	m := writeOnce(t, w).Meter
	if m == nil || !m.FiveHourPassed || !m.SevenDayPassed {
		t.Fatalf("meter = %+v", m)
	}
}
