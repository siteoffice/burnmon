package snapshotwriter_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"burnmon/internal/pricing"
	"burnmon/internal/schema"
	"burnmon/internal/snapshot"
	"burnmon/internal/snapshotwriter"
)

// Run U: the file carries the one sessions list and the two counts. A session
// with a turn in the last 30 minutes has a row, an older one has none.
func TestSnapshotOnceWritesSessionsList(t *testing.T) {
	st := snapshotTestStore(t)
	now := time.Now().UTC()
	if err := st.UpsertEvents([]schema.Event{
		{Vendor: "anthropic", Agent: "claude-code", Surface: "cli", SessionID: "headless", RequestID: "h1",
			At: now.Add(-15 * time.Minute), Model: "claude-sonnet-5", Input: 100, Output: 10, Entrypoint: "sdk-cli", Project: `C:\work\demo`},
		{Vendor: "anthropic", Agent: "claude-code", Surface: "cli", SessionID: "old", RequestID: "o1",
			At: now.Add(-3 * time.Hour), Model: "claude-sonnet-5", Input: 100, Output: 10, Entrypoint: "sdk-cli"},
	}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "snapshot.json")
	if err := newWriter(st, path, noProcesses, nil).Once(); err != nil {
		t.Fatal(err)
	}
	got, err := snapshot.Read(path)
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]string{}
	for _, r := range got.SessionsList {
		ids[r.SessionID] = r.Kind + "/" + r.State
	}
	if len(ids) != 2 || ids["s1"] == "" || ids["headless"] != "unattended/ended" {
		t.Fatalf("sessions_list = %v, want s1 and headless (unattended/ended), no old", ids)
	}
	if got.SessionCounts.Running != 1 || got.SessionCounts.Open != 1 {
		t.Fatalf("session_counts = %+v, want running 1 open 1", got.SessionCounts)
	}
}

// D-S8: the setting recent_unattended_hours no longer drives BurnMon Dev. The
// file has no recent_unattended key and the list does not move with the setting.
func TestRecentUnattendedHoursIgnored(t *testing.T) {
	st := snapshotTestStore(t)
	now := time.Now().UTC()
	if err := st.UpsertEvents([]schema.Event{{Vendor: "anthropic", Agent: "claude-code", Surface: "cli", SessionID: "night",
		RequestID: "n1", At: now.Add(-3 * time.Hour), Model: "claude-sonnet-5", Input: 100, Output: 10, Entrypoint: "sdk-cli"}}); err != nil {
		t.Fatal(err)
	}
	read := func(hours float64) (snapshot.Snapshot, string) {
		cfg, err := pricing.Load("")
		if err != nil {
			t.Fatal(err)
		}
		cfg.RecentUnattendedHours = hours
		path := filepath.Join(t.TempDir(), "snapshot.json")
		w := &snapshotwriter.Writer{Store: st, Path: path, Tick: 5 * time.Second, Config: func() pricing.Config { return cfg }, Procs: noProcesses}
		if err := w.Once(); err != nil {
			t.Fatal(err)
		}
		s, err := snapshot.Read(path)
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := os.ReadFile(path)
		return s, string(raw)
	}
	a, rawA := read(1)
	b, rawB := read(100)
	for _, raw := range []string{rawA, rawB} {
		if strings.Contains(raw, "recent_unattended") {
			t.Fatal("the file still has a recent_unattended key")
		}
	}
	if len(a.SessionsList) != len(b.SessionsList) {
		t.Fatalf("list moved with the setting: %d rows at 1 h, %d at 100 h", len(a.SessionsList), len(b.SessionsList))
	}
	for _, r := range b.SessionsList {
		if r.SessionID == "night" {
			t.Fatal("a run of 3 hours ago is on the 30 minute list")
		}
	}
}
