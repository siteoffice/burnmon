package dataset

import (
	"testing"
	"time"

	"burnmon/internal/pricing"
	"burnmon/internal/schema"
)

func TestSessionsAreNamed(t *testing.T) {
	at := time.Date(2026, 12, 29, 12, 7, 0, 0, time.Local)
	got := SessionsFromEvents([]schema.Event{
		{Vendor: "anthropic", Agent: "cowork-cloud", Surface: "cloud", SessionID: "a", At: at, Model: "m", Input: 1},
		{Vendor: "openai", Agent: "codex", SessionID: "b", At: at, Model: "m", Input: 1},
		{Vendor: "anthropic", Agent: "claude-code", SessionID: "c", At: at, Model: "m", Input: 1, Title: "You run alone. Run mode: Unattended."},
	}, &pricing.Config{})
	want := map[string]string{"a": "Cloud session 12:07", "b": "Codex b", "c": "lane-a night turn 12:07"}
	for _, s := range got {
		if s.Title != want[s.SessionID] {
			t.Errorf("session %s is called %q, want %q", s.SessionID, s.Title, want[s.SessionID])
		}
	}
	if len(got) != len(want) {
		t.Errorf("%d sessions, want %d", len(got), len(want))
	}
}
