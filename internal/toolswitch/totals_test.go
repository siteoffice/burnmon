package toolswitch_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"burnmon/internal/agg"
	"burnmon/internal/dataset"
	"burnmon/internal/forecast"
	"burnmon/internal/history"
	"burnmon/internal/historyadmin"
	"burnmon/internal/live"
	"burnmon/internal/pricing"
	"burnmon/internal/schema"
	"burnmon/internal/snapshot"
	"burnmon/internal/snapshotwriter"
	"burnmon/internal/store"
	"burnmon/internal/street"
	"burnmon/internal/sysmon"
	"burnmon/internal/vendorstrip"
)

// totals is every token total the two apps show, from the builders they call.
func totals(t *testing.T, st *store.Store, cfg *pricing.Config, now time.Time) map[string]int64 {
	t.Helper()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	out := map[string]int64{}
	events, err := st.AllEvents()
	must(err)

	strip, err := vendorstrip.Build(st, cfg, now)
	must(err)
	out["strip today"], out["strip week"], out["strip month"] = strip.Total.Today, strip.Total.Week, strip.Total.Month

	days := street.Build(events, cfg, now, street.Sources{Off: st.HiddenAgents()}).Days
	out["street today"] = days[len(days)-1].Tokens

	out["history"] = history.Build(events, cfg, history.Filter{Period: "day"}).Totals.Tokens

	months, weeks, byDay, kept := agg.Build(dataset.SessionsFromEvents(events, cfg), now.AddDate(0, -2, 0))
	out["sessions page"] = dataset.BuildPayload(cfg, "Standard", now.AddDate(0, -2, 0), now, months, weeks, byDay, kept).Totals.Tokens

	fc, err := forecast.Build(st, cfg, now)
	must(err)
	out["forecast today"] = fc.History[len(fc.History)-1].Tokens

	recent, err := st.EventsSince(now.Add(-live.ChartWindow))
	must(err)
	cards := live.BuildSnapshot(recent, cfg, now)
	must(live.ApplySessionTotals(cards.Sessions, st, cfg))
	for _, s := range cards.Sessions {
		out["now cards"] += s.Tokens
	}

	w := &snapshotwriter.Writer{Store: st, Path: filepath.Join(t.TempDir(), "snapshot.json"), Tick: 5 * time.Second,
		Config: func() pricing.Config { return *cfg }, Now: func() time.Time { return now },
		Procs: func() ([]sysmon.ProcessGroupSample, error) { return nil, nil }}
	must(w.Once())
	s, err := snapshot.Read(w.Path)
	must(err)
	for _, x := range s.Sessions {
		out["snapshot sessions"] += x.Tokens
	}
	for _, x := range s.SessionsList {
		out["sessions list"] += x.Tokens
	}
	for _, x := range s.BurnChart.Tokens {
		out["burn chart"] += x
	}
	out["burn total"] = s.BurnUnitsTotal.Tokens
	for _, x := range s.EndedRuns {
		out["ended runs"] += x.Tokens
	}

	exp, err := historyadmin.Export(st, cfg, historyadmin.ExportRequest{Dir: t.TempDir()}, now)
	must(err)
	out["export rows"] = int64(exp.Rows)
	written, err := os.ReadFile(exp.Path)
	must(err)
	if named := strings.Contains(string(written), "Not counted: Codex"); named != st.Hidden("codex") {
		t.Errorf("the export names the tool that is off: %v", named)
	}
	return out
}

// TestAllTotalsAgree: with a tool off, every total is the total without it;
// switched on again, every total is as before.
func TestAllTotalsAgree(t *testing.T) {
	home := t.TempDir()
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOME", home)
	st, err := store.Open(filepath.Join(t.TempDir(), "burnmon.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	now := time.Date(2026, 6, 17, 12, 0, 0, 0, time.Local)
	row := func(vendor, agent, id, model, entry string, ago time.Duration, tokens int64) schema.Event {
		return schema.Event{Vendor: vendor, Agent: agent, SessionID: id, RequestID: id + "-1", Model: model,
			Entrypoint: entry, Project: "demo", At: now.Add(-ago).UTC(), Input: tokens}
	}
	if err := st.UpsertEvents([]schema.Event{
		row("anthropic", "claude-code", "a", "claude-sonnet-5", "cli", 5*time.Minute, 1000),
		row("openai", "codex", "c", "gpt-5-codex", "cli", 4*time.Minute, 70),
		row("anthropic", "claude-code", "night-a", "claude-sonnet-5", "sdk-cli", 3*time.Hour, 200),
		row("openai", "codex", "night-c", "gpt-5-codex", "sdk-cli", 3*time.Hour, 8),
	}); err != nil {
		t.Fatal(err)
	}
	cfg := pricing.Defaults()
	on := totals(t, st, &cfg, now)
	st.SetHidden([]string{"codex"})
	off := totals(t, st, &cfg, now)
	st.SetHidden(nil)
	again := totals(t, st, &cfg, now)

	want := map[string]int64{"now cards": 1000, "snapshot sessions": 1000, "sessions list": 1000, "burn chart": 1000,
		"burn total": 1000, "ended runs": 200, "export rows": 1}
	for name, n := range off {
		w, short := want[name]
		if !short {
			w = 1200 // the totals that hold the whole day
		}
		if n != w {
			t.Errorf("off: %s = %d, want %d", name, n, w)
		}
		if on[name] <= n {
			t.Errorf("on: %s = %d, not more than %d with the tool off", name, on[name], n)
		}
		if again[name] != on[name] {
			t.Errorf("on again: %s = %d, want %d", name, again[name], on[name])
		}
	}
}
