package snapshotwriter

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"burnmon/internal/agentcount"
	"burnmon/internal/graph"
	"burnmon/internal/sysmon"
)

// A login without a sessions folder says nothing about its sessions: their last
// turn decides, while the sessions of the other login are decided by processes.
func TestLoginWithoutSessionsFolder(t *testing.T) {
	home, second := t.TempDir(), filepath.Join(t.TempDir(), "login-two")
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	for _, d := range []string{filepath.Join(home, ".claude", "sessions"), filepath.Join(second, "projects", "demo")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range []string{"two", "two-quiet"} {
		if err := os.WriteFile(filepath.Join(second, "projects", "demo", id+".jsonl"), []byte("{}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now()
	gr := NewGraphReaders(home, "", second)
	gr.Rows = func() ([]sysmon.ProcRow, time.Time) {
		return []sysmon.ProcRow{{PID: 1, Name: "x.exe"}}, now
	}
	m, _ := gr.machine()
	sess := func(id string) graph.Session {
		return graph.Session{Vendor: "anthropic", Agent: "claude-code", ID: id, LastActivity: now}
	}
	r := agentcount.Decide(agentcount.Input{Now: now, Window: time.Minute, Sessions: []graph.Session{sess("two"), sess("main")}, Machine: m})
	if a := r.Of("anthropic", "two"); !a.Open || !a.Estimated {
		t.Errorf("session of the login without a sessions folder = %+v, want open and estimated", a)
	}
	if a := r.Of("anthropic", "main"); a.Open {
		t.Errorf("session of the login with a sessions folder and no process = %+v, want ended", a)
	}
	if r.Closed("session:anthropic:two-quiet") {
		t.Error("a quiet session of that login counts as closed")
	}
	if !r.Closed("session:anthropic:main-quiet") {
		t.Error("a quiet session of the other login is not closed")
	}
}

// A login that does not answer, like a share that is offline, costs one short
// wait and is not looked at again while that look still runs.
func TestLoginThatDoesNotAnswer(t *testing.T) {
	home, second := t.TempDir(), filepath.Join(t.TempDir(), "offline")
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	release := make(chan struct{})
	old := statLogin
	statLogin = func(p string) (fs.FileInfo, error) {
		if strings.HasPrefix(p, second) {
			<-release
		}
		return os.Stat(p)
	}
	t.Cleanup(func() { close(release); statLogin = old })
	gr := NewGraphReaders(home, "", second)
	gr.Rows = func() ([]sysmon.ProcRow, time.Time) { return nil, time.Now() }
	read := func(limit time.Duration) agentcount.Machine {
		t.Helper()
		done := make(chan agentcount.Machine, 1)
		go func() { m, _ := gr.machine(); done <- m }()
		select {
		case m := <-done:
			return m
		case <-time.After(limit):
			t.Fatalf("the read took more than %v", limit)
			return agentcount.Machine{}
		}
	}
	for _, limit := range []time.Duration{3 * time.Second, 200 * time.Millisecond} {
		m := read(limit)
		if m.PidErr == nil || !strings.Contains(m.PidErr.Error(), second) {
			t.Errorf("error does not name the login that did not answer: %v", m.PidErr)
		}
	}
	if !gr.skipLogin(second) || gr.skipLogin(home) {
		t.Errorf("skip: offline %v, home %v", gr.skipLogin(second), gr.skipLogin(home))
	}
}
