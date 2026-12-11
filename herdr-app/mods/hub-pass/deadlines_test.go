package hubpasspanel

// Run B33, turn B33.2: the tests of the Deadlines list of the Hub pass view (spec 2026-12-10-herdr-hub-pass-deadlines.md,
// scope step 4). The pure rules run in node against the real function sources of main.js, as the tests of hub_test.go
// do. The class that draws is checked by source. Every fixture holds made-up project names and items.

import (
	"encoding/json"
	"strings"
	"testing"
)

const dlScenarioHead = `
const dlDoc = (o) => Object.assign({ name: "kettle-hub", problem: "", total: 3, rows: [
  { date: "2026-12-09", state: "partial", project: "kettle", item: "Late one", line: 21 },
  { date: "2026-12-10", state: "open", project: "teapot", item: "Today one", line: 22 },
  { date: "2026-12-11", state: "open", project: "kettle", item: "Tomorrow", line: 23 }] }, o || {});
`

func TestDeadlineRowsMarkTodayAndEarlierAsNeedsYouWithASquare(t *testing.T) {
	m := runJS(t, dlScenarioHead+`
const doc = dlDoc({ rows: dlDoc().rows.concat([{ date: "", state: "open", project: "", item: "private row", line: 24 }]) });
out.rows = deadlineRows(rules, doc, "2026-12-10").map((r) => [r.date, r.word, r.mark, r.token, r.needs, r.project, r.item]);`)
	same(t, m, "rows", `[["2026-12-09","partial",9632,"state_needs_you",true,"kettle","Late one"],`+
		`["2026-12-10","open",9632,"state_needs_you",true,"teapot","Today one"],`+
		`["2026-12-11","open",9679,"text",false,"kettle","Tomorrow"],`+
		`["no date","open",9679,"text",false,"","private row"]]`)
}

func TestDeadlineRowsKeepTheOrderOfZndAndGiveEachRowItsLineAsKey(t *testing.T) {
	m := runJS(t, dlScenarioHead+`
const rows = deadlineRows(rules, dlDoc(), "2026-12-10");
out.keys = rows.map((r) => r.key); out.hover = rows[0].hover; out.none = deadlineRows(rules, null, "2026-12-10").length;`)
	same(t, m, "keys", `["dl|21","dl|22","dl|23"]`)
	same(t, m, "hover", `"Late one | DEADLINES.md line 21"`)
	same(t, m, "none", `0`)
}

func TestNearestDeadlineIsTheFirstDateWithItsProject(t *testing.T) {
	m := runJS(t, dlScenarioHead+`
const undated = { date: "", state: "open", project: "teapot", item: "No date", line: 5 };
const nd = (x) => [x.text, x.token];
out.plain = nd(nearestDeadline(rules, dlDoc({ rows: [undated, dlDoc().rows[2], dlDoc().rows[1]] }), "2026-12-01"));
out.today = nd(nearestDeadline(rules, dlDoc(), "2026-12-09"));
out.noDate = nd(nearestDeadline(rules, dlDoc({ rows: [undated] }), "2026-12-10"));
out.empty = nd(nearestDeadline(rules, dlDoc({ rows: [] }), "2026-12-10"));
out.nullDoc = nd(nearestDeadline(rules, null, "2026-12-10"));`)
	same(t, m, "plain", `["2026-12-10 teapot","text"]`)
	same(t, m, "today", `["2026-12-09 kettle","state_needs_you"]`)
	same(t, m, "noDate", `["no dated deadline","text_muted"]`)
	same(t, m, "empty", `["no dated deadline","text_muted"]`)
	same(t, m, "nullDoc", `["no dated deadline","text_muted"]`)
}

