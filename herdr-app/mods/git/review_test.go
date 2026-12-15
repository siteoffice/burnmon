package gitpanel

// Run B11, turn B11.2: the tests of the Review view of the git mod. The pure rules (groupFiles, headlineOf,
// landHandOff, landGate, diffStart, diffAnswer, reportOpen, backChild, isShown) run in node with the real
// function sources cut out of main.js, as the Git tests do. The class that draws is checked by source.

import (
	"burnmon/internal/statewords"
	"encoding/json"
	"strings"
	"testing"
)

// Group order is policy, build, acting, code, tests, docs; a group with no file is hidden.
func TestReviewGroupOrderAndEmptyHidden(t *testing.T) {
	m := runJS(t, `
const files = [
  { path: "README.md", layer: "docs" }, { path: "b.go", layer: "code" }, { path: ".gitignore", layer: "policy" },
  { path: "z_test.go", layer: "tests" }, { path: "a.go", layer: "acting" }, { path: "go.mod", layer: "build" },
  { path: "a/rules.json", layer: "policy" }];
const g = groupFiles(rules, files, {});
out.order = g.map((x) => x.layer).join(",");
out.counts = g.map((x) => x.count).join(",");
out.policy = g[0].rows.map((x) => x.path).join(",");
const h = groupFiles(rules, [{ path: "a.go", layer: "code" }], { code: true });
out.only = h.map((x) => x.layer).join(",");
out.folded = h[0].folded;
out.none = groupFiles(rules, [], {}).length;
out.word = g[0].word;
`)
	if got := asString(t, m, "order"); got != "policy,build,acting,code,tests,docs" {
		t.Errorf("order = %q", got)
	}
	if got := asString(t, m, "counts"); got != "2,1,1,1,1,1" {
		t.Errorf("counts = %q", got)
	}
	if got := asString(t, m, "policy"); got != ".gitignore,a/rules.json" {
		t.Errorf("rows inside a group are sorted by path: %q", got)
	}
	if asString(t, m, "only") != "code" || !asBool(t, m, "folded") || m["none"].(float64) != 0 {
		t.Errorf("empty groups must be hidden and a folded flag kept: %v", m)
	}
	if asString(t, m, "word") != "policy" {
		t.Errorf("word = %q", m["word"])
	}
}

// The headline is the first true line of the list: policy, acting, failing checks, no receipt, else calm.
func TestReviewHeadlinePick(t *testing.T) {
	m := runJS(t, `
const doc = (c, checks, found) => ({ layer_counts: Object.assign({ policy: 0, build: 0, acting: 0, code: 0, tests: 0, docs: 0 }, c),
  pr: { checks: checks }, receipt: { found: found } });
out.two = headlineOf(rules, doc({ policy: 2, acting: 1 }, "pass", true));
out.one = headlineOf(rules, doc({ policy: 1 }, "pass", true));
out.acting = headlineOf(rules, doc({ acting: 1 }, "pass", true));
out.actings = headlineOf(rules, doc({ acting: 3 }, "pass", true));
out.fail = headlineOf(rules, doc({}, "fail", true));
out.noRec = headlineOf(rules, doc({}, "pass", false));
out.calm = headlineOf(rules, doc({ code: 4 }, "pass", true));
out.pending = headlineOf(rules, doc({}, "pending", true));
`)
	want := map[string]string{
		"two": "2 policy files changed", "one": "1 policy file changed", "acting": "1 file with acting code", "actings": "3 files with acting code",
		"fail": "checks failing", "noRec": "no pass receipt for this commit", "calm": "no policy or acting change, checks pass",
	}
	for k, w := range want {
		if got := asString(t, m, k); got != w {
			t.Errorf("%s: %q, want %q", k, got, w)
		}
	}
	if got := asString(t, m, "pending"); got == "no policy or acting change, checks pass" {
		t.Errorf("pending checks must not read as pass: %q", got)
	}
}

