package waits

import (
	"testing"

	"burnmon/internal/graph"
)

// Lane A run E, repair (c): a node the graph marks "done" (an ended `claude -p`
// run) lists as no wait, not even through an idle agent view entry.
func TestEndedUnattendedNodeIsNoWait(t *testing.T) {
	g := graph.Graph{Nodes: []graph.Node{sessNode("u", 40, map[string]string{"wait": graph.WaitDone})}}
	w, _ := Build(Input{Now: now, Graph: g})
	if len(w) != 0 {
		t.Fatalf("graph only: %+v", w)
	}
	w, _ = Build(Input{Now: now, Graph: g, Agents: []AgentEntry{{SessionID: "u", Status: "idle"}}})
	if len(w) != 0 {
		t.Fatalf("idle agent entry for a done node must not list: %+v", w)
	}
}
