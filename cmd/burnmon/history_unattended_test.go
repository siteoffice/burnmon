package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"burnmon/internal/history"
	"burnmon/internal/pricing"
	"burnmon/internal/schema"
	"burnmon/internal/snapshotwriter/writertest"
)

func runEvent(sess string, at time.Time, entry string) schema.Event {
	return schema.Event{Vendor: "anthropic", Agent: "claude-code", Surface: "cli", SessionID: sess,
		RequestID: "r-" + sess, Model: "claude-sonnet-5", Project: `C:\work\demo`,
		Entrypoint: entry, At: at, Input: 100, Output: 50}
}

// D-H1: the History payload carries the unattended runs of the period shown,
// newest first, under the key unattended_runs.
func TestHistoryPayloadCarriesUnattendedRuns(t *testing.T) {
	st := writertest.Store(t)
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.Local)
	if err := st.UpsertEvents([]schema.Event{
		runEvent("old", now.AddDate(0, 0, -3), "sdk-cli"),
		runEvent("new", now.Add(-2*time.Hour), "sdk-cli"),
		runEvent("person", now.Add(-time.Hour), "cli"),
		runEvent("outside", now.AddDate(0, 0, -40), "sdk-cli"),
	}); err != nil {
		t.Fatal(err)
	}
	cfg := pricing.Defaults()
	f := history.Filter{Period: "day", From: "2026-11-24", To: "2026-12-01"}
	res, err := historyWithRuns(st, &cfg, f, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.UnattendedRuns) != 2 || res.UnattendedRuns[0].SessionID != "new" || res.UnattendedRuns[1].SessionID != "old" {
		t.Fatalf("want new then old, got %+v", res.UnattendedRuns)
	}
	blob, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{`"unattended_runs"`, `"totals"`, `"rows"`} {
		if !strings.Contains(string(blob), key) {
			t.Errorf("payload JSON lacks %s", key)
		}
	}
	// An agent filter other than claude-code leaves no run.
	f.Vendor = "codex"
	res, err = historyWithRuns(st, &cfg, f, now)
	if err != nil || len(res.UnattendedRuns) != 0 {
		t.Fatalf("vendor codex: %+v err %v", res.UnattendedRuns, err)
	}
}

// D-H2: bindings.go reaches the rows only through live.UnattendedRuns, the same
// function BuildRecentUnattended wraps.
func TestHistoryUsesSharedUnattendedFunction(t *testing.T) {
	src, err := os.ReadFile("bindings.go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(src), "live.UnattendedRuns(") {
		t.Error("bindings.go does not call live.UnattendedRuns")
	}
	if strings.Contains(string(src), "UnattendedSessions(") {
		t.Error("bindings.go queries the store itself instead of live.UnattendedRuns")
	}
}
