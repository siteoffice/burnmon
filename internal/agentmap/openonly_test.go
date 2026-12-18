package agentmap

import (
	"testing"

	"burnmon/internal/graph"
)

// The live map draws what the agent count counts: no closed session, no subagent that
// stopped, and the group counts are those boxes. A node of an older file stays.
func TestOpenOnlyAndGroupCounts(t *testing.T) {
	n := func(id, kind, attr, v string) graph.Node {
		a := map[string]string{"agent": "claude-code"}
		if attr != "" {
			a[attr] = v
		}
		return graph.Node{ID: id, Kind: kind, Label: id, Attrs: a}
	}
	nodes := []graph.Node{n("p", graph.KindSession, "open", "true"), n("gone", graph.KindSession, "open", "false"), n("older", graph.KindSession, "", ""),
		n("s1", graph.KindSubagent, "active", "true"), n("s2", graph.KindSubagent, "active", "true"), n("s3", graph.KindSubagent, "active", "false")}
	var edges []graph.Edge
	for _, s := range []string{"s1", "s2", "s3"} {
		edges = append(edges, graph.Edge{From: "p", To: s, Kind: graph.KindSpawned})
	}
	v := Build(OpenOnly(nodes), edges)
	if len(v.Groups) != 1 || v.Groups[0].Sessions != 2 || v.Groups[0].Subagents != 2 || v.Counts.Sessions != 2 || v.Counts.Subagents != 2 {
		t.Fatalf("view = %+v", v)
	}
}
