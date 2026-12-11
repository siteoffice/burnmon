package rulespanel

// Run B6, turn B6.2: the tests of the Rules panel mod. The pure rules of main.js (the state words, the
// sort, the count line, the error words, the redraw rule, the grid plan) run in node with the real function
// sources cut out of main.js, as the Git mod tests do. Node is started from go test; a test skips when node
// is missing. The class that draws is checked by source, because gpui-kit needs Herdr.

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
var pureFns = []string{"pad2", "fmtExact", "fmtAge", "fill", "firstLine", "stateWord", "stateMark", "stateToken", "sortRules",
	"countLine", "sourceLine", "guardText", "catchesText", "lastCatchText", "wallText", "openSource", "parseReport", "reportProblem",
	"rejectedText", "errorText", "switchArgv", "switchInfo", "stripShown", "stripLines", "switchResult", "runDue", "gridH", "gridPlan", "compactRows", "pickRule", "logLines", "nextSlot", "noticeOf", "viewOpened", "viewerSteps"}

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
const rule = (o) => Object.assign({ id: "r", sentence: "A rule.", kind: "text", source: "C:/x/AGENTS.md", source_line: 3, guards: [], wall: "", term_count: 0,
  state: "by hand", guarded_by: "", catches: { state: "no log", count: 0, last: "", recent: [] }, note: "" }, o || {});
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
	Program      string                 `json:"program"`
	Argv         []string               `json:"argv"`
	TimeoutMS    int                    `json:"timeout_ms"`
	TickMS       int                    `json:"tick_ms"`
	RerunAfterMS int                    `json:"rerun_after_ms"`
	StateWords   map[string]string      `json:"state_words"`
	StateMarks   map[string]string      `json:"state_marks"`
	StateTokens  map[string]string      `json:"state_tokens"`
	Marks        map[string]string      `json:"marks"`
	Grid         struct{ Row, Gap int } `json:"grid"`
	Words        map[string]string      `json:"words"`
}

func loadRules(t *testing.T) modRules {
	t.Helper()
	var r modRules
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatal(err)
	}
	return r
}

// The three state words come from the one word file (rule 15), and each has a mark and a theme colour name
// (A6): a round mark for a calm word, a square mark for the word that asks for a look.
func TestStateWordsMarksAndTokens(t *testing.T) {
	r := loadRules(t)
	for state, word := range statewords.RuleWords {
		if r.StateWords[state] != word {
			t.Errorf("state %q: mod word %q, word file %q", state, r.StateWords[state], word)
		}
	}
	if len(r.StateWords) != len(statewords.RuleWords) || len(r.StateWords) != 4 {
		t.Errorf("mod has %d state words, word file %d, want 4", len(r.StateWords), len(statewords.RuleWords))
	}
	if r.StateMarks["hook missing"] != "square" || r.StateMarks["guarded"] != "round" || r.StateMarks["by hand"] != "round" || r.StateMarks["off"] != "round" {
		t.Errorf("marks %v", r.StateMarks)
	}
	want := map[string]string{"guarded": "state_working", "by hand": "state_idle", "hook missing": "state_needs_you", "off": "state_idle"}
	for s, tok := range want {
		if r.StateTokens[s] != tok {
			t.Errorf("token of %q = %q, want %q", s, r.StateTokens[s], tok)
		}
	}
	var tf struct {
		Tokens map[string]string `json:"tokens"`
	}
	if err := json.Unmarshal([]byte(readFile(t, herdrRoot+"/tokens/znd.json")), &tf); err != nil {
		t.Fatal(err)
	}
	for s, tok := range r.StateTokens {
		if v := tf.Tokens[tok]; v == "" || strings.HasPrefix(v, "#") {
			t.Errorf("state %s: token %q maps to %q, want a colour name of the theme", s, tok, v)
		}
	}
	m := runJS(t, `out.w = stateWord(rules, "hook missing"); out.mark = stateMark(rules, "hook missing"); out.round = stateMark(rules, "guarded");
out.tok = stateToken(rules, "by hand"); out.unknown = stateWord(rules, "odd");`)
	if str(t, m, "w") != "hook missing" || str(t, m, "mark") != r.Marks["square"] || str(t, m, "round") != r.Marks["round"] || str(t, m, "tok") != "state_idle" || str(t, m, "unknown") != "odd" {
		t.Errorf("got %v", m)
	}
}

