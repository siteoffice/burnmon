package planpanel

// Run B12, turn B12.2: the tests of the Plan view mod. The pure rules of main.js (the count line, the cells, the
// detail, the Open state, the redraw rule, the answer order) run in node with the real function sources cut out
// of main.js, as the Hub pass and Files mod tests do. Node is started from go test; a test skips when node is
// missing. The class that draws is checked by source, because gpui-kit needs Herdr. Every fixture holds made-up
// project names and titles.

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
var pureFns = []string{"pad2", "fmtExact", "fmtAge", "fill", "firstLine", "lastPart", "joinPath", "parseDoc", "rejectedText", "errorText",
	"failText", "pathNote", "errorTail", "isBusy", "runDue", "nextSlot", "acceptAnswer", "rootsOf", "chipState", "waitLine", "midnightOf", "dayText", "dateTime",
	"distanceText", "countLine", "chipsFit", "chipText", "chipView", "cellPlan", "dayView", "weekHead", "daysOf", "detailRows", "openState", "planFile",
	"viewerProps", "viewerSteps", "viewOpened", "keepSelection", "emptyText", "gridH"}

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
const VIEW = "plan";
const NOW = new Date(2026, 10, 18, 12, 0, 0).getTime();
const REVIEW = { date: "2026-11-20", time: "10:00", title: "Kettle review", short: "Review", note: "Gate review of the brew flow.", ids: ["i-kettle"], fixed: true, source: "DEADLINES.md" };
const DEMO = { date: "2026-11-25", title: "Lamp demo", short: "Demo", ids: ["i-kettle"] };
const EARLY = { date: "2026-11-25", time: "09:00", title: "Alpha walk", note: "Walk the lamp." };
// grid builds what znd plan show returns: weeks rows of seven days from Monday 16 November 2026, the dates by day.
const grid = (weeks, dates, notes) => {
  const rows = [];
  for (let w = 0; w < weeks; w++) {
    const days = [];
    for (let d = 0; d < 7; d++) {
      const t = new Date(2026, 10, 16 + 7 * w + d);
      const date = t.getFullYear() + "-" + pad2(t.getMonth() + 1) + "-" + pad2(t.getDate());
      const byTime = (a, b) => (a.time !== b.time ? ((a.time || "") < (b.time || "") ? -1 : 1) : (a.title < b.title ? -1 : 1));
      days.push({ date: date, label: t.getDate() + " " + rules.months[t.getMonth()], weekday: rules.weekdays[t.getDay()], today: date === "2026-11-18",
        weekend: t.getDay() === 0 || t.getDay() === 6, dates: (dates || []).filter((x) => x.date === date).sort(byTime) });
    }
    rows.push({ week: "2026-W" + (47 + w), label: "W" + (47 + w), notes: (notes || {})[47 + w] || [], days: days });
  }
  return { weeks: weeks, monday: "2026-11-16", today: "2026-11-18", rows: rows };
};
const root = (o) => Object.assign({ name: "kettle", has_plan: true, plan_file: "siteoffice.plan.json", problem: "",
  planning: grid(2, [REVIEW, DEMO, EARLY], { 47: ["Kettle review week.", "Second line."] }), next_fixed: REVIEW, counts: { dates: 3, fixed: 1 } }, o || {});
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

