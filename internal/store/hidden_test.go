package store

import (
	"testing"
	"time"

	"burnmon/internal/schema"
)

// TestHiddenToolIsNotRead: every read leaves out a tool that is off, a clean-up
// of vanished files keeps its rows, and switching on brings all of it back.
func TestHiddenToolIsNotRead(t *testing.T) {
	st := openTemp(t)
	at := time.Now().Add(-time.Hour).UTC()
	rows := []schema.Event{
		{Vendor: "anthropic", Agent: "claude-code", SessionID: "a", RequestID: "1", At: at, Model: "m", Input: 10, Project: "p", Entrypoint: "sdk-cli"},
		{Vendor: "openai", Agent: "codex", SessionID: "c", RequestID: "2", At: at, Model: "m", Input: 100, Project: "p", Entrypoint: "sdk-cli"},
	}
	if err := st.UpsertEvents(rows); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertToolCalls([]schema.ToolCall{
		{Vendor: "anthropic", Agent: "claude-code", SessionID: "a", CallID: "x", Tool: "Write", Path: "a.go", At: at},
		{Vendor: "openai", Agent: "codex", SessionID: "c", CallID: "y", Tool: "Write", Path: "c.go", At: at},
	}); err != nil {
		t.Fatal(err)
	}
	keys := []SessionKey{{Vendor: "anthropic", SessionID: "a"}, {Vendor: "openai", SessionID: "c"}}
	from := at.Add(-time.Hour)
	count := func() map[string]int {
		out := map[string]int{}
		must := func(name string, n int, err error) {
			t.Helper()
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			out[name] = n
		}
		all, err := st.AllEvents()
		must("AllEvents", len(all), err)
		since, err := st.EventsSince(from)
		must("EventsSince", len(since), err)
		one, err := st.EventsForSession("c")
		must("EventsForSession", len(one)+1, err)
		strip, err := st.VendorStripTotals(from, from, from)
		must("VendorStripTotals", len(strip), err)
		daily, err := st.DailyTokenTotals(from)
		var sum int64
		for _, d := range daily {
			sum += d.Tokens
		}
		must("DailyTokenTotals", int(sum), err)
		totals, err := st.SessionTotals(keys)
		must("SessionTotals", len(totals), err)
		runs, err := st.UnattendedSessions(from, time.Now())
		must("UnattendedSessions", len(runs), err)
		calls, err := st.ToolCallTotals(from)
		var n int64
		for _, c := range calls {
			n += c.Calls
		}
		must("ToolCallTotals", int(n), err)
		latest, err := st.LatestToolCalls(keys)
		must("LatestToolCalls", len(latest), err)
		outputs, err := st.OutputCalls(from)
		must("OutputCalls", len(outputs), err)
		folders, err := st.StartFolders(keys)
		must("StartFolders", len(folders), err)
		last, err := st.LastTurns(keys)
		must("LastTurns", len(last), err)
		hist, err := st.SessionsBetween(from, time.Now())
		must("SessionsBetween", len(hist), err)
		return out
	}
	before := count()
	if !st.SetHidden([]string{"codex"}) || st.SetHidden([]string{"codex"}) {
		t.Fatal("SetHidden reports a change once")
	}
	if !st.Hidden("codex") || st.Hidden("claude-code") {
		t.Fatal("Hidden")
	}
	off := count()
	for name, n := range off {
		if n >= before[name] {
			t.Errorf("%s still counts the tool that is off: %d of %d", name, n, before[name])
		}
	}
	// keep_history off: no file of either tool is left.
	if err := st.SetCursor("c.jsonl", 1, at, 1); err != nil {
		t.Fatal(err)
	}
	if err := st.DeleteEventsForOtherPaths(nil); err != nil {
		t.Fatal(err)
	}
	st.SetHidden(nil)
	after := count()
	for name, n := range after {
		if n != before[name] {
			t.Errorf("%s after on: %d, want %d", name, n, before[name])
		}
	}
}
