package store_test

import (
	"path/filepath"
	"testing"
	"time"

	"burnmon/internal/schema"
	"burnmon/internal/store"
)

// A row that comes again with its one hour part, and nothing else new, gets it.
// A part that is stored is never taken away.
func TestLateOneHourPartIsStored(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "burnmon.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	cw, part := int64(100), int64(60)
	e := schema.Event{Vendor: "anthropic", Agent: "cowork-cloud", SessionID: "s", RequestID: "turn-t-0-1",
		At: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC), Model: "claude-opus-5-6", Output: 10, CacheWrite: &cw}
	late := e
	late.CacheWrite1h = &part
	for _, ev := range []schema.Event{e, late, e} {
		if err := st.UpsertEvents([]schema.Event{ev}); err != nil {
			t.Fatal(err)
		}
	}
	got, err := st.EventsForSession("s")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].CacheWrite1h == nil || *got[0].CacheWrite1h != part {
		t.Fatalf("stored %+v, want one row with the one hour part %d", got, part)
	}
}
