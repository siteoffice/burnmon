package runpanel

// Run B9, turn B9.7: the tests of the Run mod. The pure rules of main.js (the counts, the rows, the states of the
// buttons, the argument lists, the notices, the redraw rule) run in node with the real function sources cut out of
// main.js, as the Plan and Hub pass mod tests do. Node is started from go test; a test skips when node is missing.
// The class that draws is checked by source, because gpui-kit needs Herdr. Every fixture holds made-up project
// names and titles.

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
var pureFns = []string{"pad2", "fmtExact", "fmtAge", "fill", "firstLine", "lastPart", "parseDoc", "rejectedText", "errorText", "failText",
	"isSetup", "isBusy", "runDue", "nextSlot", "acceptAnswer", "rowState", "rowsOf", "countsOf", "countLine", "runnerLine", "compactRows",
	"emptyText", "detailRows", "textState", "projectsOf", "quickState", "startState", "openState", "argvOf", "confirmText", "actNotice",
	"viewerSteps", "viewOpened", "gridH", "keepSelection", "refusalReason", "noProjectText"}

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
const VIEW = "run";
const NOW = new Date(2026, 11, 11, 12, 0, 0).getTime();
const SPEC = "C:\\hub\\05_docs\\superpowers\\specs\\2026-12-11-kettle.md";
const READY = { path: SPEC, title: "Kettle spec", project: "kettle", age: 600 };
const READY2 = { path: "C:\\hub\\05_docs\\superpowers\\specs\\2026-12-10-lamp.md", title: "Lamp spec", project: "lamp", age: 90 };
const WORK = { project: "kettle", slug: "brew", title: "Brew the kettle", age: 120, stage: "sprint", status: "running", gate: "gate:kettle:accept", gate_status: "pending", spec_path: SPEC };
const NEEDS = { project: "lamp", slug: "glow", title: "Glow the lamp", age: 900, stage: "spec", status: "awaiting-owner", gate: "gate:lamp:spec", gate_status: "awaiting-owner", spec_path: "" };
const doc = (o) => Object.assign({ source: "Foreman at C:\\hub", runner: "on", ready: [READY, READY2], flows: [WORK, NEEDS] }, o || {});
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

func j(m map[string]interface{}, k string) string { b, _ := json.Marshal(m[k]); return string(b) }

func same(t *testing.T, m map[string]interface{}, k, want string) {
	t.Helper()
	if got := j(m, k); got != want {
		t.Errorf("%s = %s, want %s", k, got, want)
	}
}