// Rule 15 and scope step 6: the two words come from the one word file, and a fixed date has the warn token, a
// planned date the text token. Every token the mod names exists in the ZND token file.
func TestWordsAndTokensAreTheOneFile(t *testing.T) {
	var r struct {
		DateWords  map[string]string `json:"date_words"`
		DateTokens map[string]string `json:"date_tokens"`
		DayTokens  map[string]string `json:"day_tokens"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{"fixed", "planned"} {
		if statewords.PlanWords[w] != w || r.DateWords[w] != statewords.PlanWords[w] {
			t.Errorf("word %q: word file %q, rules.json %q", w, statewords.PlanWords[w], r.DateWords[w])
		}
	}
	if len(r.DateWords) != 2 || r.DateTokens["fixed"] != "warn" || r.DateTokens["planned"] != "text" {
		t.Errorf("date_words %v date_tokens %v", r.DateWords, r.DateTokens)
	}
	if r.DayTokens["today"] != "accent" || r.DayTokens["dim"] != "text_dim" {
		t.Errorf("day_tokens = %v", r.DayTokens)
	}
	var tf struct {
		Tokens map[string]string `json:"tokens"`
	}
	if err := json.Unmarshal([]byte(readFile(t, herdrRoot+"/tokens/znd.json")), &tf); err != nil {
		t.Fatal(err)
	}
	src := readFile(t, "main.js")
	names := map[string]bool{"warn": true, "text": true, "text_muted": true, "text_dim": true, "accent": true, "surface": true, "surface_raised": true,
		"surface_selected": true, "surface_hover": true, "line": true, "button": true, "button_text": true}
	for _, m := range regexp.MustCompile(`this\.tok\("([a-z_]+)"\)`).FindAllStringSubmatch(src, -1) {
		names[m[1]] = true
	}
	for _, m := range r.DayTokens {
		names[m] = true
	}
	for n := range names {
		if _, ok := tf.Tokens[n]; !ok {
			t.Errorf("token %q is not in tokens\\znd.json", n)
		}
	}
}

func TestCountLineNamesProjectHorizonSourceAndDistance(t *testing.T) {
	m := runJS(t, `
out.fixed = countLine(rules, "kettle", root(), 2, NOW - 20000, NOW);
out.far = countLine(rules, "kettle", root({ next_fixed: Object.assign({}, REVIEW, { date: "2026-11-28", time: "" }) }), 4, NOW - 90000, NOW);
out.today = countLine(rules, "kettle", root({ next_fixed: Object.assign({}, REVIEW, { date: "2026-11-18", time: "08:00" }) }), 2, NOW, NOW);
out.nofixed = countLine(rules, "kettle", root({ next_fixed: null, counts: { dates: 2, fixed: 0 } }), 2, NOW, NOW);
out.nothing = countLine(rules, "kettle", root({ next_fixed: null, counts: { dates: 0, fixed: 0 } }), 2, NOW, NOW);`)
	same(t, m, "fixed", `{"hover":"next fixed date at 2026-11-20 10:00 | read at 2026-11-18 11:59:40","text":"kettle, 2 weeks, from siteoffice.plan.json, read 20 s ago. Next fixed: Fri 20 Nov, in 46 h","token":"text"}`)
	var far struct{ Text string }
	if err := json.Unmarshal([]byte(j(m, "far")), &far); err != nil || far.Text != "kettle, 4 weeks, from siteoffice.plan.json, read 1 min ago. Next fixed: Sat 28 Nov, in 9 d" {
		t.Errorf("far = %s", j(m, "far"))
	}
	if !strings.HasSuffix(j(m, "today"), `Next fixed: Wed 18 Nov, today","token":"text"}`) && !strings.Contains(j(m, "today"), "Next fixed: Wed 18 Nov, today") {
		t.Errorf("today = %s", j(m, "today"))
	}
	if !strings.Contains(j(m, "nofixed"), ". No fixed date ahead") || !strings.Contains(j(m, "nothing"), ". Nothing planned") {
		t.Errorf("nofixed = %s nothing = %s", j(m, "nofixed"), j(m, "nothing"))
	}
}

func TestDistanceUsesHoursUnderTwoDaysThenDays(t *testing.T) {
	m := runJS(t, `
out.h = distanceText(rules, "2026-11-19", "09:00", NOW);
out.edge = distanceText(rules, "2026-11-20", "11:59", NOW);
out.d = distanceText(rules, "2026-11-20", "12:00", NOW);
out.date = distanceText(rules, "2026-11-25", "", NOW);
out.bad = distanceText(rules, "nope", "", NOW);`)
	same(t, m, "h", `"in 21 h"`)
	same(t, m, "edge", `"in 47 h"`)
	same(t, m, "d", `"in 2 d"`)
	same(t, m, "date", `"in 6 d"`)
	same(t, m, "bad", `""`)
}

// P3 fallback (spec): a zone size that is not known gives 6 chips at two weeks and 2 at four weeks; a known size
// counts what fits, at least one.
func TestChipsPerCellFollowTheZoneAndFallBackToTheSpecCounts(t *testing.T) {
	m := runJS(t, `
out.unknown2 = chipsFit(rules, 2, 0);
out.unknown4 = chipsFit(rules, 4, 0);
out.big = chipsFit(rules, 2, 600);
out.small4 = chipsFit(rules, 4, 340);
out.tiny = chipsFit(rules, 4, 60);`)
	same(t, m, "unknown2", "6")
	same(t, m, "unknown4", "2")
	same(t, m, "big", "16")
	same(t, m, "small4", "3")
	same(t, m, "tiny", "1")
}

