package hubpasspanel

// Run B13, turn B13.2: the tests of the Hub pass view mod. The pure rules of main.js (the state, the state
// line, the rows, the detail, the Open state, the redraw rule, the answer order) run in node with the real
// function sources cut out of main.js, as the Files and Machine mod tests do. Node is started from go test; a
// test skips when node is missing. The class that draws is checked by source, because gpui-kit needs Herdr.
// Every fixture holds made-up project names and headlines.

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
var pureFns = []string{"pad2", "fmtExact", "fmtAge", "fill", "firstLine", "lastPart", "parentOf", "joinPath", "isDriveRoot", "parseDoc",
	"rejectedText", "errorText", "failText", "pathNote", "isBusy", "runDue", "nextSlot", "acceptAnswer", "rootsOf", "stateView", "lastPassText",
	"snapshotAgeSec", "stateLine", "projectRows", "briefRows", "listFooter", "detailRows", "openState", "inboxState", "briefFile", "inboxFile",
	"viewerProps", "viewerSteps", "viewOpened", "keepSelection", "chipState", "emptyText", "ageOfDate", "midnightOf", "exactIso", "countsText", "briefKey", "waitLine", "oldestWaiting", "gridH",
	"deadlineRows", "nearestDeadline", "nextDateLine", "deadlineState", "nextDeadlines", "parseDeadlines", "dayOf", "deadlinesStale", "previewLines", "previewRows", "canPreview"}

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
const VIEW = "hub-pass";
const PANEL = "pass";
const NOW = new Date(2026, 11, 10, 12, 0, 0).getTime();
const item = (o) => Object.assign({ date: "2026-12-10", project: "kettle", file: "a.md", rel: "kettle/04_assets/a.md", headline: "Kettle ships the lid" }, o || {});
const root = (o) => Object.assign({ name: "kettle-hub", has_hub: true, problem: "", generated_at: "2026-12-10T09:00:00+01:00", snapshot_age_seconds: 10800,
  counts: { new: 3, changed: 1, processed: 2, on_disk: 6 },
  projects: [{ project: "kettle", new: 2, changed: 0, oldest: "2026-12-09" }, { project: "teapot", new: 1, changed: 1, oldest: "2026-12-08" }],
  new: [item({ date: "2026-12-10", file: "a.md" }), item({ date: "2026-12-09", project: "teapot", file: "b.md", rel: "teapot/04_assets/b.md", headline: "Teapot gate" }),
    item({ date: "2026-12-09", file: "c.md", rel: "kettle/04_assets/c.md", headline: "Kettle plan" })],
  changed: [item({ date: "2026-12-08", project: "teapot", file: "d.md", rel: "teapot/04_assets/d.md", headline: "Teapot changed" })],
  oldest_new_days: 1, last_pass: "2026-12-10", pass_state: "waiting" }, o || {});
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

func TestStateWordShapeAndTokenPerPassState(t *testing.T) {
	m := runJS(t, `
for (const s of ["done", "waiting", "late", "empty", "unknown"]) out[s] = stateView(rules, s);`)
	same(t, m, "done", `{"mark":10003,"shape":"check","token":"state_done","word":"done"}`)
	same(t, m, "waiting", `{"mark":9719,"shape":"clock","token":"state_idle","word":"waiting"}`)
	same(t, m, "late", `{"mark":33,"shape":"exclamation","token":"warn","word":"late"}`)
	same(t, m, "empty", `{"mark":9675,"shape":"ring","token":"text_muted","word":"nothing waits"}`)
	same(t, m, "unknown", `{"mark":63,"shape":"question","token":"text_muted","word":"no data"}`)
}

