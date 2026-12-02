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

// Lane A run E, repair C1: a Cowork (Cloud) session carries the entrypoint
// sdk-cli but is never an unattended run, so it gets no row.
func TestUnattendedSessionsSkipsCoworkCloud(t *testing.T) {
	st := openUnattended(t)
	base := time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC)
	ev := func(agent, surface, sess string) schema.Event {
		return schema.Event{Vendor: "anthropic", Agent: agent, Surface: surface, SessionID: sess,
			RequestID: "r1", Model: "claude-x", Entrypoint: "sdk-cli", At: base.Add(time.Minute), Input: 5, Output: 5}
	}
	if err := st.UpsertEvents([]schema.Event{ev("cowork-cloud", "cloud", "cloud1"), ev("claude-code", "cli", "head")}); err != nil {
		t.Fatal(err)
	}
	rows, err := st.UnattendedSessions(base, base.Add(10*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].SessionID != "head" {
		t.Fatalf("want only the claude -p run head, got %+v", rows)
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

// C2: the last turn decides. A session that began as `claude -p` and was
// resumed by a person (newest turn entrypoint cli) is the person's, so it gets no
// row. A session whose newest turn is sdk-cli still does, whatever came before.
func TestUnattendedSessionsLastTurnDecides(t *testing.T) {
	st := openUnattended(t)
	base := time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC)
	ev := func(sess, req, entry string, min int) schema.Event {
		return schema.Event{Vendor: "anthropic", Agent: "claude-code", Surface: "cli", SessionID: sess,
			RequestID: req, Model: "claude-x", Entrypoint: entry, At: base.Add(time.Duration(min) * time.Minute), Input: 5, Output: 5}
	}
	if err := st.UpsertEvents([]schema.Event{
		ev("resumed", "a", "sdk-cli", 1), ev("resumed", "b", "cli", 2),
		ev("headless", "a", "cli", 1), ev("headless", "b", "sdk-cli", 2),
	}); err != nil {
		t.Fatal(err)
	}
	rows, err := st.UnattendedSessions(base, base.Add(10*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		if r.SessionID == "resumed" {
			t.Fatalf("a session resumed by a person is listed as unattended: %+v", r)
		}
	}
	found := false
	for _, r := range rows {
		if r.SessionID == "headless" {
			found = true
		}
	}
	if !found {
		t.Fatalf("a session whose newest turn is sdk-cli is missing: %+v", rows)
	}
}

// RP.3 Q17: SubagentSessions lists every subagent of the given sessions from the whole table,
// whatever its age, so the sessions list counts the same subagents as the run row of BurnMon.
func TestSubagentSessionsIgnoresAge(t *testing.T) {
	st := openUnattended(t)
	base := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	ev := func(sess, parent string, at time.Time, in, out int64) schema.Event {
		return schema.Event{Vendor: "anthropic", Agent: "claude-code", Surface: "cli", SessionID: sess, ParentID: parent,
			RequestID: "r-" + sess, Model: "claude-x", Entrypoint: "sdk-cli", At: at, Input: in, Output: out}
	}
	if err := st.UpsertEvents([]schema.Event{
		ev("p", "", base.Add(time.Hour), 5, 5),
		ev("a1", "p", base, 5, 5),
		ev("a2", "p", base.Add(2*time.Hour), 5, 5),
		ev("other", "", base, 5, 5),
		ev("o1", "other", base, 5, 5),
		func() schema.Event { e := ev("empty", "p", base, 0, 0); e.Model = ""; return e }(),
	}); err != nil {
		t.Fatal(err)
	}
	got, err := st.SubagentSessions([]SessionKey{{Vendor: "anthropic", SessionID: "p"}})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"a1": true, "a2": true}
	if len(got) != 2 {
		t.Fatalf("want a1 and a2 of p, got %+v", got)
	}
	for _, k := range got {
		if !want[k.SessionID] || k.ParentID != "p" {
			t.Errorf("unexpected subagent %+v", k)
		}
	}
	if k, err := st.SubagentSessions(nil); err != nil || k != nil {
		t.Errorf("no roots: %v %v", k, err)
	}
}