func TestACellWithMoreDatesThanFitShowsMoreAndAHoverOfAll(t *testing.T) {
	m := runJS(t, `
const five = [REVIEW, EARLY, DEMO, Object.assign({}, DEMO, { title: "Third" }), Object.assign({}, DEMO, { title: "Fourth" })];
out.fits = cellPlan(rules, [REVIEW, DEMO], 3);
out.more = cellPlan(rules, five, 3);
out.one = cellPlan(rules, [REVIEW, DEMO], 1);
out.none = cellPlan(rules, [], 4);`)
	var fits, more, one struct {
		Chips     []map[string]interface{}
		More      int
		MoreText  string
		MoreHover string
	}
	for k, dst := range map[string]*struct {
		Chips     []map[string]interface{}
		More      int
		MoreText  string
		MoreHover string
	}{"fits": &fits, "more": &more, "one": &one} {
		if err := json.Unmarshal([]byte(j(m, k)), dst); err != nil {
			t.Fatal(err)
		}
	}
	if len(fits.Chips) != 2 || fits.More != 0 || fits.MoreText != "" {
		t.Errorf("fits = %+v", fits)
	}
	if len(more.Chips) != 2 || more.More != 3 || more.MoreText != "+3 more" || strings.Count(more.MoreHover, "\n") != 4 {
		t.Errorf("more = %+v", more)
	}
	if !strings.HasPrefix(more.MoreHover, "\u25c6 10:00 Review\n") {
		t.Errorf("the hover lists the dates in order, fixed with its pin: %q", more.MoreHover)
	}
	if len(one.Chips) != 0 || one.More != 2 || one.MoreText != "+2 more" {
		t.Errorf("one = %+v", one)
	}
	same(t, m, "none", `{"chips":[],"more":0,"moreHover":"","moreText":""}`)
}

func TestAFixedChipHasThePinAndWarnAPlannedChipTheTextToken(t *testing.T) {
	m := runJS(t, `
const flat = (v) => [v.word, v.token, v.text, v.hover, v.key];
out.fixed = flat(chipView(rules, REVIEW));
out.planned = flat(chipView(rules, DEMO));
out.timed = flat(chipView(rules, EARLY));`)
	same(t, m, "fixed", "[\"fixed\",\"warn\",\"\u25c6 10:00 Review\",\"10:00 Review - Kettle review\",\"2026-11-20|Kettle review\"]")
	same(t, m, "planned", `["planned","text","Demo","Demo - Lamp demo","2026-11-25|Lamp demo"]`)
	same(t, m, "timed", `["planned","text","09:00 Alpha walk","09:00 Alpha walk","2026-11-25|Alpha walk"]`)
}

func TestTodayHasTheOutlineWeekendAndPastCellsTheDimToken(t *testing.T) {
	m := runJS(t, `
const days = daysOf(root());
const by = (d) => dayView(rules, days.find((x) => x.date === d), "2026-11-18");
out.today = by("2026-11-18");
out.past = by("2026-11-17");
out.weekend = by("2026-11-21");
out.sunday = by("2026-11-22");
out.normal = by("2026-11-19");`)
	same(t, m, "today", `{"dim":false,"outline":true,"token":"accent"}`)
	same(t, m, "past", `{"dim":true,"outline":false,"token":"text_dim"}`)
	same(t, m, "weekend", `{"dim":true,"outline":false,"token":"text_dim"}`)
	same(t, m, "sunday", `{"dim":true,"outline":false,"token":"text_dim"}`)
	same(t, m, "normal", `{"dim":false,"outline":false,"token":"text_muted"}`)
}

// Fixture shape: two rows of seven days, Monday first, the week label and the first line of the week note.
func TestGridHasOneRowPerWeekAndSevenCellsMondayFirst(t *testing.T) {
	m := runJS(t, `
const r2 = root();
const r4 = root({ planning: grid(4, [REVIEW], {}) });
out.rows2 = r2.planning.rows.length;
out.rows4 = r4.planning.rows.length;
out.cells = r2.planning.rows.map((r) => r.days.length);
out.first = r2.planning.rows[0].days[0].weekday;
out.head = weekHead(rules, r2.planning.rows[0]);
out.nohead = weekHead(rules, r2.planning.rows[1]);
out.order = daysOf(r2)[9].dates.map((d) => d.title);`)
	same(t, m, "rows2", "2")
	same(t, m, "rows4", "4")
	same(t, m, "cells", "[7,7]")
	same(t, m, "first", `"Mon"`)
	same(t, m, "head", `{"first":"Kettle review week.","full":"Kettle review week.\nSecond line.","label":"W47","week":"2026-W47"}`)
	same(t, m, "nohead", `{"first":"","full":"","label":"W48","week":"2026-W48"}`)
}

