package graph

import (
	"testing"
	"time"
)

// Lane A run E, repair (c): a `claude -p` run whose last turn ended is no wait.
// It is not Your turn, even with an idle pid file or an open ask tool; its wait
// word is "done". The agent view's own Blocked still wins.
func TestUnattendedEndedIsDoneNotYourTurn(t *testing.T) {
	for _, state := range []string{"waiting", "dormant"} {
		s := ws("anthropic", "claude-code", "u1", "", state, t0.Add(-20*time.Second))
		s.Unattended = true
		s.AskOpen = true
		g := Build(Input{Now: t0, Sessions: []Session{s},
			Procs: []Proc{{PID: 2, PPID: 0, Name: "claude.exe", CreateTime: 100, Harness: "claude"}},
			Pids:  []PidFile{{PID: 2, ProcStart: 100, SessionID: "u1", Cwd: `C:\example\a`, Status: "idle", UpdatedAt: t0}}})
		id := "session:anthropic:u1"
		if got := waitOf(t, g, id); got != WaitDone {
			t.Errorf("%s: wait = %q, want done", state, got)
		}
		if _, ok := edge(g, id, personID, KindWaitsOn); ok {
			t.Errorf("%s: an ended unattended run draws a line to You", state)
		}
	}
}

func TestUnattendedStillWorkingIsWorking(t *testing.T) {
	s := ws("anthropic", "claude-code", "u1", "", "running", t0.Add(-5*time.Second))
	s.Unattended = true
	g := Build(Input{Now: t0, Sessions: []Session{s}})
	if got := waitOf(t, g, "session:anthropic:u1"); got != WaitWorking {
		t.Fatalf("wait = %q, want working", got)
	}
}

func TestUnattendedAgentViewBlockedStaysBlocked(t *testing.T) {
	s := ws("anthropic", "claude-code", "u1", "", "waiting", t0.Add(-20*time.Second))
	s.Unattended = true
	g := Build(Input{Now: t0, Sessions: []Session{s},
		Agents: []AgentState{{SessionID: "u1", State: "blocked", Status: "waiting", WaitingFor: "permission prompt"}}})
	if got := waitOf(t, g, "session:anthropic:u1"); got != WaitBlocked {
		t.Fatalf("wait = %q, want blocked (the agent view says so)", got)
	}
}

// An interactive session at the same stage stays Your turn.
func TestInteractiveEndedStaysYourTurn(t *testing.T) {
	g := Build(Input{Now: t0, Sessions: []Session{ws("anthropic", "claude-code", "i1", "", "dormant", t0.Add(-20*time.Second))}})
	if got := waitOf(t, g, "session:anthropic:i1"); got == WaitDone {
		t.Fatalf("interactive session read done")
	}
}
