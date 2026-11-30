package store

import (
	"path/filepath"
	"testing"
	"time"

	"burnmon/internal/schema"
)

func openUnattended(t *testing.T) *Store {
	t.Helper()
	st, err := Open(filepath.Join(t.TempDir(), "burnmon.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	return st
}

func TestEntrypointRoundTripAndUpsertKeepsIt(t *testing.T) {
	st := openUnattended(t)
	at := time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC)
	e := schema.Event{Vendor: "anthropic", Agent: "claude-code", Surface: "cli", SessionID: "s1",
		RequestID: "r1", Model: "m", At: at, Input: 1, Output: 5, Entrypoint: "sdk-cli"}
	if err := st.UpsertEvents([]schema.Event{e}); err != nil {
		t.Fatal(err)
	}
	e.Output = 9
	if err := st.UpsertEvents([]schema.Event{e}); err != nil {
		t.Fatal(err)
	}
	got, err := st.AllEvents()
	if err != nil || len(got) != 1 {
		t.Fatalf("events %v err %v", got, err)
	}
	if got[0].Entrypoint != "sdk-cli" || got[0].Output != 9 {
		t.Fatalf("round trip lost the entrypoint or the upsert: %+v", got[0])
	}
}

func TestUnattendedSessions(t *testing.T) {
	st := openUnattended(t)
	base := time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC)
	ev := func(sess, req, ep, parent string, min int, in, out int64) schema.Event {
		return schema.Event{Vendor: "anthropic", Agent: "claude-code", Surface: "cli", SessionID: sess,
			RequestID: req, ParentID: parent, Model: "claude-x", Project: `C:\a\proj`, Entrypoint: ep,
			At: base.Add(time.Duration(min) * time.Minute), Input: in, Output: out}
	}
	events := []schema.Event{
		ev("head", "r1", "sdk-cli", "", 1, 10, 5),
		ev("head", "r2", "sdk-cli", "", 3, 20, 7),
		ev("inter", "r1", "cli", "", 2, 99, 99),
		ev("old", "r1", "sdk-cli", "", -600, 1, 1),
		ev("late", "r1", "sdk-cli", "", 100, 1, 1),
		ev("sub", "r1", "sdk-cli", "head", 2, 1, 1),
	}
	if err := st.UpsertEvents(events); err != nil {
		t.Fatal(err)
	}
	rows, err := st.UnattendedSessions(base, base.Add(10*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("want only session head (its subagent counted in), got %+v", rows)
	}
	r := rows[0]
	if r.SessionID != "head" || r.Count != 3 || r.Input != 31 || r.Output != 13 || r.Project != `C:\a\proj` {
		t.Fatalf("totals wrong: %+v", r)
	}
	if !r.MaxAt.Equal(base.Add(3 * time.Minute)) {
		t.Fatalf("MaxAt = %v", r.MaxAt)
	}
}