// Spec scope step 8 and rule 15: the four state words come from the one word file, and every token the mod names
// exists in the ZND token file.
func TestWordsAndTokensAreTheOneFile(t *testing.T) {
	var r struct {
		StateWords  map[string]string `json:"state_words"`
		StateTokens map[string]string `json:"state_tokens"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{"not built", "built", "working", "needs you", "done"} {
		if r.StateWords[w] != w {
			t.Errorf("state word %q reads %q in rules.json", w, r.StateWords[w])
		}
	}
	if statewords.Word("blocked") != r.StateWords["needs you"] {
		t.Errorf("the word file reads blocked %q", statewords.Word("blocked"))
	}
	if len(r.StateWords) != 5 {
		t.Errorf("%d state words, want 5", len(r.StateWords))
	}
	var tf struct {
		Tokens map[string]string `json:"tokens"`
	}
	if err := json.Unmarshal([]byte(readFile(t, herdrRoot+"/tokens/znd.json")), &tf); err != nil {
		t.Fatal(err)
	}
	for w, tok := range r.StateTokens {
		if _, ok := tf.Tokens[tok]; !ok {
			t.Errorf("state %q names the token %q, which znd.json lacks", w, tok)
		}
	}
	src := readFile(t, "main.js")
	for _, m := range regexp.MustCompile(`(?:this\.tok\(|, \d+, )"([a-z_]+)"\)`).FindAllStringSubmatch(src, -1) {
		if _, ok := tf.Tokens[m[1]]; !ok && m[1] != "text" {
			t.Errorf("main.js names the token %q, which znd.json lacks", m[1])
		}
	}
}

func TestRowsSortNeedsYouFirstAndUseTheStateWords(t *testing.T) {
	m := runJS(t, `
const l = rowsOf(rules, doc(), NOW, NOW);
out.flows = l.flows.map((r) => [r.word, r.project]);
out.ready = l.ready.map((r) => [r.word, r.project, r.title]);
out.counts = countsOf(rules, l);
out.tokens = [l.ready[0].token, l.flows[0].token, l.flows[1].token];
`)
	same(t, m, "flows", `[["needs you","lamp"],["working","kettle"]]`)
	same(t, m, "ready", `[["not built","kettle","Kettle spec"],["not built","lamp","Lamp spec"]]`)
	same(t, m, "counts", `{"needs":1,"ready":2,"working":1}`)
	same(t, m, "tokens", `["state_idle","state_needs_you","state_working"]`)
}

func TestCountLineNamesTheSourceTheAgeAndTheThreeCounts(t *testing.T) {
	m := runJS(t, `
const l = rowsOf(rules, doc(), NOW - 12000, NOW);
const c = countLine(rules, doc(), l, NOW - 12000, NOW);
out.text = c.text; out.hover = c.hover.indexOf("read at 2026-12-11") === 0;
out.aged = l.ready[0].age;
`)
	same(t, m, "text", `"Foreman at C:\\hub, read 12 s ago. 2 not built, 1 working, 1 needs you"`)
	same(t, m, "hover", `true`)
	same(t, m, "aged", `612`)
}

func TestCompactShowsTheTopThreeRowsNeedsYouFirstAndTheRunnerWhenPaused(t *testing.T) {
	m := runJS(t, `
const l = rowsOf(rules, doc({ runner: "paused" }), NOW, NOW);
out.top = compactRows(rules, l).map((r) => r.word);
out.paused = runnerLine(rules, doc({ runner: "paused" }));
out.on = runnerLine(rules, doc());
out.unknown = runnerLine(rules, doc({ runner: "unknown" }));
`)
	same(t, m, "top", `["needs you","not built","not built"]`)
	same(t, m, "paused", `"Foreman's runner is paused: the sprint starts after you resume it"`)
	same(t, m, "on", `""`)
}

func TestTheDetailNamesTheRunnerAndTheStop(t *testing.T) {
	m := runJS(t, `
const l = rowsOf(rules, doc({ runner: "paused" }), NOW, NOW);
const needs = l.flows[0];
out.plain = detailRows(rules, needs, doc({ runner: "paused" }), null, NOW).map((r) => r[1]);
out.stopped = detailRows(rules, needs, doc(), { line: "stopped: the chain stopped at the spec gate" }, NOW).map((r) => r[1]);
out.none = detailRows(rules, null, doc(), null, NOW);
out.ready = detailRows(rules, l.ready[0], doc(), null, NOW).map((r) => r[0]);
`)
	plain, _ := m["plain"].([]interface{})
	if len(plain) == 0 || plain[len(plain)-1] != "Foreman's runner is paused: the sprint starts after you resume it" {
		t.Errorf("a paused runner is the last line of the detail: %v", plain)
	}
	if !strings.Contains(j(m, "stopped"), "Foreman stopped the chain: stopped: the chain stopped at the spec gate") {
		t.Errorf("the stop is named: %s", j(m, "stopped"))
	}
	if !strings.Contains(j(m, "plain"), "waits on your decision") {
		t.Errorf("a needs you flow says what it waits for: %s", j(m, "plain"))
	}
	if !strings.Contains(j(m, "none"), "No row selected") {
		t.Errorf("empty detail = %s", j(m, "none"))
	}
	if strings.Contains(j(m, "ready"), "STAGE") {
		t.Errorf("a ready spec has no stage: %s", j(m, "ready"))
	}
}

func TestQuickJobIsOffUntilTheTextIsValid(t *testing.T) {
	m := runJS(t, `
const q = (text, project, extra) => quickState(rules, Object.assign({ setup: false, busy: false, project: project === undefined ? "kettle" : project, text: text }, extra || {}));
out.ok = q("fix the label");
out.empty = q("");
out.long = q("x".repeat(201));
out.max = q("x".repeat(200));
out.newline = q("two\nlines");
out.tick = q("run `+"`"+`x`+"`"+`");
out.nonascii = q("caf\u00e9");
out.noproject = q("fix", "");
out.setup = q("fix", "kettle", { setup: true });
out.busy = q("fix", "kettle", { busy: true });
out.left = [textState(rules, "").left, textState(rules, "abc").left, textState(rules, "x".repeat(201)).left];
`)
	same(t, m, "ok", `{"on":true,"reason":""}`)
	for k, reason := range map[string]string{"empty": "write one line first", "long": "over 200 characters", "newline": "printable ASCII", "tick": "backtick",
		"nonascii": "printable ASCII", "noproject": "No project", "setup": "Foreman is not set up", "busy": "a call is going"} {
		got := j(m, k)
		if !strings.Contains(got, `"on":false`) || !strings.Contains(got, reason) {
			t.Errorf("%s = %s, want off with %q", k, got, reason)
		}
	}
	same(t, m, "max", `{"on":true,"reason":""}`)
	same(t, m, "left", `[200,197,-1]`)
}

func TestStartFlowIsOnForASelectedReadySpecOnly(t *testing.T) {
	m := runJS(t, `
const l = rowsOf(rules, doc(), NOW, NOW);
out.ready = startState(rules, { setup: false, busy: false, row: l.ready[0] });
out.none = startState(rules, { setup: false, busy: false, row: null });
out.flow = startState(rules, { setup: false, busy: false, row: l.flows[0] });
out.setup = startState(rules, { setup: true, busy: false, row: l.ready[0] });
out.openReady = openState(rules, l.ready[0]);
out.openFlowNoSpec = openState(rules, l.flows[0]);
out.openNone = openState(rules, null);
out.openFlow = openState(rules, l.flows[1]);
`)
	same(t, m, "ready", `{"on":true,"reason":""}`)
	if !strings.Contains(j(m, "none"), "select a spec that is not built first") || !strings.Contains(j(m, "flow"), `"on":false`) || !strings.Contains(j(m, "setup"), "Foreman is not set up") {
		t.Errorf("none %s flow %s setup %s", j(m, "none"), j(m, "flow"), j(m, "setup"))
	}
	same(t, m, "openReady", `{"on":true,"reason":""}`)
	same(t, m, "openFlow", `{"on":true,"reason":""}`)
	for _, k := range []string{"openFlowNoSpec", "openNone"} {
		if !strings.Contains(j(m, k), "no spec file for this row") {
			t.Errorf("%s = %s", k, j(m, k))
		}
	}
}

// The first press runs the call with --dry-run, Confirm the same call with --yes, and the text goes into one
// argument with the project, never into a command string.
func TestTheFirstPressIsADryRunAndConfirmIsTheSameCallWithYes(t *testing.T) {
	m := runJS(t, `
const p = { project: "kettle", text: "fix the label" };
out.dry = argvOf("quick", "--dry-run", p);
out.yes = argvOf("quick", "--yes", p);
out.startDry = argvOf("start", "--dry-run", { spec: SPEC });
out.startYes = argvOf("start", "--yes", { spec: SPEC });
out.list = rules.argv;
`)
	same(t, m, "dry", `["run","quick","--project","kettle","--text","fix the label","--dry-run"]`)
	same(t, m, "yes", `["run","quick","--project","kettle","--text","fix the label","--yes"]`)
	same(t, m, "startDry", `["run","start","--spec","C:\\hub\\05_docs\\superpowers\\specs\\2026-12-11-kettle.md","--dry-run"]`)
	same(t, m, "startYes", `["run","start","--spec","C:\\hub\\05_docs\\superpowers\\specs\\2026-12-11-kettle.md","--yes"]`)
	same(t, m, "list", `["run","list","--json"]`)
	src := readFile(t, "main.js")
	press := src[strings.Index(src, "  press(kind, p, cx) {"):]
	press = press[:strings.Index(press, "\n  }\n")]
	confirm := src[strings.Index(src, "  confirmAct(cx) {"):]
	confirm = confirm[:strings.Index(confirm, "\n  }\n")]
	if !strings.Contains(press, `argvOf(kind, "--dry-run", p)`) || strings.Contains(press, `"--yes"`) {
		t.Error("the first press runs --dry-run and never --yes")
	}
	if !strings.Contains(confirm, `argvOf(c.kind, "--yes", c.p)`) || strings.Contains(confirm, `"--dry-run"`) {
		t.Error("Confirm runs the same call (the same p) with --yes")
	}
}

func TestTheConfirmStripShowsForemansOutputAndSaysConfirmApproves(t *testing.T) {
	m := runJS(t, `
out.quick = confirmText(rules, "quick", "kettle", { spec: SPEC, spec_text: "# Quick job\nfix it", steps: ["write the spec", "create the flow"] });
out.start = confirmText(rules, "start", "", { spec: SPEC, steps: ["create the flow"] });
out.empty = confirmText(rules, "quick", "kettle", null);
`)
	q, _ := m["quick"].(map[string]interface{})
	if !strings.Contains(q["question"].(string), "approves its spec") || !strings.Contains(q["question"].(string), "kettle") {
		t.Errorf("question = %v", q["question"])
	}
	if q["steps"] != "Foreman would: write the spec; create the flow" || !strings.HasPrefix(q["spec"].(string), "spec: C:") || q["hover"] != "# Quick job\nfix it" {
		t.Errorf("quick strip = %v", q)
	}
	if !strings.Contains(j(m, "start"), "approves its spec") {
		t.Errorf("start strip = %s", j(m, "start"))
	}
	if !strings.Contains(j(m, "empty"), "Foreman printed no steps") {
		t.Errorf("empty strip = %s", j(m, "empty"))
	}
}

func TestNoticesPerExitCode(t *testing.T) {
	m := runJS(t, `
const n = (code, stderr, kind, runner) => actNotice(rules, kind || "quick", { code: code, stdout: "", stderr: stderr || "" }, runner || "on");
out.ok = n(0);
out.okStart = n(0, "", "start");
out.okPaused = n(0, "", "quick", "paused");
out.refused = n(1, "refused: the project x has an active sprint (s)\nmore");
out.stopped = n(4, "stopped: the chain stopped at gate");
out.five = n(5, "python not found; Foreman needs Python 3.8 or later");
out.noRoot = n(5, "foreman_root is not set in burnmon.json");
out.rejected = actNotice(rules, "quick", { code: -1, stdout: "", stderr: "znd not found", rejected: true }, "on");
out.setup = [isSetup({ code: 5 }), isSetup({ code: 1 }), isSetup({ code: -1, rejected: true })];
`)
	if !strings.Contains(j(m, "ok"), `"ok":true`) || !strings.Contains(j(m, "ok"), `"refresh":true`) || !strings.Contains(j(m, "ok"), "Quick job started") {
		t.Errorf("ok = %s", j(m, "ok"))
	}
	if !strings.Contains(j(m, "okStart"), "Flow started") || !strings.Contains(j(m, "okPaused"), "runner is paused") {
		t.Errorf("okStart %s okPaused %s", j(m, "okStart"), j(m, "okPaused"))
	}
	if r := j(m, "refused"); !strings.Contains(r, "Foreman refused: the project x has an active sprint (s)") || strings.Contains(r, "more") || !strings.Contains(r, `"refresh":false`) {
		t.Errorf("refused = %s", r)
	}
	if r := j(m, "stopped"); !strings.Contains(r, "Foreman stopped the chain") || !strings.Contains(r, `"refresh":true`) || !strings.Contains(r, `"stop":"stopped: the chain stopped at gate"`) {
		t.Errorf("a stopped chain keeps the flow and names the stop: %s", r)
	}
	if !strings.Contains(j(m, "five"), "python not found; Foreman needs Python 3.8 or later") || !strings.Contains(j(m, "noRoot"), "Foreman is not set up: set foreman_root in burnmon.json") {
		t.Errorf("five %s noRoot %s", j(m, "five"), j(m, "noRoot"))
	}
	if !strings.Contains(j(m, "rejected"), "znd not found; install it from the catalog") {
		t.Errorf("rejected = %s", j(m, "rejected"))
	}
	same(t, m, "setup", `[true,false,false]`)
}

func TestProjectChipsStartWithTheSpaceThenTheListedProjects(t *testing.T) {
	m := runJS(t, `
out.chips = projectsOf(rules, "burnmon", doc());
out.dup = projectsOf(rules, "kettle", doc());
out.none = projectsOf(rules, "", null);
out.bad = projectsOf(rules, "a b", doc({ ready: [{ path: "x", project: ".." }], flows: [] }));
out.cap = projectsOf(rules, "p0", doc({ ready: [1,2,3,4,5,6,7,8].map((n) => ({ path: "x" + n, project: "p" + n })), flows: [] })).length;
`)
	same(t, m, "chips", `["burnmon","kettle","lamp"]`)
	same(t, m, "dup", `["kettle","lamp"]`)
	same(t, m, "none", `[]`)
	same(t, m, "bad", `[]`)
	same(t, m, "cap", `6`)
}

func TestTheListIsReadOnOpenThenThirtySecondsAfterTheLastReadEnded(t *testing.T) {
	m := runJS(t, `
out.first = runDue(rules, null, NOW);
out.busy = runDue(rules, { running: true, startMs: NOW - 1000, endMs: 0 }, NOW);
out.stale = runDue(rules, { running: true, startMs: NOW - 3 * rules.act_timeout_ms, endMs: 0 }, NOW);
out.young = runDue(rules, { running: false, endMs: NOW - 29000 }, NOW);
out.due = runDue(rules, { running: false, endMs: NOW - 30000 }, NOW);
out.rerun = rules.rerun_ms;
`)
	same(t, m, "first", `true`)
	same(t, m, "busy", `false`)
	same(t, m, "stale", `true`)
	same(t, m, "young", `false`)
	same(t, m, "due", `true`)
	same(t, m, "rerun", `30000`)
}

func TestAnAnswerThatStartedEarlierNeverOverwritesALaterOneAndAFailedReadKeepsTheDocument(t *testing.T) {
	m := runJS(t, `
out.later = acceptAnswer(100, 200);
out.earlier = acceptAnswer(200, 100);
const good = nextSlot(rules, null, { code: 0, stdout: JSON.stringify(doc()), stderr: "" }, NOW);
const bad = nextSlot(rules, good, { code: 1, stdout: "", stderr: "boom" }, NOW + 40000);
const junk = nextSlot(rules, good, { code: 0, stdout: "not json", stderr: "" }, NOW + 40000);
const five = nextSlot(rules, null, { code: 5, stdout: "", stderr: "foreman_root is not set in burnmon.json" }, NOW);
out.good = [!!good.doc, good.atMs === NOW, good.err];
out.bad = [!!bad.doc, bad.atMs === NOW, bad.err, bad.endMs === NOW + 40000, bad.setup];
out.junk = [!!junk.doc, junk.err];
out.five = [five.doc === null, five.setup, five.err];
`)
	same(t, m, "later", `true`)
	same(t, m, "earlier", `false`)
	same(t, m, "good", `[true,true,""]`)
	same(t, m, "bad", `[true,true,"Foreman refused: boom",true,false]`)
	same(t, m, "junk", `[true,"znd printed a document this panel cannot read"]`)
	same(t, m, "five", `[true,true,"Foreman is not set up: set foreman_root in burnmon.json"]`)
}

func TestSelectionSurvivesARedrawOnlyWhenItsRowStillExists(t *testing.T) {
	m := runJS(t, `
const l = rowsOf(rules, doc(), NOW, NOW);
out.kept = keepSelection({ key: l.ready[0].key }, l);
const gone = "ready|C:\\gone.md"; out.gone = keepSelection({ key: gone }, l);
out.none = keepSelection(null, l);
`)
	if !strings.Contains(j(m, "kept"), "ready|C:") {
		t.Errorf("kept = %s", j(m, "kept"))
	}
	same(t, m, "gone", `null`)
	same(t, m, "none", `null`)
}

func TestEmptyStateUsesTheSpecWords(t *testing.T) {
	m := runJS(t, `
out.empty = emptyText(rules, doc({ ready: [], flows: [] }), rowsOf(rules, doc({ ready: [], flows: [] }), NOW, NOW));
out.full = emptyText(rules, doc(), rowsOf(rules, doc(), NOW, NOW));
out.nodoc = emptyText(rules, null, { ready: [], flows: [] });
`)
	same(t, m, "empty", `"Every approved spec is built"`)
	same(t, m, "full", `""`)
	same(t, m, "nodoc", `""`)
}

func TestRulesListOnlyTheRunListCommandAndTheTwoReads(t *testing.T) {
	var r struct {
		Program  string            `json:"program"`
		Argv     []string          `json:"argv"`
		RerunMs  int               `json:"rerun_ms"`
		Reads    []string          `json:"reads"`
		Commands []string          `json:"herdr_commands"`
		FootRows int               `json:"foot_rows"`
		RowPx    int               `json:"row_px"`
		MaxText  struct{ Max int } `json:"text"`
		MaxChips int               `json:"max_chips"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatal(err)
	}
	if r.Program != "znd" || strings.Join(r.Argv, " ") != "run list --json" {
		t.Errorf("program %q argv %v", r.Program, r.Argv)
	}
	if strings.Join(r.Reads, ",") != "catalog.json,tokens/znd.json" || strings.Join(r.Commands, ",") != "pane.split,pane.close" {
		t.Errorf("reads %v commands %v", r.Reads, r.Commands)
	}
	if r.RerunMs != 30000 || r.FootRows != 6 || r.RowPx%30 != 0 || r.MaxText.Max != 200 || r.MaxChips != 6 {
		t.Errorf("rerun %d foot rows %d row_px %d text max %d chips %d", r.RerunMs, r.FootRows, r.RowPx, r.MaxText.Max, r.MaxChips)
	}
	// The recipe fixes the three commands the mod may run; the two acting ones are named in main.js only through argvOf.
	recipe := readFile(t, "RECIPE.md")
	if !strings.Contains(recipe, "\nruns: znd run list --json, znd run start, znd run quick\n") || !strings.Contains(recipe, "\nacts: yes\n") {
		t.Error("RECIPE.md lacks the fixed runs and acts lines")
	}
	src := readFile(t, "main.js")
	for _, m := range regexp.MustCompile(`argvOf\("([a-z]+)"`).FindAllStringSubmatch(src, -1) {
		if m[1] != "start" && m[1] != "quick" {
			t.Errorf("argvOf(%q): only start and quick act", m[1])
		}
	}
}