func TestDetailForAChipADayAWeekAndNothing(t *testing.T) {
	m := runJS(t, `
out.chip = detailRows(rules, root(), { kind: "chip", date: "2026-11-20", title: "Kettle review" }, NOW);
out.planned = detailRows(rules, root(), { kind: "chip", date: "2026-11-25", title: "Lamp demo" }, NOW);
out.empty = detailRows(rules, root(), { kind: "day", date: "2026-11-19" }, NOW);
out.day = detailRows(rules, root(), { kind: "day", date: "2026-11-25" }, NOW);
out.week = detailRows(rules, root(), { kind: "week", week: "2026-W47" }, NOW);
out.noweek = detailRows(rules, root(), { kind: "week", week: "2026-W48" }, NOW);
out.none = detailRows(rules, root(), null, NOW);
out.gone = detailRows(rules, root(), { kind: "chip", date: "2026-11-20", title: "Nope" }, NOW);`)
	same(t, m, "chip", `[["TITLE","Kettle review","text"],["DATE","2026-11-20 10:00","text"],["NOTE","Gate review of the brew flow.","text"],["IDS","i-kettle","text_muted"],["SOURCE","DEADLINES.md","text_muted"],["STATE","fixed","warn"]]`)
	same(t, m, "planned", `[["TITLE","Lamp demo","text"],["DATE","2026-11-25","text"],["NOTE","-","text"],["IDS","i-kettle","text_muted"],["SOURCE","-","text_muted"],["STATE","planned","text"]]`)
	same(t, m, "empty", `[["","Nothing planned on Thu 19 Nov","text_muted"]]`)
	same(t, m, "day", `[["DATE","Wed 25 Nov","text"],["","Demo","text"],["","09:00 Alpha walk","text"]]`)
	same(t, m, "week", `[["WEEK NOTE","Kettle review week.\nSecond line.","text"]]`)
	same(t, m, "noweek", `[["WEEK NOTE","No note for this week","text"]]`)
	same(t, m, "none", `[["NEXT FIXED","Fri 20 Nov, in 46 h","text","2026-11-20 10:00"],["IN VIEW","3 dates, 1 fixed","text"],["","No date selected","text_dim"]]`)
	same(t, m, "gone", j(m, "none"))
}

func TestOpenPlanFileIsOffWithItsHoverWhenThereIsNoFileOrItIsRefused(t *testing.T) {
	m := runJS(t, `
out.on = openState(rules, root());
out.none = openState(rules, root({ has_plan: false }));
out.refused = openState(rules, root({ problem: "plan date is bad" }));
out.nodoc = openState(rules, null);
out.file = planFile(rules, "C:\\work\\kettle");
out.unix = planFile(rules, "/home/u/kettle/");
out.props = viewerProps(out.file);`)
	same(t, m, "on", `{"on":true,"reason":""}`)
	same(t, m, "none", `{"on":false,"reason":"no plan file in this project"}`)
	same(t, m, "refused", `{"on":false,"reason":"no plan file in this project"}`)
	same(t, m, "nodoc", `{"on":false,"reason":"no plan file in this project"}`)
	same(t, m, "file", `"C:\\work\\kettle\\siteoffice.plan.json"`)
	same(t, m, "unix", `"/home/u/kettle/siteoffice.plan.json"`)
	same(t, m, "props", `{"file":"C:\\work\\kettle\\siteoffice.plan.json"}`)
}

func TestSpaceChipsAndTheFolderFallback(t *testing.T) {
	m := runJS(t, `
const spaces = [{ name: "kettle", folder: "C:\\ZND\\kettle", machine: null }, { name: "remote", folder: "/srv/x", machine: "box" }, { name: "scratch", folder: "" }, { name: "dup", folder: "c:\\znd\\kettle" }];
out.roots = rootsOf(spaces, "");
out.nofolder = rootsOf([{ name: "scratch", folder: "" }], "");
out.picked = rootsOf([{ name: "scratch", folder: "" }], "C:\\ZND\\teapot");
out.pickedIgnored = rootsOf(spaces, "C:\\ZND\\teapot");
out.empty = rootsOf([], "");
out.muted1 = chipState(rules, { name: "scratch", folder: "" }, null);
out.muted2 = chipState(rules, { name: "k", folder: "C:\\k" }, { has_plan: false });
out.ok = chipState(rules, { name: "k", folder: "C:\\k" }, { has_plan: true });
out.wait1 = waitLine(rules, { chips: [], err: "" });
out.wait2 = waitLine(rules, { chips: [{ name: "s", folder: "" }], err: "" });
out.wait3 = waitLine(rules, { chips: [{ name: "s", folder: "C:\\s" }], err: "" });
out.wait4 = waitLine(rules, { chips: [], err: "znd could not run" });`)
	same(t, m, "roots", `[{"folder":"C:\\ZND\\kettle","name":"kettle"},{"folder":"","name":"scratch"}]`)
	same(t, m, "nofolder", `[{"folder":"","name":"scratch"}]`)
	same(t, m, "picked", `[{"folder":"","name":"scratch"},{"folder":"C:\\ZND\\teapot","name":"teapot"}]`)
	same(t, m, "pickedIgnored", j(m, "roots"))
	same(t, m, "empty", `[]`)
	same(t, m, "muted1", `{"hover":"this space has no folder","muted":true}`)
	same(t, m, "muted2", `{"hover":"no siteoffice.plan.json in this folder","muted":true}`)
	same(t, m, "ok", `{"hover":"","muted":false}`)
	for k, want := range map[string]string{"wait1": "No project is open", "wait2": "No space has a folder", "wait3": "reading", "wait4": "znd could not run"} {
		if !strings.Contains(j(m, k), want) {
			t.Errorf("%s = %s, want it to hold %q", k, j(m, k), want)
		}
	}
}