func TestWordsAreTheOneWordFile(t *testing.T) {
	var r struct {
		StateWords map[string]string `json:"state_words"`
		Words      map[string]string `json:"words"`
		BriefWords map[string]string `json:"brief_words"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{"new", "changed", "waiting", "late"} {
		if statewords.HubWords[w] != w {
			t.Errorf("statewords.HubWords lacks %q", w)
		}
	}
	if r.BriefWords["new"] != statewords.HubWords["new"] || r.BriefWords["changed"] != statewords.HubWords["changed"] || len(r.BriefWords) != 2 {
		t.Errorf("brief_words %v differ from the word file", r.BriefWords)
	}
	if r.StateWords["waiting"] != statewords.HubWords["waiting"] || r.StateWords["late"] != statewords.HubWords["late"] || r.StateWords["done"] != "done" {
		t.Errorf("state_words %v differ from the word file", r.StateWords)
	}
	if r.StateWords["unknown"] != statewords.SkillWords["no data"] {
		t.Errorf("unknown reads %q, want the word %q that already means no data", r.StateWords["unknown"], statewords.SkillWords["no data"])
	}
}

func TestStateLineNamesProjectCountsPassAndSource(t *testing.T) {
	m := runJS(t, `
out.waiting = stateLine(rules, "kettle-hub", root(), NOW, NOW);
out.late = stateLine(rules, "kettle-hub", root({ pass_state: "late", last_pass: "2026-12-07" }), NOW, NOW);
out.nopass = stateLine(rules, "kettle-hub", root({ pass_state: "unknown", last_pass: null }), NOW, NOW);
out.empty = stateLine(rules, "kettle-hub", root({ pass_state: "empty", counts: { new: 0, changed: 0, processed: 2, on_disk: 2 } }), NOW, NOW);
out.old = stateLine(rules, "kettle-hub", root({ snapshot_age_seconds: 90000 }), NOW, NOW);
out.aged = stateLine(rules, "kettle-hub", root(), NOW + 3600 * 1000, NOW);`)
	var w struct {
		Text, Token, Hover string
		Old                bool
	}
	if err := json.Unmarshal([]byte(j(m, "waiting")), &w); err != nil {
		t.Fatal(err)
	}
	for _, need := range []string{"waiting", "kettle-hub", "3 new", "1 changed", "last pass today", "inbox file as of 3 h ago", `from 03_logs\hub_inbox.md`} {
		if !strings.Contains(w.Text, need) {
			t.Errorf("state line %q lacks %q", w.Text, need)
		}
	}
	if w.Old {
		t.Error("a 3 h old snapshot is not old")
	}
	if !strings.Contains(j(m, "late"), "late") || !strings.Contains(j(m, "late"), "last pass 3 d ago") {
		t.Errorf("late line %s", j(m, "late"))
	}
	if !strings.Contains(j(m, "nopass"), "no pass recorded") {
		t.Errorf("no pass line %s", j(m, "nopass"))
	}
	if !strings.Contains(j(m, "empty"), "nothing waits") {
		t.Errorf("empty line %s", j(m, "empty"))
	}
	if !strings.Contains(j(m, "old"), `"old":true`) || !strings.Contains(j(m, "old"), "The inbox file is old. Run the sweep to refresh it.") {
		t.Errorf("old line %s", j(m, "old"))
	}
	if !strings.Contains(j(m, "aged"), "inbox file as of 4 h ago") {
		t.Errorf("the age grows after the read: %s", j(m, "aged"))
	}
	if !strings.Contains(w.Hover, "2026-12-10 09:00") {
		t.Errorf("hover %q lacks the exact snapshot time (rule 17)", w.Hover)
	}
}

func TestAgesUseHoursUnderTwoDaysThenDays(t *testing.T) {
	m := runJS(t, `
out.a = fmtAge(rules, 45); out.b = fmtAge(rules, 12 * 60); out.c = fmtAge(rules, 47 * 3600); out.d = fmtAge(rules, 49 * 3600); out.e = fmtAge(rules, 19 * 86400);`)
	same(t, m, "a", `"45 s"`)
	same(t, m, "b", `"12 min"`)
	same(t, m, "c", `"47 h"`)
	same(t, m, "d", `"2 d"`)
	same(t, m, "e", `"19 d"`)
}

func TestProjectRowsKeepTheOrderOfZnd(t *testing.T) {
	m := runJS(t, `out.rows = projectRows(rules, root(), NOW);`)
	var rows []struct {
		Key, Project, Age, AgeTitle string
		New, Changed                int
	}
	if err := json.Unmarshal([]byte(j(m, "rows")), &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0].Project != "kettle" || rows[0].New != 2 || rows[1].Project != "teapot" || rows[1].Changed != 1 {
		t.Fatalf("rows %+v", rows)
	}
	if rows[1].Age != "2 d" || !strings.HasPrefix(rows[1].AgeTitle, "2026-12-08") {
		t.Errorf("oldest age %q hover %q", rows[1].Age, rows[1].AgeTitle)
	}
}

func TestBriefRowsAreNewestFirstWithNewBeforeChangedAndCapped(t *testing.T) {
	m := runJS(t, `
out.rows = briefRows(rules, root());
const many = []; for (let i = 0; i < 200; i++) many.push(item({ file: "n" + i + ".md" }));
const big = root({ new: many, changed: [item({ file: "c1.md" })], counts: { new: 230, changed: 20, processed: 0, on_disk: 250 } });
out.bigRows = briefRows(rules, big).length;
out.footer = listFooter(rules, big, briefRows(rules, big).length);
out.noFooter = listFooter(rules, root(), briefRows(rules, root()).length);`)
	var rows []struct{ Key, Date, File, Word, Token, Headline string }
	if err := json.Unmarshal([]byte(j(m, "rows")), &rows); err != nil {
		t.Fatal(err)
	}
	var files []string
	for _, r := range rows {
		files = append(files, r.File)
	}
	if strings.Join(files, ",") != "a.md,b.md,c.md,d.md" {
		t.Errorf("order %v, want a,b,c,d (newest first, the file order inside a day)", files)
	}
	if rows[0].Word != "new" || rows[3].Word != "changed" {
		t.Errorf("words %q %q", rows[0].Word, rows[3].Word)
	}
	same(t, m, "bigRows", "200")
	same(t, m, "footer", `"showing 200 of 250"`)
	same(t, m, "noFooter", `""`)
}

func TestDetailRowsForABriefAProjectAndNothing(t *testing.T) {
	m := runJS(t, `
const rows = briefRows(rules, root());
out.brief = detailRows(rules, root(), { kind: "brief", key: rows[1].key }, NOW);
out.project = detailRows(rules, root(), { kind: "project", key: "teapot" }, NOW);
out.none = detailRows(rules, root(), null, NOW);`)
	brief := j(m, "brief")
	for _, need := range []string{"2026-12-09", "teapot", "Teapot gate", "b.md", "new"} {
		if !strings.Contains(brief, need) {
			t.Errorf("brief detail %s lacks %q", brief, need)
		}
	}
	project := j(m, "project")
	for _, need := range []string{"teapot", "1 new", "1 changed", "2026-12-08"} {
		if !strings.Contains(project, need) {
			t.Errorf("project detail %s lacks %q", project, need)
		}
	}
	none := j(m, "none")
	for _, need := range []string{"3 new", "1 changed", "No brief selected", "2026-12-10"} {
		if !strings.Contains(none, need) {
			t.Errorf("empty detail %s lacks %q", none, need)
		}
	}
}

func TestOpenAndInboxStatesEachHaveTheirOwnHover(t *testing.T) {
	m := runJS(t, `
const rows = briefRows(rules, root());
const sel = (i) => ({ kind: "brief", key: rows[i].key });
out.none = openState(rules, root(), null);
out.project = openState(rules, root(), { kind: "project", key: "kettle" });
out.ok = openState(rules, root(), sel(0));
out.outside = openState(rules, root({ new: [item({ rel: "" })], changed: [] }), { kind: "brief", key: briefRows(rules, root({ new: [item({ rel: "" })], changed: [] }))[0].key });
out.inbox = inboxState(rules, root());
out.noInbox = inboxState(rules, root({ has_hub: false }));`)
	same(t, m, "none", `{"on":false,"reason":"select a brief first"}`)
	same(t, m, "project", `{"on":false,"reason":"select a brief first"}`)
	same(t, m, "ok", `{"on":true,"reason":""}`)
	same(t, m, "outside", `{"on":false,"reason":"this brief is outside the project tree"}`)
	same(t, m, "inbox", `{"on":true,"reason":""}`)
	same(t, m, "noInbox", `{"on":false,"reason":"no inbox file in this project"}`)
}

func TestViewerFileIsTheDevRootPlusRelAndTheInboxFile(t *testing.T) {
	m := runJS(t, `
out.a = briefFile("C:\\ZND\\10_holding", "kettle/04_assets/a.md");
out.b = briefFile("/home/me/dev/hub", "kettle/04_assets/a.md");
out.inbox = inboxFile("C:\\ZND\\10_holding");
out.inboxUnix = inboxFile("/home/me/dev/hub");
out.props = viewerProps("C:\\x\\a.md");
out.stepsTerminals = viewerSteps("terminals");
out.stepsOther = viewerSteps("hub-pass");`)
	same(t, m, "a", `"C:\\ZND\\kettle\\04_assets\\a.md"`)
	same(t, m, "b", `"/home/me/dev/kettle/04_assets/a.md"`)
	same(t, m, "inbox", `"C:\\ZND\\10_holding\\03_logs\\hub_inbox.md"`)
	same(t, m, "inboxUnix", `"/home/me/dev/hub/03_logs/hub_inbox.md"`)
	same(t, m, "props", `{"file":"C:\\x\\a.md"}`)
	same(t, m, "stepsTerminals", `{"before":"","terminals":false}`)
	same(t, m, "stepsOther", `{"before":"hub-pass","terminals":true}`)
}

func TestSpacesGiveChipsAndOnlyFolderedOnesGoToZnd(t *testing.T) {
	m := runJS(t, `
const spaces = [{ name: "hub", folder: "C:\\ZND\\10_holding", machine: null }, { name: "remote", folder: "/srv/x", machine: "box" }, { name: "scratch", folder: "" }, { name: "dup", folder: "c:\\znd\\10_holding" }];
out.roots = rootsOf(spaces);
out.hubChip = chipState(rules, { name: "hub", folder: "C:\\ZND\\10_holding" }, root());
out.plainChip = chipState(rules, { name: "app", folder: "C:\\x" }, root({ has_hub: false }));
out.emptyChip = chipState(rules, { name: "scratch", folder: "" }, null);
out.waiting = chipState(rules, { name: "hub", folder: "C:\\ZND\\10_holding" }, null);`)
	same(t, m, "roots", `[{"folder":"C:\\ZND\\10_holding","name":"hub"},{"folder":"","name":"scratch"}]`)
	same(t, m, "hubChip", `{"hover":"","muted":false}`)
	same(t, m, "plainChip", `{"hover":"no 03_logs\\hub_inbox.md in this folder","muted":true}`)
	same(t, m, "emptyChip", `{"hover":"no folder for this space","muted":true}`)
	same(t, m, "waiting", `{"hover":"","muted":false}`)
}

func TestEmptyStatesUseTheSpecWords(t *testing.T) {
	m := runJS(t, `
out.notHub = emptyText(rules, { spaces: 1, root: root({ has_hub: false }) });
out.noSpace = emptyText(rules, { spaces: 0, root: null });
out.nothing = emptyText(rules, { spaces: 1, root: root({ pass_state: "empty", counts: { new: 0, changed: 0, processed: 2, on_disk: 2 }, new: [], changed: [], projects: [] }) });
out.problem = emptyText(rules, { spaces: 1, root: root({ problem: "inbox file over 1 MiB", pass_state: "unknown", new: [], changed: [] }) });
out.full = emptyText(rules, { spaces: 1, root: root() });`)
	same(t, m, "notHub", `"No hub in this project. A hub holds 03_logs\\hub_inbox.md."`)
	same(t, m, "noSpace", `"No project is open. Open a terminal in the hub folder."`)
	same(t, m, "nothing", `"Nothing new since the last pass"`)
	same(t, m, "full", `""`)
	if p := j(m, "problem"); !strings.Contains(p, "inbox file over 1 MiB") || !strings.Contains(p, "Run hub_inbox.py in the hub to write it again.") {
		t.Errorf("problem text %s", p)
	}
}

func TestSelectionSurvivesARedrawOnlyWhenTheFileStillExists(t *testing.T) {
	m := runJS(t, `
const rows = briefRows(rules, root());
const sel = { kind: "brief", key: rows[1].key, file: "b.md" };
out.kept = keepSelection(sel, root());
out.gone = keepSelection(sel, root({ new: [item()], changed: [] }));
out.project = keepSelection({ kind: "project", key: "teapot" }, root());
out.projectGone = keepSelection({ kind: "project", key: "nobody" }, root());
out.none = keepSelection(null, root());`)
	if j(m, "kept") == "null" || j(m, "gone") != "null" || j(m, "project") == "null" || j(m, "projectGone") != "null" || j(m, "none") != "null" {
		t.Errorf("kept %s gone %s project %s projectGone %s none %s", j(m, "kept"), j(m, "gone"), j(m, "project"), j(m, "projectGone"), j(m, "none"))
	}
}

func TestRedrawRunsOnOpenThenSixtySecondsAfterTheLastRunEnded(t *testing.T) {
	m := runJS(t, `
out.first = runDue(rules, null, NOW);
out.young = runDue(rules, { endMs: NOW - 59000, running: false }, NOW);
out.due = runDue(rules, { endMs: NOW - 60000, running: false }, NOW);
out.busy = runDue(rules, { running: true, startMs: NOW - 1000, endMs: 0 }, NOW);
out.stale = runDue(rules, { running: true, startMs: NOW - 41000, endMs: 0 }, NOW);
out.opened = viewOpened("hub-pass", false);
out.stays = viewOpened("hub-pass", true);
out.other = viewOpened("burn", false);`)
	same(t, m, "first", "true")
	same(t, m, "young", "false")
	same(t, m, "due", "true")
	same(t, m, "busy", "false")
	same(t, m, "stale", "true")
	same(t, m, "opened", `{"open":true,"shown":true}`)
	same(t, m, "stays", `{"open":false,"shown":true}`)
	same(t, m, "other", `{"open":false,"shown":false}`)
}

func TestAnAnswerThatStartedEarlierNeverOverwritesALaterOne(t *testing.T) {
	m := runJS(t, `
out.newer = acceptAnswer(100, 200);
out.older = acceptAnswer(200, 100);
out.same = acceptAnswer(200, 200);
const good = JSON.stringify({ now: "x", roots: [root()] });
const slot = nextSlot(rules, null, { code: 0, stdout: good, stderr: "" }, 5000);
out.slotOk = slot.err === "" && !!slot.doc && slot.atMs === 5000;
const failed = nextSlot(rules, slot, { code: 1, stdout: "", stderr: "boom\nmore" }, 9000);
out.keeps = !!failed.doc && failed.atMs === 5000 && failed.endMs === 9000 && failed.err.indexOf("boom") >= 0;
out.bad = nextSlot(rules, null, { code: 0, stdout: "{}", stderr: "" }, 1).err;
out.none = nextSlot(rules, null, { code: 0, stdout: "", stderr: "" }, 1).err;`)
	same(t, m, "newer", "true")
	same(t, m, "older", "false")
	same(t, m, "same", "false")
	same(t, m, "slotOk", "true")
	same(t, m, "keeps", "true")
	same(t, m, "bad", `"znd printed a document this panel cannot read"`)
	same(t, m, "none", `"znd printed nothing"`)
}

func TestZndErrorWordsAreThoseOfTheNextMoveSpecPlusTheFirstLine(t *testing.T) {
	m := runJS(t, `
out.notFound = failText(rules, { rejected: true, stderr: "cannot run znd: program not found" });
out.timeout = failText(rules, { rejected: true, stderr: "timed out" });
out.other = failText(rules, { rejected: true, stderr: "weird" });
out.one = failText(rules, { code: 1, stderr: "could not read\nsecond" });
out.two = failText(rules, { code: 2, stderr: "root is not a folder" });
out.nine = failText(rules, { code: 9, stderr: "" });
out.ok = failText(rules, { code: 0, stderr: "" });
out.pathNote = pathNote(rules, "znd not found; install it from the catalog: x");
out.noPathNote = pathNote(rules, "znd did not answer in 20 s");`)
	same(t, m, "notFound", `"znd not found; install it from the catalog: cannot run znd: program not found"`)
	same(t, m, "timeout", `"znd did not answer in 20 s: timed out"`)
	same(t, m, "other", `"znd could not run: weird"`)
	same(t, m, "one", `"znd hub show could not read: could not read"`)
	same(t, m, "two", `"znd refused the call: root is not a folder"`)
	same(t, m, "nine", `"znd stopped with exit 9"`)
	same(t, m, "ok", `""`)
	if p := j(m, "pathNote"); p == `""` {
		t.Error("the PATH sentence is missing for a znd that was not found")
	}
	same(t, m, "noPathNote", `""`)
}

func TestRulesListOnlyTheHubShowCommand(t *testing.T) {
	var r struct {
		Program    string   `json:"program"`
		Argv       []string `json:"argv"`
		RerunMs    int      `json:"rerun_ms"`
		TimeoutMs  int      `json:"timeout_ms"`
		MaxFileLen int      `json:"max_file_bytes"`
		Reads      []string `json:"reads"`
		Commands   []string `json:"herdr_commands"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatal(err)
	}
	if r.Program != "znd" || strings.Join(r.Argv, " ") != "hub show --json" {
		t.Errorf("program %q argv %v", r.Program, r.Argv)
	}
	if r.RerunMs != 60000 || r.TimeoutMs != 20000 {
		t.Errorf("rerun_ms %d timeout_ms %d, want 60000 and 20000", r.RerunMs, r.TimeoutMs)
	}
	if strings.Join(r.Reads, ",") != "catalog.json,tokens/znd.json" || strings.Join(r.Commands, ",") != "pane.split,pane.close" {
		t.Errorf("reads %v commands %v", r.Reads, r.Commands)
	}
}

