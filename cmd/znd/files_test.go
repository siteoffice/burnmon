package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"burnmon/internal/files"
	"burnmon/internal/rules"
)

// Run B10, turn B10.2: znd files outputs, list and peek are read commands, like skills and machine.

var filesNow = time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)

func filesDeps(calls []files.Call, walls ...rules.Wall) deps {
	return deps{files: func() files.Env {
		return files.Env{Now: func() time.Time { return filesNow }, Walls: walls,
			Calls: func(time.Time) ([]files.Call, error) { return calls, nil }}
	}}
}

func runFilesCmd(d deps, args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := run(append([]string{"files"}, args...), &out, &errb, d)
	return code, out.String(), errb.String()
}

func TestFilesOutputsJSON(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.md")
	writeFile(t, p, "hello")
	d := filesDeps([]files.Call{{Path: p, Tool: "Write", Agent: "claude-code", SessionID: "s1", At: filesNow.Add(-time.Minute), Calls: 2}})
	code, out, errs := runFilesCmd(d, "outputs", "--json", "--since", "6", "--limit", "10")
	if code != 0 || errs != "" {
		t.Fatalf("exit %d stderr %q", code, errs)
	}
	var rep files.OutputsReport
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	if rep.SinceHours != 6 || rep.Limit != 10 || len(rep.Outputs) != 1 || rep.Outputs[0].Kind != "written" || rep.Outputs[0].Calls != 2 || rep.Store != "read" {
		t.Errorf("report %+v", rep)
	}
	for _, key := range []string{`"path"`, `"name"`, `"dir"`, `"kind"`, `"at"`, `"agent"`, `"session_id"`, `"calls"`, `"exists"`, `"size"`, `"secret"`, `"private"`, `"truncated"`, `"total"`, `"store"`} {
		if !strings.Contains(out, key) {
			t.Errorf("the output lacks %s", key)
		}
	}
}

func TestFilesOutputsDefaults(t *testing.T) {
	d := filesDeps(nil)
	_, out, _ := runFilesCmd(d, "outputs", "--json")
	var rep files.OutputsReport
	json.Unmarshal([]byte(out), &rep)
	if rep.SinceHours != 24 || rep.Limit != 200 {
		t.Errorf("defaults %d hours and %d rows, want 24 and 200", rep.SinceHours, rep.Limit)
	}
}

func TestFilesListJSON(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sub", "a.txt"), "x")
	writeFile(t, filepath.Join(root, ".env"), "k")
	code, out, errs := runFilesCmd(filesDeps(nil), "list", "--json", "--root", root)
	if code != 0 || errs != "" {
		t.Fatalf("exit %d stderr %q", code, errs)
	}
	var rep files.ListReport
	if err := json.Unmarshal([]byte(out), &rep); err != nil || len(rep.Entries) != 2 || rep.Entries[0].Name != "sub" || !rep.Entries[1].Secret {
		t.Errorf("list %+v %v", rep, err)
	}
	code, out, _ = runFilesCmd(filesDeps(nil), "list", "--json", "--root", root, "--dir", filepath.Join(root, "sub"))
	if err := json.Unmarshal([]byte(out), &rep); code != 0 || err != nil || len(rep.Entries) != 1 || rep.Entries[0].Name != "a.txt" {
		t.Errorf("a sub folder: %d %+v %v", code, rep, err)
	}
}

func TestFilesPeekJSON(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "n.md")
	writeFile(t, p, "one\ntwo\nthree\n")
	code, out, errs := runFilesCmd(filesDeps(nil), "peek", "--json", "--root", root, "--path", p, "--lines", "2")
	if code != 0 || errs != "" {
		t.Fatalf("exit %d stderr %q", code, errs)
	}
	var rep files.PeekReport
	if err := json.Unmarshal([]byte(out), &rep); err != nil || len(rep.Lines) != 2 || rep.Lines[1] != "two" || rep.LinesTotal == nil || *rep.LinesTotal != 3 {
		t.Errorf("peek %+v %v", rep, err)
	}
}

// A path that leaves the root exits 2 with the words of the spec and writes nothing to stdout.
func TestFilesRefusalsExitTwoAndWriteNothing(t *testing.T) {
	root, other := t.TempDir(), t.TempDir()
	writeFile(t, filepath.Join(other, "x.txt"), "x")
	cases := map[string][]string{
		"list outside": {"list", "--json", "--root", root, "--dir", other},
		"peek outside": {"peek", "--json", "--root", root, "--path", filepath.Join(other, "x.txt")},
		"list dotdot":  {"list", "--json", "--root", root, "--dir", filepath.Join(root, "..")},
		"relative":     {"list", "--json", "--root", "proj"},
		"drive":        {"list", "--json", "--root", filepath.VolumeName(root) + string(filepath.Separator)},
	}
	for name, args := range cases {
		code, out, errs := runFilesCmd(filesDeps(nil), args...)
		if code != exitUsage || out != "" || !strings.Contains(errs, "path is outside the project folder") {
			t.Errorf("%s: exit %d stdout %q stderr %q", name, code, out, errs)
		}
		if strings.Contains(errs, other) {
			t.Errorf("%s: the error names a path the caller did not give: %q", name, errs)
		}
	}
}

