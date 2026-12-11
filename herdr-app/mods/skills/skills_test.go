package skillspanel

// Run B7, turn B7.2: the tests of the Skills panel mod. The pure rules of main.js (the verdict words, the
// sort, the count line, the detail lines, the error words, the redraw rule, the grid plan) run in node with
// the real function sources cut out of main.js, as the Rules mod tests do. Node is started from go test; a
// test skips when node is missing. The class that draws is checked by source, because gpui-kit needs Herdr.

import (
	"burnmon/internal/statewords"
	"burnmon/internal/testexec"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const herdrRoot = "../.."

func readFile(t *testing.T, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.FromSlash(rel))
	if err != nil {
		t.Fatalf("cannot read %s: %v", rel, err)
	}
	return string(b)
}

// pureFns are the top-level functions of main.js that the scenarios may call.
var pureFns = []string{"pad2", "fmtExact", "fmtAge", "fill", "firstLine", "verdictWord", "verdictMark", "verdictToken", "sortSkills",
	"rowKey", "countLine", "sourceLine", "tokensText", "openSkill", "detailLines", "parseReport", "rejectedText", "errorText", "runDue",
	"nextSlot", "noticeOf", "needsFileCheck", "viewerSteps", "viewOpened", "gridH", "gridPlan", "compactRows", "pickSkill", "displayName", "compactSub",
	"switchArgv", "switchOff", "switchResult", "analyseLines", "switchButtons", "stripLines", "rowName"}

func fnSource(t *testing.T, src, name string) string {
	t.Helper()
	i := strings.Index(src, "\nfunction "+name+"(")
	if i < 0 {
		t.Fatalf("function %s not found in main.js", name)
	}
	j := strings.Index(src[i+1:], "\n}\n")
	if j < 0 {
		t.Fatalf("end of function %s not found", name)
	}
	return src[i+1 : i+1+j+3]
}

// runJS runs a scenario in node against the real function sources and rules.json. The scenario sets `out`.
func runJS(t *testing.T, scenario string) map[string]interface{} {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	src := readFile(t, "main.js")
	var b strings.Builder
	b.WriteString("const rules = " + readFile(t, "rules.json") + ";\n")
	for _, name := range pureFns {
		b.WriteString(fnSource(t, src, name))
	}
	b.WriteString(`
const skill = (o) => Object.assign({ id: "graphify", source: "user", path: "C:/u/.claude/skills/graphify/SKILL.md", desc: "A graph of a folder.",
  desc_bytes: 100, est_tokens: 25, capped: false, calls_window: 0, sessions_window: 0, calls_total: 0, verdict: "unused", private: false }, o || {});
let out = {};
` + scenario + "\nconsole.log(JSON.stringify(out));")
	res, err := testexec.Command(node, "-e", b.String()).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, res)
	}
	line := strings.TrimSpace(string(res))
	if i := strings.LastIndex(line, "\n"); i >= 0 {
		line = line[i+1:]
	}
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(line), &m); err != nil {
		t.Fatalf("node output %q: %v", res, err)
	}
	return m
}

func str(t *testing.T, m map[string]interface{}, k string) string {
	t.Helper()
	v, ok := m[k].(string)
	if !ok {
		t.Fatalf("%s is not a string in %v", k, m)
	}
	return v
}

func boolean(t *testing.T, m map[string]interface{}, k string) bool {
	t.Helper()
	v, ok := m[k].(bool)
	if !ok {
		t.Fatalf("%s is not a bool in %v", k, m)
	}
	return v
}

type modRules struct {
	Program       string                 `json:"program"`
	Argv          []string               `json:"argv"`
	RerunAfterMS  int                    `json:"rerun_after_ms"`
	VerdictWords  map[string]string      `json:"verdict_words"`
	VerdictMarks  map[string]string      `json:"verdict_marks"`
	VerdictTokens map[string]string      `json:"verdict_tokens"`
	Marks         map[string]string      `json:"marks"`
	Grid          struct{ Row, Gap int } `json:"grid"`
	Words         map[string]string      `json:"words"`
}

func loadRules(t *testing.T) modRules {
	t.Helper()
	var r modRules
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatal(err)
	}
	return r
}

