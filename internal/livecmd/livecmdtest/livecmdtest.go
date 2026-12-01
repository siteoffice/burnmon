// Package livecmdtest holds the fixture and the golden file that the tests of
// "znd live" and of its alias "burnmon-cli live" share, so both prove the same
// document. Nothing here reads the real store or the real session trails.
package livecmdtest

import (
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"burnmon/internal/live"
	"burnmon/internal/pricing"
	"burnmon/internal/schema"
	"burnmon/internal/snapshot"
	"burnmon/internal/store"
)

// FixedNow is the clock every fixture runs on.
var FixedNow = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

// GoldenPath is the golden document, relative to a test in cmd\znd or
// cmd\burnmon-cli.
var GoldenPath = filepath.Join("..", "..", "internal", "livecmd", "testdata", "live_json.golden")

// FileDocument builds the snapshot FILE document (the shape burnmon.exe writes)
// from the store at path, through the same calls the snapshot writer makes:
// BuildSnapshot, ApplySessionTotals, ApplyStages, then snapshot.Build. It lets a
// test compare the file shape with the collector shape of "znd live --json".
func FileDocument(path string, now time.Time) ([]byte, error) {
	st, err := store.Open(path)
	if err != nil {
		return nil, err
	}
	defer st.Close()
	cfg, err := pricing.Load("")
	if err != nil {
		return nil, err
	}
	events, err := st.EventsSince(now.Add(-live.ChartWindow))
	if err != nil {
		return nil, err
	}
	snap := live.BuildSnapshot(events, &cfg, now)
	if err := live.ApplySessionTotals(snap.Sessions, st, &cfg); err != nil {
		return nil, err
	}
	if err := live.ApplyStages(snap.Sessions, st, now); err != nil {
		return nil, err
	}
	return json.Marshal(snapshot.Build(snapshot.Input{Now: now, TickSeconds: 5, FXUSDEUR: cfg.FXUSDEUR, Live: snap}))
}

// Store makes a temp store with three recent sessions in three folders, two of
// them named app, and returns its path.
func Store(t testing.TB) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "burnmon.db")
	st, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	evs := []schema.Event{
		{Vendor: "anthropic", Agent: "claude-code", Surface: "cli", SessionID: "s1", RequestID: "r1",
			Model: "claude-opus-5-5", Project: `C:\work\app`, At: FixedNow.Add(-40 * time.Second), Input: 500, Output: 50},
		{Vendor: "anthropic", Agent: "claude-code", Surface: "cli", SessionID: "s2", RequestID: "r2",
			Model: "claude-opus-5-5", Project: `D:\other\app`, At: FixedNow.Add(-20 * time.Second), Input: 300, Output: 30},
		{Vendor: "openai", Agent: "codex", Surface: "cli", SessionID: "s3", RequestID: "r3",
			Model: "gpt-5.6-terra", Project: `C:\work\lib`, At: FixedNow.Add(-10 * time.Second), Input: 800, Output: 80},
	}
	if err := st.UpsertEvents(evs); err != nil {
		t.Fatal(err)
	}
	return path
}