func TestFilesIsAReadCommand(t *testing.T) {
	root := t.TempDir()
	for _, sub := range [][]string{{"outputs", "--json"}, {"list", "--json", "--root", root}, {"peek", "--json", "--root", root, "--path", root}} {
		for _, flag := range []string{"--dry-run", "--yes"} {
			code, _, errs := runFilesCmd(filesDeps(nil), append(sub, flag)...)
			if code != exitUsage || !strings.Contains(errs, "read command") {
				t.Errorf("%v %s: exit %d stderr %q", sub, flag, code, errs)
			}
		}
	}
}

func TestFilesUsageErrors(t *testing.T) {
	root := t.TempDir()
	cases := map[string][]string{
		"no subcommand":      {},
		"unknown subcommand": {"search"},
		"unknown flag":       {"outputs", "--json", "--bogus"},
		"since not a number": {"outputs", "--json", "--since", "soon"},
		"list no root":       {"list", "--json"},
		"peek no path":       {"peek", "--json", "--root", root},
		"peek no root":       {"peek", "--json", "--path", filepath.Join(root, "a")},
		"flag without value": {"outputs", "--json", "--limit"},
	}
	for name, args := range cases {
		if code, _, errs := runFilesCmd(filesDeps(nil), args...); code != exitUsage || errs == "" {
			t.Errorf("%s: exit %d stderr %q, want exit 2 and a line", name, code, errs)
		}
	}
}

func TestFilesWithoutAnEnvironmentExitsOne(t *testing.T) {
	if code, _, errs := runFilesCmd(deps{}, "outputs", "--json"); code != exitFailed || !strings.Contains(errs, "nothing to read") {
		t.Errorf("exit %d stderr %q", code, errs)
	}
}

func TestFilesClosesTheStoreItOpened(t *testing.T) {
	closed := 0
	d := deps{files: func() files.Env {
		return files.Env{Now: func() time.Time { return filesNow }, Close: func() { closed++ },
			Calls: func(time.Time) ([]files.Call, error) { return nil, nil }}
	}}
	runFilesCmd(d, "outputs", "--json")
	if closed != 1 {
		t.Errorf("Close ran %d times", closed)
	}
}

// The wall term never reaches the output of any of the three commands.
func TestFilesWallTermNeverPrinted(t *testing.T) {
	root := t.TempDir()
	secretDir := filepath.Join(root, "Zebracorp-notes")
	p := filepath.Join(secretDir, "plan.md")
	writeFile(t, p, "inside")
	wall := rules.Wall{Name: "one", Terms: []string{"zebracorp"}}
	d := filesDeps([]files.Call{{Path: p, Tool: "Write", Agent: "a", At: filesNow, Calls: 1}}, wall)
	for _, args := range [][]string{{"outputs", "--json"}, {"list", "--json", "--root", root}, {"peek", "--json", "--root", root, "--path", p}} {
		_, out, errs := runFilesCmd(d, args...)
		if strings.Contains(strings.ToLower(out+errs), "zebracorp") || strings.Contains(out, "plan.md") || strings.Contains(out, "inside") {
			t.Errorf("%v prints a private name or text: %s%s", args[0], out, errs)
		}
	}
}

func TestUsageNamesFiles(t *testing.T) {
	for _, need := range []string{"znd files outputs --json", "znd files list --json", "znd files peek --json"} {
		if !strings.Contains(usage, need) {
			t.Errorf("usage lacks %q", need)
		}
	}
}

// Blind check F5 of run B10: a store that cannot be opened must not put the store path (the user folder is in
// it) into the line the panel shows. The words name what is wrong and what to do, and no path.
func TestFilesEnvUnopenableStorePrintsNoPath(t *testing.T) {
	dir := storeHome(t)
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "burnmon.db"), []byte("this is not a database, only text that is long enough to be read as a bad header"), 0o644)
	e := realFilesEnv(t.TempDir(), t.TempDir())
	if e.Calls != nil {
		t.Error("a store that cannot be opened must give no reader")
	}
	if !strings.HasPrefix(e.StoreReason, "no outputs list: BurnMon's store cannot be opened") {
		t.Errorf("reason %q", e.StoreReason)
	}
	for _, leak := range []string{dir, filepath.Dir(dir), "burnmon.db", `\`, ":/"} {
		if strings.Contains(e.StoreReason, leak) {
			t.Errorf("the reason %q holds the path part %q", e.StoreReason, leak)
		}
	}
}

// The real environment: a missing store is named in the report, never created.
func TestFilesEnvMissingStoreSaysOpenBurnMonDev(t *testing.T) {
	storeHome(t)
	e := realFilesEnv(t.TempDir(), t.TempDir())
	if e.Calls != nil || e.Close != nil {
		t.Error("a missing store must give no reader")
	}
	if e.StoreReason != "no outputs list: run BurnMon Dev once so it has read your sessions" {
		t.Errorf("reason %q", e.StoreReason)
	}
}
