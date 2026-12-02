package waits

import (
	"testing"
	"time"

	"burnmon/internal/graph"
)

func yourTurnItem(t *testing.T, items []Item) Item {
	t.Helper()
	for _, it := range items {
		if it.Kind == KindYourTurn {
			return it
		}
	}
	t.Fatalf("no your_turn item in %+v", items)
	return Item{}
}

// D-P5, F11: an idle agent view entry shows its real idle time. The graph knows
// the session: the age of its last turn. The graph does not know it: the first
// poll that saw it idle. It never reads 0 plus the snapshot age.
func TestYourTurnAgentViewAge(t *testing.T) {
	g := graph.Graph{Nodes: []graph.Node{sessNode("known", 7200, map[string]string{"wait": graph.WaitYourTurn})}}
	w, _ := Build(Input{Now: now, Graph: g, Agents: []AgentEntry{{SessionID: "known", Status: "idle", Cwd: `C:\work\known`}}})
	it := yourTurnItem(t, w)
	if it.AgeSeconds != 7200 || it.Since != utc(now.Add(-2*time.Hour)) {
		t.Fatalf("known session: age %d since %s, want 7200 and %s", it.AgeSeconds, it.Since, utc(now.Add(-2*time.Hour)))
	}

	first := now.Add(-90 * time.Minute)
	w, _ = Build(Input{Now: now, Agents: []AgentEntry{{PID: 9, Status: "idle", Cwd: `C:\work\other`, Since: first}}})
	it = yourTurnItem(t, w)
	if it.AgeSeconds != 5400 || it.Since != utc(first) {
		t.Fatalf("unknown session: age %d since %s, want 5400 and %s", it.AgeSeconds, it.Since, utc(first))
	}
}
