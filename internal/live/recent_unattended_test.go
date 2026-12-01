package live

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"burnmon/internal/schema"
	"burnmon/internal/store"
)

func recentStore(t *testing.T, events []schema.Event) *store.Store {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "burnmon.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	if err := st.UpsertEvents(events); err != nil {
		t.Fatal(err)
	}
	return st
}

func headlessEvent(sess string, at time.Time, parent string) schema.Event {
	return schema.Event{Vendor: "anthropic", Agent: "claude-code", Surface: "cli", SessionID: sess,
		RequestID: "r-" + sess, ParentID: parent, Model: "claude-sonnet-5", Project: `C:\ZND\50_projects\burnmon`,
		Entrypoint: "sdk-cli", At: at, Input: 100, Output: 50}
}

func TestBuildRecentUnattended(t *testing.T) {
	now := time.Date(2026, 11, 30, 20, 0, 0, 0, time.UTC)
	cfg := testConfig()
	window := time.Duration(cfg.RunningWindowSeconds()) * time.Second
	st := recentStore(t, []schema.Event{
		headlessEvent("running", now.Add(-window+time.Minute), ""),
		headlessEvent("older", now.Add(-2*time.Hour), ""),
		headlessEvent("newer", now.Add(-window-time.Minute), ""),
		headlessEvent("ancient", now.Add(-25*time.Hour), ""),
		headlessEvent("child", now.Add(-time.Hour), "older"),
	})
	got, err := BuildRecentUnattended(st, cfg, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].SessionID != "newer" || got[1].SessionID != "older" {
		t.Fatalf("want newer then older, got %+v", got)
	}
	r := got[0]
	if r.Project != "burnmon" || r.Model != "claude-sonnet-5" || r.Turns != 1 || r.Tokens != 150 || r.CostUSD <= 0 {
		t.Fatalf("row fields wrong: %+v", r)
	}
	if r.Ended != now.Add(-window-time.Minute).Format(time.RFC3339) {
		t.Fatalf("Ended = %s", r.Ended)
	}

	cfg.RecentUnattendedHours = 1
	got, err = BuildRecentUnattended(st, cfg, now)
	if err != nil || len(got) != 1 || got[0].SessionID != "newer" {
		t.Fatalf("1 h setting: %+v err %v", got, err)
	}
}

func TestBuildRecentUnattendedCapsAtFifty(t *testing.T) {
	now := time.Date(2026, 11, 30, 20, 0, 0, 0, time.UTC)
	var evs []schema.Event
	for i := 0; i < 60; i++ {
		evs = append(evs, headlessEvent(fmt.Sprintf("s%02d", i), now.Add(-time.Hour-time.Duration(i)*time.Minute), ""))
	}
	got, err := BuildRecentUnattended(recentStore(t, evs), testConfig(), now)
	if err != nil || len(got) != 50 || got[0].SessionID != "s00" {
		t.Fatalf("len %d first %v err %v", len(got), got, err)
	}
}

// A `claude -p` run with a subagent: the subagent writes its own trail (its own
// session id, parent_id set). The run's row carries the subagent's turns,
// tokens and cost, and the subagent never gets a row of its own.
func TestBuildRecentUnattendedAddsSubagentToParent(t *testing.T) {
	now := time.Date(2026, 11, 30, 20, 0, 0, 0, time.UTC)
	cfg := testConfig()
	at := now.Add(-2 * time.Hour)
	solo := headlessEvent("solo", at, "")
	parent := headlessEvent("parent", at, "")
	child := headlessEvent("agent-1", at.Add(-time.Minute), "parent")
	got, err := BuildRecentUnattended(recentStore(t, []schema.Event{solo, parent, child}), cfg, now)
	if err != nil || len(got) != 2 {
		t.Fatalf("want 2 rows (solo, parent), got %+v err %v", got, err)
	}
	var p, s RecentUnattended
	for _, r := range got {
		switch r.SessionID {
		case "parent":
			p = r
		case "solo":
			s = r
		}
	}
	if p.Turns != 2 || p.Tokens != 300 {
		t.Fatalf("parent row should carry the subagent: %+v", p)
	}
	if s.Turns != 1 || s.Tokens != 150 || p.CostUSD <= s.CostUSD {
		t.Fatalf("solo row or cost wrong: solo %+v parent %+v", s, p)
	}
}

func cachedEvent(sess, model string, at time.Time) schema.Event {
	e := headlessEvent(sess, at, "")
	e.Model = model
	cw, cr := int64(20000), int64(900000)
	e.CacheWrite, e.CacheRead = &cw, &cr
	e.Input, e.Output = 1000, 20000
	return e
}

// The cost column is the figure the Sessions list shows for the same session:
// Session.BusinessCost, which counts cache tokens. The first build used the
// output-driven subscription share, so a cache-heavy run read far lower.
func TestBuildRecentUnattendedCostAgreesWithSessionsList(t *testing.T) {
	now := time.Date(2026, 11, 30, 20, 0, 0, 0, time.UTC)
	cfg := testConfig()
	st := recentStore(t, []schema.Event{cachedEvent("cmp", "claude-opus-5-5", now.Add(-2*time.Hour))})
	got, err := BuildRecentUnattended(st, cfg, now)
	if err != nil || len(got) != 1 {
		t.Fatalf("rows %+v err %v", got, err)
	}
	s := &Session{Vendor: "anthropic", SessionID: "cmp"}
	if err := ApplySessionTotals([]*Session{s}, st, cfg); err != nil {
		t.Fatal(err)
	}
	if s.BusinessCost == nil || s.BusinessCost.USD <= 0 {
		t.Fatalf("session cost missing: %+v", s.BusinessCost)
	}
	if got[0].CostUSD != s.BusinessCost.USD || got[0].NoPrice {
		t.Fatalf("recent cost %v (no_price %v), Sessions list %v", got[0].CostUSD, got[0].NoPrice, s.BusinessCost.USD)
	}
}

// A model with no rate in the price book is "no price", never a 0.00 cost.
func TestBuildRecentUnattendedNoPriceForUnknownModel(t *testing.T) {
	now := time.Date(2026, 11, 30, 20, 0, 0, 0, time.UTC)
	st := recentStore(t, []schema.Event{
		cachedEvent("haiku", "claude-haiku-9-9", now.Add(-2*time.Hour)),
		cachedEvent("known", "claude-opus-5-5", now.Add(-3*time.Hour)),
	})
	got, err := BuildRecentUnattended(st, testConfig(), now)
	if err != nil || len(got) != 2 {
		t.Fatalf("rows %+v err %v", got, err)
	}
	for _, r := range got {
		if r.SessionID == "haiku" && (!r.NoPrice || r.CostUSD != 0) {
			t.Errorf("unknown model row: %+v", r)
		}
		if r.SessionID == "known" && r.NoPrice {
			t.Errorf("priced model row marked no price: %+v", r)
		}
	}
}
