package live

import (
	"path/filepath"
	"testing"
	"time"

	"burnmon/internal/graph"
	"burnmon/internal/schema"
	"burnmon/internal/store"
)

// Lane A run E, repair C1: a Cowork (Cloud) session keeps the CLI entrypoint
// sdk-cli in its transcript, but nobody runs it as `claude -p`. A cloud session
// that waits on the person must read "waiting" and give a your_turn wait, never
// the "done" of an ended unattended run.
func TestCoworkCloudSdkCliIsNotUnattended(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	var events []schema.Event
	for i, sec := range []int{280, 240} {
		events = append(events, schema.Event{Vendor: "anthropic", Agent: "cowork-cloud", Surface: "cloud",
			SessionID: "cloud-sess", RequestID: string(rune('a' + i)), Model: "claude-sonnet-5",
			At: now.Add(time.Duration(-sec) * time.Second), Input: 1000, Output: 20, Entrypoint: "sdk-cli"})
	}
	st, err := store.Open(filepath.Join(t.TempDir(), "burnmon.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := st.UpsertEvents(events); err != nil {
		t.Fatal(err)
	}
	cfg := testConfig()
	snap := BuildSnapshot(events, cfg, now)
	if len(snap.Sessions) != 1 {
		t.Fatalf("%d sessions, want 1", len(snap.Sessions))
	}
	if err := ApplySessionTotals(snap.Sessions, st, cfg); err != nil {
		t.Fatal(err)
	}
	if err := ApplyStages(snap.Sessions, st, now); err != nil {
		t.Fatal(err)
	}
	s := snap.Sessions[0]
	if s.Unattended || s.Stage != "waiting" {
		t.Fatalf("cloud session: unattended %v, stage %q; want false, waiting", s.Unattended, s.Stage)
	}
	last, _ := time.Parse(time.RFC3339, s.LastTurn)
	g := graph.Build(graph.Input{Now: now, Sessions: []graph.Session{{Vendor: s.Vendor, Agent: s.Agent,
		ID: s.SessionID, State: s.Stage, LastActivity: last, AskOpen: s.AskOpen, Unattended: s.Unattended}}})
	var wait string
	for _, n := range g.Nodes {
		if n.ID == "session:anthropic:cloud-sess" {
			wait = n.Attrs["wait"]
		}
	}
	if wait != graph.WaitYourTurn {
		t.Fatalf("graph wait = %q, want %q", wait, graph.WaitYourTurn)
	}
}
