package snapshotwriter

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"burnmon/internal/agentcount"
	"burnmon/internal/sysmon"
)

// A process file of the second login gives an open session, also when a file in
// the first login cannot be read. The error names the bad folder.
func TestSecondLoginOpenSession(t *testing.T) {
	home, second := t.TempDir(), filepath.Join(t.TempDir(), "login-two")
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	put := func(dir, name, body string) {
		t.Helper()
		p := filepath.Join(dir, "sessions")
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(p, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	good := `{"pid":101,"sessionId":"two","procStart":"1010","cwd":"C:\\work\\two","status":"idle"}`
	put(second, "101.json", good)
	now := time.Now()
	read := func() agentcount.Machine {
		gr := NewGraphReaders(home, "", second)
		gr.Rows = func() ([]sysmon.ProcRow, time.Time) {
			return []sysmon.ProcRow{{PID: 101, PPID: 1, CreateTime: 1010, Name: "claude.exe", Harness: sysmon.HarnessClaude}}, now
		}
		m, _ := gr.machine()
		return m
	}
	open := func(m agentcount.Machine) bool {
		return agentcount.Decide(agentcount.Input{Now: now, Window: time.Minute, Machine: m}).Of("anthropic", "two").Open
	}

	// No sessions folder in the first login is no error.
	if m := read(); m.PidErr != nil || m.NoPidDir || !open(m) {
		t.Errorf("second login alone: %+v", m)
	}
	put(home+string(os.PathSeparator)+".claude", "102.json", `{"pid":102}`)
	m := read()
	if m.PidErr == nil || !strings.Contains(m.PidErr.Error(), filepath.Join(home, ".claude")) {
		t.Errorf("error does not name the bad folder: %v", m.PidErr)
	}
	if !open(m) {
		t.Errorf("a bad first login dropped the session of the second: %+v", m)
	}
}
