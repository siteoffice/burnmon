package filespanel

// Run B10, turn B10.2: the tests of the Files and Outputs panel mod. The pure rules of main.js (the rows, the
// words, the count line, the roots, the Open state, the redraw rule, the answer order, the grid plan) run in
// node with the real function sources cut out of main.js, as the Skills and Machine mod tests do. Node is
// started from go test; a test skips when node is missing. The class that draws is checked by source,
// because gpui-kit needs Herdr.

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
var pureFns = []string{"pad2", "fmtExact", "fmtAge", "fmtSize", "fill", "firstLine", "lastPart", "kindWord", "kindMark", "kindToken", "ageSec",
	"outputRow", "entryRow", "rowAction", "parseDoc", "rejectedText", "errorText", "failText", "pathNote", "runDue", "nextSlot", "sourceLine",
	"countLine", "parentOf", "isDriveRoot", "peekRoot", "joinPath", "pathParts", "rootsOf", "openState", "viewerProps", "viewerSteps",
	"viewOpened", "acceptAnswer", "isBusy", "overviewEmpty", "overviewRows", "previewText", "gridH", "gridPlan", "compactRows", "compactLine", "compactCounts"}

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
const NOW = Date.parse("2026-12-09T12:00:00Z");
const outp = (o) => Object.assign({ path: "C:\\proj\\docs\\a.md", name: "a.md", dir: "C:\\proj\\docs", kind: "written", at: "2026-12-09T11:59:00Z", agent: "claude-code",
  session_id: "s1", calls: 2, exists: true, size: 120, secret: false, private: false }, o || {});
const ent = (o) => Object.assign({ name: "n.txt", path: "C:\\proj\\n.txt", type: "file", size: 2048, mtime: "2026-12-09T11:00:00Z", secret: false, private: false }, o || {});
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
	Program      string                 `json:"program"`
	ArgvOutputs  []string               `json:"argv_outputs"`
	ArgvList     []string               `json:"argv_list"`
	ArgvPeek     []string               `json:"argv_peek"`
	RerunMS      int                    `json:"rerun_ms"`
	FileWords    map[string]string      `json:"file_words"`
	KindTokens   map[string]string      `json:"kind_tokens"`
	KindMarks    map[string]string      `json:"kind_marks"`
	Marks        map[string]int         `json:"marks"`
	Grid         struct{ Row, Gap int } `json:"grid"`
	Words        map[string]string      `json:"words"`
	SecretNote   string                 `json:"-"`
	OutputsHours int                    `json:"outputs_since_hours"`
	OutputsLimit int                    `json:"outputs_limit"`
	PeekLines    int                    `json:"peek_lines"`
}

func loadRules(t *testing.T) modRules {
	t.Helper()
	var r modRules
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatal(err)
	}
	return r
}

// The three kind words come from the one word file (rule 15). Colours: written takes done, edited idle, a gone
// file the muted colour with the word "gone" (spec step 6).
func TestFileWordsMarksAndTokens(t *testing.T) {
	r := loadRules(t)
	if len(r.FileWords) != len(statewords.FileWords) {
		t.Errorf("mod has %d file words, word file %d", len(r.FileWords), len(statewords.FileWords))
	}
	for state, word := range statewords.FileWords {
		if r.FileWords[state] != word {
			t.Errorf("%q: mod word %q, word file %q", state, r.FileWords[state], word)
		}
	}
	want := map[string]string{"written": "state_done", "edited": "state_idle", "gone": "text_muted"}
	for s, tok := range want {
		if r.KindTokens[s] != tok {
			t.Errorf("token of %q = %q, want %q", s, r.KindTokens[s], tok)
		}
	}
	if r.KindMarks["gone"] != "ring" || r.KindMarks["written"] != "round" {
		t.Errorf("marks %v: colour is never alone, a gone file has a ring", r.KindMarks)
	}
	m := runJS(t, `out.w = kindWord(rules, "written", true); out.e = kindWord(rules, "edited", true); out.g = kindWord(rules, "edited", false);
out.tg = kindToken(rules, "edited", false); out.mg = kindMark(rules, "written", false);`)
	if str(t, m, "w") != "written" || str(t, m, "e") != "edited" || str(t, m, "g") != "gone" || str(t, m, "tg") != "text_muted" || str(t, m, "mg") != string(rune(r.Marks["ring"])) {
		t.Errorf("kind words %v", m)
	}
}

// Two hidden rows with one time and one agent have no path, so the place in the
// list makes their keys differ.
func TestHiddenRowsGetTheirOwnKey(t *testing.T) {
	m := runJS(t, `const o = { private: true, hidden: true, kind: "written", at: "2026-12-09T11:00:00Z", agent: "claude-code", calls: 1, exists: true };
const outs = [o, Object.assign({}, o)].map((x, i) => outputRow(rules, x, NOW, i).key);
const e = ent({ private: true, hidden: true, name: undefined, path: undefined });
const ents = [e, Object.assign({}, e)].map((x, i) => entryRow(rules, x, NOW, i).key);
out.outputs = outs[0] !== outs[1]; out.entries = ents[0] !== ents[1];`)
	if m["outputs"] != true || m["entries"] != true {
		t.Errorf("two hidden rows share a key: %v", m)
	}
}