// Land in the Git view sets the review pull request and the view, keeps the view before, and the plan holds no
// znd call; the source of pick() routes Land there and never starts znd git land from the Git view.
func TestReviewLandHandOff(t *testing.T) {
	m := runJS(t, `
const p = landHandOff({ path: "C:/work/r" }, "git");
out.key = p.key; out.view = p.view; out.before = p.before; out.argv = JSON.stringify(p.argv || null);
out.again = landHandOff({ path: "C:/work/r" }, "review").before;
const k = parseReviewKey("C:/work/r|7");
out.repo = k.repo; out.pr = k.pr;
out.cur = parseReviewKey("C:/a|b/r|current").pr; out.bad = parseReviewKey("nope") === null;
`)
	if asString(t, m, "key") != "C:/work/r|current" || asString(t, m, "view") != "review" || asString(t, m, "before") != "git" || asString(t, m, "argv") != "null" {
		t.Errorf("hand-off = %v", m)
	}
	if m["again"] != nil && m["again"] != "" {
		t.Errorf("a hand-off made from Review keeps no new view before, got %v", m["again"])
	}
	if asString(t, m, "repo") != "C:/work/r" || asString(t, m, "pr") != "7" || asString(t, m, "cur") != "current" || !asBool(t, m, "bad") {
		t.Errorf("parse = %v", m)
	}
	src := readFile(t, "main.js")
	pick := methodSource(t, src, "pick")
	if !strings.Contains(pick, `recipe === "land"`) || !strings.Contains(pick, "landToReview") {
		t.Errorf("pick() must hand Land to Review:\n%s", pick)
	}
	land := methodSource(t, src, "landToReview")
	for _, bad := range []string{"znd(", "exec(", "dryRun"} {
		if strings.Contains(land, bad) {
			t.Errorf("landToReview runs %q: the first Land press must run no znd git land", bad)
		}
	}
	for _, need := range []string{"znd.review.pr", `"znd.view"`, "znd.view.before"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
}

// A changed head_sha, or a merged or closed pull request, turns Land off before the first press.
func TestReviewHeadChangeTurnsLandOff(t *testing.T) {
	m := runJS(t, `
const fresh = (sha, state) => ({ pr: { head_sha: sha, state: state } });
const same = landGate(rules, "aaa", fresh("aaa", "OPEN"));
const moved = landGate(rules, "aaa", fresh("bbb", "OPEN"));
const merged = landGate(rules, "aaa", fresh("aaa", "MERGED"));
const closed = landGate(rules, "aaa", fresh("aaa", "CLOSED"));
out.same = same.ok; out.moved = moved.ok; out.movedText = moved.text; out.merged = merged.ok; out.mergedText = merged.text; out.closed = closed.ok;
out.nofresh = landGate(rules, "aaa", null).ok;
`)
	if !asBool(t, m, "same") || asBool(t, m, "moved") || asBool(t, m, "merged") || asBool(t, m, "closed") || asBool(t, m, "nofresh") {
		t.Errorf("landGate = %v", m)
	}
	if asString(t, m, "movedText") != "The pull request changed since you read it. Read it again." {
		t.Errorf("moved text = %q", m["movedText"])
	}
	if !strings.Contains(asString(t, m, "mergedText"), "merged or closed") {
		t.Errorf("merged text = %q", m["mergedText"])
	}
}

// The four steps of the D3 Land confirm run unchanged in the Review view: two presses, a click away resets,
// Enter never confirms, and the repo handed to the strip comes from the pull request on screen.
func TestReviewD3LandStepsUnchanged(t *testing.T) {
	m := runJS(t, `
const r = landStripRepo({ pr: { branch: "work/x/y" } }, "C:/work/zz");
out.id = r.id; out.name = r.name; out.path = r.path; out.branch = r.branch;
let s = stripPick(rules, r, "land", null);
out.phase = s.phase;
s = stripOnDry(rules, s, { code: 0, stdout: "gh pr merge 7 --squash\n# expect: merged\n", stderr: "" });
out.ready = s.phase;
const enter = stripKey(s, "enter", false);
out.enterRuns = enter.run;
const first = stripConfirm(s);
out.firstRuns = first.run; out.armed = first.strip.armed;
out.clickAway = stripClickAway(first.strip) === null;
const second = stripConfirm(first.strip);
out.secondRuns = second.run;
out.argvYes = JSON.stringify(buildArgv(rules, "land", r, {}, rules.mode_yes));
out.argvDry = JSON.stringify(buildArgv(rules, "land", r, {}, rules.mode_dry));
`)
	if asString(t, m, "id") != "C:/work/zz" || asString(t, m, "name") != "zz" || asString(t, m, "path") != "C:/work/zz" || asString(t, m, "branch") != "work/x/y" {
		t.Errorf("strip repo = %v", m)
	}
	if asString(t, m, "phase") != "dry" || asString(t, m, "ready") != "ready" || asBool(t, m, "enterRuns") || asBool(t, m, "firstRuns") || !asBool(t, m, "armed") || !asBool(t, m, "clickAway") || !asBool(t, m, "secondRuns") {
		t.Errorf("D3 steps = %v", m)
	}
	if asString(t, m, "argvYes") != `["git","land","--cwd","C:/work/zz","--yes"]` || asString(t, m, "argvDry") != `["git","land","--cwd","C:/work/zz","--dry-run"]` {
		t.Errorf("argv = %v %v", m["argvYes"], m["argvDry"])
	}
}

// A newer diff answer is never overwritten by an older one (start-time compare).
func TestReviewDiffOrder(t *testing.T) {
	m := runJS(t, `
let st = { latest: 0, diff: null };
const a = diffStart(st); st = a.state;
const b = diffStart(st); st = b.state;
out.seqs = a.seq + "," + b.seq;
st = diffAnswer(st, b.seq, { path: "b.go", text: "new" });
st = diffAnswer(st, a.seq, { path: "a.go", text: "old" });
out.path = st.diff.path;
const c = diffStart(st); st = c.state;
st = diffAnswer(st, c.seq, { path: "c.go", text: "x" });
out.after = st.diff.path;
`)
	if asString(t, m, "seqs") != "1,2" || asString(t, m, "path") != "b.go" || asString(t, m, "after") != "c.go" {
		t.Errorf("diff order = %v", m)
	}
}

// Open report runs pane.split with znd-viewer and the report path, and is off with its hover when there is none.
func TestReviewOpenReportOffWithoutFile(t *testing.T) {
	m := runJS(t, `
const none = reportOpen(rules, null, "demo-reader");
const have = reportOpen(rules, { path: "C:/r/x_demo-reader_sprint_report.md", name: "x_demo-reader_sprint_report.md" }, "demo-reader");
out.noneOn = none.on; out.noneTip = none.tip; out.haveOn = have.on; out.haveFile = have.file;
out.steps = JSON.stringify(viewerSteps("git")) + JSON.stringify(viewerSteps("terminals"));
`)
	if asBool(t, m, "noneOn") || asString(t, m, "noneTip") != "no report found for demo-reader" || !asBool(t, m, "haveOn") || asString(t, m, "haveFile") != "C:/r/x_demo-reader_sprint_report.md" {
		t.Errorf("report open = %v", m)
	}
	src := readFile(t, "main.js")
	for _, need := range []string{`"pane.split"`, `mod: "znd-viewer"`, "props: { file"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
}

// Back from Review goes to the view before it, a known one that is not Review itself, else Terminals.
func TestReviewBackChild(t *testing.T) {
	m := runJS(t, `
out.git = backChild("review", "git"); out.burn = backChild("review", "burn"); out.self = backChild("review", "review");
out.none = backChild("review", ""); out.odd = backChild("review", "weird");
`)
	for k, w := range map[string]string{"git": "git", "burn": "burn", "self": "terminals", "none": "terminals", "odd": "terminals"} {
		if got := asString(t, m, k); got != w {
			t.Errorf("backChild %s = %q, want %q", k, got, w)
		}
	}
}

// The Review view shows only while the centre stack holds Review, so a hidden Review reads nothing.
func TestReviewIsShownOnlyInItsView(t *testing.T) {
	m := runJS(t, `
out.shown = isShown("review", "git", "review"); out.git = isShown("review", "git", "git"); out.panel = isShown("review", "review", "terminals");
out.gitStill = isShown("git", "x", "git"); out.compact = isShown("panel", "git", "review");
`)
	if !asBool(t, m, "shown") || asBool(t, m, "git") || asBool(t, m, "panel") || !asBool(t, m, "gitStill") || !asBool(t, m, "compact") {
		t.Errorf("isShown = %v", m)
	}
	src := readFile(t, "main.js")
	if !strings.Contains(src, `kind === "review"`) {
		t.Error("main.js does not know the kind review")
	}
	watch := methodSource(t, src, "startWatching")
	if !strings.Contains(watch, `"review"`) {
		t.Errorf("startWatching must not poll for the Review view (no timer):\n%s", watch)
	}
}

// The six layer words of the mod are the six of the word file, in the same order and with a colour each; the
// two review reads and the two Herdr commands are listed (rules.json lists what the mod runs).
func TestReviewRulesJSON(t *testing.T) {
	var r struct {
		Layers      []string          `json:"layers"`
		LayerWords  map[string]string `json:"layer_words"`
		LayerTokens map[string]string `json:"layer_tokens"`
		ReviewReads []string          `json:"review_reads"`
		HerdrCmds   []string          `json:"herdr_commands"`
		Words       map[string]string `json:"words"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatal(err)
	}
	if strings.Join(r.Layers, ",") != "policy,build,acting,code,tests,docs" {
		t.Errorf("layers = %v", r.Layers)
	}
	if len(r.LayerWords) != len(statewords.LayerWords) {
		t.Errorf("mod has %d layer words, word file %d", len(r.LayerWords), len(statewords.LayerWords))
	}
	for k, w := range statewords.LayerWords {
		if r.LayerWords[k] != w {
			t.Errorf("%q: mod word %q, word file %q", k, r.LayerWords[k], w)
		}
	}
	want := map[string]string{"policy": "state_needs_you", "acting": "state_needs_you", "build": "state_working", "code": "text", "tests": "state_idle", "docs": "state_idle"}
	for k, tok := range want {
		if r.LayerTokens[k] != tok {
			t.Errorf("token of %q = %q, want %q", k, r.LayerTokens[k], tok)
		}
	}
	if strings.Join(r.ReviewReads, "|") != "review show --json|review diff --json|review list --json" {
		t.Errorf("review_reads = %v", r.ReviewReads)
	}
	if strings.Join(r.HerdrCmds, ",") != "pane.split,pane.close" {
		t.Errorf("herdr_commands = %v", r.HerdrCmds)
	}
	for _, k := range []string{"review_empty", "review_changed", "review_closed", "no_report", "review_refresh", "review_land_hint"} {
		if r.Words[k] == "" {
			t.Errorf("words.%s is missing", k)
		}
	}
}

// The recipe, the catalog row, the layout block and the rail entry of the Review view.
func TestReviewWiring(t *testing.T) {
	recipe := readFile(t, "RECIPE.md")
	wantRuns := "runs: znd git save, znd git share, znd git land, znd git tag, znd git sync, znd review show --json, znd review diff --json"
	if !strings.Contains(recipe, wantRuns) || !strings.Contains(recipe, "acts: yes") {
		t.Errorf("RECIPE.md lacks the runs line with the two review reads or acts: yes")
	}
	cat := readFile(t, herdrRoot+"/catalog.json")
	if !strings.Contains(cat, "Shows a pull request by risk before Land.") || !strings.Contains(cat, `"views": [{ "id": "review", "title": "Review" }]`) {
		t.Errorf("catalog row git lacks the review line or the views entry")
	}
	lay := readFile(t, herdrRoot+"/layouts/groundwork.json")
	if !strings.Contains(lay, `"mod": "git", "props": { "view": "review" }`) {
		t.Errorf("layout lacks the review block")
	}
	if strings.Index(lay, `"id": "review"`) < strings.Index(lay, `"id": "files"`) || strings.Index(lay, `"id": "review"`) > strings.Index(lay, `"id": "themes"`) {
		t.Errorf("the review block must stand after files in the centre stack")
	}
	rail := readFile(t, herdrRoot+"/mods/next-move/rules.json")
	if !strings.Contains(rail, `{ "id": "review", "label": "Review", "child": "panel-review", "mod": "git", "centre": "review" }`) {
		t.Errorf("rail entry review lacks child panel-review, mod git and centre review")
	}
}

// The mod draws Review from the document of znd review and runs only znd; the source holds the parts of the view.
func TestReviewViewSource(t *testing.T) {
	src := readFile(t, "main.js")
	for _, need := range []string{"renderReview", `"review", "show"`, `"review", "diff"`, "loadShow", "loadDiff", "reviewKey", "takeReviewPr", "landGate", "znd.review.pr"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	for _, bad := range []string{"writeTextFile", "fetch(", "child_process", `exec("gh"`, `exec('gh'`} {
		if strings.Contains(src, bad) {
			t.Errorf("main.js uses %q: the mod runs only znd", bad)
		}
	}
}

// methodSource returns the source of one class method of main.js, from its line to the next method.
func methodSource(t *testing.T, src, name string) string {
	t.Helper()
	i := strings.Index(src, "\n  "+name+"(")
	if i < 0 {
		t.Fatalf("method %s not found in main.js", name)
	}
	j := strings.Index(src[i+1:], "\n  }\n")
	if j < 0 {
		t.Fatalf("end of method %s not found", name)
	}
	return src[i+1 : i+1+j+5]
}

// The diff rows: the kind of each line, and the acting mark on an added line by its line number in the new file.
func TestReviewDiffRows(t *testing.T) {
	m := runJS(t, `
const text = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -10,3 +10,5 @@\n a\n-b\n+exec.Command(x)\n+c\n\ No newline at end of file\n d";
const rows = diffRows(text, [11]);
out.kinds = rows.map((r) => r.kind).join(",");
out.acting = rows.map((r) => (r.acting ? "1" : "0")).join("");
out.none = diffRows("", []).length;
`)
	if got := asString(t, m, "kinds"); got != "hunk,hunk,hunk,hunk,ctx,del,add,add,ctx,ctx" {
		t.Errorf("kinds = %q", got)
	}
	if got := asString(t, m, "acting"); got != "0000001000" {
		t.Errorf("acting marks = %q: only the added line 11 is acting", got)
	}
}

// Only the two listed read commands start from the Review view.
func TestReviewRunsOnlyListedReads(t *testing.T) {
	m := runJS(t, `
out.show = isListedRead(rules, ["review", "show", "--json", "--cwd", "C:/r", "--pr", "7"]);
out.diff = isListedRead(rules, ["review", "diff", "--json", "--cwd", "C:/r", "--pr", "7", "--file", "a.go"]);
out.land = isListedRead(rules, ["git", "land", "--cwd", "C:/r", "--yes"]);
out.other = isListedRead(rules, ["review", "merge", "--json"]);
`)
	if !asBool(t, m, "show") || !asBool(t, m, "diff") || asBool(t, m, "land") || asBool(t, m, "other") {
		t.Errorf("isListedRead = %v", m)
	}
}
