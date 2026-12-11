package machinepanel

// Run B8, turn B8.2: the tests of the Machine and Lanes panel mod. The pure rules of main.js (the verdict
// words, the sorts, the merge of the quick and the full report, the headline, the redraw rule, the error
// words, the grid plan) run in node with the real function sources cut out of main.js, as the Skills mod
// tests do. Node is started from go test; a test skips when node is missing. The class that draws is
// checked by source, because gpui-kit needs Herdr.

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
var pureFns = []string{"pad2", "fmtExact", "fmtAge", "fill", "firstLine", "verdictWord", "verdictMark", "verdictToken", "rankOf", "orderOf", "numText", "coresText",
	"sortChecks", "sortLanes", "mergeChecks", "worstOf", "valueText", "lineText", "headline", "laneName", "checkKey", "laneKey", "pickCheck", "pickLane",
	"showFix", "showStop", "viewerProps", "sourceLine", "parseReport", "rejectedText", "errorText", "runDue", "nextSlot", "noticeOf", "viewerSteps",
	"viewOpened", "gridH", "gridPlan", "compactRows", "checkDetail", "laneDetail", "laneCount", "compactLane", "compactCheck",
	"barModel", "laneBarModel", "worstBars"}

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
const chk = (o) => Object.assign({ id: "W2", name: "Memory committed", verdict: "ok", value: 60, unit: "percent of RAM", threshold_watch: 100,
  threshold_critical: 150, source: "znd machine", detail: "d", fix_snippet_id: "" }, o || {});
const lane = (o) => Object.assign({ kind: "night lane", label: "lane-x", private: false, owner: "no owner known", pid: 42, started_at: "2026-12-09T10:00:00Z",
  cpu_cores: 1.5, mem_mb: 300, verdict: "ok", stop_snippet: "stop text" }, o || {});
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

func str(t *testing.T, m map[string]interface{}, k string) string {
	t.Helper()
	v, ok := m[k].(string)
	if !ok {
		t.Fatalf("%s is not a string in %v", k, m)
	}
	return v
}