// The mod starts one program, writes no file, makes no network call and keeps the text and the titles out of every
// shared value, log and other mod (spec security review: privacy).
func TestModRunsOnlyZndAndSharesNoText(t *testing.T) {
	src := readFile(t, "main.js")
	if n := strings.Count(src, "exec("); n != 1 {
		t.Errorf("main.js calls exec %d times, want 1 (the one znd helper)", n)
	}
	if !strings.Contains(src, "exec(PROGRAM, argv") || !strings.Contains(src, `const PROGRAM = "znd"`) {
		t.Error("the only program is znd")
	}
	for _, bad := range []string{"writeTextFile", "writeFile", "fetch(", "http", "XMLHttpRequest", "WebSocket", "child_process"} {
		if strings.Contains(src, bad) {
			t.Errorf("main.js holds %q: the mod writes no file and makes no network call", bad)
		}
	}
	for _, m := range regexp.MustCompile(`setShared\(([^,)]+)`).FindAllStringSubmatch(src, -1) {
		if m[1] != `"znd.view"` && m[1] != `"znd.view.before"` {
			t.Errorf("setShared(%s ...): only the view names may be shared, never a text or a title", m[1])
		}
	}
	for _, line := range strings.Split(src, "\n") {
		if strings.Contains(line, "console.log") && !strings.Contains(line, "znd token missing") {
			t.Errorf("a log line may name a text or a title: %s", line)
		}
	}
	if !strings.Contains(src, `run("pane.split", { direction: "right", mod: "znd-viewer"`) {
		t.Error("Open spec runs pane.split with the viewer, direction right")
	}
}