func TestEmptyStatesUseTheSpecWords(t *testing.T) {
	m := runJS(t, `
out.nospace = emptyText(rules, { spaces: 0, root: null });
out.noplan = emptyText(rules, { spaces: 1, root: root({ has_plan: false }) });
out.refused = emptyText(rules, { spaces: 1, root: root({ problem: "plan date \"x\" is not a YYYY-MM-DD date" }) });
out.good = emptyText(rules, { spaces: 1, root: root() });
out.first = emptyText(rules, { spaces: 1, root: null });`)
	same(t, m, "nospace", `"No project is open. Open a terminal in a project folder."`)
	same(t, m, "noplan", `"No plan file in this project. Put siteoffice.plan.json in the project folder. The Control Centre reads the same file."`)
	same(t, m, "refused", `"plan date \"x\" is not a YYYY-MM-DD date. Fix the file; the Control Centre refuses it too."`)
	same(t, m, "good", `""`)
	same(t, m, "first", `""`)
}

// The selection survives a redraw when its date, day or week still exists, and is cleared when it does not.
func TestSelectionSurvivesARedrawOnlyWhenItsDateStillExists(t *testing.T) {
	m := runJS(t, `
const chip = { kind: "chip", date: "2026-11-20", title: "Kettle review" };
out.keep = keepSelection(chip, root());
out.gone = keepSelection(chip, root({ planning: grid(2, [DEMO], {}) }));
out.moved = keepSelection(chip, root({ planning: grid(2, [Object.assign({}, REVIEW, { date: "2026-11-23" })], {}) }));
out.day = keepSelection({ kind: "day", date: "2026-11-19" }, root());
out.dayOut = keepSelection({ kind: "day", date: "2026-12-30" }, root());
out.week = keepSelection({ kind: "week", week: "2026-W48" }, root());
out.weekOut = keepSelection({ kind: "week", week: "2026-W50" }, root());
out.shrunk = keepSelection({ kind: "day", date: "2026-11-30" }, root({ planning: grid(1, [], {}) }));
out.none = keepSelection(null, root());
out.nodoc = keepSelection(chip, null);`)
	same(t, m, "keep", `{"date":"2026-11-20","kind":"chip","title":"Kettle review"}`)
	for _, k := range []string{"gone", "moved", "dayOut", "weekOut", "shrunk", "none", "nodoc"} {
		same(t, m, k, "null")
	}
	same(t, m, "day", `{"date":"2026-11-19","kind":"day"}`)
	same(t, m, "week", `{"kind":"week","week":"2026-W48"}`)
}

func TestRedrawRunsOnOpenThenSixtySecondsAfterTheLastRunEnded(t *testing.T) {
	m := runJS(t, `
out.first = runDue(rules, null, 1000);
out.young = runDue(rules, { endMs: 1000, running: false }, 30000);
out.due = runDue(rules, { endMs: 1000, running: false }, 61000);
out.busy = runDue(rules, { startMs: 1000, running: true }, 20000);
out.stale = runDue(rules, { startMs: 1000, endMs: 0, running: true }, 1000 + 2 * rules.timeout_ms + 1);
out.open = viewOpened("plan", false);
out.shown = viewOpened("plan", true);
out.other = viewOpened("burn", false);
out.steps1 = viewerSteps("plan");
out.steps2 = viewerSteps("terminals");`)
	same(t, m, "first", "true")
	same(t, m, "young", "false")
	same(t, m, "due", "true")
	same(t, m, "busy", "false")
	same(t, m, "stale", "true")
	same(t, m, "open", `{"open":true,"shown":true}`)
	same(t, m, "shown", `{"open":false,"shown":true}`)
	same(t, m, "other", `{"open":false,"shown":false}`)
	same(t, m, "steps1", `{"before":"plan","terminals":true}`)
	same(t, m, "steps2", `{"before":"","terminals":false}`)
}