// One Outputs row per entry of the fixture, in the order znd gave (newest first), with the right word.
func TestOutputRows(t *testing.T) {
	m := runJS(t, `const doc = { outputs: [outp({ name: "b.md", kind: "edited", at: "2026-12-09T11:55:00Z" }), outp({ name: "a.md" }), outp({ name: "x.md", exists: false, size: undefined })] };
out.rows = doc.outputs.map((o) => outputRow(rules, o, NOW));
out.priv = outputRow(rules, { private: true, kind: "written", at: "2026-12-09T11:00:00Z", agent: "claude-code", calls: 1, exists: true, secret: false }, NOW);`)
	rows := m["rows"].([]interface{})
	if len(rows) != 3 {
		t.Fatalf("%d rows", len(rows))
	}
	first := rows[0].(map[string]interface{})
	if first["word"] != "edited" || first["name"] != "b.md" || first["folder"] != "docs" || first["age"] != "5 min" || first["agent"] != "claude-code" {
		t.Errorf("row 0 %v", first)
	}
	if rows[1].(map[string]interface{})["word"] != "written" || rows[2].(map[string]interface{})["word"] != "gone" {
		t.Errorf("words %v %v", rows[1], rows[2])
	}
	if !strings.Contains(j(m, "priv"), `"name":"private file"`) || strings.Contains(j(m, "priv"), `"path":"C:`) {
		t.Errorf("private row %s", j(m, "priv"))
	}
	if first["ageTitle"] == "" {
		t.Error("the exact time shows on hover (rule 17)")
	}
}

func TestFilesRowsAndSingleClick(t *testing.T) {
	m := runJS(t, `out.d = rowAction(ent({ type: "dir" })); out.f = rowAction(ent()); out.l = rowAction(ent({ type: "dir", link: true })); out.p = rowAction(ent({ type: "dir", private: true, path: undefined, name: undefined }));
out.row = entryRow(rules, ent({ size: 2048 }), NOW); out.dirrow = entryRow(rules, ent({ type: "dir", name: "src" }), NOW);
out.priv = entryRow(rules, ent({ private: true, name: undefined, path: undefined }), NOW);`)
	if str(t, m, "d") != "folder" || str(t, m, "f") != "select" || str(t, m, "l") != "select" || str(t, m, "p") != "select" {
		t.Errorf("actions: dir %v file %v link %v private %v (a single click opens a folder and selects a file, rule 13)", m["d"], m["f"], m["l"], m["p"])
	}
	row := m["row"].(map[string]interface{})
	if row["size"] != "2 KB" || row["age"] != "1 h" || row["name"] != "n.txt" {
		t.Errorf("file row %v", row)
	}
	if dr := m["dirrow"].(map[string]interface{}); dr["size"] != "" {
		t.Errorf("a folder row has no size: %v", dr)
	}
	if !strings.Contains(j(m, "priv"), "private file") {
		t.Errorf("private row %s", j(m, "priv"))
	}
}

// Open is off for a gone, secret, private, large, binary, link or folder row, each with its own hover, and on
// for a plain file (spec step 3 and the recipe, part 2).
func TestOpenStateEachOffReasonHasItsOwnHover(t *testing.T) {
	m := runJS(t, `const sel = (o) => Object.assign({ kind: "output", path: "C:\\proj\\a.md", exists: true, size: 10, secret: false, private: false, link: false, type: "file" }, o || {});
out.ok = openState(rules, sel(), null); out.none = openState(rules, null, null);
out.gone = openState(rules, sel({ exists: false }), null); out.secret = openState(rules, sel({ secret: true }), null);
out.priv = openState(rules, sel({ private: true, path: "" }), null); out.big = openState(rules, sel({ size: 1048577 }), null);
out.bin = openState(rules, sel(), { reason: "binary file" }); out.link = openState(rules, sel({ link: true }), null); out.dir = openState(rules, sel({ type: "dir" }), null);
out.okpeek = openState(rules, sel(), { reason: "" });`)
	if m["ok"].(map[string]interface{})["on"] != true || m["okpeek"].(map[string]interface{})["on"] != true {
		t.Errorf("a plain file opens: %v %v", m["ok"], m["okpeek"])
	}
	seen := map[string]string{}
	w := loadRules(t).Words
	for _, k := range []string{"none", "gone", "secret", "priv", "big", "bin", "link", "dir"} {
		s := m[k].(map[string]interface{})
		reason, _ := s["reason"].(string)
		if s["on"] != false || reason == "" {
			t.Errorf("%s: %v must be off with a reason", k, s)
		}
		if other, dup := seen[reason]; dup {
			t.Errorf("%s and %s share the hover %q", k, other, reason)
		}
		seen[reason] = k
	}
	if m["secret"].(map[string]interface{})["reason"] != w["off_looks"] || m["priv"].(map[string]interface{})["reason"] != w["off_private"] {
		t.Errorf("hovers %v %v", m["secret"], m["priv"])
	}
	if w["off_looks"] != "looks like a secret file, not shown here" || w["off_private"] != "private file, not shown here" || w["off_link"] != "link, not followed" {
		t.Errorf("the hover words of the spec: %q %q %q", w["off_looks"], w["off_private"], w["off_link"])
	}
}