// The mod starts one program, writes no file, makes no network call and keeps the headlines out of every shared
// value, log and other mod (spec scope step 6).
func TestModRunsOnlyZndAndSharesNoHeadline(t *testing.T) {
	src := readFile(t, "main.js")
	if n := strings.Count(src, "exec("); n != 1 {
		t.Errorf("main.js calls exec %d times, want 1 (the one znd helper)", n)
	}
	if !strings.Contains(src, "exec(PROGRAM, argv") || !strings.Contains(src, `const PROGRAM = "znd"`) {
		t.Error("the only program is znd")
	}
	for _, bad := range []string{"writeTextFile", "writeFile", "fetch(", "http", "XMLHttpRequest", "WebSocket"} {
		if strings.Contains(src, bad) {
			t.Errorf("main.js holds %q: the mod writes no file and makes no network call", bad)
		}
	}
	for _, m := range regexp.MustCompile(`setShared\(([^,)]+)`).FindAllStringSubmatch(src, -1) {
		// Run B47 adds one slot: the nearest open date alone (YYYY-MM-DD), no project name and no document.
		if m[1] != `"znd.view"` && m[1] != `"znd.view.before"` && m[1] != "DEADLINE_SLOT" {
			t.Errorf("setShared(%s ...): only the view names may be shared, never a document or a headline", m[1])
		}
	}
	if strings.Contains(src, "shared(SLOT") || strings.Contains(src, "console.log(this.st") {
		t.Error("the document must stay in the instance")
	}
	for _, line := range strings.Split(src, "\n") {
		if strings.Contains(line, "console.log") && (strings.Contains(line, "headline") || strings.Contains(line, "doc")) {
			t.Errorf("a log line may name a headline: %s", line)
		}
	}
	if !strings.Contains(src, `run("pane.split", { direction: "right", mod: "znd-viewer"`) {
		t.Error("Open runs pane.split with the viewer, direction right")
	}
}

