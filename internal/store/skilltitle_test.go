package store

import (
	"path/filepath"
	"testing"
	"time"

	"burnmon/internal/schema"
)

// FirstTitle passes over a stored skill text.
func TestFirstTitleSkipsSkillText(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "burnmon.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	at := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	e := schema.Event{Vendor: "anthropic", Agent: "claude-code", SessionID: "s", RequestID: "1", At: at,
		Model: "claude-sonnet-4-5", Input: 1, Title: `Base directory for this skill: C:\made-up\skills\one`}
	next := e
	next.RequestID, next.At, next.Title = "2", at.Add(time.Minute), "fix the parser"
	if err := st.UpsertEvents([]schema.Event{e, next}); err != nil {
		t.Fatal(err)
	}
	if got, err := st.FirstTitle("anthropic", "s"); err != nil || got != "fix the parser" {
		t.Fatalf("%q %v", got, err)
	}
}