func TestAnAnswerThatStartedEarlierNeverOverwritesALaterOne(t *testing.T) {
	m := runJS(t, `
out.older = acceptAnswer(5000, 4000);
out.newer = acceptAnswer(5000, 6000);
out.equal = acceptAnswer(5000, 5000);
const good = JSON.stringify({ now: "x", weeks: 2, roots: [root()] });
const slot = nextSlot(rules, null, { code: 0, stdout: good, stderr: "" }, 5000);
out.slot = { atMs: slot.atMs, endMs: slot.endMs, err: slot.err, running: slot.running, has: !!slot.doc };
const failed = nextSlot(rules, slot, { code: 1, stdout: "", stderr: "boom\nmore" }, 9000);
out.failed = { atMs: failed.atMs, endMs: failed.endMs, err: failed.err, has: !!failed.doc };
const bad = nextSlot(rules, slot, { code: 0, stdout: "not json", stderr: "" }, 9500);
out.bad = { atMs: bad.atMs, err: bad.err, has: !!bad.doc };
const empty = nextSlot(rules, null, { code: 0, stdout: "  ", stderr: "" }, 1);
out.empty = empty.err;`)
	same(t, m, "older", "false")
	same(t, m, "newer", "true")
	same(t, m, "equal", "false")
	same(t, m, "slot", `{"atMs":5000,"endMs":5000,"err":"","has":true,"running":false}`)
	same(t, m, "failed", `{"atMs":5000,"endMs":9000,"err":"znd plan show could not read: boom","has":true}`)
	same(t, m, "bad", `{"atMs":5000,"err":"znd printed a document this panel cannot read","has":true}`)
	same(t, m, "empty", `"znd printed nothing"`)
}

func TestZndErrorWordsAreThoseOfTheNextMoveSpecPlusTheFirstLine(t *testing.T) {
	m := runJS(t, `
out.notfound = failText(rules, { rejected: true, code: -1, stderr: "cannot run znd: program not found" });
out.timeout = failText(rules, { rejected: true, code: -1, stderr: "timed out after 20000 ms" });
out.other = failText(rules, { rejected: true, code: -1, stderr: "boom" });
out.exit2 = failText(rules, { rejected: false, code: 2, stderr: "weeks must be 2 or 4" });
out.exit7 = failText(rules, { rejected: false, code: 7, stderr: "" });
out.ok = failText(rules, { rejected: false, code: 0, stderr: "" });
out.note1 = pathNote(rules, out.notfound);
out.note2 = pathNote(rules, out.timeout);`)
	same(t, m, "notfound", `"znd not found; install it from the catalog: cannot run znd: program not found"`)
	same(t, m, "timeout", `"znd did not answer in 20 s: timed out after 20000 ms"`)
	same(t, m, "other", `"znd could not run: boom"`)
	same(t, m, "exit2", `"znd refused the call: weeks must be 2 or 4"`)
	same(t, m, "exit7", `"znd stopped with exit 7"`)
	same(t, m, "ok", `""`)
	if !strings.HasPrefix(j(m, "note1"), `"Needs znd on the PATH of Herdr.`) {
		t.Errorf("note1 = %s", j(m, "note1"))
	}
	same(t, m, "note2", `""`)
}

// B12.4, finding F1: a failed run after a good read keeps the document, and the screen still says why. The words
// show while a document is held; with no document the wait line already holds them, so they are not drawn twice.
func TestAFailedRunAfterAGoodReadStillShowsItsWords(t *testing.T) {
	m := runJS(t, `
const good = JSON.stringify({ now: "x", weeks: 2, roots: [root()] });
const slot = nextSlot(rules, null, { code: 0, stdout: good, stderr: "" }, 5000);
const timeout = nextSlot(rules, slot, { rejected: true, code: -1, stdout: "", stderr: "timed out after 20000 ms" }, 9000);
const gone = nextSlot(rules, slot, { rejected: true, code: -1, stdout: "", stderr: "cannot run znd: program not found" }, 9000);
out.ok = errorTail(rules, slot.err, !!slot.doc);
out.timeout = errorTail(rules, timeout.err, !!timeout.doc);
out.gone = errorTail(rules, gone.err, !!gone.doc);
out.nodoc = errorTail(rules, "znd printed nothing", false);`)
	same(t, m, "ok", `""`)
	same(t, m, "timeout", `"znd did not answer in 20 s: timed out after 20000 ms"`)
	same(t, m, "gone", `"znd not found; install it from the catalog: cannot run znd: program not found"`)
	same(t, m, "nodoc", `""`)
	if !strings.Contains(readFile(t, "main.js"), "errorTail(r, this.st") {
		t.Error("renderFull must draw errorTail")
	}
}