func TestDeadlineStateSaysWhatIsMissingInPlainWords(t *testing.T) {
	m := runJS(t, dlScenarioHead+`
const st = (dl, folder) => { const s = deadlineState(rules, dl, folder || "C:\\hub", "2026-12-10"); return [s.rows.length, s.note, s.footer]; };
out.none = st(null);
out.other = st({ folder: "C:\\other", doc: dlDoc(), err: "", atMs: 1 });
out.err = st({ folder: "C:\\hub", doc: null, err: "znd did not answer in 20 s", atMs: 0 });
out.problem = st({ folder: "C:\\hub", doc: dlDoc({ rows: [], total: 0, problem: "DEADLINES.md not found" }), err: "", atMs: 1 });
out.empty = st({ folder: "C:\\hub", doc: dlDoc({ rows: [], total: 0 }), err: "", atMs: 1 });
out.rows = st({ folder: "C:\\hub", doc: dlDoc(), err: "", atMs: 1 });
out.cut = st({ folder: "C:\\hub", doc: dlDoc({ total: 30 }), err: "", atMs: 1 });
out.stale = st({ folder: "C:\\hub", doc: dlDoc(), err: "znd did not answer in 20 s", atMs: 1 });`)
	same(t, m, "none", `[0,"reading",""]`)
	same(t, m, "other", `[0,"reading",""]`)
	same(t, m, "err", `[0,"znd did not answer in 20 s",""]`)
	same(t, m, "problem", `[0,"DEADLINES.md not found",""]`)
	same(t, m, "empty", `[0,"No open deadlines in DEADLINES.md",""]`)
	same(t, m, "rows", `[3,"",""]`)
	same(t, m, "cut", `[3,"","showing 3 of 30"]`)
	// A failed run keeps the last good list and says so, so old data never looks fresh.
	same(t, m, "stale", `[3,"znd did not answer in 20 s",""]`)
}

func TestNextDeadlinesKeepsTheListOnlyForTheSameFolder(t *testing.T) {
	m := runJS(t, dlScenarioHead+`
const good = (folder) => ({ code: 0, stdout: JSON.stringify(dlDoc()), stderr: "" });
const a = nextDeadlines(rules, null, "C:\\hub", good(), 1000);
const failed = nextDeadlines(rules, a, "C:\\hub", { code: 1, stdout: "", stderr: "boom" }, 2000);
const moved = nextDeadlines(rules, a, "C:\\other", { code: 1, stdout: "", stderr: "boom" }, 2000);
const junk = nextDeadlines(rules, a, "C:\\hub", { code: 0, stdout: "not json", stderr: "" }, 3000);
out.a = [a.folder, a.doc.rows.length, a.err, a.atMs, a.running];
out.failed = [failed.folder, failed.doc.rows.length, failed.err, failed.atMs];
out.moved = [moved.folder, moved.doc, moved.atMs];
out.junk = [junk.doc.rows.length, junk.err, junk.atMs];`)
	same(t, m, "a", `["C:\\hub",3,"",1000,false]`)
	same(t, m, "failed", `["C:\\hub",3,"znd hub deadlines could not read: boom",1000]`)
	same(t, m, "moved", `["C:\\other",null,0]`)
	same(t, m, "junk", `[3,"znd printed a document this panel cannot read",1000]`)
}

// Finding F3: a run for hub A ends after Wilco picked the chip of hub B. The slot then holds A, so the list of B
// must run once more; a slot that already holds the shown folder, or no shown hub, needs no run.
func TestDeadlinesStaleWhenTheSlotHoldsAnotherFolderThanTheShownOne(t *testing.T) {
	m := runJS(t, `
out.other = deadlinesStale({ folder: "C:\\a", doc: null, err: "", running: false }, "C:\\b");
out.same = deadlinesStale({ folder: "C:\\b", doc: null, err: "", running: false }, "C:\\b");
out.noSlot = deadlinesStale(null, "C:\\b");
out.noShown = deadlinesStale({ folder: "C:\\a" }, "");`)
	same(t, m, "other", `true`)
	same(t, m, "same", `false`)
	same(t, m, "noSlot", `false`)
	same(t, m, "noShown", `false`)
	src := readFile(t, "main.js")
	body := src[strings.Index(src, "  async runDeadlines()"):]
	body = body[:strings.Index(body, "\n  }\n")]
	if !strings.Contains(body, "deadlinesStale(") {
		t.Error("runDeadlines must run again when deadlinesStale says the slot holds another folder")
	}
}

