package act

import (
	"testing"
	"time"

	"burnmon/internal/controls"
)

// The starts that were measured: parents nearest first, the mark of Claude
// Code, and who asked.
func TestCallerRule(t *testing.T) {
	cases := []struct {
		parents []string
		mark    bool
		want    string
	}{
		{[]string{"bash.exe", "bash.exe", "bash.exe", "claude.exe", "pwsh.exe", "WindowsTerminal.exe"}, true, "agent claude"},
		{[]string{"pwsh.exe", "cmd.exe", "claude.exe", "pwsh.exe", "windowsterminal.exe"}, true, "agent claude"},
		{[]string{"env.exe"}, false, "not known"},
		{[]string{"pwsh.exe", "codex.exe"}, false, "agent codex"},
		{[]string{"cmd.exe", "codex-windows-sandbox-service.exe"}, false, "agent codex"},
		{[]string{"pwsh.exe", "copilot.exe"}, false, "agent copilot"},
		{[]string{"herdr.exe"}, false, "herdr"},
		{[]string{"herdr.exe"}, true, "herdr"},
		{[]string{"burnmon-dev.exe"}, false, "window"},
		{[]string{"controlcentre.exe"}, true, "window"},
		{[]string{"pwsh.exe"}, false, "not known"},
		{[]string{"pwsh.exe"}, true, "agent claude"},
		{[]string{"pwsh.exe", "windowsterminal.exe", "explorer.exe"}, false, "terminal"},
		{[]string{"bash.exe", "herdr-core.exe"}, false, "terminal"},
		{[]string{"bash.exe", "windowsterminal.exe"}, true, "agent claude"},
		{nil, false, "not known"},
	}
	for _, c := range cases {
		if got := CallerFrom(c.parents, c.mark); got != c.want {
			t.Errorf("%v mark %v: %q, want %q", c.parents, c.mark, got, c.want)
		}
	}
}

// The walk over an injected process table: a reused parent id and a loop end it.
func TestCallerWalk(t *testing.T) {
	procs := map[uint32]controls.Proc{
		10: {Parent: 9, Exe: "znd.exe"}, 9: {Parent: 8, Exe: "pwsh.exe"}, 8: {Parent: 7, Exe: "claude.exe"},
		20: {Parent: 19, Exe: "znd.exe"}, 19: {Parent: 8, Exe: "pwsh.exe"},
		30: {Parent: 31, Exe: "znd.exe"}, 31: {Parent: 30, Exe: "pwsh.exe"},
	}
	at := map[uint32]int{10: 100, 9: 90, 8: 80, 20: 100, 19: 50, 30: 100, 31: 90}
	created := func(pid uint32) (time.Time, bool) {
		s, ok := at[pid]
		return time.Unix(int64(s), 0), ok
	}
	for pid, want := range map[uint32]string{
		10: "agent claude", // the plain chain
		20: "not known",    // process 8 started after 19, so its id was used again
		30: "not known",    // a loop
	} {
		if got := CallerFrom(controls.Ancestry(pid, procs, created), false); got != want {
			t.Errorf("from %d: %q, want %q", pid, got, want)
		}
	}
}