// The four verdict words come from the one word file (rule 15). "unused" asks for a look, so it has the
// square mark and the needs-you colour; "no data" has a ring, the idle colour, and so is muted.
func TestVerdictWordsMarksAndTokens(t *testing.T) {
	r := loadRules(t)
	for state, word := range statewords.SkillWords {
		if r.VerdictWords[state] != word {
			t.Errorf("verdict %q: mod word %q, word file %q", state, r.VerdictWords[state], word)
		}
	}
	if len(r.VerdictWords) != len(statewords.SkillWords) || len(r.VerdictWords) != 4 {
		t.Errorf("mod has %d verdict words, word file %d, want 4", len(r.VerdictWords), len(statewords.SkillWords))
	}
	if r.VerdictMarks["unused"] != "square" || r.VerdictMarks["in use"] != "round" || r.VerdictMarks["idle"] != "round" || r.VerdictMarks["no data"] != "ring" {
		t.Errorf("marks %v", r.VerdictMarks)
	}
	want := map[string]string{"in use": "state_working", "idle": "state_idle", "unused": "state_needs_you", "no data": "state_idle"}
	for s, tok := range want {
		if r.VerdictTokens[s] != tok {
			t.Errorf("token of %q = %q, want %q", s, r.VerdictTokens[s], tok)
		}
	}
	for _, w := range r.VerdictWords {
		if w == "needs you" {
			t.Error("a verdict reads needs you, a word that means a person waits")
		}
	}
	var tf struct {
		Tokens map[string]string `json:"tokens"`
	}
	if err := json.Unmarshal([]byte(readFile(t, herdrRoot+"/tokens/znd.json")), &tf); err != nil {
		t.Fatal(err)
	}
	for s, tok := range r.VerdictTokens {
		if v := tf.Tokens[tok]; v == "" || strings.HasPrefix(v, "#") {
			t.Errorf("verdict %s: token %q maps to %q, want a colour name of the theme", s, tok, v)
		}
	}
	m := runJS(t, `out.w = verdictWord(rules, "no data"); out.mark = verdictMark(rules, "unused"); out.ring = verdictMark(rules, "no data");
out.tok = verdictToken(rules, "in use"); out.unknown = verdictWord(rules, "odd");`)
	if str(t, m, "w") != "no data" || str(t, m, "mark") != r.Marks["square"] || str(t, m, "ring") != r.Marks["ring"] || str(t, m, "tok") != "state_working" || str(t, m, "unknown") != "odd" {
		t.Errorf("got %v", m)
	}
}

// Rows sort "unused" by tokens largest first, then "idle", then "in use", then "no data"; the input stays.
func TestSortSkills(t *testing.T) {
	m := runJS(t, `const l = [skill({id:"a",verdict:"in use"}), skill({id:"b",verdict:"unused",est_tokens:10}), skill({id:"c",verdict:"no data"}),
 skill({id:"d",verdict:"idle"}), skill({id:"e",verdict:"unused",est_tokens:90}), skill({id:"f",verdict:"idle"}), skill({id:"g",verdict:"unused",est_tokens:50})];
out.ids = sortSkills(l).map((x) => x.id).join(","); out.before = l.map((x) => x.id).join(",");`)
	if str(t, m, "ids") != "e,g,b,d,f,a,c" {
		t.Errorf("order %s", str(t, m, "ids"))
	}
	if str(t, m, "before") != "a,b,c,d,e,f,g" {
		t.Error("sortSkills changed its input")
	}
}

func TestCountAndSourceLines(t *testing.T) {
	m := runJS(t, `const doc = { count: 50, total_tokens: 2400, window_days: 30, by_verdict: { "in use": 10, "idle": 5, "unused": 34, "no data": 0 }, store: "read" };
out.count = countLine(rules, doc); out.source = sourceLine(rules, doc, 12); out.old = sourceLine(rules, doc, 3700);
const nodata = { count: 3, total_tokens: 90, window_days: 30, by_verdict: { "in use": 0, "idle": 0, "unused": 0, "no data": 3 }, store: "no usage data: open BurnMon Dev once so it writes the store" };
out.nodataCount = countLine(rules, nodata); out.nodataSource = sourceLine(rules, nodata, 5);
out.failed = sourceLine(rules, { store: "the store could not be read: database is locked" }, 5);`)
	if got := str(t, m, "count"); got != "50 skills, about 2400 tokens per session, 10 in use, 5 idle, 34 unused, verdicts are a rule of this panel, not your decision" {
		t.Errorf("count line %q", got)
	}
	if got := str(t, m, "source"); got != "from znd skills, usage from BurnMon's store, read 12 s ago" {
		t.Errorf("source line %q", got)
	}
	if got := str(t, m, "old"); got != "from znd skills, usage from BurnMon's store, read 1 h ago" {
		t.Errorf("old source line %q", got)
	}
	if got := str(t, m, "nodataCount"); got != "3 skills, about 90 tokens per session, 0 in use, 0 idle, 0 unused, 3 no data, verdicts are a rule of this panel, not your decision" {
		t.Errorf("a store that cannot be read adds the no data count: %q", got)
	}
	if got := str(t, m, "nodataSource"); got != "no usage data: open BurnMon Dev once so it writes the store" {
		t.Errorf("missing store: %q", got)
	}
	if got := str(t, m, "failed"); got != "no usage data: the store could not be read: database is locked" {
		t.Errorf("failed store: %q", got)
	}
}