func TestModDrawsOnlyWhileItsViewShowsAndHasBackAndTheFiveLooks(t *testing.T) {
	src := readFile(t, "main.js")
	for _, need := range []string{"viewOpened(", "this.wasShown", `on_mouse_down("back"`, `on_window_mouse_up("back"`, `.hover(`, `.active(`, `.focus(`,
		"button_off_opacity", `keystroke === "escape"`, `keystroke === "enter"`, "checking()", "acceptAnswer(", "keepSelection(", "w.back"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	tick := src[strings.Index(src, "startTimer(cx)"):]
	tick = tick[:strings.Index(tick, "\n  }\n")]
	if !strings.Contains(tick, "if (!this.wasShown) return") || !strings.Contains(tick, "w.visible === false") {
		t.Error("the timer must skip a tick while the view is hidden or the window is hidden (on-demand rule)")
	}
	for _, bad := range []string{"overflow_x_scrollbar", "overflow_scroll("} {
		if strings.Contains(src, bad) {
			t.Errorf("main.js holds %q: the page never scrolls and has no horizontal bar", bad)
		}
	}
	if strings.Contains(src, "on_double_click") {
		t.Error("rule 13: a single click selects; no double click")
	}
}

// The full view has the head row, the body and a foot strip of exactly six grid rows with the quick job bar in it
// (addendum step 6), and the confirm strip never changes the strip's size (rule 6).
func TestFullViewHasHeadBodyAndAFootStripOfSixRowsWithTheQuickJobBar(t *testing.T) {
	src := readFile(t, "main.js")
	full := src[strings.Index(src, "  renderFull(cx, lists) {"):]
	full = full[:strings.Index(full, "\n  }\n")]
	for _, need := range []string{"fullLayout(", "footRows: r.foot_rows", "this.footRows(", `"run-back"`, `"run-refresh"`, "detailRows("} {
		if !strings.Contains(full, need) {
			t.Errorf("renderFull lacks %q", need)
		}
	}
	foot := src[strings.Index(src, "  footRows(cx, lists, row, setup, busy, doc) {"):]
	foot = foot[:strings.Index(foot, "\n  }\n")]
	for _, need := range []string{`"run-quick"`, `"run-start"`, `"run-open"`, `"run-confirm"`, `"run-cancel"`, "Input.new(this.field)", "textState(", "quickState(", "startState(", "openState(", "confirmText("} {
		if !strings.Contains(foot, need) {
			t.Errorf("the foot strip lacks %q", need)
		}
	}
	// Three bar rows, then three rows in either branch: the strip always holds six.
	if !strings.Contains(foot, "const rows = [chips, field, buttons];") {
		t.Error("the quick job bar is three rows")
	}
	confirm := foot[strings.Index(foot, "if (c) {"):strings.Index(foot, "} else {")]
	rest := foot[strings.Index(foot, "} else {"):]
	if n := strings.Count(confirm, "rows.push("); n != 3 {
		t.Errorf("the confirm strip pushes %d rows, want 3", n)
	}
	// Run B43: the idle strip is one notice row three grid rows high, so a refusal of Foreman is read in full.
	if n := strings.Count(rest, "rows.push("); n != 1 || !strings.Contains(rest, "h(g * 3)") {
		t.Errorf("the idle strip pushes %d rows, want one notice row of three grid rows", n)
	}
	if !strings.Contains(foot, "h(g)") || !strings.Contains(foot, "const g = r.grid.row") {
		t.Error("every foot row is one grid row high")
	}
}

func TestCompactCardIsWholeGridRowsAndReadsOnlyWhilePanelShows(t *testing.T) {
	m := runJS(t, `out.h = gridH(rules, rules.compact.card_rows); out.card = rules.compact.card_rows; out.max = rules.compact.max_rows;
out.row = rules.grid.row; out.gap = rules.grid.gap;
out.panelOn = viewOpened("terminals", false, "panel", "run");
out.panelOff = viewOpened("run", false, "panel", "git");
out.fullOn = viewOpened("run", false, "run", "git");
out.fullOff = viewOpened("terminals", false, "run", "run");
out.opened = viewOpened("run", true, "run", "git");`)
	row, gap := int(m["row"].(float64)), int(m["gap"].(float64))
	if h := int(m["h"].(float64)); (h+gap)%(row+gap) != 0 {
		t.Errorf("the card height %d is not whole grid rows (rows of %d, gap %d)", h, row, gap)
	}
	if int(m["card"].(float64)) <= int(m["max"].(float64)) {
		t.Errorf("card_rows %v leaves no row for the runner line beside max_rows %v", m["card"], m["max"])
	}
	on, _ := m["panelOn"].(map[string]interface{})
	off, _ := m["panelOff"].(map[string]interface{})
	full, _ := m["fullOn"].(map[string]interface{})
	fullOff, _ := m["fullOff"].(map[string]interface{})
	opened, _ := m["opened"].(map[string]interface{})
	if on["shown"] != true || on["open"] != true || off["shown"] != false || full["shown"] != true || fullOff["shown"] != false || opened["open"] != false {
		t.Errorf("on %v off %v full %v fullOff %v opened %v", on, off, full, fullOff, opened)
	}
	src := readFile(t, "main.js")
	body := src[strings.Index(src, "  renderCompact(cx, lists) {"):]
	body = body[:strings.Index(body, "\n  }\n")]
	for _, need := range []string{"gridH(r, r.compact.card_rows)", "h(r.grid.row)", "r.grid.gap", "compactRows(", "runnerLine(", "overflow_y_scrollbar", "foot_compact"} {
		if !strings.Contains(body, need) {
			t.Errorf("renderCompact lacks %q", need)
		}
	}
	if strings.Contains(body, "Input.new") {
		t.Error("the compact view has no quick job field")
	}
}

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
	if strings.ContainsRune(r, rune(0x2014)) {
		t.Error("RECIPE.md holds an em dash")
	}
	for _, f := range []string{"main.js", "rules.json", "RECIPE.md", "mod.json", "run_test.go", "doc.go"} {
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
	done := r[strings.Index(r, "### 5. Done when"):strings.Index(r, "### Chosen by lane A")]
	for _, line := range strings.Split(done, "\n") {
		if strings.HasPrefix(line, "- ") && !strings.HasSuffix(line, "Test.") && !strings.HasSuffix(line, "Waits on Wilco's eyes.") && !strings.HasSuffix(line, "Measured by herdr-app check.") {
			t.Errorf("a done when line has no proof mark: %q", line)
		}
	}
	for _, need := range []string{"STILL-ASSUMED", "MEASURED", "DOCUMENTED", "L3"} {
		if !strings.Contains(r, need) {
			t.Errorf("RECIPE.md lacks %q", need)
		}
	}
}

// The rail, the layout, the catalog and the other mods know the view: run has two levels and no soon entry.
func TestWiring(t *testing.T) {
	var rail struct {
		Rail []struct{ ID, Child, Mod, Centre string } `json:"rail"`
		Soon map[string]string                         `json:"soon"`
	}
	if err := json.Unmarshal([]byte(readFile(t, herdrRoot+"/mods/next-move/rules.json")), &rail); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range rail.Rail {
		if e.ID == "run" {
			found = true
			if e.Child != "panel-run" || e.Mod != "run" || e.Centre != "run" {
				t.Errorf("rail entry run = %+v, want mod and centre run and the compact child panel-run", e)
			}
		}
	}
	if !found {
		t.Error("rail has no run entry")
	}
	if _, ok := rail.Soon["run"]; ok {
		t.Error("soon still names run")
	}
	layout := readFile(t, herdrRoot+"/layouts/groundwork.json")
	for _, need := range []string{`"id": "run"`, `"mod": "run", "props": { "view": "run" }`, `"id": "panel-run"`, `"mod": "run", "props": { "view": "panel" }`} {
		if !strings.Contains(layout, need) {
			t.Errorf("layout lacks %s", need)
		}
	}
	if p := strings.Index(layout, `"id": "run"`); p < strings.Index(layout, `"id": "hub-pass"`) || p > strings.Index(layout, `"id": "themes"`) {
		t.Error("the centre block run sits between hub-pass and themes")
	}
	cat := readFile(t, herdrRoot+"/catalog.json")
	for _, need := range []string{`"id": "run"`, `"recipe": "herdr-app/mods/run/RECIPE.md"`, `"view": "run"`, `"folder": "herdr-app/mods/run"`} {
		if !strings.Contains(cat, need) {
			t.Errorf("catalog lacks %s", need)
		}
	}
	if !strings.Contains(readFile(t, herdrRoot+"/mods/znd-settings/rules.json"), `"hub-pass", "plan", "run"`) {
		t.Error("znd-settings version_mods must list run")
	}
}
