//go:build windows || darwin

package main

import (
	"strings"
	"testing"

	"burnmon/internal/centre"
)

// The Git page follows the one setting git_read of znd.json (run B26, step 4): off reads nothing and
// says how to turn it on, local reads git without gh, github reads both.
func TestGitViewFollowsGitReadSetting(t *testing.T) {
	cases := []struct {
		name, znd, centreJSON string
		wantOff, wantPRs      bool
	}{
		{"off", `{"git_read":"off"}`, `{"git_prs":true}`, true, false},
		{"local beats git_prs", `{"git_read":"local"}`, `{"git_prs":true}`, false, false},
		{"github", `{"git_read":"github"}`, ``, false, true},
		{"no key, git_prs true", ``, `{"git_prs":true}`, false, true},
		{"no key, no git_prs", ``, ``, false, false},
	}
	for _, c := range cases {
		e, _, _ := rootEnv(t, false)
		data := t.TempDir()
		e.dataDir = data
		if c.znd != "" {
			writeTo(t, data, "znd.json", c.znd)
		}
		if c.centreJSON != "" {
			writeTo(t, data, "controlcentre.json", c.centreJSON)
		}
		e.git = centre.NewGitScanner(centre.GitDeps{StatusWhy: centre.GitMissingLine})
		v := gitView(e, GitRequest{Rows: 10})
		e.git.Wait()
		if got := strings.Contains(v.Line, "Git reading is off"); got != c.wantOff {
			t.Errorf("%s: line %q, off message %v, want %v", c.name, v.Line, got, c.wantOff)
		}
		if !c.wantOff && v.PRsOn != c.wantPRs {
			t.Errorf("%s: PRsOn %v, want %v", c.name, v.PRsOn, c.wantPRs)
		}
		if c.wantOff && (v.Loading || len(v.Repos) != 0) {
			t.Errorf("%s: off still reads: %+v", c.name, v)
		}
	}
}