// A private row shows "private skill" and never a name; the others show their id.
func TestDisplayNameAndKeys(t *testing.T) {
	m := runJS(t, `out.plain = displayName(rules, skill()); out.priv = displayName(rules, skill({ id: "", path: "", private: true, wall: "first wall" }));
out.k1 = rowKey(skill(), 0); out.k2 = rowKey(skill({ source: "plugin:x@m" }), 1); out.k3 = rowKey(skill({ id: "", private: true, wall: "w" }), 2);`)
	if str(t, m, "plain") != "graphify" || str(t, m, "priv") != "private skill" {
		t.Errorf("names %v", m)
	}
	if str(t, m, "k1") == str(t, m, "k2") || str(t, m, "k3") == "" {
		t.Errorf("keys %v", m)
	}
}

func TestTokensText(t *testing.T) {
	m := runJS(t, `out.a = tokensText(rules, skill({ est_tokens: 25, desc_bytes: 100 })); out.b = tokensText(rules, skill({ est_tokens: 1025, desc_bytes: 4100, capped: true }));`)
	if got := str(t, m, "a"); got != "about 25 tokens (100 bytes, estimate: bytes divided by 4, not checked against a tokenizer)" {
		t.Errorf("tokens text %q", got)
	}
	if got := str(t, m, "b"); !strings.Contains(got, "capped at 4 KiB") {
		t.Errorf("a capped listing must say so: %q", got)
	}
}

// Open skill is off, with its hover, for a private row and for a file that moved (rule 19).
func TestOpenSkillOffStates(t *testing.T) {
	m := runJS(t, `const priv = openSkill(rules, skill({ private: true, id: "", path: "" }), false);
const gone = openSkill(rules, skill(), true); const ok = openSkill(rules, skill(), false); const nil = openSkill(rules, null, false);
out.privOn = priv.on; out.privWhy = priv.reason; out.goneOn = gone.on; out.goneWhy = gone.reason; out.okOn = ok.on; out.okPath = ok.path; out.nilOn = nil.on;`)
	if boolean(t, m, "privOn") || str(t, m, "privWhy") != "private skill, no path shown" {
		t.Errorf("private: %v", m)
	}
	if boolean(t, m, "goneOn") || str(t, m, "goneWhy") != "no file for this skill" {
		t.Errorf("moved file: %v", m)
	}
	if !boolean(t, m, "okOn") || str(t, m, "okPath") != "C:/u/.claude/skills/graphify/SKILL.md" {
		t.Errorf("ok: %v", m)
	}
	if boolean(t, m, "nilOn") {
		t.Error("Open skill is on with no skill selected")
	}
}

// The detail: name, path, description, cost, use, the A3 note, and the verdict as a rule of this panel.
func TestDetailLines(t *testing.T) {
	m := runJS(t, `const rows = detailLines(rules, skill({ verdict: "in use", calls_window: 4, sessions_window: 2, calls_total: 9 }), { window_days: 30 });
out.labels = rows.map((r) => r[0]).join("|"); out.text = rows.map((r) => r[1]).join("\n");
const p = detailLines(rules, skill({ private: true, id: "", path: "", desc: "", wall: "first wall" }), { window_days: 30 });
out.ptext = p.map((r) => r[1]).join("\n");`)
	text := str(t, m, "text")
	for _, need := range []string{"graphify", "C:/u/.claude/skills/graphify/SKILL.md", "A graph of a folder.", "about 25 tokens", "4 calls, 2 sessions in 30 d", "9 calls in all time",
		"verdict: a rule of this panel, you decide", "A skill used through a link in another skill is not counted"} {
		if !strings.Contains(text, need) {
			t.Errorf("detail lacks %q in:\n%s", need, text)
		}
	}
	ptext := str(t, m, "ptext")
	if strings.Contains(ptext, "graphify") || strings.Contains(ptext, "SKILL.md") || !strings.Contains(ptext, "private skill") {
		t.Errorf("a private detail shows a name or a path:\n%s", ptext)
	}
}

