package main

// Run B12, turn B12.2: the tests of the read command `znd plan show` (spec 2026-12-06-herdr-panel-plan.md,
// scope steps 1 to 3). Every fixture is a temp folder with made-up titles. No test writes a plan file into a
// real repository or touches the real znd.json.

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"burnmon/internal/centre"
)

// planNow is the clock of the tests: Wednesday 18 November 2026, noon, local time (week W47).
func planNow() time.Time { return time.Date(2026, 11, 18, 12, 0, 0, 0, time.Local) }

// planFixturePath is the plan file the Control Centre tests use.
const planFixturePath = "../../internal/centre/testdata/tree/siteoffice.plan.json"

func planDeps(now func() time.Time, exe, data string) deps {
	return deps{now: now, settings: func() settingsEnv { return settingsEnv{ExeDir: exe, DataDir: data} }}
}

func planRun(t *testing.T, d deps, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := run(append([]string{"plan", "show"}, args...), &out, &errb, d)
	return code, out.String(), errb.String()
}

// planFolder makes a project folder named name under a fresh temp folder, with the plan text when it is not "".
func planFolder(t *testing.T, name, plan string) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), name)
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if plan != "" {
		if err := os.WriteFile(filepath.Join(root, "siteoffice.plan.json"), []byte(plan), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func planFixture(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(planFixturePath)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// planShow runs the command and decodes the answer; a non-zero exit fails the test.
func planShow(t *testing.T, d deps, args ...string) planDoc {
	t.Helper()
	code, out, errs := planRun(t, d, args...)
	if code != exitOK {
		t.Fatalf("exit %d, stderr %q", code, errs)
	}
	var doc planDoc
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	return doc
}

func planClock() deps { return planDeps(planNow, "", "") }

// One rule per fact (rule 16): the grid and the next fixed date are the ones the Control Centre code builds.
func TestPlanShowAgreesWithTheCentreGrid(t *testing.T) {
	root := planFolder(t, "kettle", planFixture(t))
	doc := planShow(t, planClock(), "--json", "--root", root, "--weeks", "2")
	if len(doc.Roots) != 1 {
		t.Fatalf("%d roots", len(doc.Roots))
	}
	plan, prob := centre.LoadPlan(root)
	if prob != nil || plan == nil {
		t.Fatalf("fixture refused: %+v", prob)
	}
	now := planNow()
	wantGrid, _ := json.Marshal(centre.PlanningGrid(centre.MondayOf(now), 2, now, plan))
	gotGrid, _ := json.Marshal(doc.Roots[0].Planning)
	if string(wantGrid) != string(gotGrid) {
		t.Errorf("planning differs from the centre grid:\n%s\n---\n%s", wantGrid, gotGrid)
	}
	wantNext, _ := json.Marshal(centre.NextFixed(plan, now))
	gotNext, _ := json.Marshal(doc.Roots[0].NextFixed)
	if string(wantNext) != string(gotNext) || string(gotNext) == "null" {
		t.Errorf("next_fixed = %s, want %s", gotNext, wantNext)
	}
	r := doc.Roots[0]
	if !r.HasPlan || r.PlanFile != "siteoffice.plan.json" || r.Problem != "" || r.Name != "kettle" {
		t.Errorf("root = %+v", r)
	}
	if doc.Now != planNow().Format(time.RFC3339) || doc.Weeks != 2 || doc.WeeksNote != "" {
		t.Errorf("top level = %s %d %q", doc.Now, doc.Weeks, doc.WeeksNote)
	}
}

func TestPlanShowGivesTwoOrFourRowsOfSevenDays(t *testing.T) {
	root := planFolder(t, "kettle", planFixture(t))
	for _, w := range []string{"2", "4"} {
		doc := planShow(t, planClock(), "--json", "--root", root, "--weeks", w)
		want := 2
		if w == "4" {
			want = 4
		}
		rows := doc.Roots[0].Planning.Rows
		if doc.Weeks != want || len(rows) != want {
			t.Fatalf("--weeks %s: weeks %d, %d rows", w, doc.Weeks, len(rows))
		}
		for _, row := range rows {
			if len(row.Days) != 7 || row.Days[0].Weekday != "Mon" {
				t.Errorf("row %s holds %d days, first %q", row.Label, len(row.Days), row.Days[0].Weekday)
			}
		}
	}
}

func TestPlanShowRefusesAWeeksValueOtherThanTwoOrFour(t *testing.T) {
	root := planFolder(t, "kettle", planFixture(t))
	for _, w := range []string{"3", "0", "x", ""} {
		code, out, errs := planRun(t, planClock(), "--json", "--root", root, "--weeks", w)
		if code != exitUsage || out != "" || !strings.Contains(errs, "weeks must be 2 or 4") {
			t.Errorf("--weeks %q: exit %d, stdout %q, stderr %q", w, code, out, errs)
		}
	}
	code, _, errs := planRun(t, planClock(), "--json", "--root", root, "--weeks")
	if code != exitUsage || !strings.Contains(errs, "--weeks needs a value") {
		t.Errorf("--weeks with no value: exit %d, stderr %q", code, errs)
	}
}

func TestPlanShowTakesTheHorizonFromZndJSON(t *testing.T) {
	root := planFolder(t, "kettle", planFixture(t))
	put := func(text string) deps {
		data := t.TempDir()
		if text != "" {
			if err := os.WriteFile(filepath.Join(data, "znd.json"), []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return planDeps(planNow, t.TempDir(), data)
	}
	args := []string{"--json", "--root", root}
	if d := planShow(t, put(`{"plan_weeks":"4"}`), args...); d.Weeks != 4 || len(d.Roots[0].Planning.Rows) != 4 || d.WeeksNote != "" {
		t.Errorf("plan_weeks 4: %d weeks, note %q", d.Weeks, d.WeeksNote)
	}
	if d := planShow(t, put(`{"plan_weeks":"4"}`), append(args, "--weeks", "2")...); d.Weeks != 2 {
		t.Errorf("the flag must win over znd.json, got %d weeks", d.Weeks)
	}
	if d := planShow(t, put(""), args...); d.Weeks != 2 || d.WeeksNote != "" {
		t.Errorf("no settings file: %d weeks, note %q", d.Weeks, d.WeeksNote)
	}
	if d := planShow(t, put(`{"plan_weeks":"3"}`), args...); d.Weeks != 2 || !strings.Contains(d.WeeksNote, `"3"`) {
		t.Errorf("bad value 3: %d weeks, note %q", d.Weeks, d.WeeksNote)
	}
	if d := planShow(t, put(`{"plan_weeks":4}`), args...); d.Weeks != 2 || !strings.Contains(d.WeeksNote, "4") {
		t.Errorf("a number is not a value: %d weeks, note %q", d.Weeks, d.WeeksNote)
	}
	if d := planShow(t, put(`{not json`), args...); d.Weeks != 2 || d.WeeksNote == "" {
		t.Errorf("unreadable znd.json: %d weeks, note %q", d.Weeks, d.WeeksNote)
	}
}

func TestPlanShowRootWithNoPlanFileHasNoProblem(t *testing.T) {
	root := planFolder(t, "teapot", "")
	r := planShow(t, planClock(), "--json", "--root", root).Roots[0]
	if r.HasPlan || r.Problem != "" || r.NextFixed != nil || r.Counts != (planCounts{}) {
		t.Errorf("root = %+v", r)
	}
	if len(r.Planning.Rows) != 2 {
		t.Errorf("the grid still shows, got %d rows", len(r.Planning.Rows))
	}
}

func TestPlanShowRefusedFileGivesTheProblemLineOfLoadPlan(t *testing.T) {
	root := planFolder(t, "kettle", `{"schemaVersion":1,"dates":[{"date":"2026-13-40","title":"x"}]}`)
	r := planShow(t, planClock(), "--json", "--root", root).Roots[0]
	_, want := centre.LoadPlan(root)
	if want == nil || r.Problem != want.Message || !r.HasPlan {
		t.Errorf("problem %q has_plan %v, want %v", r.Problem, r.HasPlan, want)
	}
	for _, row := range r.Planning.Rows {
		for _, day := range row.Days {
			if len(day.Dates) != 0 {
				t.Errorf("a refused file must leave the grid empty, %s holds %d", day.Date, len(day.Dates))
			}
		}
	}
	if r.NextFixed != nil || r.Counts != (planCounts{}) {
		t.Errorf("next %v counts %+v", r.NextFixed, r.Counts)
	}
}

// B12.4, finding F4: a plan file that is seen but cannot be read (here the name is a folder, so the read fails
// with an error that carries the full path) gives a problem line with no folder path in it, and the file name stays.
func TestPlanShowUnreadablePlanFileGivesAProblemWithNoFolderPath(t *testing.T) {
	root := planFolder(t, "kettle", "")
	if err := os.Mkdir(filepath.Join(root, "siteoffice.plan.json"), 0o755); err != nil {
		t.Fatal(err)
	}
	r := planShow(t, planClock(), "--json", "--root", root).Roots[0]
	if !r.HasPlan || r.Problem == "" {
		t.Fatalf("an unreadable plan file must be a problem of its root, got %+v", r)
	}
	if strings.Contains(r.Problem, filepath.Dir(root)) || strings.Contains(r.Problem, root) {
		t.Errorf("the problem holds a folder path: %q", r.Problem)
	}
	if !strings.Contains(r.Problem, "siteoffice.plan.json") {
		t.Errorf("the problem must name the file: %q", r.Problem)
	}
}

func TestPlanShowFileOverOneMiBIsAProblemOfThatRoot(t *testing.T) {
	big := `{"schemaVersion":1,"dates":[],"pad":"` + strings.Repeat("a", planMaxFile) + `"}`
	root := planFolder(t, "kettle", big)
	other := planFolder(t, "teapot", planFixture(t))
	doc := planShow(t, planClock(), "--json", "--root", root, "--root", other)
	if doc.Roots[0].Problem != "plan file over 1 MiB" || !doc.Roots[0].HasPlan {
		t.Errorf("big root = %+v", doc.Roots[0])
	}
	if doc.Roots[1].Problem != "" || !doc.Roots[1].HasPlan {
		t.Errorf("the next root must read on, got %+v", doc.Roots[1])
	}
}

func TestPlanShowPlanFileThatIsALinkIsRefused(t *testing.T) {
	real := planFolder(t, "real", planFixture(t))
	root := planFolder(t, "kettle", "")
	if err := os.Symlink(filepath.Join(real, "siteoffice.plan.json"), filepath.Join(root, "siteoffice.plan.json")); err != nil {
		t.Skip("symlinks are not allowed here: " + err.Error())
	}
	r := planShow(t, planClock(), "--json", "--root", root).Roots[0]
	if r.Problem != "plan file is a link" || !r.HasPlan || r.NextFixed != nil {
		t.Errorf("root = %+v", r)
	}
}

// Symlinks need a privilege on Windows and a junction shows as irregular, so the rule is also proved on file infos.
func TestPlanIsLinkSeesASymlinkAndAnIrregularFile(t *testing.T) {
	fi, err := os.Stat(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if planIsLink(fi) || !planIsLink(fakeLink{fi}) || !planIsLink(fakeIrregular{fi}) {
		t.Error("planIsLink must be true for a symlink and a reparse point and false for a plain entry")
	}
}

type fakeIrregular struct{ os.FileInfo }

func (fakeIrregular) Mode() os.FileMode { return os.ModeIrregular }

func TestPlanShowCountsOnlyTheDatesInTheHorizon(t *testing.T) {
	root := planFolder(t, "kettle", planFixture(t))
	// Wednesday 18 November, two weeks from Monday 16 November: the 20th (fixed) and the 25th.
	if c := planShow(t, planClock(), "--json", "--root", root).Roots[0].Counts; c != (planCounts{Dates: 2, Fixed: 1}) {
		t.Errorf("counts = %+v", c)
	}
	// Thursday 1 October, four weeks from Monday 28 September: only the kickoff on 1 October, which is fixed.
	oct := planDeps(func() time.Time { return time.Date(2026, 10, 1, 9, 0, 0, 0, time.Local) }, "", "")
	if c := planShow(t, oct, "--json", "--root", root, "--weeks", "4").Roots[0].Counts; c != (planCounts{Dates: 1, Fixed: 1}) {
		t.Errorf("counts in October = %+v", c)
	}
}

func TestPlanShowNameIsTheLastFolderAndNoPathIsPrinted(t *testing.T) {
	a := planFolder(t, "kettle", planFixture(t))
	b := planFolder(t, "kettle", "")
	c := planFolder(t, "stove", "")
	code, out, errs := planRun(t, planClock(), "--json", "--root", a, "--root", b, "--root", c+string(os.PathSeparator))
	if code != exitOK {
		t.Fatalf("exit %d, %s", code, errs)
	}
	var doc planDoc
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatal(err)
	}
	names := []string{doc.Roots[0].Name, doc.Roots[1].Name, doc.Roots[2].Name}
	if strings.Join(names, ",") != "kettle,kettle,stove" {
		t.Errorf("names = %v", names)
	}
	if !doc.Roots[0].HasPlan || doc.Roots[1].HasPlan {
		t.Error("each root keeps its own plan, in the order given")
	}
	for _, p := range []string{filepath.Dir(a), filepath.Dir(b), filepath.Dir(c)} {
		if strings.Contains(out, p) || strings.Contains(out, strings.ReplaceAll(p, `\`, `\\`)) {
			t.Errorf("the output holds the path %q", p)
		}
	}
}

func TestPlanShowUsageErrorsExitTwo(t *testing.T) {
	root := planFolder(t, "kettle", "")
	thirteen := []string{"--json"}
	for i := 0; i < 13; i++ {
		thirteen = append(thirteen, "--root", root)
	}
	twelve := thirteen[:1+12*2]
	cases := map[string][]string{
		"no --json":      {"--root", root},
		"no root":        {"--json"},
		"drive letter":   {"--json", "--root", `C:\`},
		"drive no slash": {"--json", "--root", "D:"},
		"missing folder": {"--json", "--root", filepath.Join(root, "nope")},
		"a file":         {"--json", "--root", filepath.Join(root, "..", "..", "x.txt")},
		"13 roots":       thirteen,
		"unknown flag":   {"--json", "--root", root, "--wat"},
		"--dry-run":      {"--json", "--root", root, "--dry-run"},
		"--yes":          {"--json", "--root", root, "--yes"},
		"root no value":  {"--json", "--root"},
	}
	for name, args := range cases {
		if code, out, _ := planRun(t, planClock(), args...); code != exitUsage || out != "" {
			t.Errorf("%s: exit %d, stdout %q", name, code, out)
		}
	}
	if code, _, errs := planRun(t, planClock(), twelve...); code != exitOK {
		t.Errorf("12 roots must pass, exit %d: %s", code, errs)
	}
	var out, errb bytes.Buffer
	if code := run([]string{"plan"}, &out, &errb, planClock()); code != exitUsage || !strings.Contains(errb.String(), "znd plan show") {
		t.Errorf("znd plan alone: exit %d, %q", code, errb.String())
	}
}

func TestPlanShowChangesNoFile(t *testing.T) {
	root := planFolder(t, "kettle", planFixture(t))
	parent := filepath.Dir(root)
	list := func() string {
		var b strings.Builder
		_ = filepath.Walk(parent, func(p string, fi os.FileInfo, err error) error {
			if err == nil {
				b.WriteString(p + "|" + fi.ModTime().String() + "|" + string(rune('0'+fi.Size()%10)) + "\n")
			}
			return nil
		})
		return b.String()
	}
	before := list()
	planRun(t, planClock(), "--json", "--root", root)
	planRun(t, planClock(), "--json", "--root", root, "--weeks", "3")
	if after := list(); after != before {
		t.Errorf("the folder changed:\n%s\n---\n%s", before, after)
	}
}

func TestPlanUsageListsTheCommand(t *testing.T) {
	if !strings.Contains(usage, "znd plan show --json --root <folder>") {
		t.Error("the usage text of znd does not name znd plan show")
	}
}
