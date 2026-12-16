package live

import (
	"path/filepath"
	"testing"
	"time"

	"burnmon/internal/pricing"
	"burnmon/internal/schema"
	"burnmon/internal/store"
)

// Acceptance 8: a session that starts in C:\ZND and moves to ai-news-radar is
// always ZND, also when its first turns have left the 30 minute window. Its
// subagent follows it.
func TestProjectIsTheStartingFolder(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "b.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	start := time.Date(2026, 12, 16, 8, 0, 0, 0, time.UTC)
	ev := func(id, parent, req, project string, m int) schema.Event {
		return schema.Event{Vendor: "anthropic", Agent: "claude-code", Surface: "cli", SessionID: id, ParentID: parent, RequestID: req,
			At: start.Add(time.Duration(m) * time.Minute), Model: "claude-sonnet-5", Project: project, Input: 10, Output: 1}
	}
	var evs []schema.Event
	evs = append(evs, ev("s", "", "1", `C:\ZND`, 0))
	for m := 8; m <= 60; m += 4 {
		evs = append(evs, ev("s", "", "r"+time.Duration(m).String(), `C:\ZND\50_projects\ai-news-radar`, m))
	}
	evs = append(evs, ev("agent-1", "s", "1", `C:\ZND\50_projects\ai-news-radar`, 58))
	if err := st.UpsertEvents(evs); err != nil {
		t.Fatal(err)
	}
	cfg := pricing.Defaults()
	var f StartFolders
	for _, m := range []int{9, 25, 60} {
		now := start.Add(time.Duration(m)*time.Minute + time.Second)
		events, err := st.EventsSince(now.Add(-ChartWindow))
		if err != nil {
			t.Fatal(err)
		}
		snap := BuildSnapshot(events, &cfg, now)
		rows, err := BuildSessionsList(events, snap, st, &cfg, now)
		if err != nil {
			t.Fatal(err)
		}
		if err := f.Apply(st, &snap, rows, events); err != nil {
			t.Fatal(err)
		}
		for _, s := range snap.Sessions {
			for _, x := range append([]*Session{s}, s.Subagents...) {
				if x.Project != `C:\ZND` {
					t.Errorf("minute %d: %s is in %q", m, x.SessionID, x.Project)
				}
			}
		}
		for id, p := range snap.ChartProjects {
			if p != `C:\ZND` {
				t.Errorf("minute %d: chart project of %s is %q", m, id, p)
			}
		}
		if len(rows) == 0 || rows[0].Project != "ZND" {
			t.Errorf("minute %d: rows %+v", m, rows)
		}
	}
}
