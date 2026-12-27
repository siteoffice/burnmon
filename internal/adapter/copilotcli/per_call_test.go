package copilotcli_test

import (
	"database/sql"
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
// session id. The migration removes those rows once, so they do not count
// twice next to the per-call rows.
func TestMigrationRemovesOneRowSessionsOnce(t *testing.T) {
	path := filepath.Join(t.TempDir(), "burnmon.db")
	st, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	events, err := copilotcli.PollOnce(fixture)
	if err != nil {
		t.Fatal(err)
	}
	var old []schema.Event
	seen := map[string]bool{}
	for _, e := range events {
		if !seen[e.SessionID] {
			seen[e.SessionID] = true
			e.RequestID, e.Input = e.SessionID, 128_807
			old = append(old, e)
		}
	}
	// A row of another Copilot harness with the same key shape must stay.
	other := old[0]
	other.Agent, other.SessionID, other.RequestID = "copilot-vscode", "vsc", "vsc"
	if err := st.UpsertEvents(append(old, other)); err != nil {
		t.Fatal(err)
	}
	st.Close()

	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE schema_version SET version = 11`); err != nil {
		t.Fatal(err)
	}
	db.Close()

	st, err = store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := storedTotals(t, st); !slices.Equal(got, wantTotals) {
		t.Fatalf("totals after migration %v, want %v", got, wantTotals)
	}
	if kept, err := st.EventsForSession("vsc"); err != nil || len(kept) != 1 {
		t.Fatalf("other harness rows = %d (%v), want 1", len(kept), err)
	}

	again := old[0]
	again.SessionID, again.RequestID = "later", "later"
	if err := st.UpsertEvents([]schema.Event{again}); err != nil {
		t.Fatal(err)
	}
	st.Close()
	st, err = store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if kept, err := st.EventsForSession("later"); err != nil || len(kept) != 1 {
		t.Fatalf("rows after a second open = %d (%v), want 1: the migration must run once", len(kept), err)
	}
}
