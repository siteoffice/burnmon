package store

import (
	"path/filepath"
	"testing"
	"time"

	"burnmon/internal/schema"
)

// A row that grew keeps the owner and client it has; one without an owner
// takes both from the read.
func TestUpsertKeepsASetOwner(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "burnmon.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	row := func(id, owner, client string, output int64) schema.Event {
		return schema.Event{Vendor: "anthropic", SessionID: "s", RequestID: id, At: time.Now(),
			Model: "claude-x", Input: 1, Output: output, Owner: owner, Client: client}
	}
	for _, batch := range [][]schema.Event{
		{row("set", "acme", "widgets", 1), row("empty", "", "unassigned", 1)},
		{row("set", "", "unassigned", 2), row("empty", "acme", "widgets", 2)},
	} {
		if err := st.UpsertEvents(batch); err != nil {
			t.Fatal(err)
		}
	}
	events, err := st.AllEvents()
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range events {
		if e.Owner != "acme" || e.Client != "widgets" || e.Output != 2 {
			t.Errorf("%s: owner %q client %q output %d", e.RequestID, e.Owner, e.Client, e.Output)
		}
	}
}