func TestViewerPropsAndSteps(t *testing.T) {
	m := runJS(t, `out.p = viewerProps("C:\\proj\\a.md"); out.a = viewerSteps("terminals"); out.b = viewerSteps("files"); out.c = viewerSteps(undefined);
out.v1 = viewOpened("files", "files", false, ""); out.v2 = viewOpened("files", "terminals", false, ""); out.v3 = viewOpened("files", "files", true, "");
out.p1 = viewOpened("panel", "terminals", false, "files"); out.p2 = viewOpened("panel", "burn", true, "files"); out.p3 = viewOpened("panel", "terminals", true, "skills");`)
	want := map[string]string{"p": `{"file":"C:\\proj\\a.md"}`, "a": `{"before":"","terminals":false}`, "b": `{"before":"files","terminals":true}`, "c": `{"before":"","terminals":false}`,
		"v1": `{"open":true,"shown":true}`, "v2": `{"open":false,"shown":false}`, "v3": `{"open":false,"shown":true}`,
		"p1": `{"open":true,"shown":true}`, "p2": `{"open":false,"shown":true}`, "p3": `{"open":false,"shown":false}`}
	for k, w := range want {
		if got := j(m, k); got != w {
			t.Errorf("%s = %s, want %s", k, got, w)
		}
	}
}

// The count line names its source for each data state (rule 20).
func TestCountLineNamesTheSourceInEveryState(t *testing.T) {
	w := loadRules(t).Words
	m := runJS(t, `const ok = { doc: { store: "read", total: 3, truncated: false, since_hours: 24, outputs: [] }, err: "", atMs: NOW - 8000, endMs: NOW - 8000 };
out.reading = countLine(rules, null, NOW); out.ok = countLine(rules, ok, NOW);
out.trunc = countLine(rules, { doc: { store: "read", total: 250, truncated: true, since_hours: 24, outputs: new Array(200).fill(1) }, err: "", atMs: NOW - 8000 }, NOW);
out.nostore = countLine(rules, { doc: { store: "no outputs list: run BurnMon Dev once so it has read your sessions", total: 0, outputs: [] }, err: "", atMs: NOW }, NOW);
out.noznd = countLine(rules, { doc: null, err: rules.words.no_znd + ": cannot find", atMs: 0 }, NOW);
out.stale = countLine(rules, Object.assign({}, ok, { err: "znd stopped with exit 1: boom" }), NOW);
out.one = countLine(rules, { doc: { store: "read", total: 1, truncated: false, since_hours: 24, outputs: [1] }, err: "", atMs: NOW - 8000 }, NOW);`)
	line := func(k string) string { return m[k].(map[string]interface{})["text"].(string) }
	if got := line("ok"); got != "3 outputs in the last 24 hours | from BurnMon's store, read 8 s ago" {
		t.Errorf("ok reads %q", got)
	}
	if got := line("one"); !strings.HasPrefix(got, "1 output in the last 24 hours") {
		t.Errorf("one reads %q", got)
	}
	if got := line("trunc"); !strings.HasPrefix(got, "showing 200 of 250 outputs") {
		t.Errorf("truncated reads %q", got)
	}
	if got := line("nostore"); got != "no outputs list: run BurnMon Dev once so it has read your sessions" {
		t.Errorf("no store reads %q", got)
	}
	if got := line("noznd"); !strings.HasPrefix(got, w["no_znd"]) {
		t.Errorf("no znd reads %q", got)
	}
	if got := line("reading"); !strings.Contains(got, w["reading"]) || !strings.Contains(got, "BurnMon's store") {
		t.Errorf("reading names its source: %q", got)
	}
	if got := line("stale"); !strings.Contains(got, "boom") || !strings.Contains(got, "3 outputs") {
		t.Errorf("a failed newer run keeps the old count and names the error: %q", got)
	}
}

func TestPathSentenceOnlyWhenZndIsNotFound(t *testing.T) {
	w := loadRules(t).Words
	m := runJS(t, `out.a = pathNote(rules, rules.words.no_znd + ": cannot find"); out.b = pathNote(rules, "znd stopped with exit 1: boom"); out.c = pathNote(rules, rules.words.timeout);`)
	if str(t, m, "a") != w["needs"] || str(t, m, "b") != "" || str(t, m, "c") != "" {
		t.Errorf("path notes %v", m)
	}
}

func TestErrorWords(t *testing.T) {
	w := loadRules(t).Words
	m := runJS(t, `out.nf = failText(rules, { rejected: true, stderr: "program not found" }); out.to = failText(rules, { rejected: true, stderr: "timed out after 20 s" });
out.e1 = failText(rules, { code: 1, stderr: "znd files could not read: access denied\nmore" }); out.e2 = failText(rules, { code: 2, stderr: "path is outside the project folder" });
out.e9 = failText(rules, { code: 9, stderr: "" }); out.ok = failText(rules, { code: 0, stdout: "{}" });`)
	if !strings.HasPrefix(str(t, m, "nf"), w["no_znd"]) || !strings.HasPrefix(str(t, m, "to"), w["timeout"]) || strings.Contains(str(t, m, "to"), w["no_znd"]) {
		t.Errorf("rejected: %q %q", m["nf"], m["to"])
	}
	if !strings.Contains(str(t, m, "e1"), "access denied") || strings.Contains(str(t, m, "e1"), "more") || !strings.Contains(str(t, m, "e2"), "outside the project folder") || !strings.Contains(str(t, m, "e9"), "exit 9") || str(t, m, "ok") != "" {
		t.Errorf("exit words %v", m)
	}
}