func TestModDrawsOnlyWhileItsViewShowsAndHasBackAndTheFiveLooks(t *testing.T) {
	src := readFile(t, "main.js")
	for _, need := range []string{"viewOpened(", "this.wasShown", `on_mouse_down("back"`, `on_window_mouse_up("back"`, `.hover(`, `.active(`, `.focus(`,
		"button_off_opacity", `keystroke === "escape"`, `keystroke === "enter"`, "checking()", "acceptAnswer(", "keepSelection(", "rules.words.back"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	tick := src[strings.Index(src, "startTimer(cx)"):]
	tick = tick[:strings.Index(tick, "\n  }\n")]
	if !strings.Contains(tick, "if (!this.wasShown) return") || !strings.Contains(tick, "w.visible === false") {
		t.Error("the timer must skip a tick while the view is hidden or the window is hidden (on-demand rule)")
	}
	// Each list scrolls inside its own fixed zone (vertical only) and a zone clips what does not fit.
	for _, need := range []string{"overflow_y_scrollbar", "overflow_hidden"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q: a list scrolls vertically inside a clipped zone", need)
		}
	}
	if strings.Contains(src, "overflow_x_scrollbar") || strings.Contains(src, "overflow_scroll(") {
		// Run B27 changed rule 11: a section may scroll both ways, only through the shared fullLayout (overflow_scrollbar).
		t.Error("rule 11: no horizontal scrollbar")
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
	for _, line := range []string{"runs: znd hub show --json, znd hub deadlines --json\n", "acts: no\n"} {
		if !strings.Contains(r, "\n"+line) {
			t.Errorf("RECIPE.md lacks the line %q", strings.TrimSpace(line))
		}
	}
	if strings.ContainsRune(r, rune(0x2014)) {
		t.Error("RECIPE.md holds an em dash")
	}
	for _, f := range []string{"main.js", "rules.json", "RECIPE.md", "mod.json", "hub_test.go", "doc.go"} {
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
	for _, need := range []string{"STILL-ASSUMED", "MEASURED", "DOCUMENTED", "L6"} {
		if !strings.Contains(r, need) {
			t.Errorf("RECIPE.md lacks %q", need)
		}
	}
}

// The rail, the layout, the catalog and the other mods know the view.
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
		if e.ID == "pass" {
			found = true
			if e.Child != "panel-pass" || e.Mod != "hub-pass" || e.Centre != "hub-pass" {
				t.Errorf("rail entry pass = %+v, want mod and centre hub-pass and the compact child panel-pass", e)
			}
		}
	}
	if !found {
		t.Error("rail has no pass entry")
	}
	if _, ok := rail.Soon["pass"]; ok {
		t.Error("soon still names pass")
	}
	layout := readFile(t, herdrRoot+"/layouts/groundwork.json")
	for _, need := range []string{`"id": "hub-pass"`, `"mod": "hub-pass", "props": { "view": "hub-pass" }`} {
		if !strings.Contains(layout, need) {
			t.Errorf("layout lacks %s", need)
		}
	}
	if strings.Index(layout, `"id": "hub-pass"`) < strings.Index(layout, `"id": "review"`) {
		t.Error("the centre block hub-pass comes after review")
	}
	cat := readFile(t, herdrRoot+"/catalog.json")
	for _, need := range []string{`"id": "hub-pass"`, `"needs": ["groundwork-layout", "znd"]`, `"recipe": "herdr-app/mods/hub-pass/RECIPE.md"`, `"view": "hub-pass"`,
		`"folder": "herdr-app/mods/hub-pass"`} {
		if !strings.Contains(cat, need) {
			t.Errorf("catalog lacks %s", need)
		}
	}
	if !strings.Contains(readFile(t, herdrRoot+"/mods/znd-settings/rules.json"), `"znd-files", "hub-pass"`) {
		t.Error("znd-settings version_mods must list hub-pass")
	}
}

