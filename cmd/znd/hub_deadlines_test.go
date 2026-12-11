package main

// Run B33, turn B33.2: the tests of the read command `znd hub deadlines` (spec 2026-12-10-herdr-hub-pass-deadlines.md,
// scope steps 1 to 3). The fixtures are made-up tables in the shape of the NOW table of DEADLINES.md: no test reads
// the real hub file. Non-ASCII marks are written as escapes so this file stays ASCII.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	dlCheck = "\u2705"
	dlWhite = "\u26aa"
	dlRed   = "\U0001F534"
)

// dlHead is the heading and table head of the fixture; the first data row is line 9.
const dlHead = "# DEADLINES\n\nintro line\n\n## " + dlRed + " NOW - open and recent rows\n\n| Date | Project | Item | Notes |\n|---|---|---|---|\n"

func dlRow(first, project, item string) string {
	return "| " + first + " | " + project + " | " + item + " | note |\n"
}

// dlFixture holds every shape of row. The expected open rows, nearest date first:
// 2026-12-08 partial, 2026-12-11, 2026-12-14 (week of), 2026-12-18, then no date in file order: GATE row, January row.
func dlFixture() string {
	s := dlHead
	s += dlRow(dlCheck+" **DONE 2026-11-03, 6 days early**", "Hub", "**Closed by DONE**")
	s += dlRow(dlCheck+" **SENT 2026-11-23**", "Hub", "**Closed by SENT**")
	s += dlRow(dlCheck+" **done 2026-11-16**", "Hub", "**Closed by lower-case done**")
	s += dlRow(dlCheck+" **CLOSED 2026-11-17**", "Hub", "**Closed by CLOSED**")
	s += dlRow(dlWhite+" **DECIDED 2026-10-11**", "Hub", "**Closed by DECIDED**")
	s += dlRow(dlWhite+" **SUPERSEDED 2026-10-19**", "Hub", "**Closed by SUPERSEDED**")
	s += dlRow("**ON HOLD (2026-10-20)**", "Hub", "**Closed by ON HOLD**")
	s += dlRow(dlCheck+" **2026-11-20**", "Hub", "**Closed by the mark alone**")
	s += dlRow("**2026-12-18 (Fri)**", "kettle", "**Open row with a bold date** "+dlRed+" and an emoji")
	s += dlRow(dlWhite+" **PARTIAL 2026-12-08, was 2026-12-06 (Sun)**", "teapot", "**Partial row, upper case**")
	s += dlRow("**Week of 2026-12-14 (Mon 14 to Sun 20 Dec)**", "kettle", "**Week row**")
	s += dlRow("GATE B2, no date given", "teapot", "**Gate row with no date**")
	s += dlRow("**2026-12-11 (Fri)**", "teapot", "**Open row, nearest**")
	s += dlRow("**January 2027, day open: Wilco sets it**", "kettle", "**January row**")
	return s
}

