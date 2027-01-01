package dataset

import (
	"strings"
	"testing"
	"time"

	"burnmon/internal/pricing"
	"burnmon/internal/schema"
)

// A stored skill text is not the title of a session.
func TestStoredSkillTextIsNoTitle(t *testing.T) {
	cfg := pricing.Defaults()
	at := time.Date(2026, 12, 29, 10, 0, 0, 0, time.Local)
	e := schema.Event{Vendor: "anthropic", Agent: "claude-code", SessionID: "s", RequestID: "1", At: at,
		Model: "claude-sonnet-4-5", Input: 1, Title: `Base directory for this skill: C:\made-up\skills\one`}
	next := e
	next.RequestID, next.At, next.Title = "2", at.Add(time.Minute), "fix the parser"
	if got := SessionsFromEvents([]schema.Event{e, next}, &cfg); len(got) != 1 || got[0].Title != "fix the parser" {
		t.Fatalf("%+v", got)
	}
	if got := SessionsFromEvents([]schema.Event{e}, &cfg)[0].Title; strings.Contains(got, "skill") || got == "" {
		t.Fatalf("only a skill text: %q", got)
	}
}