func TestErrorWords(t *testing.T) {
	m := runJS(t, `out.nf = rejectedText(rules, "program not found\nmore"); out.to = rejectedText(rules, "timed out");
out.other = rejectedText(rules, "boom");
out.e1 = errorText(rules, { code: 1, stderr: "cannot read\nx" }); out.e2 = errorText(rules, { code: 2, stderr: "" }); out.e9 = errorText(rules, { code: 9, stderr: "x" });`)
	if got := str(t, m, "nf"); got != "znd not found; install it from the catalog: program not found" {
		t.Errorf("not found: %q", got)
	}
	if got := str(t, m, "to"); !strings.HasPrefix(got, "znd did not answer in 60 s") {
		t.Errorf("timeout: %q", got)
	}
	if got := str(t, m, "other"); got != "znd could not run: boom" {
		t.Errorf("other: %q", got)
	}
	if got := str(t, m, "e1"); got != "znd skills could not read: cannot read" {
		t.Errorf("exit 1: %q", got)
	}
	if got := str(t, m, "e2"); got != "znd refused the call (usage)" {
		t.Errorf("exit 2: %q", got)
	}
	if got := str(t, m, "e9"); got != "znd stopped with exit 9: x" {
		t.Errorf("exit 9: %q", got)
	}
}

func TestParseReport(t *testing.T) {
	m := runJS(t, `const ok = parseReport(rules, JSON.stringify({ schema: 1, skills: [], by_verdict: {}, store: "read" }));
const bad = parseReport(rules, "{no"); const empty = parseReport(rules, ""); const odd = parseReport(rules, "{}");
out.okDoc = !!ok.doc; out.okErr = ok.err; out.badDoc = !!bad.doc; out.badErr = bad.err; out.emptyErr = empty.err; out.oddDoc = !!odd.doc;`)
	if !boolean(t, m, "okDoc") || str(t, m, "okErr") != "" || boolean(t, m, "badDoc") || str(t, m, "badErr") == "" || str(t, m, "emptyErr") == "" || boolean(t, m, "oddDoc") {
		t.Errorf("parse %v", m)
	}
}

// The redraw rule: run when the view opens, then 60 s after the last run ended, never two at once.
func TestRunDue(t *testing.T) {
	m := runJS(t, `out.never = runDue(rules, { running: false, endMs: 0 }, 1000);
out.running = runDue(rules, { running: true, endMs: 0 }, 1e9);
out.early = runDue(rules, { running: false, endMs: 100000 }, 100000 + 59999);
out.exact = runDue(rules, { running: false, endMs: 100000 }, 100000 + 60000);
out.fresh = runDue(rules, null, 1000);`)
	if !boolean(t, m, "never") || boolean(t, m, "running") || boolean(t, m, "early") || !boolean(t, m, "exact") || !boolean(t, m, "fresh") {
		t.Errorf("runDue %v", m)
	}
	if loadRules(t).RerunAfterMS != 60000 {
		t.Error("rerun_after_ms must be 60000")
	}
}

func TestPickSkill(t *testing.T) {
	m := runJS(t, `const l = [skill({id:"a"}), skill({id:"b", source:"synced"})];
out.sel = pickSkill(l, rowKey(l[1], 1)).id; out.first = pickSkill(l, "zz").id; out.empty = pickSkill([], "a") === null;`)
	if str(t, m, "sel") != "b" || str(t, m, "first") != "a" || !boolean(t, m, "empty") {
		t.Errorf("pick %v", m)
	}
}