func TestParseDoc(t *testing.T) {
	m := runJS(t, `out.a = parseDoc(rules, "outputs", JSON.stringify({ outputs: [] })).err; out.b = parseDoc(rules, "outputs", "").err; out.c = parseDoc(rules, "outputs", "not json").err;
out.d = parseDoc(rules, "entries", JSON.stringify({ outputs: [] })).err; out.e = parseDoc(rules, "entries", JSON.stringify({ entries: [] })).err; out.f = parseDoc(rules, "lines", JSON.stringify({ lines: ["a"] })).err;`)
	w := loadRules(t).Words
	if str(t, m, "a") != "" || str(t, m, "b") != w["no_output"] || str(t, m, "c") != w["bad_output"] || str(t, m, "d") != w["bad_output"] || str(t, m, "e") != "" || str(t, m, "f") != "" {
		t.Errorf("parse %v", m)
	}
}

// The redraw: when the view opens, then 15 s after the last run ended; never two runs at once; a failed run
// keeps the last good document and its age.
func TestRunDueAndNextSlot(t *testing.T) {
	m := runJS(t, `out.none = runDue(rules, null, NOW); out.running = runDue(rules, { running: true, startMs: NOW - 1000, endMs: 0 }, NOW);
out.soon = runDue(rules, { running: false, endMs: NOW - 14000 }, NOW); out.late = runDue(rules, { running: false, endMs: NOW - 15000 }, NOW);
const good = nextSlot(rules, null, { code: 0, stdout: JSON.stringify({ outputs: [outp()], total: 1 }) }, NOW);
const bad = nextSlot(rules, good, { code: 1, stdout: "", stderr: "boom" }, NOW + 20000);
out.good = [good.err, good.atMs === NOW, good.running, !!good.doc]; out.bad = [bad.err, bad.atMs === NOW, !!bad.doc, bad.endMs === NOW + 20000];
const rej = nextSlot(rules, null, { rejected: true, stderr: "program not found" }, NOW); out.rej = [rej.err, rej.doc];`)
	if m["none"] != true || m["running"] != false || m["soon"] != false || m["late"] != true {
		t.Errorf("due: %v %v %v %v", m["none"], m["running"], m["soon"], m["late"])
	}
	if got := j(m, "good"); got != `["",true,false,true]` {
		t.Errorf("good run %s", got)
	}
	if got := j(m, "bad"); !strings.HasPrefix(got, `["znd files could not read: boom",true,true,true]`) && !strings.Contains(got, "boom") {
		t.Errorf("bad run %s", got)
	}
	if !strings.Contains(j(m, "bad"), "true,true,true") {
		t.Errorf("a failed run keeps the last good report, its age, and moves endMs: %s", j(m, "bad"))
	}
	if !strings.Contains(j(m, "rej"), "znd not found") {
		t.Errorf("rejected %s", j(m, "rej"))
	}
}

// Blind check F1 of run B10: the busy flag lives in the shared slot, which survives a reload or a close of
// Herdr. A flag older than twice the timeout is stale: it no longer blocks a read, a forced one included.
func TestStaleBusyFlagDoesNotBlockReads(t *testing.T) {
	m := runJS(t, `const to = rules.timeout_ms;
out.fresh = isBusy(rules, { running: true, startMs: NOW - 1000 }, NOW); out.edge = isBusy(rules, { running: true, startMs: NOW - 2 * to }, NOW);
out.stale = isBusy(rules, { running: true, startMs: NOW - 2 * to - 1 }, NOW); out.nostart = isBusy(rules, { running: true }, NOW);
out.idle = isBusy(rules, { running: false, startMs: NOW }, NOW); out.none = isBusy(rules, null, NOW);
out.dueStale = runDue(rules, { running: true, startMs: NOW - 3 * to, endMs: NOW - 1000 }, NOW + 20000);
out.dueFresh = runDue(rules, { running: true, startMs: NOW - 1000, endMs: 0 }, NOW);`)
	if m["fresh"] != true || m["edge"] != true || m["stale"] != false || m["nostart"] != false || m["idle"] != false || m["none"] != false {
		t.Errorf("busy: %v", m)
	}
	if m["dueStale"] != true || m["dueFresh"] != false {
		t.Errorf("due with a stale flag %v, with a fresh flag %v", m["dueStale"], m["dueFresh"])
	}
	src := readFile(t, "main.js")
	run := src[strings.Index(src, "async maybeRun("):]
	run = run[:strings.Index(run, "\n  }\n")]
	if !strings.Contains(run, "isBusy(") || !strings.Contains(run, "startMs: Date.now()") || strings.Contains(run, "slot.running)") {
		t.Errorf("maybeRun must test isBusy and stamp startMs when it sets running:\n%s", run)
	}
}

