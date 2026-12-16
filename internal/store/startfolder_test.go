package store

import (
	"path/filepath"
	"testing"
	"time"

	"burnmon/internal/schema"
)

func TestStartFoldersAndLastTurns(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "b.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	at := time.Date(2026, 12, 16, 8, 0, 0, 0, time.UTC)
	ev := func(vendor, id, req, project, model string, m int) schema.Event {
		e := schema.Event{Vendor: vendor, Agent: "claude-code", Surface: "cli", SessionID: id, RequestID: req, At: at.Add(time.Duration(m) * time.Minute), Model: model, Project: project}
		if model != "" {
			e.Input = 10
		}
		return e
	}
	if err := st.UpsertEvents([]schema.Event{
		ev("anthropic", "a", "1", "", "m", 0), ev("anthropic", "a", "2", `C:\ZND`, "m", 1), ev("anthropic", "a", "3", `C:\ZND\news`, "m2", 90),
		ev("anthropic", "a", "4", `C:\ZND\other`, "", 91), // a tool-only row is no turn
		ev("openai", "a", "1", `D:\x`, "m", 5), ev("anthropic", "none", "1", "", "m", 5),
	}); err != nil {
		t.Fatal(err)
	}
	keys := []SessionKey{{"anthropic", "a"}, {"openai", "a"}, {"anthropic", "none"}, {"anthropic", "unknown"}}
	got, err := st.StartFolders(keys)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[keys[0]] != `C:\ZND` || got[keys[1]] != `D:\x` {
		t.Fatalf("StartFolders = %v", got)
	}
	last, err := st.LastTurns(keys)
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]schema.Event{}
	for _, e := range last {
		byID[e.Vendor+"|"+e.SessionID] = e
	}
	if len(last) != 3 || byID["anthropic|a"].RequestID != "3" || byID["anthropic|a"].Model != "m2" {
		t.Fatalf("LastTurns = %+v", last)
	}
	if m, err := st.StartFolders(nil); err != nil || len(m) != 0 {
		t.Fatalf("no keys: %v %v", m, err)
	}
}