// A failed run after a good run keeps the old report but shows the error; the age stays the age of the last
// good read. A good run clears the error.
func TestFailedRunAfterGoodRunShowsTheError(t *testing.T) {
	m := runJS(t, `const good = JSON.stringify({ schema: 1, skills: [skill({id:"a"})], by_verdict: {}, count: 1, store: "read" });
const s1 = nextSlot(rules, { doc: null, err: "", atMs: 0, endMs: 0, running: true }, { code: 0, stdout: good }, 1000);
const s2 = nextSlot(rules, s1, { code: -1, stdout: "", stderr: "program not found", rejected: true }, 5000);
const s3 = nextSlot(rules, s2, { code: 1, stdout: "", stderr: "cannot read" }, 9000);
const s4 = nextSlot(rules, s3, { code: 0, stdout: good }, 70000);
out.s1 = [s1.err, s1.atMs, s1.endMs, s1.running, !!s1.doc];
out.s2 = [s2.err, s2.atMs, s2.endMs, s2.running, !!s2.doc];
out.s3 = [s3.err, s3.atMs, s3.endMs];
out.s4 = [s4.err, s4.atMs, s4.endMs];
out.n2 = noticeOf(rules, s2).head; out.n1 = noticeOf(rules, s1); out.n0 = noticeOf(rules, null).head;
out.empty = noticeOf(rules, { doc: { skills: [] }, err: "" }).head;`)
	j := func(k string) string { b, _ := json.Marshal(m[k]); return string(b) }
	if j("s1") != `["",1000,1000,false,true]` {
		t.Errorf("good run %s", j("s1"))
	}
	if !strings.HasPrefix(j("s2"), `["znd not found; install it from the catalog: program not found",1000,5000,false,true]`) {
		t.Errorf("a failed run must keep doc and atMs, move endMs: %s", j("s2"))
	}
	if !strings.HasPrefix(j("s3"), `["znd skills could not read: cannot read",1000,9000]`) {
		t.Errorf("second failure %s", j("s3"))
	}
	if j("s4") != `["",70000,70000]` {
		t.Errorf("a good run clears the error: %s", j("s4"))
	}
	if got := str(t, m, "n2"); got != "znd not found; install it from the catalog: program not found" {
		t.Errorf("the notice must show the error with a report held: %q", got)
	}
	if m["n1"] != nil {
		t.Errorf("a good report with skills has no notice: %v", m["n1"])
	}
	if got := str(t, m, "n0"); got != loadRules(t).Words["reading"] {
		t.Errorf("no slot reads %q", got)
	}
	if got := str(t, m, "empty"); got != "No skills found. Add one under .claude\\skills, or check the plugin list." {
		t.Errorf("empty state %q", got)
	}
}

// A9: every child of the compact view has a top and a height of whole grid rows (rows of 22, gap 8).
func TestCompactGridWholeRows(t *testing.T) {
	m := runJS(t, `out.plans = [0, 1, 3, 5, 9].map((n) => gridPlan(rules, compactRows(rules, n)));
out.row = rules.grid.row; out.gap = rules.grid.gap;`)
	row, gap := int(m["row"].(float64)), int(m["gap"].(float64))
	if row != 22 || gap != 8 {
		t.Fatalf("grid = %d and %d, want 22 and 8", row, gap)
	}
	for _, p := range m["plans"].([]interface{}) {
		kids := p.([]interface{})
		if len(kids) != 3 {
			t.Errorf("the plan has %d children, want 3 (label, card, foot)", len(kids))
		}
		for _, c := range kids {
			child := c.(map[string]interface{})
			top, h := int(child["top"].(float64)), int(child["height"].(float64))
			if top%(row+gap) != 0 || (h+gap)%(row+gap) != 0 {
				t.Errorf("child %v is not whole grid rows", child)
			}
		}
	}
	var tok struct {
		GridRow int `json:"grid_row"`
		GridGap int `json:"grid_gap"`
	}
	if err := json.Unmarshal([]byte(readFile(t, herdrRoot+"/tokens/znd.json")), &tok); err != nil {
		t.Fatal(err)
	}
	if tok.GridRow != row || tok.GridGap != gap {
		t.Errorf("rules.json grid %d/%d differs from the token file %d/%d", row, gap, tok.GridRow, tok.GridGap)
	}
	m2 := runJS(t, `out.sub = compactSub(rules, skill({ est_tokens: 25, calls_window: 4 }), { window_days: 30 });`)
	if got := str(t, m2, "sub"); got != "about 25 tokens | 4 calls in 30 d" {
		t.Errorf("compact second row %q", got)
	}
}

