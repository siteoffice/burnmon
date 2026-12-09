package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"burnmon/internal/skills"
)

// Run B7, turn B7.2: znd skills --json is a read command, like rules, waits and live.

func skillsDeps(t *testing.T) (deps, string, string) {
	t.Helper()
	data, claude := t.TempDir(), t.TempDir()
	d := deps{skills: func() skills.Env {
		return skills.Env{DataDir: data, ClaudeDir: claude, WindowDays: 30,
			Calls: func(time.Time) ([]skills.CallTotal, error) { return nil, nil },
			Now:   func() time.Time { return time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC) }}
	}}
	return d, data, claude
}

func runSkillsCmd(d deps, args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := run(append([]string{"skills"}, args...), &out, &errb, d)
	return code, out.String(), errb.String()
}

func TestSkillsJSONPrintsTheReport(t *testing.T) {
	d, _, claude := skillsDeps(t)
	p := filepath.Join(claude, "skills", "graphify", "SKILL.md")
	os.MkdirAll(filepath.Dir(p), 0o755)
	os.WriteFile(p, []byte("---\nname: graphify\ndescription: A graph.\n---\n"), 0o644)
	code, out, errs := runSkillsCmd(d, "--json")
	if code != 0 || errs != "" {
		t.Fatalf("exit %d, stderr %q", code, errs)
	}
	var rep skills.Report
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	if rep.Count != 1 || len(rep.Skills) != 1 || rep.Skills[0].ID != "graphify" || rep.WindowDays != 30 || rep.Store != "read" {
		t.Errorf("report %+v", rep)
	}
	for _, key := range []string{`"window_days"`, `"total_tokens"`, `"by_verdict"`, `"store"`, `"skills"`, `"est_tokens"`, `"calls_window"`, `"sessions_window"`, `"calls_total"`, `"verdict"`, `"private"`, `"desc_bytes"`, `"source"`, `"path"`} {
		if !strings.Contains(out, key) {
			t.Errorf("the output lacks %s", key)
		}
	}
}

func TestSkillsIsAReadCommand(t *testing.T) {
	d, _, _ := skillsDeps(t)
	for _, a := range []string{"--dry-run", "--yes"} {
		if code, _, errs := runSkillsCmd(d, "--json", a); code != exitUsage || !strings.Contains(errs, "read command") {
			t.Errorf("%s: exit %d, stderr %q", a, code, errs)
		}
	}
	if code, _, _ := runSkillsCmd(d, "--bogus"); code != exitUsage {
		t.Errorf("a bad flag must exit 2, got %d", code)
	}
}

func TestSkillsWithoutFoldersExitsOne(t *testing.T) {
	if code, _, errs := runSkillsCmd(deps{}, "--json"); code != exitFailed || !strings.Contains(errs, "no folders") {
		t.Errorf("exit %d, stderr %q", code, errs)
	}
}

func TestSkillsClosesTheStoreItOpened(t *testing.T) {
	d, _, _ := skillsDeps(t)
	closed := 0
	inner := d.skills
	d.skills = func() skills.Env {
		e := inner()
		e.Close = func() { closed++ }
		return e
	}
	runSkillsCmd(d, "--json")
	if closed != 1 {
		t.Errorf("Close ran %d times", closed)
	}
}

func TestSkillsWallTermNeverPrinted(t *testing.T) {
	d, data, claude := skillsDeps(t)
	os.WriteFile(filepath.Join(data, "rules.json"), []byte(`{"rules":[{"id":"w","sentence":"A wall.","kind":"wall","wall":"one","terms":["Zebracorp"]}]}`), 0o644)
	p := filepath.Join(claude, "skills", "zebracorp-x", "SKILL.md")
	os.MkdirAll(filepath.Dir(p), 0o755)
	os.WriteFile(p, []byte("---\nname: zebracorp-x\ndescription: Private.\n---\n"), 0o644)
	_, out, _ := runSkillsCmd(d, "--json")
	if strings.Contains(strings.ToLower(out), "zebracorp") || !strings.Contains(out, `"private": true`) {
		t.Errorf("out %s", out)
	}
}

func TestUsageNamesSkills(t *testing.T) {
	if !strings.Contains(usage, "znd skills --json") {
		t.Error("usage lacks znd skills --json")
	}
}
