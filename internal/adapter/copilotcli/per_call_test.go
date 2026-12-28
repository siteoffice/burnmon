package copilotcli_test

import (
	"database/sql"
	"os"
	"path/filepath"
	"slices"
	"testing"

	_ "modernc.org/sqlite"

	"burnmon/internal/adapter/copilotcli"
	"burnmon/internal/schema"
	"burnmon/internal/store"
)

const fixture = "../../../testdata/copilot/copilot_fixture.db"

// wantTotals is the true token count of the three fixture sessions, smallest first.
var wantTotals = []int64{3_671_066, 4_953_047, 6_525_483}

// storedTotals reads the fixture once into st and returns the stored token
// total of each session, smallest first.
func storedTotals(t *testing.T, st *store.Store) []int64 {
	t.Helper()
	events, err := copilotcli.PollOnce(fixture)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertEvents(events); err != nil {
		t.Fatal(err)
	}
	ids := map[string]bool{}
	for _, e := range events {
		ids[e.SessionID] = true
	}
	var out []int64
	for id := range ids {
		stored, err := st.EventsForSession(id)
		if err != nil {
			t.Fatal(err)
		}
		var n int64
		for _, e := range stored {
			n += tokens(e)
		}
		out = append(out, n)
	}
	slices.Sort(out)
	return out
}

func tokens(e schema.Event) int64 {
	n := e.Input + e.Output
	if e.CacheRead != nil {
		n += *e.CacheRead
	}
	if e.CacheWrite != nil {
		n += *e.CacheWrite
	}
	return n
}

func TestFixtureSessionTotalsAlsoAfterSecondRead(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "burnmon.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	for read := 1; read <= 2; read++ {
		if got := storedTotals(t, st); !slices.Equal(got, wantTotals) {
			t.Fatalf("read %d: totals %v, want %v", read, got, wantTotals)
		}
	}
}

// A store from before this change holds one row per session, keyed by the
// session id. The migration deletes none of them. The first read of a session's
// calls replaces its old row, and a session that Copilot no longer holds keeps
// it.
func TestOneRowSessionsAreReplacedOnReadAndNeverLost(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "burnmon.db")
	st, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	events, err := copilotcli.PollOnce(fixture)
	if err != nil {
		t.Fatal(err)
	}
	var old []schema.Event
	var ids []string
	full := map[string]int64{}
	for _, e := range events {
		if _, seen := full[e.SessionID]; !seen {
			ids = append(ids, e.SessionID)
			first := e
			first.RequestID = e.SessionID
			old = append(old, first)
		}
		full[e.SessionID] += tokens(e)
	}
	if len(old) != 3 {
		t.Fatalf("fixture sessions = %d, want 3", len(old))
	}
	// A row of another Copilot harness with the same key shape must stay.
	other := old[0]
	other.Agent, other.SessionID, other.RequestID = "copilot-vscode", "vsc", "vsc"
	if err := st.UpsertEvents(append(slices.Clone(old), other)); err != nil {
		t.Fatal(err)
	}
	st.Close()
	execOn(t, path, `UPDATE schema_version SET version = 11`)

	// Copilot's own store, without the first session.
	raw, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(dir, "session-store.db")
	if err := os.WriteFile(source, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	gone := ids[0]
	execOn(t, source, `DELETE FROM assistant_usage_events WHERE session_id = ?`, gone)
	execOn(t, source, `DELETE FROM sessions WHERE id = ?`, gone)

	st, err = store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	check := func(when string, want func(i int) int64) {
		t.Helper()
		for i, id := range ids {
			rows, err := st.EventsForSession(id)
			if err != nil {
				t.Fatal(err)
			}
			var n int64
			for _, e := range rows {
				n += tokens(e)
			}
			if n != want(i) {
				t.Fatalf("%s: session %d holds %d tokens, want %d", when, i, n, want(i))
			}
		}
	}
	check("after the migration", func(i int) int64 { return tokens(old[i]) })

	for _, when := range []string{"after a read", "after a second read"} {
		read, err := copilotcli.PollOnce(source)
		if err != nil {
			t.Fatal(err)
		}
		if err := st.ReplaceCopilotCLI(read); err != nil {
			t.Fatal(err)
		}
		check(when, func(i int) int64 {
			if ids[i] == gone {
				return tokens(old[i])
			}
			return full[ids[i]]
		})
	}

	if kept, err := st.EventsForSession("vsc"); err != nil || len(kept) != 1 {
		t.Fatalf("other harness rows = %d (%v), want 1", len(kept), err)
	}
}

func execOn(t *testing.T, path, query string, args ...any) {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(query, args...); err != nil {
		t.Fatal(err)
	}
}
