package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"os"
	"strings"
	"testing"
	"time"

	"burnmon/internal/history"
	"burnmon/internal/pricing"
	"burnmon/internal/schema"
	"burnmon/internal/snapshotwriter/writertest"
	"burnmon/internal/store"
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

// RP.3 Q18 (run U F8): the list follows the owner and client filters, as the rest of the page
// does, and past 200 rows it carries the full count so the page can say "showing 200 of N".
func TestHistoryUnattendedFollowsOwnerAndClient(t *testing.T) {
	st := writertest.Store(t)
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.Local)
	mk := func(sess, owner, client string) schema.Event {
		e := runEvent(sess, now.Add(-2*time.Hour), "sdk-cli")
		e.Owner, e.Client = owner, client
		return e
	}
	if err := st.UpsertEvents([]schema.Event{
		mk("mine-acme", "me", "acme"), mk("mine-other", "me", "other"), mk("theirs-acme", "them", "acme"),
	}); err != nil {
		t.Fatal(err)
	}
	cfg := pricing.Defaults()
	ids := func(f history.Filter) string {
		res, err := historyWithRuns(st, &cfg, f, now)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, r := range res.UnattendedRuns {
			out = append(out, r.SessionID)
		}
		sort.Strings(out)
		return strings.Join(out, ",")
	}
	base := history.Filter{Period: "day", From: "2026-11-24", To: "2026-12-01"}
	if got, want := ids(base), "mine-acme,mine-other,theirs-acme"; got != want {
		t.Errorf("no filter: %s, want %s", got, want)
	}
	f := base
	f.Client = "acme"
	if got, want := ids(f), "mine-acme,theirs-acme"; got != want {
		t.Errorf("client acme: %s, want %s", got, want)
	}
	f = base
	f.Owner = "me"
	if got, want := ids(f), "mine-acme,mine-other"; got != want {
		t.Errorf("owner me: %s, want %s", got, want)
	}
	f.Client = "other"
	if got, want := ids(f), "mine-other"; got != want {
		t.Errorf("owner me, client other: %s, want %s", got, want)
	}
}

func TestHistoryUnattendedCapSaysHowManyThereAre(t *testing.T) {
	st := writertest.Store(t)
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.Local)
	var events []schema.Event
	for i := 0; i < 205; i++ {
		e := runEvent(fmt.Sprintf("run-%03d", i), now.Add(-time.Duration(i+120)*time.Minute), "sdk-cli")
		events = append(events, e)
	}
	if err := st.UpsertEvents(events); err != nil {
		t.Fatal(err)
	}
	cfg := pricing.Defaults()
	res, err := historyWithRuns(st, &cfg, history.Filter{Period: "day", From: "2026-11-24", To: "2026-12-01"}, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.UnattendedRuns) != 200 || res.UnattendedTotal != 205 {
		t.Fatalf("got %d rows and total %d, want 200 and 205", len(res.UnattendedRuns), res.UnattendedTotal)
	}
	small, err := historyWithRuns(writertestWith(t, now), &cfg, history.Filter{Period: "day", From: "2026-11-24", To: "2026-12-01"}, now)
	if err != nil || small.UnattendedTotal != len(small.UnattendedRuns) {
		t.Fatalf("under the cap the total is the row count: %d vs %d (%v)", small.UnattendedTotal, len(small.UnattendedRuns), err)
	}
}

func writertestWith(t *testing.T, now time.Time) *store.Store {
	t.Helper()
	st := writertest.Store(t)
	if err := st.UpsertEvents([]schema.Event{runEvent("one", now.Add(-2*time.Hour), "sdk-cli")}); err != nil {
		t.Fatal(err)
	}
	return st
}