// F2 of the B13.3 check: with only folder-less spaces the state line must say so, not "reading" for good.
func TestStateLineWhenNoSpaceHasAFolderSaysSo(t *testing.T) {
	m := runJS(t, `
out.none = waitLine(rules, { chips: [], err: "" });
out.noFolder = waitLine(rules, { chips: [{ name: "scratch", folder: "" }, { name: "other", folder: "" }], err: "" });
out.reading = waitLine(rules, { chips: [{ name: "hub", folder: "C:\ZND\hub" }], err: "" });
out.failed = waitLine(rules, { chips: [{ name: "hub", folder: "C:\ZND\hub" }], err: "znd did not answer in 20 s" });`)
	same(t, m, "none", `{"text":"No project is open. Open a terminal in the hub folder.","token":"text_muted"}`)
	if got := j(m, "noFolder"); !strings.Contains(got, "No space has a folder") || strings.Contains(got, "reading") {
		t.Errorf("folder-less spaces: %s", got)
	}
	same(t, m, "reading", `{"text":"reading znd hub","token":"text_muted"}`)
	same(t, m, "failed", `{"hover":"Install znd from the catalog, then press Refresh","text":"znd hub not read: znd did not answer in 20 s","token":"warn"}`)
}

// F3: two briefs of two projects with one file name are two rows with two keys.
func TestTwoBriefsWithOneFileNameSelectApart(t *testing.T) {
	m := runJS(t, `
const r = root({ new: [item({ file: "same.md", project: "kettle", headline: "Kettle one" }), item({ file: "same.md", project: "teapot", rel: "teapot/04_assets/same.md", headline: "Teapot one" })], changed: [],
  counts: { new: 2, changed: 0, processed: 0, on_disk: 2 } });
const rows = briefRows(rules, r);
out.keys = rows.map((x) => x.key);
out.second = detailRows(rules, r, { kind: "brief", key: rows[1].key }, NOW);
out.kept = keepSelection({ kind: "brief", key: rows[1].key }, r);
out.gone = keepSelection({ kind: "brief", key: rows[1].key }, root({ new: [rows[0] && item({ file: "same.md", project: "kettle" })], changed: [] }));`)
	var keys []string
	if err := json.Unmarshal([]byte(j(m, "keys")), &keys); err != nil || len(keys) != 2 || keys[0] == keys[1] {
		t.Fatalf("keys %v: two briefs of two projects with one file name need two keys", keys)
	}
	if got := j(m, "second"); !strings.Contains(got, "Teapot one") || strings.Contains(got, "Kettle one") {
		t.Errorf("the second row shows the first brief: %s", got)
	}
	if j(m, "kept") == "null" || j(m, "gone") != "null" {
		t.Errorf("selection kept %s gone %s", j(m, "kept"), j(m, "gone"))
	}
}