// The mod starts only znd, with the one argument list of rules.json, reads two files and writes none.
func TestRunsOnlyZndSkillsJSON(t *testing.T) {
	r := loadRules(t)
	if r.Program != "znd" || strings.Join(r.Argv, " ") != "skills --json" {
		t.Errorf("program %q argv %v", r.Program, r.Argv)
	}
	src := readFile(t, "main.js")
	// Two calls: the read command, and the switch (Disable and Enable, run B27 step 7, reopens rule A5 for Skills).
	if n := strings.Count(src, "exec("); n != 2 {
		t.Errorf("main.js calls exec %d times, want 2", n)
	}
	if !strings.Contains(src, "exec(PROGRAM, rules.argv") {
		t.Error("exec must run PROGRAM with the argv of rules.json")
	}
	// The two reads: its own rules.json and the token file.
	if n := strings.Count(src, `readText(appHome() + "/`); n != 2 {
		t.Errorf("main.js reads %d app home files, want 2 (mods/skills/rules.json and tokens/znd.json)", n)
	}
	for _, bad := range []string{"writeTextFile", "writeFile", "appendFile", "rmFile", "removeFile", "child_process", "spawn(\"", "shell", "fetch(", "http"} {
		if strings.Contains(src, bad) {
			t.Errorf("main.js names %s", bad)
		}
	}
	if !strings.Contains(src, `import { View, div } from "gpui-kit";`) || !strings.Contains(src, `import { v_flex, h_flex, ScrollHandle } from "gpui-base";`) {
		t.Error("View and div come from gpui-kit, the flex helpers from gpui-base")
	}
	if strings.Contains(src, ".terms") {
		t.Error("main.js reads a terms field")
	}
}

// The source of the draw code: a single click selects, Open skill goes through pane.split into the viewer,
// Back is at the top left and the mouse back button acts window-wide (rules 13, 14, 19).
func TestFullViewSource(t *testing.T) {
	src := readFile(t, "main.js")
	for _, need := range []string{`.on_click((e, cx2) => this.selectSkill(`, `this.openInViewer("znd-viewer", s.path)`, `run("pane.split", { direction: "right", mod: mod, props: { file: file } })`,
		`.on_mouse_down("back", () => this.back())`, `.on_window_mouse_up("back", () => this.back())`, `"skills-back"`, `"skills-open-skill"`} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	for _, need := range []string{".hover((s)", ".active((s)", ".focus((s)", `e.keystroke === "enter"`, "button_off_opacity", "fullLayout(", "overflow_y_scrollbar"} {
		if !strings.Contains(src, need) {
			t.Errorf("draw code lacks %q", need)
		}
	}
	open := src[strings.Index(src, "  openSkill(skill)"):strings.Index(src, "  openInViewer(")]
	if !strings.Contains(open, "this.openInViewer(") || strings.Contains(open, `run("pane.split"`) {
		t.Error("Open skill must go through openInViewer, not call pane.split itself")
	}
	if !regexp.MustCompile(`openInViewer\([\s\S]{0,400}"znd.view.before"[\s\S]{0,400}pane\.split`).MatchString(src) {
		t.Error("openInViewer must keep the view in znd.view.before and show Terminals before pane.split")
	}
	if !strings.Contains(src, `["terminals", "settings", "burn", "git", "rules", "machine", "files", "run", "world"].indexOf(v)`) {
		t.Error("Back must know the views it can return to, world included, and not skills")
	}
}

// Step 6 of the on-demand spec: the mod reads only while its compact or full view shows.
func TestViewOpeningAsksForARunAndReadsOnlyWhileShown(t *testing.T) {
	m := runJS(t, `out.a = viewOpened("skills", "terminals", false); out.b = viewOpened("skills", "skills", false);
out.c = viewOpened("skills", "skills", true); out.d = viewOpened("skills", "terminals", true);
out.e = viewOpened("panel", "terminals", false, "skills"); out.f = viewOpened("panel", "burn", true, "skills");
out.g = viewOpened("panel", "terminals", false, "waits"); out.h = viewOpened("panel", "terminals", true, "rules");`)
	want := map[string]string{"a": `{"open":false,"shown":false}`, "b": `{"open":true,"shown":true}`, "c": `{"open":false,"shown":true}`,
		"d": `{"open":false,"shown":false}`, "e": `{"open":true,"shown":true}`, "f": `{"open":false,"shown":true}`,
		"g": `{"open":false,"shown":false}`, "h": `{"open":false,"shown":false}`}
	for k, w := range want {
		b, _ := json.Marshal(m[k])
		if got := string(b); got != w {
			t.Errorf("%s = %s, want %s", k, got, w)
		}
	}
	src := readFile(t, "main.js")
	if !regexp.MustCompile(`viewOpened\(this\.kind[\s\S]{0,300}maybeRun\(true\)`).MatchString(src) {
		t.Error("render must ask for a forced run when the view opens")
	}
	tick := src[strings.Index(src, "cx.timer.every("):]
	tick = tick[:strings.Index(tick, "\n    });")]
	if !strings.Contains(tick, "this.wasShown") {
		t.Error("the timer must skip a tick while no view of this mod shows (this.wasShown)")
	}
}

