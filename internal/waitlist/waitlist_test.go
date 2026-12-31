package waitlist

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"burnmon/internal/waits"
)

var now = time.Date(2026, 3, 2, 12, 0, 0, 0, time.UTC)

// put writes a made-up waiting list of the given rows, checked age before now.
func put(t *testing.T, age time.Duration, rows []map[string]string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), FileName)
	b, err := json.Marshal(map[string]any{"schema_version": 1, "checked_at": now.Add(-age).Format(time.RFC3339), "rows": rows})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, b, 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func many(rows []map[string]string, n int, kind, group string) []map[string]string {
	for i := 0; i < n; i++ {
		rows = append(rows, map[string]string{"kind": kind, "group": group, "title": "Made-up row", "project": "demo"})
	}
	return rows
}

// The made-up file has the counts of the real one: 7 questions (2 deferred),
// 4 specs, 11 briefs and 33 hand steps. That is 9 decisions and 44 small things.
func TestRedNumberCountsDecisions(t *testing.T) {
	rows := many(nil, 5, "ask", "waiting")
	rows = many(rows, 2, "ask", "deferred")
	rows = many(rows, 4, "spec", "waiting")
	rows = many(rows, 11, "brief", "waiting")
	rows = many(rows, 33, "hand", "waiting")
	l := Read(put(t, time.Hour, rows), now)
	got := Join(l, nil)
	if got.Decisions != 9 || got.Small == nil || *got.Small != 44 || got.Note != "" {
		t.Fatalf("got %+v", got)
	}

	// The snapshot adds its gates, questions, prompts and the sessions that wait,
	// nothing else.
	items := []waits.Item{}
	for _, k := range []string{waits.KindGate, waits.KindQuestion, waits.KindPrompt, waits.KindSprint, waits.KindFailedCheck, waits.KindSession} {
		items = append(items, waits.Item{Kind: k, ID: k, Project: "other", Title: k, Group: waits.GroupBlocked})
	}
	items = append(items, waits.Item{Kind: waits.KindQuestion, ID: "old", Group: waits.GroupDone})
	if got = Join(l, items); got.Decisions != 13 || *got.Small != 44 {
		t.Fatalf("with the snapshot: %+v", got)
	}
}

func TestGateInBothSourcesCountsOnce(t *testing.T) {
	l := Read(put(t, time.Hour, []map[string]string{
		{"kind": "gate", "group": "waiting", "project": "hub", "title": "G1 gate: demo-flow"},
		{"kind": "gate", "group": "waiting", "project": "demo", "title": "G2 gate: other-flow"},
	}), now)
	got := Join(l, []waits.Item{
		{Kind: waits.KindGate, Project: "10_holding", Title: "demo-flow", Group: waits.GroupBlocked},
		{Kind: waits.KindGate, Project: "demo", Title: "third-flow", Group: waits.GroupBlocked},
	})
	if got.Decisions != 3 {
		t.Fatalf("got %+v, want 3", got)
	}
}

// A missing, unreadable or old file is named, and never reads as zero.
func TestMissingWaitListIsNotZero(t *testing.T) {
	gone := filepath.Join(t.TempDir(), FileName)
	bad := filepath.Join(t.TempDir(), FileName)
	if err := os.WriteFile(bad, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{gone: "not found", bad: "cannot be read"} {
		got := Join(Read(path, now), nil)
		if got.Small != nil || !strings.Contains(got.Note, path) || !strings.Contains(got.Note, want) {
			t.Errorf("%s: %+v", want, got)
		}
	}
	old := put(t, 30*time.Hour, many(nil, 2, "ask", "waiting"))
	got := Join(Read(old, now), nil)
	if got.Decisions != 2 || got.Small == nil || !strings.Contains(got.Note, old) || !strings.Contains(got.Note, "30 h old") {
		t.Errorf("old file: %+v", got)
	}
}

// Without a Foreman folder there is no tree, so no list is expected.
func TestNoTreeHasNoNote(t *testing.T) {
	if p := Find(""); p != "" {
		t.Fatalf("Find(\"\") = %q", p)
	}
	got := Join(Read("", now), []waits.Item{{Kind: waits.KindGate, Group: waits.GroupBlocked}})
	if got.Decisions != 1 || got.Small != nil || got.Note != "" {
		t.Fatalf("got %+v", got)
	}
}

func TestFindLooksUpTheTree(t *testing.T) {
	tree := t.TempDir()
	root := filepath.Join(tree, "hub")
	if err := os.MkdirAll(root, 0o700); err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(tree, FileName)
	if got := Find(root); got != filepath.Join(root, FileName) {
		t.Errorf("no file yet: %q", got)
	}
	if err := os.WriteFile(want, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := Find(root); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