func dlWrite(t *testing.T, content string) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "kettle-hub")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if content != "" {
		if err := os.WriteFile(filepath.Join(root, "DEADLINES.md"), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func dlRun(t *testing.T, d deps, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := run(append([]string{"hub", "deadlines"}, args...), &out, &errb, d)
	return code, out.String(), errb.String()
}

func dlDoc(t *testing.T, d deps, root string) (hubDeadlineDoc, string) {
	t.Helper()
	code, out, errs := dlRun(t, d, "--json", "--root", root)
	if code != exitOK {
		t.Fatalf("exit %d, stderr %q", code, errs)
	}
	var doc hubDeadlineDoc
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	return doc, out
}

func TestHubDeadlinesKeepsOpenRowsInDateOrderWithNoDateLast(t *testing.T) {
	doc, _ := dlDoc(t, hubDeps(), dlWrite(t, dlFixture()))
	type want struct{ date, state, project, line string } // line is the item text
	wants := []want{
		{"2026-12-08", "partial", "teapot", "Partial row, upper case"},
		{"2026-12-11", "open", "teapot", "Open row, nearest"},
		{"2026-12-14", "open", "kettle", "Week row"},
		{"2026-12-18", "open", "kettle", "Open row with a bold date  and an emoji"},
		{"", "open", "teapot", "Gate row with no date"},
		{"", "open", "kettle", "January row"},
	}
	if len(doc.Rows) != len(wants) || doc.Total != len(wants) {
		t.Fatalf("rows %d total %d, want %d (closed rows left out)\n%+v", len(doc.Rows), doc.Total, len(wants), doc.Rows)
	}
	for i, w := range wants {
		r := doc.Rows[i]
		item := strings.Join(strings.Fields(w.line), " ")
		if r.Date != w.date || r.State != w.state || r.Project != w.project || r.Item != item {
			t.Errorf("row %d = %+v, want date %q state %q project %q item %q", i, r, w.date, w.state, w.project, item)
		}
	}
	if doc.Problem != "" || doc.Name != "kettle-hub" {
		t.Errorf("problem %q name %q", doc.Problem, doc.Name)
	}
}

func TestHubDeadlinesLineNumbersAndLowerCasePartial(t *testing.T) {
	s := dlHead + dlRow(dlWhite+" **partial 2026-12-09**", "kettle", "lower case") + dlRow("**2026-12-10**", "kettle", "second")
	doc, _ := dlDoc(t, hubDeps(), dlWrite(t, s))
	if len(doc.Rows) != 2 || doc.Rows[0].Line != 9 || doc.Rows[1].Line != 10 || doc.Rows[0].State != "partial" {
		t.Fatalf("rows %+v, want lines 9 and 10 and the first partial", doc.Rows)
	}
}

func TestHubDeadlinesOutputIsASCIIWithNoBoldMarks(t *testing.T) {
	_, out := dlDoc(t, hubDeps(), dlWrite(t, dlFixture()))
	for i := 0; i < len(out); i++ {
		if out[i] > 0x7e {
			t.Fatalf("byte %d of the output is %#x, want printable ASCII only", i, out[i])
		}
	}
	if strings.Contains(out, "**") {
		t.Error("a bold mark is left in the output")
	}
}

func TestHubDeadlinesShowsTwentyAndCountsAll(t *testing.T) {
	s := dlHead
	for i := 0; i < 30; i++ {
		s += dlRow(fmt.Sprintf("**2026-12-%02d**", i%28+1), "kettle", fmt.Sprintf("row %d", i))
	}
	doc, _ := dlDoc(t, hubDeps(), dlWrite(t, s))
	if len(doc.Rows) != 20 || doc.Total != 30 {
		t.Fatalf("rows %d total %d, want 20 and 30", len(doc.Rows), doc.Total)
	}
	for i := 1; i < len(doc.Rows); i++ {
		if doc.Rows[i-1].Date > doc.Rows[i].Date {
			t.Fatalf("not in date order at %d: %s then %s", i, doc.Rows[i-1].Date, doc.Rows[i].Date)
		}
	}
	// Equal dates keep the file order (stable sort): 2026-12-01 holds i=0 and i=28.
	if doc.Rows[0].Item != "row 0" || doc.Rows[1].Item != "row 28" {
		t.Errorf("equal dates out of file order: %q then %q", doc.Rows[0].Item, doc.Rows[1].Item)
	}
}

func TestHubDeadlinesRowsWithTooFewOrTooManyCellsDoNotFail(t *testing.T) {
	s := dlHead + "| **2026-12-12** | only two cells |\n| **2026-12-13** | a | b | c | d | e |\n| **2026-12-14** |\n"
	doc, _ := dlDoc(t, hubDeps(), dlWrite(t, s))
	if len(doc.Rows) != 3 || doc.Problem != "" {
		t.Fatalf("rows %+v problem %q, want three rows and no problem", doc.Rows, doc.Problem)
	}
	if doc.Rows[0].Project != "only two cells" || doc.Rows[0].Item != "" || doc.Rows[2].Project != "" {
		t.Errorf("short rows read wrong: %+v", doc.Rows)
	}
}

func TestHubDeadlinesCutsAnItemAtOneHundredSixtyCharacters(t *testing.T) {
	doc, _ := dlDoc(t, hubDeps(), dlWrite(t, dlHead+dlRow("**2026-12-12**", "kettle", strings.Repeat("x", 400))))
	if len(doc.Rows) != 1 || len(doc.Rows[0].Item) != 160 {
		t.Fatalf("item length %d, want 160", len(doc.Rows[0].Item))
	}
}

func TestHubDeadlinesNoFileAndNoTableGiveOneProblemLine(t *testing.T) {
	cases := map[string]struct{ content, problem string }{
		"no file":       {"", "DEADLINES.md not found"},
		"no heading":    {"# Plain\n\n| a | b |\n|---|---|\n| x | y |\n", "DEADLINES.md has no table under a NOW heading"},
		"heading only":  {"## NOW rows\n\ntext only\n", "DEADLINES.md has no table under a NOW heading"},
		"empty file":    {"\n", "DEADLINES.md has no table under a NOW heading"},
		"table is open": {dlHead, ""},
	}
	for name, c := range cases {
		doc, out := dlDoc(t, hubDeps(), dlWrite(t, c.content))
		if doc.Problem != c.problem || len(doc.Rows) != 0 || doc.Total != 0 {
			t.Errorf("%s: problem %q rows %d total %d, want %q and an empty list", name, doc.Problem, len(doc.Rows), doc.Total, c.problem)
		}
		if !strings.Contains(out, `"rows":[]`) {
			t.Errorf("%s: rows must print as an empty list: %s", name, out)
		}
	}
}

func TestHubDeadlinesWallFilterShowsAPrivateRow(t *testing.T) {
	s := dlHead + dlRow("**2026-12-12**", "kettle", "plain row") + dlRow("**2026-12-11**", "Acme call", "the Acme budget") + dlRow("**2026-12-10**", "teapot", "about acme")
	doc, out := dlDoc(t, hubDeps("acme"), dlWrite(t, s))
	if len(doc.Rows) != 3 {
		t.Fatalf("rows %+v", doc.Rows)
	}
	for _, r := range doc.Rows {
		if r.Item == "private row" && (r.Project != "" || r.Date == "" || r.State != "open") {
			t.Errorf("a private row keeps date, state and line and shows no project: %+v", r)
		}
	}
	if doc.Rows[0].Item != "private row" || doc.Rows[1].Item != "private row" || doc.Rows[2].Item != "plain row" {
		t.Errorf("rows %+v, want the two wall rows private", doc.Rows)
	}
	if strings.Contains(strings.ToLower(out), "acme") {
		t.Errorf("a wall term reached the output: %s", out)
	}
}

func TestHubDeadlinesIsAReadCommandWithOneRootAndJSON(t *testing.T) {
	root := dlWrite(t, dlFixture())
	bad := [][]string{
		{"--json", "--root", root, "--dry-run"},
		{"--json", "--root", root, "--yes"},
		{"--root", root},
		{"--json"},
		{"--json", "--root", root, "--root", root},
		{"--json", "--root", filepath.Join(root, "missing")},
		{"--json", "--root", root, "--bogus"},
	}
	for _, a := range bad {
		code, out, _ := dlRun(t, hubDeps(), a...)
		if code != exitUsage || out != "" {
			t.Errorf("%v: exit %d stdout %q, want usage exit 2 and no output", a, code, out)
		}
	}
	var out, errb bytes.Buffer
	if code := run([]string{"hub"}, &out, &errb, hubDeps()); code != exitUsage || !strings.Contains(errb.String(), "deadlines") {
		t.Errorf("hub with no word: exit %d usage %q, want the usage to name deadlines", code, errb.String())
	}
}

func TestHubDeadlinesReadsOnlyTheFirst256KiB(t *testing.T) {
	const limit = 256 << 10
	s := dlHead
	head := len(s)
	pad := strings.Repeat("n", 500)
	var rows int
	for len(s) < 300<<10 {
		row := "| **2026-12-12** | kettle | row " + fmt.Sprint(rows) + " | " + pad + " |\n"
		s += row
		rows++
	}
	want := 0
	for off := head; ; want++ {
		off += len("| **2026-12-12** | kettle | row " + fmt.Sprint(want) + " | " + pad + " |\n")
		if off > limit {
			break
		}
	}
	doc, _ := dlDoc(t, hubDeps(), dlWrite(t, s))
	if doc.Total != want || doc.Total >= rows {
		t.Fatalf("total %d of %d rows in the file, want %d (only the first 256 KiB, no half row)", doc.Total, rows, want)
	}
}

// A closed word counts only as the first word of the first cell, after marks, emoji, bold marks and spaces. The rows
// are made-up copies of the shapes of lines 21, 36 and 40 of the hub file (turn B33.4, finding F1 and F6): a closed
// word later in the cell, such as "nothing sent", must not close the row.
func TestHubDeadlinesClosedWordCountsOnlyAsTheFirstWord(t *testing.T) {
	s := dlHead +
		dlRow("**2026-12-18 (Fri)**: kill check, nothing sent yet, done when the kettle boils", "kettle", "**Open, closed words later in the cell**") +
		dlRow("**2026-12-20** was DECIDED later, not closed", "teapot", "**Open, DECIDED in the middle**") +
		dlRow("PARTIAL (Wilco, 2026-11-30; was 2026-11-13 (Fri))", "teapot", "**Partial with two dates**") +
		dlRow(dlWhite+" **DECIDED 2026-10-11**", "kettle", "**Closed, mark then word**") +
		dlRow("**ON HOLD (2026-10-20)**", "kettle", "**Closed, bold then two words**") +
		dlRow("  **  Sent 2026-11-23", "kettle", "**Closed, spaces and bold then word**") +
		dlRow(dlCheck+" later text", "kettle", "**Closed by the mark anywhere**") +
		dlRow("Donegal 2026-12-30", "kettle", "**Open, a longer word that starts with done**")
	doc, _ := dlDoc(t, hubDeps(), dlWrite(t, s))
	var items []string
	for _, r := range doc.Rows {
		items = append(items, r.Item)
	}
	want := []string{"Partial with two dates", "Open, closed words later in the cell", "Open, DECIDED in the middle", "Open, a longer word that starts with done"}
	if strings.Join(items, "|") != strings.Join(want, "|") {
		t.Fatalf("open rows %q, want %q", items, want)
	}
	if doc.Rows[0].Date != "2026-11-30" || doc.Rows[0].State != "partial" {
		t.Errorf("partial row %+v, want the first date of the cell and the word partial (F8, for the gate)", doc.Rows[0])
	}
}

// Finding F5: NOW is a whole word. A heading such as KNOWN ISSUES above the NOW heading must not win.
func TestHubDeadlinesHeadingMatchesNOWAsAWholeWord(t *testing.T) {
	s := "# DEADLINES\n\n## KNOWN ISSUES\n\n| a | b | c | d |\n|---|---|---|---|\n| **2026-01-01** | wrong | wrong table | x |\n\n" + strings.TrimPrefix(dlHead, "# DEADLINES\n\n") +
		dlRow("**2026-12-12**", "kettle", "right table")
	doc, _ := dlDoc(t, hubDeps(), dlWrite(t, s))
	if len(doc.Rows) != 1 || doc.Rows[0].Item != "right table" {
		t.Fatalf("rows %+v, want the table under the NOW heading only", doc.Rows)
	}
	doc, _ = dlDoc(t, hubDeps(), dlWrite(t, "## KNOWN ISSUES\n\n| a | b | c |\n|---|---|---|\n| x | y | z |\n"))
	if doc.Problem != "DEADLINES.md has no table under a NOW heading" {
		t.Errorf("problem %q, want no table: KNOWN is not NOW", doc.Problem)
	}
}

// Finding F4: when the read is cut and the table runs to the cut, rows after it are lost, and the list says so.
func TestHubDeadlinesSaysSoWhenTheCutLandsInsideTheTable(t *testing.T) {
	s := dlHead
	pad := strings.Repeat("n", 500)
	for len(s) < 300<<10 {
		s += "| **2026-12-12** | kettle | row | " + pad + " |\n"
	}
	doc, _ := dlDoc(t, hubDeps(), dlWrite(t, s))
	if doc.Problem != "DEADLINES.md is over 256 KiB, rows after the cut are not read" {
		t.Errorf("problem %q, want the cut named in plain words", doc.Problem)
	}
	if doc.Total == 0 {
		t.Error("the rows before the cut still list")
	}
	// A long file whose table ends well before the cut gives no problem line.
	s = dlHead + dlRow("**2026-12-12**", "kettle", "row") + "\n## Later\n\n" + strings.Repeat("text line that is long enough to pad the file out\n", 7000)
	if len(s) <= 256<<10 {
		t.Fatalf("fixture is %d bytes, want over 256 KiB", len(s))
	}
	doc, _ = dlDoc(t, hubDeps(), dlWrite(t, s))
	if doc.Problem != "" || len(doc.Rows) != 1 {
		t.Errorf("problem %q rows %d, want no problem when the table ends before the cut", doc.Problem, len(doc.Rows))
	}
}

// Finding F2: the Go source is pure ASCII (rule A-L12), the marks are escapes.
func TestHubDeadlinesGoSourceIsASCII(t *testing.T) {
	for _, f := range []string{"hub_deadlines.go", "hub_deadlines_test.go"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for i, c := range b {
			if c > 0x7e || (c < 0x20 && c != '\n' && c != '\t' && c != '\r') {
				t.Fatalf("%s byte %d is %#x, want printable ASCII", f, i, c)
			}
		}
	}
}

func TestHubDeadlinesNeverWrites(t *testing.T) {
	root := dlWrite(t, dlFixture())
	file := filepath.Join(root, "DEADLINES.md")
	before, _ := os.Stat(file)
	listing := func(dir string) string {
		es, _ := os.ReadDir(dir)
		var names []string
		for _, e := range es {
			names = append(names, e.Name())
		}
		return strings.Join(names, ",")
	}
	dirBefore := listing(root)
	tmp := t.TempDir()
	t.Setenv("TMP", tmp)
	t.Setenv("TEMP", tmp)
	t.Setenv("TMPDIR", tmp)
	dlDoc(t, hubDeps(), root)
	after, _ := os.Stat(file)
	if after.Size() != before.Size() || !after.ModTime().Equal(before.ModTime()) {
		t.Errorf("DEADLINES.md changed: size %d to %d, mtime %v to %v", before.Size(), after.Size(), before.ModTime(), after.ModTime())
	}
	if listing(root) != dirBefore {
		t.Errorf("the hub folder changed: %q to %q", dirBefore, listing(root))
	}
	if es, _ := os.ReadDir(tmp); len(es) != 0 {
		t.Errorf("the command left %d files in the temp folder", len(es))
	}
}
