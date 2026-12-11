package snapshotwriter

import (
	"testing"
	"time"

	"burnmon/internal/schema"
)

// B43.3 F3: the writer reads the 5 h window once and cuts the 30 minute chart window from it.
func TestEventsFromCutsASuffixAndCopies(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	mk := func(ago time.Duration) schema.Event { return schema.Event{At: now.Add(-ago)} }
	wide := []schema.Event{mk(4 * time.Hour), mk(31 * time.Minute), mk(30 * time.Minute), mk(5 * time.Minute)}
	got := eventsFrom(wide, now.Add(-30*time.Minute))
	if len(got) != 2 || !got[0].At.Equal(now.Add(-30*time.Minute)) {
		t.Fatalf("eventsFrom = %v, want the last two (the cut instant stays in)", got)
	}
	got = append(got, mk(0))
	if len(wide) != 4 || !wide[3].At.Equal(now.Add(-5*time.Minute)) {
		t.Error("eventsFrom aliases the caller's slice")
	}
	if n := len(eventsFrom(nil, now)); n != 0 {
		t.Errorf("nil gives %d events", n)
	}
}