type modRules struct {
	Program       string                 `json:"program"`
	ArgvQuick     []string               `json:"argv_quick"`
	ArgvFull      []string               `json:"argv_full"`
	RerunQuickMS  int                    `json:"rerun_quick_ms"`
	RerunFullMS   int                    `json:"rerun_full_ms"`
	VerdictWords  map[string]string      `json:"verdict_words"`
	VerdictMarks  map[string]string      `json:"verdict_marks"`
	VerdictTokens map[string]string      `json:"verdict_tokens"`
	KindWords     map[string]string      `json:"kind_words"`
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

// The verdict words and the lane kinds come from the one word file (rule 15). Colours: ok takes done, watch
// idle, critical needs you, not measured idle with a ring, the muted mark (spec step 13).
func TestVerdictWordsMarksAndTokens(t *testing.T) {
	r := loadRules(t)
	for state, word := range statewords.MachineWords {
		got := r.VerdictWords[state]
		if got == "" {
			got = r.KindWords[state]
		}
		if got != word {
			t.Errorf("%q: mod word %q, word file %q", state, got, word)
		}
	}
	if len(r.VerdictWords)+len(r.KindWords) != len(statewords.MachineWords) || len(r.VerdictWords) != 4 || len(r.KindWords) != 3 {
		t.Errorf("mod has %d verdict words and %d kinds, word file %d", len(r.VerdictWords), len(r.KindWords), len(statewords.MachineWords))
	}
	want := map[string]string{"ok": "state_done", "watch": "state_idle", "critical": "state_needs_you", "not measured": "state_idle"}
	for s, tok := range want {
		if r.VerdictTokens[s] != tok {
			t.Errorf("token of %q = %q, want %q", s, r.VerdictTokens[s], tok)
		}
	}
	if r.VerdictMarks["not measured"] != "ring" || r.VerdictMarks["critical"] != "square" || r.VerdictMarks["ok"] != "round" || r.VerdictMarks["watch"] != "round" {
		t.Errorf("marks %v", r.VerdictMarks)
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
	m := runJS(t, `out.w = verdictWord(rules, "not measured"); out.mark = verdictMark(rules, "critical"); out.ring = verdictMark(rules, "not measured");
out.tok = verdictToken(rules, "ok"); out.unknown = verdictWord(rules, "odd");`)
	if str(t, m, "w") != "not measured" || str(t, m, "mark") != r.Marks["square"] || str(t, m, "ring") != r.Marks["ring"] || str(t, m, "tok") != "state_done" || str(t, m, "unknown") != "odd" {
		t.Errorf("got %v", m)
	}
}

func TestSortChecksCriticalWatchOkNotMeasuredTiesByOrder(t *testing.T) {
	m := runJS(t, `const l = [chk({id:"W7",verdict:"ok"}), chk({id:"W3",verdict:"not measured"}), chk({id:"W8",verdict:"watch"}),
 chk({id:"W2",verdict:"critical"}), chk({id:"W1",verdict:"watch"}), chk({id:"W6",verdict:"critical"}), chk({id:"W10",verdict:"ok"})];
out.ids = sortChecks(rules, l).map((x) => x.id).join(","); out.before = l.map((x) => x.id).join(",");`)
	if str(t, m, "ids") != "W2,W6,W1,W8,W7,W10,W3" {
		t.Errorf("order %s", j(m, "ids"))
	}
	if str(t, m, "before") != "W7,W3,W8,W2,W1,W6,W10" {
		t.Errorf("sort changed its input: %s", j(m, "before"))
	}
}

// The slow checks (W5, W9, W10) come from the full report; the fast ones from the quick report. Without a
// full report the quick report's placeholders stay. A check the full report leaves out (W10 with one GPU)
// does not show.
func TestMergeChecks(t *testing.T) {
	m := runJS(t, `const q = { os: "windows", checks: [chk({id:"W1",verdict:"watch"}), chk({id:"W5",verdict:"not measured"}), chk({id:"W9",verdict:"not measured"}), chk({id:"W10",verdict:"not measured"})] };
const f = { os: "windows", checks: [chk({id:"W1",verdict:"ok"}), chk({id:"W5",verdict:"critical"}), chk({id:"W9",verdict:"ok"})] };
out.both = mergeChecks(rules, q, f).map((c) => c.id + ":" + c.verdict).join(",");
out.quickOnly = mergeChecks(rules, q, null).map((c) => c.id + ":" + c.verdict).join(",");
out.fullOnly = mergeChecks(rules, null, f).map((c) => c.id + ":" + c.verdict).join(",");
out.none = mergeChecks(rules, null, null).length;`)
	if str(t, m, "both") != "W1:watch,W5:critical,W9:ok" {
		t.Errorf("both %s", j(m, "both"))
	}
	if str(t, m, "quickOnly") != "W1:watch,W5:not measured,W9:not measured,W10:not measured" {
		t.Errorf("quick only %s", j(m, "quickOnly"))
	}
	if str(t, m, "fullOnly") != "W1:ok,W5:critical,W9:ok" {
		t.Errorf("full only %s", j(m, "fullOnly"))
	}
	if m["none"].(float64) != 0 {
		t.Errorf("none %v", m["none"])
	}
}

func TestWorstWinsAndAllUnreadIsNotMeasured(t *testing.T) {
	m := runJS(t, `out.a = worstOf(rules, [chk({id:"W7",verdict:"watch"}), chk({id:"W2",verdict:"critical"}), chk({id:"W6",verdict:"critical"})]);
out.b = worstOf(rules, [chk({id:"W1",verdict:"ok"}), chk({id:"W3",verdict:"not measured"})]);
out.c = worstOf(rules, [chk({id:"W1",verdict:"not measured"})]);
out.d = worstOf(rules, []);
out.e = worstOf(rules, [chk({id:"W8",verdict:"watch"}), chk({id:"W4",verdict:"watch"})]);`)
	if j(m, "a") != `{"verdict":"critical","worst":"W2"}` || j(m, "b") != `{"verdict":"ok","worst":""}` || j(m, "c") != `{"verdict":"not measured","worst":""}` ||
		j(m, "d") != `{"verdict":"not measured","worst":""}` || j(m, "e") != `{"verdict":"watch","worst":"W4"}` {
		t.Errorf("worst %v", m)
	}
}

func TestValueLineAndHeadlineText(t *testing.T) {
	m := runJS(t, `out.v1 = valueText(rules, chk({value:151, verdict:"critical"})); out.v2 = valueText(rules, chk({id:"W7", value:7.123, unit:"days", verdict:"watch"}));
out.v3 = valueText(rules, chk({verdict:"not measured"})); out.v4 = valueText(rules, chk({id:"W9", verdict:"watch", detail:"on battery, plan Balanced"}));
out.l1 = lineText(rules, chk({})); out.l2 = lineText(rules, chk({id:"W6", threshold_watch:15, threshold_critical:5}));
out.l3 = lineText(rules, chk({id:"W1", threshold_watch:60, threshold_critical:85})); out.l4 = lineText(rules, chk({id:"W9", threshold_watch:0, threshold_critical:0}));
out.h1 = headline(rules, [chk({verdict:"critical", value:151}), chk({id:"W7", verdict:"watch"})], { verdict: "critical", worst: "W2" });
out.h2 = headline(rules, [chk()], { verdict: "ok", worst: "" }); out.h3 = headline(rules, [], { verdict: "not measured", worst: "" });`)
	want := map[string]string{"v1": "151 percent of RAM", "v2": "7.1 days", "v3": "-", "v4": "on battery, plan Balanced",
		"l1": "watch above 100, critical above 150", "l2": "watch under 15, critical under 5", "l3": "watch from 60, critical from 85", "l4": "",
		"h1": "Memory committed: 151 percent of RAM, critical", "h2": "No check is over its line.", "h3": "No check could be read."}
	for k, w := range want {
		if got := str(t, m, k); got != w {
			t.Errorf("%s = %q, want %q", k, got, w)
		}
	}
}

func TestLaneNamesSortAndKeys(t *testing.T) {
	m := runJS(t, `out.a = laneName(rules, lane()); out.b = laneName(rules, lane({private:true, label:"", wall:"employer"})); out.c = laneName(rules, lane({kind:"test run", label:""}));
out.s = sortLanes([lane({pid:1, cpu_cores:0.5}), lane({pid:2, cpu_cores:3}), lane({pid:3, cpu_cores:0.5})]).map((l) => l.pid).join(",");
out.k = laneKey(lane()); out.ck = checkKey(chk({id:"W2"}));
const ls = [lane({pid:1}), lane({pid:2})]; out.p1 = pickLane(ls, laneKey(ls[1])).pid; out.p2 = pickLane(ls, "zz").pid; out.p3 = pickLane([], "x") === null;
const cs = [chk({id:"W1"}), chk({id:"W2"})]; out.q1 = pickCheck(cs, checkKey(cs[1])).id; out.q2 = pickCheck(cs, "zz").id; out.q3 = pickCheck([], "x") === null;`)
	if str(t, m, "a") != "lane-x" || str(t, m, "b") != "private lane" || str(t, m, "c") != "test run" {
		t.Errorf("names %v %v %v", m["a"], m["b"], m["c"])
	}
	if str(t, m, "s") != "2,1,3" {
		t.Errorf("lanes sort %v", m["s"])
	}
	if str(t, m, "k") != "lane|42|2026-12-09T10:00:00Z" || str(t, m, "ck") != "check|W2" {
		t.Errorf("keys %v %v", m["k"], m["ck"])
	}
	if m["p1"].(float64) != 2 || m["p2"].(float64) != 1 || m["p3"] != true || m["q1"] != "W2" || m["q2"] != "W1" || m["q3"] != true {
		t.Errorf("pick %v", m)
	}
}

// Show fix and Show stop are off, with a hover, when there is no snippet (rule 19).
func TestShowFixAndShowStopOffStates(t *testing.T) {
	m := runJS(t, `const doc = { snippets: { W5: "fix text" } };
out.none = showFix(rules, null, doc); out.noid = showFix(rules, chk({}), doc); out.gone = showFix(rules, chk({fix_snippet_id:"W9"}), doc);
out.on = showFix(rules, chk({id:"W5", fix_snippet_id:"W5"}), doc);
out.s0 = showStop(rules, null); out.s1 = showStop(rules, lane({stop_snippet:""})); out.s2 = showStop(rules, lane());
out.props = viewerProps("t", "title");`)
	w := loadRules(t).Words
	if j(m, "none") != `{"on":false,"reason":"`+w["no_pick"]+`","text":"","title":""}` {
		t.Errorf("no selection: %s", j(m, "none"))
	}
	for _, k := range []string{"noid", "gone"} {
		if j(m, k) != `{"on":false,"reason":"`+w["no_fix"]+`","text":"","title":""}` {
			t.Errorf("%s: %s", k, j(m, k))
		}
	}
	if j(m, "on") != `{"on":true,"reason":"","text":"fix text","title":"Fix W5"}` {
		t.Errorf("on: %s", j(m, "on"))
	}
	if !strings.Contains(j(m, "s0"), `"on":false`) || !strings.Contains(j(m, "s1"), w["no_stop"]) || j(m, "s2") != `{"on":true,"reason":"","text":"stop text","title":"Stop lane 42"}` {
		t.Errorf("stop: %s %s %s", j(m, "s0"), j(m, "s1"), j(m, "s2"))
	}
	if j(m, "props") != `{"text":"t","title":"title"}` {
		t.Errorf("viewer props %s", j(m, "props"))
	}
}

func TestErrorWords(t *testing.T) {
	m := runJS(t, `out.nf = rejectedText(rules, "program not found\nmore"); out.to = rejectedText(rules, "timed out"); out.other = rejectedText(rules, "boom");
out.e1 = errorText(rules, { code: 1, stderr: "cannot read\nx" }); out.e2 = errorText(rules, { code: 2, stderr: "" }); out.e9 = errorText(rules, { code: 9, stderr: "x" });`)
	for k, w := range map[string]string{"nf": "znd not found; install it from the catalog: program not found", "other": "znd could not run: boom",
		"e1": "znd machine could not read: cannot read", "e2": "znd refused the call (usage)", "e9": "znd stopped with exit 9: x"} {
		if got := str(t, m, k); got != w {
			t.Errorf("%s = %q, want %q", k, got, w)
		}
	}
	if got := str(t, m, "to"); !strings.HasPrefix(got, "znd did not answer in time") {
		t.Errorf("timeout %q", got)
	}
}

func TestParseReport(t *testing.T) {
	m := runJS(t, `const ok = parseReport(rules, JSON.stringify({ os: "windows", verdict: "ok", checks: [], lanes: [] }));
const bad = parseReport(rules, "{no"); const empty = parseReport(rules, ""); const odd = parseReport(rules, "{}");
out.okDoc = !!ok.doc; out.okErr = ok.err; out.badDoc = !!bad.doc; out.badErr = bad.err; out.emptyErr = empty.err; out.oddDoc = !!odd.doc;`)
	if m["okDoc"] != true || str(t, m, "okErr") != "" || m["badDoc"] != false || str(t, m, "badErr") == "" || str(t, m, "emptyErr") == "" || m["oddDoc"] != false {
		t.Errorf("parse %v", m)
	}
}

// The two redraw spacings: the quick run 60 s and the full run 10 minutes after the last run of its kind
// ended, never two of a kind at once. A failed run keeps the last good report and its age.
func TestRunDueAndNextSlot(t *testing.T) {
	r := loadRules(t)
	if r.RerunQuickMS != 60000 || r.RerunFullMS != 600000 {
		t.Errorf("spacings %d and %d, want 60000 and 600000", r.RerunQuickMS, r.RerunFullMS)
	}
	m := runJS(t, `out.never = runDue(rules, "quick", { running: false, endMs: 0 }, 1000); out.running = runDue(rules, "quick", { running: true, endMs: 0 }, 1e9);
out.qEarly = runDue(rules, "quick", { running: false, endMs: 100000 }, 100000 + 59999); out.qExact = runDue(rules, "quick", { running: false, endMs: 100000 }, 160000);
out.fEarly = runDue(rules, "full", { running: false, endMs: 100000 }, 100000 + 599999); out.fExact = runDue(rules, "full", { running: false, endMs: 100000 }, 700000);
out.fresh = runDue(rules, "quick", null, 1000);
const good = JSON.stringify({ os: "windows", verdict: "ok", checks: [], lanes: [] });
const s1 = nextSlot(rules, null, { code: 0, stdout: good }, 1000);
const s2 = nextSlot(rules, s1, { code: -1, stdout: "", stderr: "program not found", rejected: true }, 5000);
const s3 = nextSlot(rules, s2, { code: 0, stdout: good }, 70000);
out.s1 = [s1.err, s1.atMs, s1.endMs, s1.running, !!s1.doc]; out.s2 = [s2.err, s2.atMs, s2.endMs, !!s2.doc]; out.s3 = [s3.err, s3.atMs];`)
	if m["never"] != true || m["running"] != false || m["qEarly"] != false || m["qExact"] != true || m["fEarly"] != false || m["fExact"] != true || m["fresh"] != true {
		t.Errorf("runDue %v", m)
	}
	if j(m, "s1") != `["",1000,1000,false,true]` || !strings.HasPrefix(j(m, "s2"), `["znd not found; install it from the catalog: program not found",1000,5000,true]`) || j(m, "s3") != `["",70000]` {
		t.Errorf("slots %s %s %s", j(m, "s1"), j(m, "s2"), j(m, "s3"))
	}
}

func TestSourceLineAndNotice(t *testing.T) {
	m := runJS(t, `const q = { doc: {}, atMs: 292000 };
out.a = sourceLine(rules, q, { doc: {}, atMs: 60000 }, 300000); out.b = sourceLine(rules, q, null, 300000);
out.n0 = noticeOf(rules, null).head; out.n1 = noticeOf(rules, { quick: { doc: null, err: "znd not found" } }).head;
out.n2 = noticeOf(rules, { quick: { doc: {os:"windows"}, err: "boom" } }).head; out.n3 = noticeOf(rules, { quick: { doc: {os:"windows"}, err: "" } });`)
	if str(t, m, "a") != "from znd machine, read 8 s ago, slow checks 4 min ago" || str(t, m, "b") != "from znd machine, read 8 s ago, slow checks not read yet" {
		t.Errorf("source lines %q | %q", m["a"], m["b"])
	}
	if str(t, m, "n0") != "reading znd machine" || str(t, m, "n1") != "znd machine not read" || str(t, m, "n2") != "znd machine not read" || m["n3"] != nil {
		t.Errorf("notices %v", m)
	}
}

func TestDetailLines(t *testing.T) {
	m := runJS(t, `out.c = checkDetail(rules, chk({id:"W2", verdict:"critical", fix_snippet_id:"W2"})).map((l) => l[0] + "=" + l[1]);
out.l = laneDetail(rules, lane({private:true, label:"", wall:"employer"})).map((l) => l[0] + "=" + l[1]);`)
	c, l := j(m, "c"), j(m, "l")
	for _, need := range []string{"Memory committed", "151", "watch above 100, critical above 150", "znd machine"} {
		_ = need
	}
	if !strings.Contains(c, "Memory committed") || !strings.Contains(c, "watch above 100, critical above 150") || !strings.Contains(c, "znd machine") {
		t.Errorf("check detail %s", c)
	}
	w := loadRules(t).Words
	if !strings.Contains(l, "private lane") || !strings.Contains(l, "employer") || !strings.Contains(l, w["stop_note"]) || !strings.Contains(l, "42") || strings.Contains(l, "lane-x") {
		t.Errorf("lane detail %s", l)
	}
}

func TestCompactPieces(t *testing.T) {
	m := runJS(t, `out.lc = laneCount(rules, { lanes: [lane(), lane()], lane_total: 7 }); out.lc0 = laneCount(rules, { lanes: [], lane_total: 0 });
out.cl = compactLane(rules, lane({cpu_cores:1.25})); out.cc = compactCheck(rules, chk({id:"W2", verdict:"watch", value:101}));`)
	w := loadRules(t).Words
	if str(t, m, "lc") != "7 lanes" || str(t, m, "lc0") != w["no_lanes"] {
		t.Errorf("lane count %v %v", m["lc"], m["lc0"])
	}
	if !strings.Contains(str(t, m, "cl"), "night lane") || !strings.Contains(str(t, m, "cl"), "lane-x") || !strings.Contains(str(t, m, "cl"), "1.25") {
		t.Errorf("compact lane %q", m["cl"])
	}
	if !strings.Contains(str(t, m, "cc"), "W2") || !strings.Contains(str(t, m, "cc"), "101") {
		t.Errorf("compact check %q", m["cc"])
	}
}

func TestViewerStepsAndViewOpening(t *testing.T) {
	m := runJS(t, `out.a = viewerSteps("terminals"); out.b = viewerSteps("machine"); out.c = viewerSteps(undefined);
out.v1 = viewOpened("machine", "machine", false, ""); out.v2 = viewOpened("machine", "terminals", false, ""); out.v3 = viewOpened("machine", "machine", true, "");
out.p1 = viewOpened("panel", "terminals", false, "machine"); out.p2 = viewOpened("panel", "burn", true, "machine"); out.p3 = viewOpened("panel", "terminals", true, "skills");`)
	want := map[string]string{"a": `{"before":"","terminals":false}`, "b": `{"before":"machine","terminals":true}`, "c": `{"before":"","terminals":false}`,
		"v1": `{"open":true,"shown":true}`, "v2": `{"open":false,"shown":false}`, "v3": `{"open":false,"shown":true}`,
		"p1": `{"open":true,"shown":true}`, "p2": `{"open":false,"shown":true}`, "p3": `{"open":false,"shown":false}`}
	for k, w := range want {
		if got := j(m, k); got != w {
			t.Errorf("%s = %s, want %s", k, got, w)
		}
	}
	src := readFile(t, "main.js")
	if !regexp.MustCompile(`viewOpened\(this\.kind[\s\S]{0,400}maybeRun\(`).MatchString(src) || !strings.Contains(src, "maybeRun(\"quick\", true)") || !strings.Contains(src, "maybeRun(\"full\", true)") {
		t.Error("render must force a quick and a full run when the view opens")
	}
	tick := src[strings.Index(src, "cx.timer.every("):]
	tick = tick[:strings.Index(tick, "\n    });")]
	if !strings.Contains(tick, "this.wasShown") || !strings.Contains(tick, "w.visible === false") {
		t.Error("the timer must skip a tick while the window is hidden or no view of this mod shows")
	}
}

func TestCompactGridWholeRows(t *testing.T) {
	m := runJS(t, `out.plans = [0, 1, 3, 9].map((n) => gridPlan(rules, compactRows(rules, n))); out.row = rules.grid.row; out.gap = rules.grid.gap;`)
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
	json.Unmarshal([]byte(readFile(t, herdrRoot+"/tokens/znd.json")), &tok)
	if tok.GridRow != row || tok.GridGap != gap {
		t.Errorf("rules.json grid %d/%d differs from the token file %d/%d", row, gap, tok.GridRow, tok.GridGap)
	}
}

// The mod starts only znd, with the two argument lists of rules.json, reads two files and writes none.
func TestRunsOnlyTheTwoZndMachineCommands(t *testing.T) {
	r := loadRules(t)
	if r.Program != "znd" || strings.Join(r.ArgvQuick, " ") != "machine --json" || strings.Join(r.ArgvFull, " ") != "machine --json --full" {
		t.Errorf("program %q argv %v and %v", r.Program, r.ArgvQuick, r.ArgvFull)
	}
	src := readFile(t, "main.js")
	if n := strings.Count(src, "exec("); n != 1 || !strings.Contains(src, "exec(PROGRAM, argv") {
		t.Errorf("main.js must call exec once, with PROGRAM and an argv of rules.json (found %d)", n)
	}
	if n := strings.Count(src, `readText(appHome() + "/`); n != 2 {
		t.Errorf("main.js reads %d app home files, want 2 (mods/machine/rules.json and tokens/znd.json)", n)
	}
	for _, bad := range []string{"writeTextFile", "writeFile", "appendFile", "rmFile", "removeFile", "child_process", "spawn(\"", "shell", "fetch(", "http", "--yes", "--dry-run", "Confirm"} {
		if strings.Contains(src, bad) {
			t.Errorf("main.js names %s", bad)
		}
	}
	if !strings.Contains(src, `import { View, div } from "gpui-kit";`) || !strings.Contains(src, `import { v_flex, h_flex, ScrollHandle } from "gpui-base";`) {
		t.Error("View and div come from gpui-kit, the flex helpers from gpui-base")
	}
	for _, bad := range []string{".cmdline", "Cmdline", ".terms"} {
		if strings.Contains(src, bad) {
			t.Errorf("main.js reads %s", bad)
		}
	}
}

// The draw code: a single click selects, Show fix and Show stop open the viewer through pane.split with the
// text of the snippet, Back sits at the top left and the mouse back button acts window-wide (rules 13, 14, 19).
func TestFullViewSource(t *testing.T) {
	src := readFile(t, "main.js")
	for _, need := range []string{`.on_click((e, cx2) => this.selectRow(`, `this.openInViewer("znd-viewer", s.text, s.title)`, `props: viewerProps(text, title)`, `run("pane.split", { direction: "right", mod: mod,`,
		`.on_mouse_down("back", () => this.back())`, `.on_window_mouse_up("back", () => this.back())`, `"machine-back"`, `"machine-show-fix"`, `"machine-show-stop"`,
		".hover((s)", ".active((s)", ".focus((s)", `e.keystroke === "enter"`, "button_off_opacity", "overflow_y_scrollbar", "FOCUS_HANDLES"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	if !regexp.MustCompile(`openInViewer\([\s\S]{0,500}"znd.view.before"[\s\S]{0,400}pane\.split`).MatchString(src) {
		t.Error("openInViewer must keep the view in znd.view.before and show Terminals before pane.split")
	}
	if !strings.Contains(src, `v !== "machine" && ["terminals", "settings", "burn", "git", "rules", "skills", "files", "run", "world"].indexOf(v)`) {
		t.Error("Back must know the views it can return to, world included, and not machine")
	}
	// Rule 6 (run B27): the detail section keeps its fixed width from rules.json and the foot strip its rows, whatever
	// they hold; both come from the shared layout.
	for _, need := range []string{`listPx: listColumnPx(`, `footRows: r.foot_rows`, `fullLayout(ui, r.grid, {`} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks the fixed size piece %q", need)
		}
	}
	var fixed struct {
		FootRows int `json:"foot_rows"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &fixed); err != nil || fixed.FootRows <= 0 {
		t.Errorf("rules.json needs foot_rows above zero: %+v %v", fixed, err)
	}
}

// Blind check B8.3 F1: a failed full run shows its error in the source line, with or without an older report.
func TestFailedFullRunShowsInTheSourceLine(t *testing.T) {
	m := runJS(t, `const q = { doc: {}, atMs: 292000 };
out.none = sourceLine(rules, q, { doc: null, err: "znd did not answer in time", atMs: 0 }, 300000);
out.old = sourceLine(rules, q, { doc: {}, err: "znd stopped with exit 3", atMs: 60000 }, 300000);
out.ok = sourceLine(rules, q, { doc: {}, err: "", atMs: 60000 }, 300000);`)
	if got := str(t, m, "none"); !strings.Contains(got, "znd did not answer in time") || strings.Contains(got, "not read yet") {
		t.Errorf("a failed full run with no report reads %q, want its error", got)
	}
	if got := str(t, m, "old"); !strings.Contains(got, "znd stopped with exit 3") || !strings.Contains(got, "4 min ago") {
		t.Errorf("a failed full run with an old report reads %q, want the age and the error", got)
	}
	if got := str(t, m, "ok"); got != "from znd machine, read 8 s ago, slow checks 4 min ago" {
		t.Errorf("a good full run reads %q", got)
	}
}

// Blind check B8.3 F9: the PATH sentence shows only when znd was not found.
func TestPathSentenceOnlyWhenZndIsNotFound(t *testing.T) {
	m := runJS(t, `out.a = noticeOf(rules, { quick: { doc: null, err: rules.words.no_znd + ": cannot find" } }).tail;
out.b = noticeOf(rules, { quick: { doc: null, err: "znd stopped with exit 1: boom" } }).tail;
out.c = noticeOf(rules, { quick: { doc: null, err: rules.words.timeout } }).tail;`)
	if !strings.Contains(str(t, m, "a"), "Install znd from the catalog") {
		t.Errorf("a missing znd keeps its to-do, got %q", m["a"])
	}
	if strings.Contains(str(t, m, "b"), "Install znd") || strings.Contains(str(t, m, "c"), "Install znd") {
		t.Errorf("an exit or a timeout must not say znd is missing from the PATH: %q %q", m["b"], m["c"])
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
	for _, line := range []string{"runs: znd machine --json, znd machine --json --full\n", "acts: no\n"} {
		if !strings.Contains(r, "\n"+line) {
			t.Errorf("RECIPE.md lacks the line %q", strings.TrimSpace(line))
		}
	}
	if strings.ContainsRune(r, rune(0x2014)) {
		t.Error("RECIPE.md holds an em dash")
	}
	for _, f := range []string{"main.js", "rules.json", "RECIPE.md", "mod.json", "machine_test.go", "doc.go"} {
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
}

// The rail, the layout, the catalog and the viewer know the panel.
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
		if e.ID == "machine" {
			found = true
			if e.Child != "panel-machine" || e.Mod != "machine" || e.Centre != "machine" {
				t.Errorf("rail entry machine = %+v", e)
			}
		}
	}
	if !found {
		t.Error("rail has no machine entry")
	}
	if _, ok := rail.Soon["machine"]; ok {
		t.Error("soon still names machine")
	}
	layout := readFile(t, herdrRoot+"/layouts/groundwork.json")
	for _, need := range []string{`"id": "panel-machine"`, `"mod": "machine", "props": { "view": "panel" }`, `"id": "machine"`, `"mod": "machine", "props": { "view": "machine" }`} {
		if !strings.Contains(layout, need) {
			t.Errorf("layout lacks %s", need)
		}
	}
	if strings.Index(layout, `"id": "machine"`) < strings.Index(layout, `"id": "skills"`) {
		t.Error("the centre block machine must come after skills")
	}
	cat := readFile(t, herdrRoot+"/catalog.json")
	for _, need := range []string{`"id": "machine"`, `"needs": ["groundwork-layout", "znd", "znd-viewer"]`, `"recipe": "herdr-app/mods/machine/RECIPE.md"`, `"view": "machine"`} {
		if !strings.Contains(cat, need) {
			t.Errorf("catalog lacks %s", need)
		}
	}
	if !strings.Contains(readFile(t, herdrRoot+"/mods/znd-viewer/main.js"), "given.text") {
		t.Error("the viewer must show a given text (props.text), because the snippets are not files")
	}
	if !strings.Contains(readFile(t, herdrRoot+"/mods/znd-settings/rules.json"), `"skills", "machine"`) {
		t.Error("znd-settings version_mods must list machine")
	}
}
