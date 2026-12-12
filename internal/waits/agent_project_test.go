package waits

import (
	"testing"
	"time"
)

// Run B44, item (g): a wait that comes from `claude agents` names its project, the last folder of the working
// folder, so the Waits detail does not show "-". The folder itself is not written.
func TestAgentWaitsNameTheirProject(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	w, _ := Build(Input{Now: now, Agents: []AgentEntry{
		{PID: 41, Status: "waiting", WaitingFor: "permission prompt", Cwd: `C:\fixture\alpha`},
		{PID: 42, Status: "idle", Cwd: `C:\fixture\beta`, Since: now.Add(-time.Hour)},
	}})
	got := map[string]string{}
	for _, it := range w {
		got[it.ID] = it.Project
	}
	if got["agentview:pid:41"] != "alpha" {
		t.Errorf("blocked agent wait project = %q, want alpha (items %v)", got["agentview:pid:41"], got)
	}
	if got["agentview:pid:42"] != "beta" {
		t.Errorf("your-turn agent wait project = %q, want beta (items %v)", got["agentview:pid:42"], got)
	}
}