func TestDeadlineRulesAreTheSecondReadCommandOfTheMod(t *testing.T) {
	var r struct {
		Argv  []string       `json:"deadlines_argv"`
		Marks map[string]int `json:"deadline_marks"`
		Words map[string]string
		Px    int `json:"deadlines_px"`
		Comp  struct {
			Card int `json:"card_rows"`
			Max  int `json:"max_rows"`
		} `json:"compact"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatal(err)
	}
	if strings.Join(r.Argv, " ") != "hub deadlines --json" {
		t.Errorf("deadlines_argv %v", r.Argv)
	}
	if r.Marks["round"] != 0x25cf || r.Marks["square"] != 0x25a0 {
		t.Errorf("deadline_marks %v, want the round and the square mark (rule A6)", r.Marks)
	}
	if r.Comp.Card != 7 {
		t.Errorf("card_rows %d, want 7 (one more than before, for the deadline line)", r.Comp.Card)
	}
	var w struct {
		Words map[string]string `json:"words"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &w); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"deadlines_label", "col_due", "col_item", "private_row", "no_deadlines", "no_date", "next_deadline", "compact_none", "line_hover", "deadlines_err"} {
		if w.Words[k] == "" {
			t.Errorf("rules.json words lacks %q", k)
		}
	}
}

// The mod starts znd for the list through the one helper, once per folder, never a second program, and the list
// is its own section that scrolls under the briefs (spec scope step 4).
func TestDeadlinesSectionIsDrawnUnderTheBriefsAndScrollsByItself(t *testing.T) {
	src := readFile(t, "main.js")
	for _, need := range []string{"this.rules.deadlines_argv", `"--root"`, "async runDeadlines()", "nextDeadlines(", "renderDeadlines(", `id("hub-deadlines")`, "deadlineState(", "nearestDeadline("} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	body := src[strings.Index(src, "  renderDeadlines("):]
	body = body[:strings.Index(body, "\n  }\n")]
	for _, need := range []string{"overflow_y_scrollbar", "r.deadlines_px", "w.deadlines_label"} {
		if !strings.Contains(body, need) {
			t.Errorf("renderDeadlines lacks %q", need)
		}
	}
	full := src[strings.Index(src, "  renderFull("):]
	full = full[:strings.Index(full, "\n  }\n")]
	if strings.Index(full, "this.renderBriefs(") > strings.Index(full, "this.renderDeadlines(") || !strings.Contains(full, "this.renderDeadlines(") {
		t.Error("renderFull draws the Deadlines section under the briefs list")
	}
	compact := src[strings.Index(src, "  renderCompact("):]
	compact = compact[:strings.Index(compact, "\n  }\n")]
	if !strings.Contains(compact, "nearestDeadline(") && !strings.Contains(compact, "deadlineState(") {
		t.Error("the compact card shows the nearest open deadline")
	}
	// A chip pick reads the list of the picked hub.
	chip := src[strings.Index(src, "  chipButton("):]
	chip = chip[:strings.Index(chip, "\n  }\n")]
	if !strings.Contains(chip, "runDeadlines()") {
		t.Error("a chip pick must read the deadlines of the picked hub")
	}
}

func TestRecipeNamesTheDeadlinesCommandAsAReadCommand(t *testing.T) {
	r := readFile(t, "RECIPE.md")
	for _, need := range []string{"\nruns: znd hub show --json, znd hub deadlines --json\n", "\nacts: no\n", "DEADLINES.md"} {
		if !strings.Contains(r, need) {
			t.Errorf("RECIPE.md lacks %q", strings.TrimSpace(need))
		}
	}
	if strings.Count(r, "\nruns:") != 1 {
		t.Error("the recipe check needs exactly one runs: line")
	}
}