// The rows sort hook missing first, then by hand, then guarded, and keep the list order inside a state.
func TestSortRules(t *testing.T) {
	m := runJS(t, `const l = [rule({id:"a",state:"guarded"}), rule({id:"b",state:"by hand"}), rule({id:"c",state:"hook missing"}),
 rule({id:"d",state:"guarded"}), rule({id:"e",state:"hook missing"}), rule({id:"f",state:"by hand"})];
out.ids = sortRules(l).map((x) => x.id).join(","); out.before = l.map((x) => x.id).join(",");`)
	if str(t, m, "ids") != "c,e,b,f,a,d" {
		t.Errorf("order %s", str(t, m, "ids"))
	}
	if str(t, m, "before") != "a,b,c,d,e,f" {
		t.Error("sortRules changed its input")
	}
}

func TestCountAndSourceLines(t *testing.T) {
	m := runJS(t, `out.count = countLine(rules, { rules: 12, guarded: 4, by_hand: 7, hook_missing: 1 });
out.source = sourceLine(rules, 12); out.old = sourceLine(rules, 3700);`)
	if got := str(t, m, "count"); got != "12 rules, 4 guarded, 7 by hand, 1 hook missing" {
		t.Errorf("count line %q", got)
	}
	if got := str(t, m, "source"); got != "from znd rules, read 12 s ago" {
		t.Errorf("source line %q", got)
	}
	if got := str(t, m, "old"); got != "from znd rules, read 1 h ago" {
		t.Errorf("source line %q", got)
	}
}

func TestGuardAndCatchesWords(t *testing.T) {
	m := runJS(t, `out.hand = guardText(rules, rule()); out.hook = guardText(rules, rule({ state: "guarded", guarded_by: "land_apply_ask.ps1" }));
out.nolog = catchesText(rules, rule()); out.some = catchesText(rules, rule({ catches: { state: "ok", count: 3, last: "", recent: [] } }));
out.nolast = lastCatchText(rules, rule(), Date.parse("2026-12-09T12:00:00Z"));
out.last = lastCatchText(rules, rule({ catches: { state: "ok", count: 3, last: "2026-12-09T09:00:00Z", recent: [] } }), Date.parse("2026-12-09T12:00:00Z"));`)
	if str(t, m, "hand") != "by hand" || str(t, m, "hook") != "land_apply_ask.ps1" {
		t.Errorf("guard text %v", m)
	}
	if str(t, m, "nolog") != "no log" || str(t, m, "some") != "3" || str(t, m, "nolast") != "" || str(t, m, "last") != "3 h" {
		t.Errorf("catches %v", m)
	}
}

// A wall rule shows its name and the count of terms, never a term (spec step 4).
func TestWallText(t *testing.T) {
	m := runJS(t, `out.none = wallText(rules, rule()); out.wall = wallText(rules, rule({ kind: "wall", wall: "first wall", term_count: 6 }));`)
	if str(t, m, "none") != "" {
		t.Errorf("a rule that is no wall has wall text %q", str(t, m, "none"))
	}
	if got := str(t, m, "wall"); got != "Wall: first wall, 6 terms, never shown" {
		t.Errorf("wall text %q", got)
	}
	if strings.Contains(readFile(t, "main.js"), ".terms") {
		t.Error("main.js reads a terms field")
	}
}