// B12.4, finding F3: a refused plan file names its problem in the count line, never "Nothing planned".
func TestCountLineOfARefusedFileNamesTheProblem(t *testing.T) {
	m := runJS(t, `
out.refused = countLine(rules, "kettle", root({ problem: "plan date \"x\" is not a YYYY-MM-DD date", next_fixed: null, counts: { dates: 0, fixed: 0 } }), 2, NOW, NOW);`)
	var got struct{ Text string }
	if err := json.Unmarshal([]byte(j(m, "refused")), &got); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got.Text, "Nothing planned") || !strings.HasSuffix(got.Text, `. plan date "x" is not a YYYY-MM-DD date`) {
		t.Errorf("count line = %q", got.Text)
	}
}

func TestRulesListOnlyThePlanShowCommand(t *testing.T) {
	var r struct {
		Program   string         `json:"program"`
		Argv      []string       `json:"argv"`
		RerunMs   int            `json:"rerun_ms"`
		TimeoutMs int            `json:"timeout_ms"`
		Reads     []string       `json:"reads"`
		Commands  []string       `json:"herdr_commands"`
		PlanFile  string         `json:"plan_file"`
		Fallback  map[string]int `json:"fallback_chips"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatal(err)
	}
	if r.Program != "znd" || strings.Join(r.Argv, " ") != "plan show --json --company" || r.PlanFile != "siteoffice.plan.json" {
		t.Errorf("program %q argv %v plan file %q", r.Program, r.Argv, r.PlanFile)
	}
	if r.RerunMs != 60000 || r.TimeoutMs != 20000 {
		t.Errorf("rerun_ms %d timeout_ms %d, want 60000 and 20000", r.RerunMs, r.TimeoutMs)
	}
	if strings.Join(r.Reads, ",") != "catalog.json,tokens/znd.json" || strings.Join(r.Commands, ",") != "pane.split,pane.close" {
		t.Errorf("reads %v commands %v", r.Reads, r.Commands)
	}
	if r.Fallback["2"] != 6 || r.Fallback["4"] != 2 {
		t.Errorf("fallback chips = %v, want 6 at two weeks and 2 at four", r.Fallback)
	}
}

// The mod starts one program, writes no file, makes no network call and keeps the titles out of every shared
// value, log and other mod (spec scope step 6 and fact 10).
func TestModRunsOnlyZndAndSharesNoTitle(t *testing.T) {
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
		if m[1] != `"znd.view"` && m[1] != `"znd.view.before"` {
			t.Errorf("setShared(%s ...): only the view names may be shared, never a document or a title", m[1])
		}
	}
	if strings.Contains(src, "shared(SLOT") || strings.Contains(src, "console.log(this.st") {
		t.Error("the document must stay in the instance")
	}
	for _, line := range strings.Split(src, "\n") {
		if strings.Contains(line, "console.log") && (strings.Contains(line, "title") || strings.Contains(line, "doc")) {
			t.Errorf("a log line may name a title: %s", line)
		}
	}
	if !strings.Contains(src, `run("pane.split", { direction: "right", mod: "znd-viewer"`) {
		t.Error("Open runs pane.split with the viewer, direction right")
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
	// The grid never scrolls: no scrollbar of any kind, one clipped zone (rules 1 and 11).
	// Run B27: the shared fullLayout copy holds overflow_scrollbar, the compact panel scrolls vertically inside
	// itself (rule 11 as changed on 2026-12-10), and the grid itself still never scrolls.
	for _, bad := range []string{"overflow_x_scrollbar", "overflow_scroll("} {
		if strings.Contains(src, bad) {
			t.Errorf("main.js holds %q: the page never scrolls and has no horizontal bar", bad)
		}
	}
	if !strings.Contains(src, "overflow_hidden") || !strings.Contains(src, "on_size_change") || !strings.Contains(src, "chipsFit(") {
		t.Error("the grid clips its zone and counts the chips per cell from its size")
	}
}

// A single click selects a chip, a day cell and a week label; a chip click is not also a day click (rule 13).
func TestAClickSelectsAChipADayAndAWeek(t *testing.T) {
	src := readFile(t, "main.js")
	for _, need := range []string{`kind: "chip"`, `kind: "day"`, `kind: "week"`, "chipClickAt", "this.sel = null"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	day := src[strings.Index(src, "  renderDay("):]
	day = day[:strings.Index(day, "\n  }\n")]
	if n := strings.Count(day, "on_click("); n != 2 {
		t.Errorf("renderDay has %d click handlers, want 2 (the cell and its chips)", n)
	}
	if !strings.Contains(day, "Date.now() - this.chipClickAt < 60") {
		t.Error("a click on a chip must not also select its day")
	}
	if strings.Contains(src, "on_double_click") {
		t.Error("rule 13: a single click selects; no double click")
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
	for _, line := range []string{"runs: znd plan show --json\n", "acts: no\n"} {
		if !strings.Contains(r, "\n"+line) {
			t.Errorf("RECIPE.md lacks the line %q", strings.TrimSpace(line))
		}
	}
	if strings.ContainsRune(r, rune(0x2014)) {
		t.Error("RECIPE.md holds an em dash")
	}
	for _, f := range []string{"main.js", "rules.json", "RECIPE.md", "mod.json", "plan_test.go", "doc.go"} {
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
		if e.ID == "plan" {
			found = true
			if e.Child != "panel-plan" || e.Mod != "plan" || e.Centre != "plan" {
				t.Errorf("rail entry plan = %+v, want mod and centre plan and the compact child panel-plan", e)
			}
		}
	}
	if !found {
		t.Error("rail has no plan entry")
	}
	if _, ok := rail.Soon["plan"]; ok {
		t.Error("soon still names plan")
	}
	layout := readFile(t, herdrRoot+"/layouts/groundwork.json")
	for _, need := range []string{`"id": "plan"`, `"mod": "plan", "props": { "view": "plan" }`} {
		if !strings.Contains(layout, need) {
			t.Errorf("layout lacks %s", need)
		}
	}
	if p := strings.Index(layout, `"id": "plan"`); p < strings.Index(layout, `"id": "review"`) || p > strings.Index(layout, `"id": "hub-pass"`) {
		t.Error("the centre block plan sits between review and hub-pass")
	}
	cat := readFile(t, herdrRoot+"/catalog.json")
	for _, need := range []string{`"id": "plan"`, `"recipe": "herdr-app/mods/plan/RECIPE.md"`, `"view": "plan"`, `"folder": "herdr-app/mods/plan"`} {
		if !strings.Contains(cat, need) {
			t.Errorf("catalog lacks %s", need)
		}
	}
	if !strings.Contains(readFile(t, herdrRoot+"/mods/znd-settings/rules.json"), `"hub-pass", "plan"`) {
		t.Error("znd-settings version_mods must list plan")
	}
}

// Run B27: the compact panel reads only while the panel column holds Plan; the full view only while the centre
// stack holds it. A hidden view reads nothing (the on-demand rule).
func TestCompactPanelReadsOnlyWhilePanelShows(t *testing.T) {
	m := runJS(t, `
out.panelOn = viewOpened("terminals", false, "panel", "plan");
out.panelOff = viewOpened("plan", false, "panel", "git");
out.fullOn = viewOpened("plan", false, "plan", "git");
out.fullOff = viewOpened("terminals", false, "plan", "plan");
`)
	on, _ := m["panelOn"].(map[string]interface{})
	off, _ := m["panelOff"].(map[string]interface{})
	full, _ := m["fullOn"].(map[string]interface{})
	fullOff, _ := m["fullOff"].(map[string]interface{})
	if on["shown"] != true || on["open"] != true {
		t.Errorf("the compact panel shows and opens while znd.panel is plan: %v", on)
	}
	if off["shown"] != false {
		t.Errorf("the compact panel must not show while znd.panel is another panel: %v", off)
	}
	if full["shown"] != true || fullOff["shown"] != false {
		t.Errorf("the full view follows znd.view: on %v, off %v", full, fullOff)
	}
	src := readFile(t, "main.js")
	if !strings.Contains(src, "renderCompact(cx, chips, sh)") || !strings.Contains(src, "overflow_y_scrollbar") {
		t.Error("the compact panel is drawn by renderCompact and scrolls vertically inside itself")
	}
}

// Run B27, turn B27.4, blind check F4: the compact Plan card is whole grid rows and holds its rows (rule 21).
func TestCompactCardIsWholeGridRows(t *testing.T) {
	m := runJS(t, `out.h = gridH(rules, rules.compact.card_rows); out.card = rules.compact.card_rows; out.max = rules.compact.max_rows;
out.row = rules.grid.row; out.gap = rules.grid.gap;`)
	row, gap := int(m["row"].(float64)), int(m["gap"].(float64))
	if h := int(m["h"].(float64)); (h+gap)%(row+gap) != 0 {
		t.Errorf("the card height %d is not whole grid rows (rows of %d, gap %d)", h, row, gap)
	}
	// The card holds at most max_rows plan rows.
	if int(m["card"].(float64)) < int(m["max"].(float64)) {
		t.Errorf("card_rows %v cannot hold max_rows %v", m["card"], m["max"])
	}
	src := readFile(t, "main.js")
	body := src[strings.Index(src, "  renderCompact(cx, chips, sh) {"):]
	body = body[:strings.Index(body, "\n  }\n")]
	for _, need := range []string{"h(r.grid.row)", "gridH(r, cardRows)", "r.grid.gap"} {
		if !strings.Contains(body, need) {
			t.Errorf("renderCompact lacks %q", need)
		}
	}
}
