package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Claude Code reads its user settings from CLAUDE_CONFIG_DIR when that is set. The dry run, install and uninstall must
// name and change that file, and leave the file of the other login alone.
func TestMeterFollowsClaudeConfigDir(t *testing.T) {
	for _, set := range []bool{true, false} {
		home, cfg := t.TempDir(), t.TempDir()
		t.Setenv("HOME", home)
		t.Setenv("USERPROFILE", home)
		t.Setenv("CLAUDE_CONFIG_DIR", "")
		def := filepath.Join(home, ".claude", "settings.json")
		want, other := def, filepath.Join(cfg, "settings.json")
		if set {
			t.Setenv("CLAUDE_CONFIG_DIR", cfg)
			want, other = other, def
		}
		const before = `{"theme":"dark"}`
		os.MkdirAll(filepath.Dir(def), 0o755)
		r := newMeterRig(t)
		r.write(want, before)
		r.write(other, before)
		r.d.meter = func() meterEnv { return realMeterEnv(r.exe, r.data) }

		code, out, errs := r.run("meter", "install", "--dry-run")
		if code != exitOK || !strings.Contains(out, "# file: "+want) || slurp(t, want) != before {
			t.Fatalf("set %v: dry run exit %d\n%s%s", set, code, out, errs)
		}
		if code, _, errs = r.run("meter", "install", "--yes"); code != exitOK || !strings.Contains(slurp(t, want), "znd meter write") {
			t.Fatalf("set %v: install exit %d %s", set, code, errs)
		}
		if code, _, errs = r.run("meter", "uninstall", "--yes"); code != exitOK || strings.Contains(slurp(t, want), "znd meter write") {
			t.Fatalf("set %v: uninstall exit %d %s", set, code, errs)
		}
		if slurp(t, other) != before {
			t.Errorf("set %v: the file of the other login changed: %s", set, slurp(t, other))
		}
	}
}

// znd.json keeps one meter_chain for all logins. A second install that replaces another command must say so.
func TestMeterInstallNamesTheChainItReplaces(t *testing.T) {
	r := newMeterRig(t)
	r.write(r.claude, `{"statusLine":{"type":"command","command":"second-bar"}}`)
	r.write(filepath.Join(r.data, "znd.json"), `{"meter_chain":"first-bar"}`)
	code, out, errs := r.run("meter", "install", "--dry-run")
	if code != exitOK || !strings.Contains(out, "warning") || !strings.Contains(out, "first-bar") {
		t.Errorf("exit %d\n%s%s", code, out, errs)
	}
}