// Open source is off, with its hover, when a rule names no source file (rule 19).
func TestOpenSource(t *testing.T) {
	m := runJS(t, `const none = openSource(rules, rule({ source: "" })); const some = openSource(rules, rule({ source: "C:/ZND/AGENTS.md" }));
const nil = openSource(rules, null);
out.noneOn = none.on; out.noneWhy = none.reason; out.someOn = some.on; out.somePath = some.path; out.nilOn = nil.on;`)
	if boolean(t, m, "noneOn") || str(t, m, "noneWhy") != "no source file for this rule" {
		t.Errorf("no source: %v", m)
	}
	if !boolean(t, m, "someOn") || str(t, m, "somePath") != "C:/ZND/AGENTS.md" {
		t.Errorf("source: %v", m)
	}
	if boolean(t, m, "nilOn") {
		t.Error("Open source is on with no rule selected")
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
	if got := str(t, m, "e1"); got != "znd rules could not read: cannot read" {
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
	m := runJS(t, `const ok = parseReport(rules, JSON.stringify({ schema: 1, rules: [], counts: {}, rules_file_error: { file: "C:/d/rules.json", message: "rules.json is not valid JSON" } }));
const bad = parseReport(rules, "{no"); const empty = parseReport(rules, "");
out.okDoc = !!ok.doc; out.okErr = ok.err; out.badDoc = !!bad.doc; out.badErr = bad.err; out.emptyErr = empty.err;
out.problem = reportProblem(rules, ok.doc); out.none = reportProblem(rules, { rules: [] });`)
	if !boolean(t, m, "okDoc") || str(t, m, "okErr") != "" || boolean(t, m, "badDoc") || str(t, m, "badErr") == "" || str(t, m, "emptyErr") == "" {
		t.Errorf("parse %v", m)
	}
	if got := str(t, m, "problem"); got != "rules.json is not valid JSON: C:/d/rules.json" {
		t.Errorf("problem %q", got)
	}
	if str(t, m, "none") != "" {
		t.Error("a clean report has a problem")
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

func TestPickRule(t *testing.T) {
	m := runJS(t, `const l = [rule({id:"a"}), rule({id:"b"})];
out.sel = pickRule(l, "b").id; out.first = pickRule(l, "zz").id; out.empty = pickRule([], "a") === null;`)
	if str(t, m, "sel") != "b" || str(t, m, "first") != "a" || !boolean(t, m, "empty") {
		t.Errorf("pick %v", m)
	}
}

func TestLogLines(t *testing.T) {
	m := runJS(t, `out.lines = logLines(rules, { log: { looked: [{ path: "C:/p/.groundwork/agent-log.ndjson", exists: true, last_line: "2026-11-12T08:30:00Z" }, { path: "C:/q/x.ndjson", exists: false, last_line: "" }] } }).join("|");
out.none = logLines(rules, { log: { looked: [] } }).join("|");`)
	want := "no log: looked at C:/p/.groundwork/agent-log.ndjson, last line 2026-11-12T08:30:00Z|no log: looked at C:/q/x.ndjson, file not found"
	if got := str(t, m, "lines"); got != want {
		t.Errorf("log lines %q", got)
	}
	if got := str(t, m, "none"); got != "no log: no log path was looked at" {
		t.Errorf("no path: %q", got)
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
	src := readFile(t, "main.js")
	for _, need := range []string{"gridPlan(r, compactRows(r,", "plan[1].height", "r.grid.row"} {
		if !strings.Contains(src, need) {
			t.Errorf("renderCompact lacks %q", need)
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
}

// The mod starts only znd, with the argument lists of rules.json (the read and the switch, run B31), and
// writes no file.
func TestRunsOnlyZndRulesJSON(t *testing.T) {
	r := loadRules(t)
	if r.Program != "znd" || strings.Join(r.Argv, " ") != "rules --json" {
		t.Errorf("program %q argv %v", r.Program, r.Argv)
	}
	src := readFile(t, "main.js")
	if n := strings.Count(src, "exec("); n != 2 {
		t.Errorf("main.js calls exec %d times, want 2 (the read and the switch)", n)
	}
	if !strings.Contains(src, "exec(PROGRAM, rules.argv") || !strings.Contains(src, "exec(PROGRAM, switchArgv(rules, verb, id, flag)") {
		t.Error("exec must run PROGRAM with an argv of rules.json")
	}
	for _, bad := range []string{"writeTextFile", "writeFile", "appendFile", "rmFile", "removeFile", "child_process", "spawn(\"", "shell"} {
		if strings.Contains(src, bad) {
			t.Errorf("main.js names %s", bad)
		}
	}
	if !strings.Contains(src, `import { View, div } from "gpui-kit";`) || !strings.Contains(src, `import { v_flex, h_flex, ScrollHandle } from "gpui-base";`) {
		t.Error("View and div come from gpui-kit, the flex helpers from gpui-base")
	}
}

// The source of the draw code: a single click selects, Open source goes through pane.split into the viewer,
// Back is at the top left and the mouse back button acts window-wide (rules 13, 14, 19).
func TestFullViewSource(t *testing.T) {
	src := readFile(t, "main.js")
	for _, need := range []string{`.on_click((e, cx2) => this.selectRule(`, `this.openInViewer("znd-viewer", s.path)`, `run("pane.split", { direction: "right", mod: mod, props: { file: file } })`,
		`.on_mouse_down("back", () => this.back())`, `.on_window_mouse_up("back", () => this.back())`, `"rules-back"`, `"rules-open-source"`} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	// Rule A5 is lifted for the own rules (run B31): Disable and Enable work like the Skills buttons.
	for _, need := range []string{`"rules-disable"`, `"rules-enable"`, `"rules-confirm"`, `"rules-cancel"`, `"--dry-run"`, `"--yes"`} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	// The five looks of rule 19 on every button, and the keyboard.
	for _, need := range []string{".hover((s)", ".active((s)", ".focus((s)", `e.keystroke === "enter"`, "button_off_opacity"} {
		if !strings.Contains(src, need) {
			t.Errorf("button lacks %q", need)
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
	for _, line := range []string{"runs: znd rules --json, znd rules disable, znd rules enable\n", "acts: yes\n"} {
		if !strings.Contains(r, "\n"+line) {
			t.Errorf("RECIPE.md lacks the line %q", strings.TrimSpace(line))
		}
	}
	if strings.ContainsRune(r, '\u2014') {
		t.Error("RECIPE.md holds an em dash")
	}
	for _, f := range []string{"main.js", "rules.json", "RECIPE.md", "mod.json", "rules_test.go", "doc.go"} {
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
	order := []string{}
	for _, e := range rail.Rail {
		order = append(order, e.ID)
		if e.ID == "rules" && (e.Child != "panel-rules" || e.Mod != "rules" || e.Centre != "rules") {
			t.Errorf("rail entry rules = %+v", e)
		}
	}
	if got := strings.Join(order, ","); got != "waits,run,review,git,burn,files,skills,rules,machine,plan,pass,divider,world,theme,settings" {
		t.Errorf("rail order changed: %s", got)
	}
	if _, ok := rail.Soon["rules"]; ok {
		t.Error("soon still names rules")
	}
	layout := readFile(t, herdrRoot+"/layouts/groundwork.json")
	for _, need := range []string{`"id": "panel-rules"`, `"mod": "rules", "props": { "view": "panel" }`, `"id": "rules"`, `"mod": "rules", "props": { "view": "rules" }`} {
		if !strings.Contains(layout, need) {
			t.Errorf("layout lacks %s", need)
		}
	}
	// The centre block sits after burn and git, the panel block after panel-git.
	if strings.Index(layout, `"id": "rules"`) < strings.Index(layout, `"id": "burn"`) {
		t.Error("the centre block rules must come after burn")
	}
	cat := readFile(t, herdrRoot+"/catalog.json")
	for _, need := range []string{`"id": "rules"`, `"needs": ["groundwork-layout", "znd", "znd-viewer"]`, `"recommends": []`, `"recipe": "herdr-app/mods/rules/RECIPE.md"`, `"view": "rules"`} {
		if !strings.Contains(cat, need) {
			t.Errorf("catalog lacks %s", need)
		}
	}
	for _, mod := range []string{"burn", "next-move", "station"} {
		if !strings.Contains(readFile(t, herdrRoot+"/mods/"+mod+"/main.js"), `["terminals", "settings", "burn", "git", "rules", "skills", "machine", "files", "run", "world"]`) {
			t.Errorf("%s keptView does not know the rules view", mod)
		}
	}
	// Back knows the same views as the other mods, the world view included, and never its own (F7).
	if !strings.Contains(readFile(t, "main.js"), `["terminals", "settings", "burn", "git", "skills", "machine", "files", "run", "world"].indexOf(v)`) {
		t.Error("Back must know the views it can return to, world included, and not rules")
	}
	if !regexp.MustCompile(`child === "world"[\s\S]{0,120}layout\.select", \{ stack: "body", child: "world"`).MatchString(readFile(t, "main.js")) {
		t.Error("Back to the world view must select the body child world")
	}
}

// F1: a failed run after a good run keeps the old rules but shows the error, and the age stays the age of
// the last good read. A good run clears the error.
func TestFailedRunAfterGoodRunShowsTheError(t *testing.T) {
	m := runJS(t, `const good = JSON.stringify({ schema: 1, rules: [rule({id:"a"})], counts: { rules: 1 } });
const s1 = nextSlot(rules, { doc: null, err: "", atMs: 0, endMs: 0, running: true }, { code: 0, stdout: good }, 1000);
const s2 = nextSlot(rules, s1, { code: -1, stdout: "", stderr: "program not found", rejected: true }, 5000);
const s3 = nextSlot(rules, s2, { code: 1, stdout: "", stderr: "cannot read" }, 9000);
const s4 = nextSlot(rules, s3, { code: 0, stdout: good }, 70000);
out.s1 = [s1.err, s1.atMs, s1.endMs, s1.running, !!s1.doc];
out.s2 = [s2.err, s2.atMs, s2.endMs, s2.running, !!s2.doc];
out.s3 = [s3.err, s3.atMs, s3.endMs];
out.s4 = [s4.err, s4.atMs, s4.endMs];
out.n2 = noticeOf(rules, s2).head; out.n1 = noticeOf(rules, s1); out.n0 = noticeOf(rules, null).head;`)
	j := func(k string) string { b, _ := json.Marshal(m[k]); return string(b) }
	if j("s1") != `["",1000,1000,false,true]` {
		t.Errorf("good run %s", j("s1"))
	}
	if !strings.HasPrefix(j("s2"), `["znd not found; install it from the catalog: program not found",1000,5000,false,true]`) {
		t.Errorf("a failed run must keep doc and atMs, move endMs: %s", j("s2"))
	}
	if !strings.HasPrefix(j("s3"), `["znd rules could not read: cannot read",1000,9000]`) {
		t.Errorf("second failure %s", j("s3"))
	}
	if j("s4") != `["",70000,70000]` {
		t.Errorf("a good run clears the error: %s", j("s4"))
	}
	if got := str(t, m, "n2"); got != "znd not found; install it from the catalog: program not found" {
		t.Errorf("the notice must show the error with a report held: %q", got)
	}
	if m["n1"] != nil {
		t.Errorf("a good report with rules has no notice: %v", m["n1"])
	}
	if got := str(t, m, "n0"); got != loadRules(t).Words["reading"] {
		t.Errorf("no slot reads %q", got)
	}
}

// viewer_helper (run B26, step 8): the viewer opens beside a terminal. A centre view that covers the terminals
// is kept in znd.view.before and Terminals show first; with the terminals showing nothing changes.
func TestViewerStepsShowTerminalsFirst(t *testing.T) {
	m := runJS(t, `out.a = viewerSteps("terminals"); out.b = viewerSteps("rules"); out.c = viewerSteps(undefined); out.d = viewerSteps("world");`)
	want := map[string]string{"a": `{"before":"","terminals":false}`, "b": `{"before":"rules","terminals":true}`,
		"c": `{"before":"","terminals":false}`, "d": `{"before":"world","terminals":true}`}
	for k, w := range want {
		b, _ := json.Marshal(m[k])
		if got := string(b); got != w {
			t.Errorf("%s = %s, want %s", k, got, w)
		}
	}
	src := readFile(t, "main.js")
	open := src[strings.Index(src, "  openSource(rule)"):strings.Index(src, "  openInViewer(")]
	if !strings.Contains(open, "this.openInViewer(") || strings.Contains(open, `run("pane.split"`) {
		t.Error("Open source must go through openInViewer, not call pane.split itself")
	}
	if !regexp.MustCompile(`openInViewer\([\s\S]{0,400}"znd.view.before"[\s\S]{0,400}pane\.split`).MatchString(src) {
		t.Error("openInViewer must keep the view in znd.view.before and show Terminals before pane.split")
	}
}

// F2: a run starts when the full view opens (the view value turns to rules), not only when the mod loads.
// The compact panel shows while the panel column holds Rules (run B26: a panel reads only while it shows).
func TestViewOpeningAsksForARun(t *testing.T) {
	m := runJS(t, `out.a = viewOpened("rules", "terminals", false); out.b = viewOpened("rules", "rules", false);
out.c = viewOpened("rules", "rules", true); out.d = viewOpened("rules", "terminals", true);
out.e = viewOpened("panel", "terminals", false, "rules"); out.f = viewOpened("panel", "burn", true, "rules");
out.g = viewOpened("panel", "terminals", false, "waits"); out.h = viewOpened("panel", "terminals", true, "git");`)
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
