package main

import (
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"burnmon/internal/meter"
	"burnmon/internal/pricing"
	"burnmon/internal/schema"
	"burnmon/internal/store"
)

func limitsApp(t *testing.T) (*app, *store.Store) {
	t.Helper()
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "burnmon.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	return &app{cfg: pricing.Defaults(), htmlPath: filepath.Join(dir, "dashboard.html")}, st
}

func toolText(p limitsPayload, tool string) string {
	for _, l := range p.Tools {
		if l.Tool == tool {
			return l.Text
		}
	}
	return ""
}

func TestLimitsSayWhichToolIsNotMeasured(t *testing.T) {
	a, st := limitsApp(t)
	now := time.Now()
	p := a.limitsPayload(st, now)
	want := "Not measured. Claude Code has not given BurnMon a limit. `znd meter install` turns it on."
	if p.Week != nil || p.WeekReason != want || p.FiveHourReason != want {
		t.Errorf("no meter file: %+v", p)
	}
	for _, tool := range []string{"Cowork", "Copilot CLI", "Copilot (VS Code)", "Hermes"} {
		if got := toolText(p, tool); got != "Not measured. BurnMon stores no limit of this tool." {
			t.Errorf("%s: %q", tool, got)
		}
	}
	if got := toolText(p, "Codex"); !strings.HasPrefix(got, "Not measured.") {
		t.Errorf("Codex without a turn: %q", got)
	}

	meterDir := filepath.Join(filepath.Dir(a.htmlPath), "meter")
	write := func(in string) {
		t.Helper()
		if _, err := meter.Write(meterDir, []byte(in), now); err != nil {
			t.Fatal(err)
		}
	}
	write(`{"session_id":"s1"}`)
	p = a.limitsPayload(st, now)
	if !strings.Contains(p.WeekReason, "Team and Enterprise seats do not get it.") {
		t.Errorf("no week value: %q", p.WeekReason)
	}

	reset := now.Add(72 * time.Hour).Unix()
	write(`{"session_id":"s1","rate_limits":{"seven_day":{"used_percentage":40,"resets_at":` + strconv.FormatInt(reset, 10) + `}}}`)
	p = a.limitsPayload(st, now)
	if p.Week == nil || p.Week.Pct != 40 || p.Week.End.State == "" || p.WeekReason != "" {
		t.Errorf("week value: %+v", p)
	}
	past := strconv.FormatInt(now.Add(-time.Hour).Unix(), 10)
	write(`{"session_id":"s1","rate_limits":{"seven_day":{"used_percentage":40,"resets_at":` + past + `}}}`)
	if p = a.limitsPayload(st, now); p.WeekReason != "Not measured. The week limit has reset since the last reading." {
		t.Errorf("reset passed: %q", p.WeekReason)
	}

	used, when := 55.0, now.Add(48*time.Hour)
	if err := st.UpsertEvents([]schema.Event{{Vendor: "openai", Agent: "codex", SessionID: "c", RequestID: "1",
		At: now.Add(-time.Hour), Model: "gpt-5-codex", Input: 1, WindowUsed: &used, WindowReset: &when}}); err != nil {
		t.Fatal(err)
	}
	got := toolText(a.limitsPayload(st, now), "Codex")
	if !strings.HasPrefix(got, "55% used, resets ") || !strings.HasSuffix(got, "BurnMon does not store the length of this window.") {
		t.Errorf("Codex: %q", got)
	}
}