// Blind check F2 of run B10: the full view has a Refresh button that runs the outputs read at once (spec
// section 2), off while a read runs, with the word in rules.json.
func TestRefreshButton(t *testing.T) {
	src := readFile(t, "main.js")
	r := loadRules(t)
	if r.Words["refresh"] != "Refresh" {
		t.Errorf("word refresh = %q", r.Words["refresh"])
	}
	for _, need := range []string{`"files-refresh"`, "w.refresh", "this.refresh(cx2)"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	fn := src[strings.Index(src, "\n  refresh("):]
	fn = fn[:strings.Index(fn, "\n  }\n")]
	if !strings.Contains(fn, "maybeRun(true)") || !strings.Contains(fn, "loadList(") {
		t.Errorf("refresh must force an outputs run and reload the folder list:\n%s", fn)
	}
}

// Blind check F3 and F4 of run B10: the age row of the overview hovers the exact time (rule 17), and with
// nothing selected the overview shows the counts and "No file selected".
func TestOverviewAgeHoverAndEmptyCounts(t *testing.T) {
	m := runJS(t, `const sel = { kind: "output", name: "a.md", path: "C:\\proj\\a.md", exists: true, size: 120, at: "2026-12-09T11:59:00Z", agent: "claude-code", calls: 2, secret: false, private: false };
const age = overviewRows(rules, sel, NOW).find((r) => r[0] === rules.words.label_age);
out.ageText = age[1]; out.ageTip = age[3]; out.exact = fmtExact(Date.parse(sel.at));
const priv = overviewRows(rules, { kind: "output", private: true, at: "2026-12-09T11:59:00Z", agent: "x", calls: 1 }, NOW).find((r) => r[0] === rules.words.label_age);
out.privTip = priv[3];
const st = { doc: { store: "read", total: 3, outputs: [outp({ kind: "written" }), outp({ kind: "edited" }), outp({ exists: false })] }, err: "" };
out.empty = overviewEmpty(rules, st, NOW); out.emptyNoDoc = overviewEmpty(rules, null, NOW);
out.emptyNoStore = overviewEmpty(rules, { doc: { store: "no outputs list: x", total: 0, outputs: [] }, err: "" }, NOW);`)
	if str(t, m, "ageTip") != str(t, m, "exact") || str(t, m, "ageTip") == str(t, m, "ageText") || str(t, m, "privTip") != str(t, m, "exact") {
		t.Errorf("the age row hovers %q and %q, want the exact time %q", m["ageTip"], m["privTip"], m["exact"])
	}
	w := loadRules(t).Words
	if got := j(m, "empty"); !strings.Contains(got, "1 written | 1 edited | 1 gone") || !strings.Contains(got, w["select_file"]) {
		t.Errorf("empty overview with a read: %s", got)
	}
	if got := j(m, "emptyNoDoc"); strings.Contains(got, "written") || !strings.Contains(got, w["select_file"]) {
		t.Errorf("empty overview with no read: %s", got)
	}
	if got := j(m, "emptyNoStore"); strings.Contains(got, "no outputs list") || !strings.Contains(got, w["select_file"]) {
		t.Errorf("empty overview with no store must not invent counts: %s", got)
	}
	src := readFile(t, "main.js")
	if !strings.Contains(src, "overviewEmpty(r,") || !strings.Contains(src, "l[3] || l[1]") {
		t.Error("renderOverview must draw overviewEmpty and the tooltip of each row")
	}
}

// Blind check F6 of run B10: a peek that znd refused, or that timed out, turns Open off with its own hover.
func TestOpenOffWhenPeekFailed(t *testing.T) {
	m := runJS(t, `const sel = { kind: "output", path: "C:\\proj\\a.md", exists: true, size: 10, secret: false, private: false, link: false, type: "file" };
out.refused = openState(rules, sel, { lines: [], reason: "znd refused the call: a link is not followed" });
out.timeout = openState(rules, sel, { lines: [], reason: rules.words.timeout });
out.drive = openState(rules, sel, { lines: [], reason: "the folder is a drive root" });
out.gone = openState(rules, sel, { lines: [], reason: "gone" }); out.bin = openState(rules, sel, { lines: [], reason: "binary file" });
out.ok = openState(rules, sel, { lines: ["a"], reason: "" }); out.wait = openState(rules, sel, null);`)
	w := loadRules(t).Words
	for _, k := range []string{"refused", "timeout", "drive"} {
		s := m[k].(map[string]interface{})
		reason, _ := s["reason"].(string)
		if s["on"] != false || !strings.HasPrefix(reason, w["off_peek"][:strings.Index(w["off_peek"], "{")]) {
			t.Errorf("%s: Open must be off with the off_peek words, got %v", k, s)
		}
	}
	if !strings.Contains(m["refused"].(map[string]interface{})["reason"].(string), "a link is not followed") {
		t.Errorf("the hover names the reason: %v", m["refused"])
	}
	if m["gone"].(map[string]interface{})["reason"] != w["off_gone"] || m["bin"].(map[string]interface{})["reason"] != w["off_binary"] {
		t.Errorf("gone and binary keep their own words: %v %v", m["gone"], m["bin"])
	}
	if m["ok"].(map[string]interface{})["on"] != true || m["wait"].(map[string]interface{})["on"] != true {
		t.Errorf("a good peek and a peek still running keep Open on: %v %v", m["ok"], m["wait"])
	}
}

// Blind check F8 of run B10: the host calls the mod makes are all named in the recipe.
func TestRecipeNamesEveryHostCall(t *testing.T) {
	r := readFile(t, "RECIPE.md")
	calls := r[strings.Index(r, "Host calls:"):strings.Index(r, "| Herdr fact")]
	for _, need := range []string{"layout.select", "pane.focus", "focused()", "panes()", "pane.split", "pickFolder", "spaces()", "window()"} {
		if !strings.Contains(calls, need) {
			t.Errorf("the host call list lacks %s", need)
		}
	}
	src := readFile(t, "main.js")
	for _, used := range []string{`run("layout.select"`, `run("pane.focus"`, "focused()", "panes()"} {
		if !strings.Contains(src, used) {
			t.Errorf("main.js no longer makes the call %s, so the list may drop it", used)
		}
	}
}

// A newer peek answer is never overwritten by an older one, and an answer for another selection is dropped
// (start-time compare).
func TestAcceptAnswerStartTimeCompare(t *testing.T) {
	m := runJS(t, `out.fresh = acceptAnswer(0, 100, "a", "a"); out.newer = acceptAnswer(100, 200, "a", "a"); out.older = acceptAnswer(200, 100, "a", "a");
out.same = acceptAnswer(100, 100, "a", "a"); out.other = acceptAnswer(0, 300, "b", "a");`)
	if m["fresh"] != true || m["newer"] != true || m["older"] != false || m["same"] != false || m["other"] != false {
		t.Errorf("accept %v", m)
	}
	src := readFile(t, "main.js")
	if !regexp.MustCompile(`acceptAnswer\([\s\S]{0,300}peekStart`).MatchString(src) {
		t.Error("the peek answer must go through acceptAnswer with the held start time")
	}
}

func TestRootsOfSpaces(t *testing.T) {
	m := runJS(t, `const sp = [{ name: "alpha", folder: "C:\\proj\\alpha", machine: null }, { name: "alpha2", folder: "c:\\PROJ\\alpha", machine: null }, { name: "home", folder: "", machine: null },
  { name: "far", folder: "/srv/x", machine: "box" }, { name: "beta", folder: "D:\\work\\beta", machine: null }];
out.roots = rootsOf(sp, "C:\\Users\\me", null); out.none = rootsOf([], "C:\\Users\\me", null); out.picked = rootsOf([], "C:\\Users\\me", "E:\\picked\\one");
out.pickedIgnored = rootsOf(sp, "C:\\Users\\me", "E:\\picked\\one").length;`)
	if got := j(m, "roots"); got != `[{"folder":"C:\\proj\\alpha","name":"alpha"},{"folder":"C:\\Users\\me","name":"home"},{"folder":"D:\\work\\beta","name":"beta"}]` {
		t.Errorf("roots %s", got)
	}
	if j(m, "none") != "[]" || j(m, "picked") != `[{"folder":"E:\\picked\\one","name":"one"}]` || m["pickedIgnored"].(float64) != 3 {
		t.Errorf("none %s picked %s kept %v", j(m, "none"), j(m, "picked"), m["pickedIgnored"])
	}
}

// The root of one peek is the parent folder of an output path, never a drive root (spec step 2).
func TestPeekRootIsTheParentFolderNeverADrive(t *testing.T) {
	m := runJS(t, `out.a = peekRoot("C:\\proj\\docs\\a.md"); out.b = peekRoot("C:\\a.md"); out.c = peekRoot("/home/me/a.md"); out.d = peekRoot("/a.md"); out.e = peekRoot("a.md");
out.p1 = parentOf("C:\\proj\\a.md"); out.dr1 = isDriveRoot("C:"); out.dr2 = isDriveRoot("C:\\"); out.dr3 = isDriveRoot("/"); out.dr4 = isDriveRoot("C:\\proj");
out.j1 = joinPath("C:\\proj", "a.md"); out.j2 = joinPath("C:\\proj\\", "a.md"); out.j3 = joinPath("/home/me", "a.md");
out.parts = pathParts("C:\\proj", "C:\\proj\\src\\deep"); out.parts0 = pathParts("C:\\proj", "C:\\proj"); out.parts1 = pathParts("/home/me", "/home/me/x");`)
	want := map[string]string{"a": `"C:\\proj\\docs"`, "b": `null`, "c": `"/home/me"`, "d": `null`, "e": `null`, "p1": `"C:\\proj"`, "dr1": "true", "dr2": "true", "dr3": "true", "dr4": "false",
		"j1": `"C:\\proj\\a.md"`, "j2": `"C:\\proj\\a.md"`, "j3": `"/home/me/a.md"`,
		"parts":  `[{"label":"proj","path":"C:\\proj"},{"label":"src","path":"C:\\proj\\src"},{"label":"deep","path":"C:\\proj\\src\\deep"}]`,
		"parts0": `[{"label":"proj","path":"C:\\proj"}]`, "parts1": `[{"label":"me","path":"/home/me"},{"label":"x","path":"/home/me/x"}]`}
	for k, w := range want {
		if got := j(m, k); got != w {
			t.Errorf("%s = %s, want %s", k, got, w)
		}
	}
}

func TestOverviewAndPreview(t *testing.T) {
	m := runJS(t, `const sel = { kind: "output", name: "a.md", path: "C:\\proj\\docs\\a.md", exists: true, size: 120, at: "2026-12-09T11:59:00Z", agent: "claude-code", calls: 2, secret: false, private: false };
out.rows = overviewRows(rules, sel, NOW).map((r) => r[0] + "=" + r[1]);
out.file = overviewRows(rules, { kind: "entry", name: "n.txt", path: "C:\\proj\\n.txt", type: "file", size: 2048, at: "2026-12-09T11:00:00Z", secret: false, private: false }, NOW).map((r) => r[0]);
out.priv = overviewRows(rules, { kind: "output", private: true, at: "2026-12-09T11:00:00Z", agent: "x", calls: 1 }, NOW).map((r) => r[0] + "=" + r[1]);
out.p1 = previewText(rules, { lines: ["one", "two"], reason: "" }); out.p2 = previewText(rules, { lines: [], reason: "binary file" }); out.p3 = previewText(rules, null);
out.p4 = previewText(rules, { lines: [], reason: "secret file" }); out.p5 = previewText(rules, { lines: [], reason: "gone" });`)
	rows := j(m, "rows")
	for _, need := range []string{"a.md", `C:\\proj\\docs\\a.md`, "120 B", "claude-code", "2"} {
		if !strings.Contains(rows, need) {
			t.Errorf("the overview of an output lacks %q: %s", need, rows)
		}
	}
	if strings.Contains(j(m, "file"), "CALLS") || strings.Contains(j(m, "file"), "AGENT") {
		t.Errorf("a plain file has no agent and no calls: %s", j(m, "file"))
	}
	if strings.Contains(j(m, "priv"), "docs") || strings.Contains(j(m, "priv"), "PATH") {
		t.Errorf("a private row names no path: %s", j(m, "priv"))
	}
	if str(t, m, "p1") != "one\ntwo" || !strings.HasPrefix(str(t, m, "p2"), "No preview: binary file") || str(t, m, "p4") != "not shown" || !strings.Contains(str(t, m, "p5"), "This file is gone") {
		t.Errorf("previews %v", m)
	}
	if str(t, m, "p3") != loadRules(t).Words["reading_preview"] {
		t.Errorf("no answer yet reads %q", m["p3"])
	}
}

func TestSizeAndAgeText(t *testing.T) {
	m := runJS(t, `out.s = [0, 120, 2048, 1536, 1048576, 5242880].map(fmtSize); out.a = [5, 59, 60, 3600, 90000].map((s) => fmtAge(rules, s));`)
	if got := j(m, "s"); got != `["0 B","120 B","2 KB","1.5 KB","1 MB","5 MB"]` {
		t.Errorf("sizes %s", got)
	}
	if got := j(m, "a"); got != `["5 s","59 s","1 min","1 h","1 d"]` {
		t.Errorf("ages %s", got)
	}
}

func TestCompactPieces(t *testing.T) {
	m := runJS(t, `const rows = [outp({ kind: "written" }), outp({ kind: "edited" }), outp({ kind: "edited" }), outp({ exists: false })];
out.counts = compactCounts(rules, { outputs: rows, total: 4 }); out.counts0 = compactCounts(rules, { outputs: [], total: 0 });
out.line = compactLine(rules, rows[1], NOW);`)
	if got := str(t, m, "counts"); got != "1 written | 2 edited | 1 gone" {
		t.Errorf("counts %q", got)
	}
	if got := str(t, m, "counts0"); got != "No outputs in 24 h" {
		t.Errorf("empty counts %q", got)
	}
	if line := str(t, m, "line"); !strings.Contains(line, "edited") || !strings.Contains(line, "a.md") || !strings.Contains(line, "1 min") {
		t.Errorf("compact line %q", line)
	}
}

// Every child of the compact panel is a whole number of grid rows (rows of 22 px, gap of 8 px), the test A9 of
// the cockpit spec, and the grid equals the token file.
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

// The mod starts only znd, with the three argument shapes of rules.json, reads two files and writes none.
func TestRunsOnlyTheThreeZndFilesCommands(t *testing.T) {
	r := loadRules(t)
	if r.Program != "znd" || strings.Join(r.ArgvOutputs, " ") != "files outputs --json" || strings.Join(r.ArgvList, " ") != "files list --json" || strings.Join(r.ArgvPeek, " ") != "files peek --json" {
		t.Errorf("program %q argv %v %v %v", r.Program, r.ArgvOutputs, r.ArgvList, r.ArgvPeek)
	}
	if r.OutputsHours != 24 || r.OutputsLimit != 200 || r.PeekLines != 12 || r.RerunMS != 15000 {
		t.Errorf("limits %d hours %d rows %d lines, rerun %d ms", r.OutputsHours, r.OutputsLimit, r.PeekLines, r.RerunMS)
	}
	src := readFile(t, "main.js")
	if n := strings.Count(src, "exec("); n != 1 || !strings.Contains(src, "exec(PROGRAM, argv") {
		t.Errorf("main.js must call exec once, with PROGRAM and an argv built from rules.json (found %d)", n)
	}
	if n := strings.Count(src, `readText(appHome() + "/`); n != 2 {
		t.Errorf("main.js reads %d app home files, want 2 (mods/znd-files/rules.json and tokens/znd.json)", n)
	}
	for _, bad := range []string{"writeTextFile", "writeFile", "appendFile", "rmFile", "removeFile", "child_process", "spawn(\"", "shell", "fetch(", "http", "--yes", "--dry-run", "Confirm", "pickFiles", "playSound", "watchFolder"} {
		if strings.Contains(src, bad) {
			t.Errorf("main.js names %s", bad)
		}
	}
	if !strings.Contains(src, `import { View, div } from "gpui-kit";`) || !strings.Contains(src, `import { v_flex, h_flex, ScrollHandle } from "gpui-base";`) {
		t.Error("View and div come from gpui-kit, the flex helpers from gpui-base")
	}
	for _, need := range []string{`"--root"`, `"--dir"`, `"--path"`, `"--lines"`} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks the argument %s", need)
		}
	}
}