// F4: rule 17 for the last pass and the oldest waiting age: hours under two days, the exact time on hover.
func TestLastPassAndOldestWaitingUseHoursUnderTwoDaysWithExactHover(t *testing.T) {
	m := runJS(t, `
const r = root({ last_pass_at: "2026-12-10T08:15:30+01:00", last_pass: "2026-12-10", oldest_new: "2026-12-09" });
out.recent = lastPassText(rules, r, NOW);
out.older = lastPassText(rules, root({ last_pass_at: "2026-12-07T08:00:00+01:00", last_pass: "2026-12-07" }), NOW);
out.dateOnly = lastPassText(rules, root({ last_pass: "2026-12-07" }), NOW);
out.line = stateLine(rules, "kettle-hub", r, NOW, NOW);
out.oldest = oldestWaiting(rules, r, NOW);
out.oldestOld = oldestWaiting(rules, root({ oldest_new: "2026-12-01" }), NOW);
out.oldestNone = oldestWaiting(rules, root({ oldest_new: null, oldest_new_days: null }), NOW);
out.oldestFallback = oldestWaiting(rules, root({ oldest_new: undefined, oldest_new_days: 3 }), NOW);
out.none = detailRows(rules, r, null, NOW);`)
	if got := j(m, "recent"); !strings.Contains(got, "last pass") || !strings.Contains(got, " h ago") {
		t.Errorf("a pass under two days old reads in hours: %s", got)
	}
	if got := j(m, "older"); !strings.Contains(got, "last pass 3 d ago") {
		t.Errorf("a pass three days old reads in days: %s", got)
	}
	if got := j(m, "dateOnly"); !strings.Contains(got, "last pass 3 d ago") {
		t.Errorf("a date-only pass (an older znd) still reads: %s", got)
	}
	var line struct{ Text, Hover string }
	if err := json.Unmarshal([]byte(j(m, "line")), &line); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(line.Hover, "2026-12-10 08:15:30") || !strings.Contains(line.Hover, "2026-12-10 09:00:00") {
		t.Errorf("the hover holds the exact pass time and the exact snapshot time (rule 17): %q", line.Hover)
	}
	var o []string
	if err := json.Unmarshal([]byte(j(m, "oldest")), &o); err != nil || len(o) < 2 || o[0] != "36 h" || !strings.HasPrefix(o[1], "2026-12-09") {
		t.Errorf("oldest waiting %v, want 36 h with its date on hover (rule 17), not 1 d", o)
	}
	if got := j(m, "oldestOld"); !strings.Contains(got, "9 d") {
		t.Errorf("oldest waiting past two days reads in days: %s", got)
	}
	if got := j(m, "oldestNone"); !strings.Contains(got, `"-"`) {
		t.Errorf("no waiting brief reads a dash: %s", got)
	}
	if got := j(m, "oldestFallback"); !strings.Contains(got, "3 d") {
		t.Errorf("an older znd with only oldest_new_days still reads: %s", got)
	}
	if got := j(m, "none"); !strings.Contains(got, "36 h") || !strings.Contains(got, "2026-12-10 08:15:30") {
		t.Errorf("the empty detail shows the oldest waiting age and the exact pass time on hover: %s", got)
	}
}

