package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"burnmon/internal/rules"
)

// Run B6, turn B6.2: znd rules --json is a read command, like waits, live and skin.

func rulesDeps(t *testing.T) (deps, string, string) {
	t.Helper()
	data, claude := t.TempDir(), t.TempDir()
	d := deps{rules: func() rules.Env {
		return rules.Env{DataDir: data, ClaudeDir: claude, Now: func() time.Time { return time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC) }}
	}}
	return d, data, claude
}

func runRulesCmd(d deps, args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := run(append([]string{"rules"}, args...), &out, &errb, d)
	return code, out.String(), errb.String()
}

func TestRulesJSONPrintsTheReport(t *testing.T) {
	d, _, _ := rulesDeps(t)
	code, out, errs := runRulesCmd(d, "--json")
	if code != 0 || errs != "" {
		t.Fatalf("exit %d, stderr %q", code, errs)
	}
	var rep rules.Report
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	if rep.Counts.Rules != 2 || rep.Counts.HookMissing != 2 {
		t.Errorf("counts %+v (nothing is installed in the fake home)", rep.Counts)
	}
}

func TestRulesIsAReadCommand(t *testing.T) {
	d, _, _ := rulesDeps(t)
	for _, a := range []string{"--dry-run", "--yes"} {
		if code, _, errs := runRulesCmd(d, "--json", a); code != exitUsage || !strings.Contains(errs, "read command") {
			t.Errorf("%s: exit %d, stderr %q", a, code, errs)
		}
	}
	if code, _, _ := runRulesCmd(d, "--bogus"); code != exitUsage {
		t.Errorf("a bad flag must exit 2, got %d", code)
	}
}

func TestRulesBadFileStillExitsZeroAndNamesTheFile(t *testing.T) {
	d, data, _ := rulesDeps(t)
	os.WriteFile(filepath.Join(data, "rules.json"), []byte("{no"), 0o644)
	code, out, _ := runRulesCmd(d, "--json")
	if code != 0 || !strings.Contains(out, "rules.json is not valid JSON") || !strings.Contains(out, "rules_file_error") {
		t.Errorf("exit %d, out %s", code, out)
	}
}

func TestRulesWithoutFoldersExitsOne(t *testing.T) {
	if code, _, errs := runRulesCmd(deps{}, "--json"); code != exitFailed || !strings.Contains(errs, "no folders") {
		t.Errorf("exit %d, stderr %q", code, errs)
	}
}

func TestRulesWallTermNeverPrinted(t *testing.T) {
	d, data, _ := rulesDeps(t)
	os.WriteFile(filepath.Join(data, "rules.json"), []byte(`{"rules":[{"id":"w","sentence":"A wall.","kind":"wall","wall":"one","terms":["Zebracorp"]}]}`), 0o644)
	_, out, _ := runRulesCmd(d, "--json")
	if strings.Contains(out, "Zebracorp") || !strings.Contains(out, `"term_count": 1`) {
		t.Errorf("out %s", out)
	}
}

func TestUsageNamesRules(t *testing.T) {
	if !strings.Contains(usage, "znd rules --json") {
		t.Error("usage lacks znd rules --json")
	}
}