// The draw code: a single click selects a file and opens a folder, Open goes through pane.split with the
// viewer and props.file, Back sits at the top left and the mouse back button acts window-wide (rules 13, 14, 19).
func TestFullViewSource(t *testing.T) {
	src := readFile(t, "main.js")
	for _, need := range []string{`.on_click((e, cx2) => this.clickEntry(`, `.on_click((e, cx2) => this.clickOutput(`, `this.openInViewer("znd-viewer", s.file)`, `props: viewerProps(file)`, `run("pane.split", { direction: "right", mod: mod,`,
		`.on_mouse_down("back", () => this.back())`, `.on_window_mouse_up("back", () => this.back())`, `"files-back"`, `"files-open"`, `"files-pick"`,
		".hover((s)", ".active((s)", ".focus((s)", `e.keystroke === "enter"`, "button_off_opacity", "overflow_y_scrollbar", "FOCUS_HANDLES", "pickFolder"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	if !regexp.MustCompile(`openInViewer\([\s\S]{0,500}"znd.view.before"[\s\S]{0,400}pane\.split`).MatchString(src) {
		t.Error("openInViewer must keep the view in znd.view.before and show Terminals before pane.split")
	}
	if !strings.Contains(src, `v !== "files" && ["terminals", "settings", "burn", "git", "rules", "skills", "machine", "run", "world"].indexOf(v)`) {
		t.Error("Back must know the views it can return to, world included, and not files")
	}
	for _, need := range []string{`h(r.outputs_px)`, `listPx: listColumnPx(`, `.flex_none()`, `.overflow_hidden()`} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks the fixed size piece %q", need)
		}
	}
	var fixed struct {
		OutputsPX int `json:"outputs_px"`
		DetailPX  int `json:"detail_px"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &fixed); err != nil || fixed.OutputsPX <= 0 {
		t.Errorf("rules.json needs outputs_px and detail_px above zero: %+v %v", fixed, err)
	}
}

// The on-demand rule (step 6 of the git-reading spec): the mod reads only while a view of it shows, and the
// picked folder is kept in shared, not in a file.
func TestReadsOnlyWhileAViewShows(t *testing.T) {
	src := readFile(t, "main.js")
	tick := src[strings.Index(src, "cx.timer.every("):]
	tick = tick[:strings.Index(tick, "\n    });")]
	if !strings.Contains(tick, "this.wasShown") || !strings.Contains(tick, "w.visible === false") {
		t.Error("the timer must skip a tick while the window is hidden or no view of this mod shows")
	}
	if !regexp.MustCompile(`viewOpened\(this\.kind[\s\S]{0,500}maybeRun\(true\)`).MatchString(src) {
		t.Error("render must force one outputs run when the view opens")
	}
	if !strings.Contains(src, `setShared("znd.files.picked"`) {
		t.Error("the picked folder is kept in shared")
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
	for _, line := range []string{"runs: znd files outputs --json, znd files list --json, znd files peek --json\n", "acts: no\n"} {
		if !strings.Contains(r, "\n"+line) {
			t.Errorf("RECIPE.md lacks the line %q", strings.TrimSpace(line))
		}
	}
	if strings.ContainsRune(r, rune(0x2014)) {
		t.Error("RECIPE.md holds an em dash")
	}
	for _, f := range []string{"main.js", "rules.json", "RECIPE.md", "mod.json", "files_test.go", "doc.go"} {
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

// The rail, the layout, the catalog and the other mods know the panel.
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
		if e.ID == "files" {
			found = true
			if e.Child != "panel-files" || e.Mod != "znd-files" || e.Centre != "files" {
				t.Errorf("rail entry files = %+v", e)
			}
		}
	}
	if !found {
		t.Error("rail has no files entry")
	}
	if _, ok := rail.Soon["files"]; ok {
		t.Error("soon still names files")
	}
	layout := readFile(t, herdrRoot+"/layouts/groundwork.json")
	for _, need := range []string{`"id": "panel-files"`, `"mod": "znd-files", "props": { "view": "panel" }`, `"id": "files"`, `"mod": "znd-files", "props": { "view": "files" }`} {
		if !strings.Contains(layout, need) {
			t.Errorf("layout lacks %s", need)
		}
	}
	if strings.Index(layout, `"id": "files"`) < strings.Index(layout, `"id": "machine"`) {
		t.Error("the centre block files must come after machine")
	}
	cat := readFile(t, herdrRoot+"/catalog.json")
	for _, need := range []string{`"id": "znd-files"`, `"needs": ["groundwork-layout", "znd", "znd-viewer"]`, `"recipe": "herdr-app/mods/znd-files/RECIPE.md"`, `"view": "files"`, `"folder": "herdr-app/mods/znd-files"`} {
		if !strings.Contains(cat, need) {
			t.Errorf("catalog lacks %s", need)
		}
	}
	for _, mod := range []string{"burn", "next-move", "station", "rules", "skills", "machine"} {
		if !strings.Contains(readFile(t, herdrRoot+"/mods/"+mod+"/main.js"), `"files", "run", "world"]`) {
			t.Errorf("%s keptView does not know the files view", mod)
		}
	}
	if !strings.Contains(readFile(t, herdrRoot+"/mods/znd-settings/rules.json"), `"machine", "znd-files"`) {
		t.Error("znd-settings version_mods must list znd-files")
	}
}
