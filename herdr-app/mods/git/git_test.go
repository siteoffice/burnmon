package gitpanel

// Run B5, turn B5.2: the tests of the Git panel mod. The pure rules of main.js (fitsTable, saveChecks,
// buildArgv, exitText, the strip steps, applyTick, gridPlan) run in node with the real function sources
// cut out of main.js, as the Next move tests do for the rail. Node is started from go test; a test skips
// when node is missing. The class that draws is checked by source, because gpui-kit needs Herdr.

import (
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
var pureFns = []string{"pad2", "fmtExact", "fmtAge", "fill", "firstLine", "stageOf", "fitsTable", "isUnsafePath", "savePaths",
	"saveChecks", "tagChecks", "buildArgv", "exitText", "stripPick", "stripCopy", "stripEdit", "stripOnDry", "stripConfirm",
	"stripKey", "stripCancel", "stripSelect", "stripDone", "snapState", "applyTick", "countLine", "gridH", "gridPlan", "compactRows",
	"reviewCompactRows", "keyOutcome", "landNote", "stripClickAway", "isShown", "tickMark", "hiddenPublished", "detailExtra",
	// The Review view (run B11).
	"lastFolder", "reviewKey", "parseReviewKey", "groupFiles", "headlineOf", "landHandOff", "landGate", "landStripRepo",
	"diffStart", "diffAnswer", "diffRows", "isListedRead", "reportOpen", "viewerSteps", "backChild",
	// The Review list (run B47).
	"reviewListRows", "reviewListState", "reviewPickFor", "firstSelection",
	// The repairs of the B11.3 blind check (run B11, turn B11.4).
	"landState", "headMoved", "rowPress", "receiptRows"}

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

// runJS runs a scenario in node against the real function sources and rules.json. The scenario sets
// `out`; the result is its JSON.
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
const repo = (o) => Object.assign({ id: "r", name: "r", path: "C:/work/r", branch: "main", detached: false, dirty: 0, ahead: 0, behind: 0,
  conflicts: 0, github: "o/r", prs: 0, published: false, files: [], files_total: 0, lane: [
  { stage: "Changes", state: "done", note: "clean" }, { stage: "Saved", state: "done", note: "" }, { stage: "Shared", state: "done", note: "" },
  { stage: "Review", state: "done", note: "" }, { stage: "Merged", state: "done", note: "" }, { stage: "Released", state: "done", note: "" }] }, o || {});
const withLane = (r, name, state) => { r.lane = r.lane.map((s) => s.stage === name ? Object.assign({}, s, { state: state }) : s); return r; };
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

func asBool(t *testing.T, m map[string]interface{}, k string) bool {
	t.Helper()
	v, ok := m[k].(bool)
	if !ok {
		t.Fatalf("%s is not a bool in %v", k, m)
	}
	return v
}

func asString(t *testing.T, m map[string]interface{}, k string) string {
	t.Helper()
	v, ok := m[k].(string)
	if !ok {
		t.Fatalf("%s is not a string in %v", k, m)
	}
	return v
}

// fits_table: for each stage state, the five buttons are on or off as the table says.
func TestFitsTable(t *testing.T) {
	m := runJS(t, `
const on = (r) => { const f = fitsTable(rules, r); return ["save","share","land","tag","sync"].map((k) => f[k].on ? k : "-").join(","); };
out.clean = on(repo());
out.dirty = on(withLane(repo({ dirty: 2 }), "Changes", "active"));
out.conflicts = fitsTable(rules, withLane(repo({ conflicts: 1 }), "Changes", "bad")).save;
out.saved = on(withLane(repo(), "Saved", "active"));
out.review = on(withLane(repo({ prs: 1 }), "Review", "active"));
out.noPr = fitsTable(rules, withLane(repo({ prs: 0 }), "Review", "active")).land;
out.prsNotRead = fitsTable(rules, withLane(repo({ prs: -1 }), "Review", "active")).land;
out.noGithub = fitsTable(rules, withLane(repo({ github: "" }), "Review", "off")).land;
out.tag = on(withLane(repo(), "Released", "todo"));
out.behind = on(repo({ behind: 2 }));
out.detached = on(withLane(repo({ detached: true, branch: "" }), "Changes", "bad"));
`)
	want := map[string]string{
		"clean": "-,-,-,-,-", "dirty": "save,-,-,-,-", "saved": "-,share,-,-,-", "review": "-,-,land,-,-",
		"tag": "-,-,-,tag,-", "behind": "-,-,-,-,sync", "detached": "save,-,-,-,-",
	}
	for k, w := range want {
		if got := asString(t, m, k); got != w {
			t.Errorf("%s: buttons on = %q, want %q", k, got, w)
		}
	}
	reasons := map[string]string{"conflicts": "conflicts", "noPr": "No pull request", "prsNotRead": "Git reading to github", "noGithub": "No GitHub remote"}
	for k, w := range reasons {
		f := m[k].(map[string]interface{})
		if f["on"] != false || !strings.Contains(f["reason"].(string), w) {
			t.Errorf("%s: %v, want off with a reason holding %q", k, f, w)
		}
	}
}

// save_argv: Save builds the dry run list; Confirm builds the same with --yes.
func TestSaveArgv(t *testing.T) {
	m := runJS(t, `
const r = repo({ files: ["a.txt", "docs/b c.md", "d.txt"] });
const form = { message: "fix the thing", checked: { "a.txt": true, "docs/b c.md": true } };
out.dry = buildArgv(rules, "save", r, form, rules.mode_dry);
out.yes = buildArgv(rules, "save", r, form, rules.mode_yes);
`)
	dry, _ := json.Marshal(m["dry"])
	yes, _ := json.Marshal(m["yes"])
	wantDry := `["git","save","--cwd","C:/work/r","--files","a.txt","docs/b c.md","--message","fix the thing","--dry-run"]`
	wantYes := strings.Replace(wantDry, `"--dry-run"`, `"--yes"`, 1)
	if string(dry) != wantDry || string(yes) != wantYes {
		t.Errorf("dry %s\nyes %s\nwant %s\n     %s", dry, yes, wantDry, wantYes)
	}
}

// save_checks: an empty selection, a 73-character message and a message ending in "." keep Save off.
func TestSaveChecks(t *testing.T) {
	m := runJS(t, `
out.none = saveChecks(rules, [], "ok");
out.empty = saveChecks(rules, ["a"], "  ");
out.long = saveChecks(rules, ["a"], "x".repeat(73));
out.edge = saveChecks(rules, ["a"], "x".repeat(72));
out.period = saveChecks(rules, ["a"], "Fix it.");
out.good = saveChecks(rules, ["a"], "Fix it");
`)
	for k, w := range map[string]string{"none": "Tick at least one file", "empty": "Write a message", "long": "over 72", "period": "period"} {
		if got := asString(t, m, k); !strings.Contains(got, w) {
			t.Errorf("%s: %q, want a reason holding %q", k, got, w)
		}
	}
	if asString(t, m, "edge") != "" || asString(t, m, "good") != "" {
		t.Errorf("72 characters and a plain message must pass: edge %q good %q", m["edge"], m["good"])
	}
}

// save_paths_from_files_only: a ticked path outside files is never passed; ".", "*", "-A" and absolute
// paths never reach argv.
func TestSavePathsFromFilesOnly(t *testing.T) {
	m := runJS(t, `
const r = repo({ files: ["a.txt", ".", "-A", "*", "C:/abs.txt", "/etc/x", "ok/b.txt"] });
const checked = { "a.txt": true, ".": true, "-A": true, "*": true, "C:/abs.txt": true, "/etc/x": true, "ok/b.txt": true, "outside.txt": true };
out.paths = savePaths(rules, r.files, checked);
out.argv = buildArgv(rules, "save", r, { message: "m", checked: checked }, rules.mode_dry);
`)
	paths, _ := json.Marshal(m["paths"])
	if string(paths) != `["a.txt","ok/b.txt"]` {
		t.Errorf("paths = %s, want only a.txt and ok/b.txt", paths)
	}
	argv, _ := json.Marshal(m["argv"])
	for _, bad := range []string{`"outside.txt"`, `"."`, `"-A"`, `"*"`, `"C:/abs.txt"`, `"/etc/x"`} {
		if strings.Contains(string(argv), bad) {
			t.Errorf("argv holds %s: %s", bad, argv)
		}
	}
}

// tag_argv: Tag builds --tag and --message and needs a tag value.
func TestTagArgv(t *testing.T) {
	m := runJS(t, `
out.argv = buildArgv(rules, "tag", repo(), { tag: " v0.6.1 ", message: "Release 0.6.1" }, rules.mode_dry);
out.noTag = tagChecks(rules, "  ", "m");
out.ok = tagChecks(rules, "v1", "m");
`)
	argv, _ := json.Marshal(m["argv"])
	if string(argv) != `["git","tag","--cwd","C:/work/r","--tag","v0.6.1","--message","Release 0.6.1","--dry-run"]` {
		t.Errorf("tag argv = %s", argv)
	}
	if !strings.Contains(asString(t, m, "noTag"), "tag") || asString(t, m, "ok") != "" {
		t.Errorf("tagChecks: noTag %q ok %q", m["noTag"], m["ok"])
	}
}

// no_shell: the program is znd only; the one exec call names PROGRAM and no argv starts with a shell.
func TestNoShell(t *testing.T) {
	src := readFile(t, "main.js")
	if !strings.Contains(src, `const PROGRAM = "znd";`) {
		t.Error(`main.js lacks const PROGRAM = "znd";`)
	}
	execs := regexp.MustCompile(`\bexec\(`).FindAllString(src, -1)
	if len(execs) != 1 || !strings.Contains(src, "await exec(PROGRAM, argv,") {
		t.Errorf("want exactly one exec call, with PROGRAM: found %d", len(execs))
	}
	for _, shell := range []string{`"cmd"`, `"cmd.exe"`, `"powershell"`, `"pwsh"`, `"bash"`, `"sh"`, `"/bin/sh"`, `"-c"`, `"/c"`} {
		if strings.Contains(src, shell) {
			t.Errorf("main.js names the shell word %s", shell)
		}
	}
	m := runJS(t, `
const r = repo({ files: ["a"] });
out.firsts = ["save","share","land","tag","sync"].map((k) => buildArgv(rules, k, r, { message: "m", tag: "t", checked: { a: true } }, rules.mode_dry)[0]);
`)
	for _, f := range m["firsts"].([]interface{}) {
		if f != "git" {
			t.Errorf("an argv starts with %v, want git (after the program znd)", f)
		}
	}
}

// cancel_runs_nothing: Cancel and Esc start no run, and no exec call is made.
func TestCancelRunsNothing(t *testing.T) {
	m := runJS(t, `
const s0 = stripPick(rules, repo(), "share");
const s1 = stripOnDry(rules, s0, { code: 0, stdout: "# runs in: x\ngit push\n# expect: pushed\n", stderr: "" });
const c = stripCancel();
const k = stripKey(s1, "escape", false);
out.cancelRun = c.run; out.cancelStrip = c.strip === null;
out.escRun = k.run; out.escStrip = k.strip === null;
`)
	if asBool(t, m, "cancelRun") || !asBool(t, m, "cancelStrip") || asBool(t, m, "escRun") || !asBool(t, m, "escStrip") {
		t.Errorf("cancel: %v", m)
	}
	if !strings.Contains(fnSource(t, readFile(t, "main.js"), "stripCancel"), "run: false") {
		t.Error("stripCancel must say run: false")
	}
}

// exit_text: exit codes 0, 1, 2, 5 and 9 map to their texts.
func TestExitText(t *testing.T) {
	m := runJS(t, `
out.c0 = exitText(rules, 0, ""); out.c1 = exitText(rules, 1, "\n boom \nmore");
out.c2 = exitText(rules, 2, "bad flag"); out.c5 = exitText(rules, 5, "no engine\nx"); out.c9 = exitText(rules, 9, "odd");
`)
	want := map[string]string{"c0": "Done, check the stage line", "c1": "A step failed: boom", "c2": "znd refused the call (usage): bad flag",
		"c5": "Refused: no engine", "c9": "znd stopped with exit 9: odd"}
	for k, w := range want {
		if got := asString(t, m, k); got != w {
			t.Errorf("%s = %q, want %q", k, got, w)
		}
	}
}

// land_two_press: the first Confirm on Land runs nothing; the second runs the --yes list once.
func TestLandTwoPress(t *testing.T) {
	m := runJS(t, `
let s = stripPick(rules, repo(), "land");
out.phase0 = s.phase;
s = stripOnDry(rules, s, { code: 0, stdout: "# runs in: x\npy land\n# expect: merged\n", stderr: "" });
out.phase1 = s.phase; out.snippet = s.snippet; out.expect = s.expect;
const a = stripConfirm(s); s = a.strip; out.firstRun = a.run; out.armed = s.armed;
const b = stripConfirm(s); s = b.strip; out.secondRun = b.run; out.phase2 = s.phase;
const c = stripConfirm(s); out.thirdRun = c.run;
`)
	if asString(t, m, "phase0") != "dry" || asString(t, m, "phase1") != "ready" || asString(t, m, "phase2") != "running" {
		t.Errorf("phases: %v", m)
	}
	if asBool(t, m, "firstRun") || !asBool(t, m, "armed") || !asBool(t, m, "secondRun") || asBool(t, m, "thirdRun") {
		t.Errorf("presses: first %v armed %v second %v third %v", m["firstRun"], m["armed"], m["secondRun"], m["thirdRun"])
	}
	if asString(t, m, "snippet") != "# runs in: x\npy land" || asString(t, m, "expect") != "merged" {
		t.Errorf("snippet %q expect %q", m["snippet"], m["expect"])
	}
}

// land_reset: Esc, Cancel and a new repo selection reset a half-confirmed Land to the dry run step.
func TestLandReset(t *testing.T) {
	m := runJS(t, `
const armed = () => { let s = stripPick(rules, repo(), "land"); s = stripOnDry(rules, s, { code: 0, stdout: "x", stderr: "" }); return stripConfirm(s).strip; };
out.esc = stripKey(armed(), "escape", false).strip === null;
out.cancel = stripCancel().strip === null;
out.other = stripSelect(armed(), "other") === null;
out.same = stripSelect(armed(), "r") !== null;
const again = stripPick(rules, repo(), "land");
out.againPhase = again.phase; out.againArmed = again.armed;
`)
	for _, k := range []string{"esc", "cancel", "other", "same"} {
		if !asBool(t, m, k) {
			t.Errorf("%s: %v", k, m)
		}
	}
	if asString(t, m, "againPhase") != "dry" || asBool(t, m, "againArmed") {
		t.Errorf("a new Land press must start at the dry run: %v", m)
	}
}

// land_enter_ignored: Enter never confirms a Land; for other recipes Enter confirms unless a text field has the keyboard.
func TestLandEnterIgnored(t *testing.T) {
	m := runJS(t, `
const ready = (recipe) => stripOnDry(rules, stripPick(rules, repo(), recipe), { code: 0, stdout: "x", stderr: "" });
let land = ready("land");
out.landEnter = stripKey(land, "enter", false).run;
land = stripConfirm(land).strip;
out.landArmedEnter = stripKey(land, "enter", false).run;
out.shareEnter = stripKey(ready("share"), "enter", false).run;
out.shareEnterText = stripKey(ready("share"), "enter", true).run;
`)
	if asBool(t, m, "landEnter") || asBool(t, m, "landArmedEnter") || !asBool(t, m, "shareEnter") || asBool(t, m, "shareEnterText") {
		t.Errorf("enter: %v", m)
	}
}

// land_no_engine: a dry run that exits 5 shows the reason and no Confirm runs.
func TestLandNoEngine(t *testing.T) {
	m := runJS(t, `
let s = stripPick(rules, repo(), "land");
s = stripOnDry(rules, s, { code: 5, stdout: "", stderr: "groundwork_engine is not set\n" });
out.phase = s.phase; out.err = s.err; out.run = stripConfirm(s).run;
`)
	if asString(t, m, "phase") != "refused" || asString(t, m, "err") != "Refused: groundwork_engine is not set" || asBool(t, m, "run") {
		t.Errorf("land without engine: %v", m)
	}
	if !strings.Contains(readFile(t, "main.js"), `s.phase === "ready"`) {
		t.Error("the Confirm button must show only in phase ready")
	}
}

// age_format: 45, 720, 18000 and 1641600 seconds give "45 s", "12 min", "5 h", "19 d".
func TestAgeFormat(t *testing.T) {
	m := runJS(t, `out.a = [45, 720, 18000, 1641600].map((s) => fmtAge(rules, s));`)
	got, _ := json.Marshal(m["a"])
	if string(got) != `["45 s","12 min","5 h","19 d"]` {
		t.Errorf("ages = %s", got)
	}
}

// list_state_text: the data is `znd git list --json` (run B26). off says Git reading is off, a missing
// answer says znd gave nothing, a list with no read time says its own line. No "too old" state is left.
func TestListStateText(t *testing.T) {
	m := runJS(t, `
out.off = snapState(rules, { setting: "off", repos: [] }, 0).kind;
out.missing = snapState(rules, null, 0).kind;
out.bad = snapState(rules, { setting: "local", read_at: "2026-12-09T10:00:00Z" }, 0).kind;
out.line = snapState(rules, { setting: "local", read_at: "", line: "No folder to scan.", repos: [] }, 0).kind;
out.repos = applyTick({}, { read_at: "x", repos: [repo()] }, 0).repos.length;
out.fresh = snapState(rules, { setting: "local", read_at: "2026-12-09T10:00:00Z", repos: [] }, Date.parse("2026-12-09T10:00:30Z"));
out.stale = snapState(rules, { setting: "local", read_at: "2026-12-09T10:00:00Z", repos: [] }, Date.parse("2026-12-09T10:01:30Z")).stale;
out.count = countLine(rules, [repo(), repo({ published: false })], { kind: "ok", stale: true, ageSec: 90 });
`)
	if asString(t, m, "off") != "off" || asString(t, m, "missing") != "missing" || asString(t, m, "bad") != "bad" || asString(t, m, "line") != "line" || m["repos"].(float64) != 1 {
		t.Errorf("snapState: %v", m)
	}
	if f := m["fresh"].(map[string]interface{}); f["kind"] != "ok" || f["stale"] != false || !asBool(t, m, "stale") {
		t.Errorf("fresh %v stale %v", m["fresh"], m["stale"])
	}
	if asString(t, m, "count") != "2 repos, 2 open, 0 published, stale, 1 min" {
		t.Errorf("count line = %q", m["count"])
	}
	var rules struct {
		Words map[string]string `json:"words"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &rules); err != nil {
		t.Fatal(err)
	}
	if _, has := rules.Words["too_old"]; has {
		t.Error("rules.json still has the word too_old")
	}
	if rules.Words["git_off"] != "Git reading is off. Turn it on in Settings, Git reading." || rules.Words["no_snapshot"] == "" || rules.Words["no_repos"] != "No repo in this unit" {
		t.Errorf("words: %v", rules.Words)
	}
	src := readFile(t, "main.js")
	for _, need := range []string{`st.kind === "off"`, `st.kind === "missing"`, `st.kind === "line"`, "if (empty)"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	if strings.Contains(src, "snap.git_repos") || strings.Contains(src, "/.burnmon/snapshot.json") {
		t.Error("main.js still reads the snapshot field git_repos")
	}
}

// reads_on_demand: the mod reads only while one of its views shows. The compact view shows while the
// panel is git, the full view while the centre view is git. The read is `znd git list --json`.
func TestReadsOnDemand(t *testing.T) {
	m := runJS(t, `
out.panelOn = isShown("panel", "git", "terminals");
out.panelOff = isShown("panel", "waits", "git");
out.fullOn = isShown("git", "waits", "git");
out.fullOff = isShown("git", "git", "terminals");
`)
	if !asBool(t, m, "panelOn") || asBool(t, m, "panelOff") || !asBool(t, m, "fullOn") || asBool(t, m, "fullOff") {
		t.Errorf("isShown: %v", m)
	}
	src := readFile(t, "main.js")
	if !strings.Contains(src, `["git", "list", "--json"`) {
		t.Error("refresh must run znd git list --json")
	}
	tick := src[strings.Index(src, "cx.timer.every("):]
	tick = tick[:strings.Index(tick, "\n    });")]
	if !strings.Contains(tick, "this.shows()") {
		t.Error("the timer must read only while a view shows (this.shows())")
	}
	if strings.Contains(src, "watchFolder(") {
		t.Error("the mod must not wake on every write of the .burnmon folder")
	}
	confirm := src[strings.Index(src, "  confirm(cx, viaKey)"):]
	confirm = confirm[:strings.Index(confirm, "  cancel(cx)")]
	if !strings.Contains(confirm, "this.refresh(true)") {
		t.Error("a Confirm must read once more with --refresh")
	}
}

// look_faults (run B26, step 10): the stage name column holds a mark plus "Released" at 12 px on one line,
// a cut name shows in full on hover, and a Save row draws a tick box (the Checkbox has no styling, so the
// mod draws the indicator itself).
func TestLookFaults(t *testing.T) {
	m := runJS(t, `
out.on = tickMark(rules, true); out.off = tickMark(rules, false);
out.hidden = hiddenPublished([repo({ published: true }), repo({ published: false }), repo({ published: true })]);
out.col = rules.stage_col_px;
out.need = ("* " + "Released").length * 7.2;
`)
	if asString(t, m, "on") == asString(t, m, "off") || asString(t, m, "on") == "" || asString(t, m, "off") == "" {
		t.Errorf("tick marks: on %q off %q", m["on"], m["off"])
	}
	if m["hidden"].(float64) != 2 {
		t.Errorf("hiddenPublished = %v, want 2", m["hidden"])
	}
	if m["col"] == nil || m["col"].(float64) < m["need"].(float64) {
		t.Errorf("stage_col_px = %v, need at least %v for a mark plus Released at 12 px", m["col"], m["need"])
	}
	src := readFile(t, "main.js")
	detail := src[strings.Index(src, "  renderDetail("):strings.Index(src, "  renderStrip(")]
	if !strings.Contains(detail, "r.stage_col_px") || !strings.Contains(detail, ".tooltip(s.stage") {
		t.Error("the stage column must use stage_col_px and show a cut name on hover")
	}
	form := src[strings.Index(src, "  renderForm("):]
	if !strings.Contains(form, "tickMark(") {
		t.Error("a Save row must draw its tick box with tickMark")
	}
	if !strings.Contains(src, "hiddenPublished(") {
		t.Error("the compact foot must count the published repos it hides")
	}
}

// form_holds_on_tick: a data tick during a confirm leaves the typed message and the ticks unchanged.
func TestFormHoldsOnTick(t *testing.T) {
	m := runJS(t, `
let s = stripPick(rules, repo({ files: ["a"] }), "save");
s = stripEdit(s, { message: "half typed", checked: { a: true } });
const before = JSON.stringify(s);
const model = { strip: s, repos: [] };
const next = applyTick(model, { read_at: "2026-12-09T10:00:00Z", repos: [repo()] }, 1);
out.same = next.strip === s; out.unchanged = JSON.stringify(next.strip) === before;
out.repos = next.repos.length;
`)
	if !asBool(t, m, "same") || !asBool(t, m, "unchanged") || m["repos"].(float64) != 1 {
		t.Errorf("tick: %v", m)
	}
	src := readFile(t, "main.js")
	if !strings.Contains(src, "InputState.new(") || strings.Contains(fnSource(t, src, "applyTick"), "strip =") {
		t.Error("the text fields must be retained InputState made in init, and a tick must not touch the strip")
	}
	// InputState.new belongs in init, never in render (gpui-kit.d.ts).
	render := src[strings.Index(src, "  render(cx) {"):]
	if strings.Contains(render, "InputState.new(") {
		t.Error("InputState.new must not be called in or after render")
	}
}

// A change of the form drops a snippet already shown, so Confirm matches what the strip displays.
func TestEditDropsSnippet(t *testing.T) {
	m := runJS(t, `
let s = stripPick(rules, repo(), "save");
s = stripEdit(s, { message: "one" });
s = stripCopy(s, { phase: "dry" });
s = stripOnDry(rules, s, { code: 0, stdout: "snippet", stderr: "" });
out.ready = s.phase;
s = stripEdit(s, { message: "two" });
out.phase = s.phase; out.snippet = s.snippet; out.run = stripConfirm(s).run;
`)
	if asString(t, m, "ready") != "ready" || asString(t, m, "phase") != "form" || asString(t, m, "snippet") != "" || asBool(t, m, "run") {
		t.Errorf("edit: %v", m)
	}
}

// no_write: the mod module calls no write host call and imports none.
func TestNoWrite(t *testing.T) {
	src := readFile(t, "main.js")
	imp := regexp.MustCompile(`import \{([^}]*)\} from "herdr"`).FindStringSubmatch(src)
	if imp == nil {
		t.Fatal("no herdr import")
	}
	for _, bad := range []string{"writeTextFile", "writeFile", "appendFile", "removeFile", "mkdir", "rename", "remove", "copyFile"} {
		if strings.Contains(src, bad) {
			t.Errorf("main.js names the write call %s", bad)
		}
	}
	if !strings.Contains(imp[1], "readTextFile") || strings.Contains(imp[1], "watchFolder") {
		t.Errorf("import line: %s", imp[1])
	}
}

// The text field and checklist exports live in gpui-base, not gpui-kit (herdr-app check found it:
// "Could not find export 'Input' in module 'gpui-kit'").
func TestImportsFromTheRightModules(t *testing.T) {
	src := readFile(t, "main.js")
	if !strings.Contains(src, `import { v_flex, h_flex, Input, InputState, Checkbox, ScrollHandle } from "gpui-base";`) {
		t.Error("Input, InputState and Checkbox must come from gpui-base")
	}
	if !strings.Contains(src, `import { View, div } from "gpui-kit";`) {
		t.Error("View and div come from gpui-kit")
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
	for _, line := range []string{"runs: znd git save, znd git share, znd git land, znd git tag, znd git sync, znd review show --json, znd review diff --json\n", "acts: yes\n"} {
		if !strings.Contains(r, "\n"+line) {
			t.Errorf("RECIPE.md lacks the line %q", strings.TrimSpace(line))
		}
	}
	if strings.ContainsRune(r, '\u2014') {
		t.Error("RECIPE.md holds an em dash")
	}
	for _, f := range []string{"main.js", "rules.json", "RECIPE.md", "mod.json", "git_test.go"} {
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

// A9: every child of the compact panel has a top and a height of whole grid rows (rows of 22, gap 8).
func TestCompactGridWholeRows(t *testing.T) {
	m := runJS(t, `
out.plans = [0, 1, 2, 3, 4, 7].map((n) => gridPlan(rules, compactRows(rules, n)));
out.row = rules.grid.row; out.gap = rules.grid.gap;
`)
	row, gap := int(m["row"].(float64)), int(m["gap"].(float64))
	if row != 22 || gap != 8 {
		t.Fatalf("grid = %d and %d, want 22 and 8", row, gap)
	}
	for _, p := range m["plans"].([]interface{}) {
		for _, c := range p.([]interface{}) {
			child := c.(map[string]interface{})
			top, h := int(child["top"].(float64)), int(child["height"].(float64))
			if top%(row+gap) != 0 || (h+gap)%(row+gap) != 0 {
				t.Errorf("child %v is not whole grid rows", child)
			}
		}
	}
	// Three cards at most, the first one row taller (its buttons): 1 + (4 + 3 + 3) + 1 rows plus the gaps.
	plan := m["plans"].([]interface{})[4].([]interface{})
	if len(plan) != 5 {
		t.Errorf("with 3 or more open repos the plan has %d children, want 5 (label, three cards, foot)", len(plan))
	}
	src := readFile(t, "main.js")
	for _, need := range []string{"gridPlan(r, compactRows(r, open.length))", "plan[i + 1].height", "r.grid.row"} {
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

// The rail, the layout, the tokens and the catalog know the panel.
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
		if e.ID == "git" && (e.Child != "panel-git" || e.Mod != "git" || e.Centre != "git") {
			t.Errorf("rail entry git = %+v", e)
		}
	}
	if got := strings.Join(order, ","); got != "waits,run,review,git,burn,files,browser,skills,rules,machine,plan,pass,divider,world,theme,settings" {
		t.Errorf("rail order changed: %s", got)
	}
	if _, ok := rail.Soon["git"]; ok {
		t.Error("soon still names git")
	}
	layout := readFile(t, herdrRoot+"/layouts/groundwork.json")
	for _, need := range []string{`"id": "panel-git"`, `"mod": "git", "props": { "view": "panel" }`, `"id": "git"`, `"mod": "git", "props": { "view": "git" }`} {
		if !strings.Contains(layout, need) {
			t.Errorf("layout lacks %s", need)
		}
	}
	var tf struct {
		Tokens map[string]string `json:"tokens"`
	}
	if err := json.Unmarshal([]byte(readFile(t, herdrRoot+"/tokens/znd.json")), &tf); err != nil {
		t.Fatal(err)
	}
	var rules struct {
		StateTokens map[string]string `json:"state_tokens"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &rules); err != nil {
		t.Fatal(err)
	}
	for _, st := range []string{"done", "active", "warn", "bad", "todo", "off"} {
		name := rules.StateTokens[st]
		v := tf.Tokens[name]
		if name == "" || v == "" || strings.HasPrefix(v, "#") {
			t.Errorf("stage state %s: token %q maps to %q, want a colour name of the theme", st, name, v)
		}
	}
	cat := readFile(t, herdrRoot+"/catalog.json")
	for _, need := range []string{`"id": "git"`, `"does": "Reads repo stages; runs znd git after your confirm. Shows a pull request by risk before Land."`,
		`"needs": ["groundwork-layout", "znd"]`, `"reason": "Writes the snapshot that lists your repos"`, `"recipe": "herdr-app/mods/git/RECIPE.md"`} {
		if !strings.Contains(cat, need) {
			t.Errorf("catalog lacks %s", need)
		}
	}
	for _, mod := range []string{"burn", "next-move", "station"} {
		if !strings.Contains(readFile(t, herdrRoot+"/mods/"+mod+"/main.js"), `["terminals", "waits", "review", "plan", "hub-pass", "settings", "burn", "git", "rules", "skills", "machine", "browser", "files", "run", "world"]`) {
			t.Errorf("%s keptView does not know the git view", mod)
		}
	}
}