func TestViewerStepsShowTerminalsFirst(t *testing.T) {
	m := runJS(t, `out.a = viewerSteps("terminals"); out.b = viewerSteps("skills"); out.c = viewerSteps(undefined);`)
	want := map[string]string{"a": `{"before":"","terminals":false}`, "b": `{"before":"skills","terminals":true}`, "c": `{"before":"","terminals":false}`}
	for k, w := range want {
		b, _ := json.Marshal(m[k])
		if got := string(b); got != w {
			t.Errorf("%s = %s, want %s", k, got, w)
		}
	}
}

// recipe_parts: RECIPE.md has the five part names in the order of RECIPE_FORMAT.md, the two fixed lines and no em dash.
func TestRecipeParts(t *testing.T) {
	r := readFile(t, "RECIPE.md")
	last := -1
	for _, part := range []string{"### 1. What you see", "### 2. How it behaves", "### 3. Built from", "### 4. Watch out", "### 5. Done when"} {
		i := strings.Index(r, part)
		if i < 0 || i < last {
			t.Fatalf("part %q missing or out of order", part)
		}
		last = i
	}
	for _, line := range []string{"runs: znd skills --json, znd skills disable, znd skills enable\n", "acts: yes\n"} {
		if !strings.Contains(r, "\n"+line) {
			t.Errorf("RECIPE.md lacks the line %q", strings.TrimSpace(line))
		}
	}
	if strings.ContainsRune(r, '\u2014') {
		t.Error("RECIPE.md holds an em dash")
	}
	for _, f := range []string{"main.js", "rules.json", "RECIPE.md", "mod.json", "skills_test.go", "doc.go"} {
		for i, c := range readFile(t, f) {
			if c > 127 {
				t.Errorf("%s holds a non-ASCII character at byte %d", f, i)
				break
			}
		}
	}
	if m := strings.TrimSpace(readFile(t, "mod.json")); m != `{ "place": "none" }` {
		t.Errorf("mod.json = %s", m)
	}
	// Every "done when" line says whether a test or Wilco's eyes prove it.
	done := r[strings.Index(r, "### 5. Done when"):strings.Index(r, "### Chosen by lane A")]
	for _, line := range strings.Split(done, "\n") {
		if strings.HasPrefix(line, "- ") && !strings.HasSuffix(line, "Test.") && !strings.HasSuffix(line, "Waits on Wilco's eyes.") && !strings.HasSuffix(line, "Measured by herdr-app check.") {
			t.Errorf("a done when line has no proof mark: %q", line)
		}
	}
}

// The rail, the layout and the catalog know the panel.
func TestWiring(t *testing.T) {
	var rail struct {
		Rail []struct{ ID, Child, Mod, Centre string } `json:"rail"`
		Soon map[string]string                         `json:"soon"`
	}
	if err := json.Unmarshal([]byte(readFile(t, herdrRoot+"/mods/next-move/rules.json")), &rail); err != nil {
		t.Fatal(err)
	}
	for _, e := range rail.Rail {
		if e.ID == "skills" && (e.Child != "panel-skills" || e.Mod != "skills" || e.Centre != "skills") {
			t.Errorf("rail entry skills = %+v", e)
		}
	}
	if _, ok := rail.Soon["skills"]; ok {
		t.Error("soon still names skills")
	}
	layout := readFile(t, herdrRoot+"/layouts/groundwork.json")
	for _, need := range []string{`"id": "panel-skills"`, `"mod": "skills", "props": { "view": "panel" }`, `"id": "skills"`, `"mod": "skills", "props": { "view": "skills" }`} {
		if !strings.Contains(layout, need) {
			t.Errorf("layout lacks %s", need)
		}
	}
	if strings.Index(layout, `"id": "skills"`) < strings.Index(layout, `"id": "rules"`) {
		t.Error("the centre block skills must come after rules")
	}
	cat := readFile(t, herdrRoot+"/catalog.json")
	for _, need := range []string{`"id": "skills"`, `"needs": ["groundwork-layout", "znd", "znd-viewer"]`, `"id": "burnmon-dev", "reason": "Keeps the usage store that the verdicts read"`,
		`"recipe": "herdr-app/mods/skills/RECIPE.md"`, `"view": "skills"`} {
		if !strings.Contains(cat, need) {
			t.Errorf("catalog lacks %s", need)
		}
	}
}