// F5: a snapshot with no time must not read "as of 0 s ago".
func TestStateLineSaysTheInboxTimeIsUnknownWhenZndGaveNone(t *testing.T) {
	m := runJS(t, `out.line = stateLine(rules, "kettle-hub", root({ generated_at: "", snapshot_age_seconds: 0, pass_state: "unknown", problem: "inbox file has no generated time" }), NOW, NOW);`)
	got := j(m, "line")
	if strings.Contains(got, "as of 0 s ago") || !strings.Contains(got, "inbox file time unknown") {
		t.Errorf("state line %s", got)
	}
}

// Run B27: the compact panel reads only while the panel column holds Pass; the full view only while the centre
// stack holds it. A hidden view reads nothing (the on-demand rule).
func TestCompactPanelReadsOnlyWhilePanelShows(t *testing.T) {
	m := runJS(t, `
out.panelOn = viewOpened("terminals", false, "panel", "pass");
out.panelOff = viewOpened("hub-pass", false, "panel", "git");
out.fullOn = viewOpened("hub-pass", false, "hub-pass", "git");
out.fullOff = viewOpened("terminals", false, "hub-pass", "pass");
`)
	on, _ := m["panelOn"].(map[string]interface{})
	off, _ := m["panelOff"].(map[string]interface{})
	full, _ := m["fullOn"].(map[string]interface{})
	fullOff, _ := m["fullOff"].(map[string]interface{})
	if on["shown"] != true || on["open"] != true {
		t.Errorf("the compact panel shows and opens while znd.panel is pass: %v", on)
	}
	if off["shown"] != false {
		t.Errorf("the compact panel must not show while znd.panel is another panel: %v", off)
	}
	if full["shown"] != true || fullOff["shown"] != false {
		t.Errorf("the full view follows znd.view: on %v, off %v", full, fullOff)
	}
	if !strings.Contains(readFile(t, "main.js"), "renderCompact(cx, chips, sh)") {
		t.Error("the compact panel is drawn by renderCompact")
	}
}