// Blind check F1 (B7.3): the count line says the verdict is a rule of this panel, not the person's decision
// (spec step 4, A-L5), also when the store gives no data.
func TestCountLineSaysTheVerdictIsARule(t *testing.T) {
	m := runJS(t, `out.a = countLine(rules, { count: 1, total_tokens: 5, by_verdict: { "in use": 1 } });
out.b = countLine(rules, { count: 2, total_tokens: 9, by_verdict: { "no data": 2 } });`)
	for _, k := range []string{"a", "b"} {
		if got := str(t, m, k); !strings.HasSuffix(got, "verdicts are a rule of this panel, not your decision") {
			t.Errorf("count line %s lacks the rule words: %q", k, got)
		}
	}
}

// Blind check F2: a row whose name also shows in another source says which row carries the store count.
func TestDetailSaysWhichRowCarriesASharedNameCount(t *testing.T) {
	m := runJS(t, `const here = detailLines(rules, skill({ shared_name: true, counts_here: true }), { window_days: 30 });
const other = detailLines(rules, skill({ shared_name: true, counts_here: false }), { window_days: 30 });
const plain = detailLines(rules, skill(), { window_days: 30 });
out.here = here.map((r) => r[1]).join(" | "); out.other = other.map((r) => r[1]).join(" | "); out.plain = plain.map((r) => r[1]).join(" | ");`)
	if got := str(t, m, "here"); !strings.Contains(got, "Two skills have this name. The store count shows on this row.") {
		t.Errorf("the counting row says nothing: %s", got)
	}
	if got := str(t, m, "other"); !strings.Contains(got, "Two skills have this name. The store count shows on the other row.") {
		t.Errorf("the other row says nothing: %s", got)
	}
	if got := str(t, m, "plain"); strings.Contains(got, "Two skills have this name") {
		t.Errorf("a plain row names a shared count: %s", got)
	}
}

// Blind check F4: Tab reaches every row, so the pool of focus handles holds one per listed row and the two
// buttons.
func TestFocusHandlePoolCoversEveryRow(t *testing.T) {
	src := readFile(t, "main.js")
	if !strings.Contains(src, "const FOCUS_HANDLES = MAX_ROWS + 2;") {
		t.Error("main.js must size the focus handle pool as MAX_ROWS + 2")
	}
	if !strings.Contains(src, "i < FOCUS_HANDLES") || strings.Contains(src, "i < 48") {
		t.Error("init must fill the pool with FOCUS_HANDLES handles")
	}
}

// Blind check F5: the row shown with no click gets its file check too, once.
func TestDefaultRowGetsItsFileCheck(t *testing.T) {
	m := runJS(t, `out.fresh = needsFileCheck(skill(), {}, {}); out.known = needsFileCheck(skill(), { "C:/u/.claude/skills/graphify/SKILL.md": false }, {});
out.running = needsFileCheck(skill(), {}, { "C:/u/.claude/skills/graphify/SKILL.md": true });
out.priv = needsFileCheck(skill({ private: true, id: "", path: "" }), {}, {}); out.none = needsFileCheck(null, {}, {});`)
	if !boolean(t, m, "fresh") || boolean(t, m, "known") || boolean(t, m, "running") || boolean(t, m, "priv") || boolean(t, m, "none") {
		t.Errorf("needsFileCheck %v", m)
	}
	src := readFile(t, "main.js")
	full := src[strings.Index(src, "  renderFull(cx)"):strings.Index(src, "  renderColumns()")]
	if !strings.Contains(full, "this.checkFile(sel, cx)") {
		t.Error("renderFull must check the file of the shown row")
	}
	sel := src[strings.Index(src, "  selectSkill(key, cx)"):strings.Index(src, "  // openSkill opens")]
	if !strings.Contains(sel, "this.checkFile(pickSkill(this.list(), key), cx)") {
		t.Error("selectSkill must use the same file check")
	}
}