// Run B27, turn B27.4, blind check F4: the compact Pass card is whole grid rows and holds the state line, its
// project rows and the button Open inbox file (rule 21).
func TestCompactCardIsWholeGridRows(t *testing.T) {
	m := runJS(t, `out.h = gridH(rules, rules.compact.card_rows); out.card = rules.compact.card_rows; out.max = rules.compact.max_rows;
out.row = rules.grid.row; out.gap = rules.grid.gap;`)
	row, gap := int(m["row"].(float64)), int(m["gap"].(float64))
	if h := int(m["h"].(float64)); (h+gap)%(row+gap) != 0 {
		t.Errorf("the card height %d is not whole grid rows (rows of %d, gap %d)", h, row, gap)
	}
	if need := int(m["max"].(float64)) + 3; int(m["card"].(float64)) < need {
		t.Errorf("card_rows %v cannot hold the state line, %v project rows, the deadline line and the button (%d rows)", m["card"], m["max"], need)
	}
	src := readFile(t, "main.js")
	body := src[strings.Index(src, "  renderCompact(cx, chips, sh) {"):]
	body = body[:strings.Index(body, "\n  }\n")]
	for _, need := range []string{"h(r.grid.row)", "gridH(r, r.compact.card_rows)", "r.grid.gap"} {
		if !strings.Contains(body, need) {
			t.Errorf("renderCompact lacks %q", need)
		}
	}
}
