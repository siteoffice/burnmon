package burn

// Run B41 (spec 2026-12-11-herdr-design-burn.md): the Burn full view fills its space. The list is ordered by cost,
// the detail holds the 5 h and week bars over its full width and one row per session with a sparkline, and the
// empty sentence is true. node runs the real pure functions of main.js; the tests skip when node is missing.

import (
	"burnmon/internal/testexec"
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
)

// runB41 runs a snippet in node with the named top-level functions of main.js and rules.json in scope. The last
// line of the output is returned.
func runB41(t *testing.T, sigs []string, body string) string {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	src := readFile(t, "main.js")
	var fns strings.Builder
	for _, sig := range sigs {
		fns.WriteString(topFunc(t, src, sig))
	}
	js := `const rules = JSON.parse(require("fs").readFileSync("rules.json", "utf8"));
` + fns.String() + "\n" + body
	out, err := testexec.Command(node, "-e", js).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, out)
	}
	line := strings.TrimSpace(string(out))
	if i := strings.LastIndex(line, "\n"); i >= 0 {
		line = line[i+1:]
	}
	return line
}

// List order: cost high first, a tie by tokens, then the input order. A unit with no cost field sorts last.
func TestB41ListOrderByCost(t *testing.T) {
	got := runB41(t, []string{"function orderUnits("}, `
const units = [
  {project: "a", cost: {eur: 1.5}, tokens: 10},
  {project: "b", cost: {eur: 9.0}, tokens: 5},
  {project: "c", cost: {eur: 1.5}, tokens: 99},
  {project: "d", cost: {eur: 1.5}, tokens: 10},
  {project: "e"},
];
console.log(orderUnits(units).map((u) => u.project).join(","));`)
	if got != "b,c,a,d,e" {
		t.Errorf("order %q, want b,c,a,d,e", got)
	}
}

// The selected unit: the one that was picked while it is still in the list, else the top unit, else none.
func TestB41PickUnit(t *testing.T) {
	got := runB41(t, []string{"function pickUnit("}, `
const ordered = [{project: "top"}, {project: "next"}];
console.log([pickUnit(ordered, ""), pickUnit(ordered, "next"), pickUnit(ordered, "gone"), JSON.stringify(pickUnit([], "x"))].join(","));`)
	if got != `top,next,top,""` {
		t.Errorf("pickUnit %q", got)
	}
}

// The list row fits 232 px at 1152 px: state word, name and cost always; sessions from 300 px; tokens per minute
// from 360 px. The widths are the ones of listColumnPx at the three window widths.
func TestB41ListCellsAtTheThreeWidths(t *testing.T) {
	var tf struct {
		Layout map[string]any `json:"layout"`
	}
	if err := json.Unmarshal([]byte(readFile(t, root+"/herdr-app/tokens/znd.json")), &tf); err != nil {
		t.Fatal(err)
	}
	layout, _ := json.Marshal(tf.Layout)
	got := runB41(t, []string{"function listColumnPx(", "function unitCells("}, `
const layout = `+string(layout)+`;
const out = [1152, 1536, 1920].map((w) => { const px = listColumnPx(layout, w); const c = unitCells(px); return px + ":" + (c.sessions ? "s" : "-") + (c.tpm ? "t" : "-"); });
console.log(out.join(" "));`)
	if got != "232:-- 300:s- 360:st" {
		t.Errorf("cells %q, want 232:-- 300:s- 360:st", got)
	}
}

// Sparkline: the bars scale to the busiest bucket; a bucket with tokens is at least 1 px; no series or no entry
// for the session is null, which the row draws as the word "not measured".
func TestB41SparkBars(t *testing.T) {
	got := runB41(t, []string{"function sparkFor(", "function sparkBars("}, `
const spark = {bucket_seconds: 600, sessions: {s1: [0, 5, 10, 0, 1]}};
const a = sparkBars(sparkFor(spark, "s1"), 20);
const none1 = sparkFor(null, "s1");
const none2 = sparkFor(spark, "other");
console.log(JSON.stringify({a: a, n1: none1, n2: none2, b: sparkBars(null, 20)}));`)
	var res struct {
		A  []int `json:"a"`
		N1 any   `json:"n1"`
		N2 any   `json:"n2"`
		B  any   `json:"b"`
	}
	if err := json.Unmarshal([]byte(got), &res); err != nil {
		t.Fatalf("%q: %v", got, err)
	}
	want := []int{0, 10, 20, 0, 2}
	if len(res.A) != len(want) {
		t.Fatalf("bars %v, want %v", res.A, want)
	}
	for i := range want {
		if res.A[i] != want[i] {
			t.Errorf("bars %v, want %v", res.A, want)
			break
		}
	}
	if res.N1 != nil || res.N2 != nil || res.B != nil {
		t.Errorf("no series must be null: %v %v %v", res.N1, res.N2, res.B)
	}
}

// The empty sentence is never false: "No sessions in the last 5 h" only when the 5 h series holds no session either.
func TestB41EmptySentence(t *testing.T) {
	got := runB41(t, []string{"function emptyWord("}, `
const none = {bucket_seconds: 600, sessions: {}};
const some = {bucket_seconds: 600, sessions: {s1: [1]}};
console.log([emptyWord(rules, none), emptyWord(rules, null), emptyWord(rules, some)].join("|"));`)
	want := "No sessions in the last 5 h|No sessions in the last 30 minutes|No sessions in the last 30 minutes"
	if got != want {
		t.Errorf("empty words %q, want %q", got, want)
	}
}

// The bar text carries the value and the limit, the reset time and the age of an old figure.
func TestB41BarText(t *testing.T) {
	got := runB41(t, []string{"function fill(", "function barText("}, `
console.log([
  barText(rules, {name: "5h", pct: 49, resets: "resets 14:00", as_of: ""}),
  barText(rules, {name: "week", pct: 24, resets: "", as_of: "as of 09:10"}),
].join("|"));`)
	if got != "5h 49% of limit, resets 14:00|week 24% of limit, as of 09:10" {
		t.Errorf("bar text %q", got)
	}
}

// The B32 order and the count row hold in the detail: the more line reads "{n} more below" with the live count.
func TestB41SessionRowsKeepB32OrderAndCountRow(t *testing.T) {
	got := runB41(t, []string{"function fill(", "function stripRows("}, `
const rows = [];
for (let i = 0; i < 10; i++) rows.push({id: "r" + i, state: "coding", tokens: i, live: i >= 8});
const out = stripRows(Object.assign({}, rules, {detail_rows: 8}), rows);
console.log(JSON.stringify({ids: out.shown.map((s) => s.id).join(","), more: out.more}));`)
	var res struct {
		IDs  string `json:"ids"`
		More string `json:"more"`
	}
	if err := json.Unmarshal([]byte(got), &res); err != nil {
		t.Fatal(err)
	}
	if res.IDs != "r9,r8,r7,r6,r5,r4,r3" {
		t.Errorf("ids %s", res.IDs)
	}
	if res.More != "3 more below" {
		t.Errorf("more %q, want %q (the hidden rows are not live)", res.More, "3 more below")
	}
}

// Source checks of the draw code: the bars span the detail width, a session row starts with its state word, the
// detail never starts empty, the compact panel carries its hint and the foot button is off with a hover.
func TestB41DrawCode(t *testing.T) {
	src := readFile(t, "main.js")
	win := src[strings.Index(src, "  renderWindow(st, now) {"):]
	if j := strings.Index(win, "\n  }\n"); j > 0 {
		win = win[:j]
	}
	for _, want := range []string{"meterView(", ".w_full()", "barText(", "this.renderDetail("} {
		if !strings.Contains(win, want) {
			t.Errorf("renderWindow does not use %s", want)
		}
	}
	sess := src[strings.Index(src, "  renderDetail(st) {"):]
	for _, want := range []string{"sparkBars(", "stripRows(", "emptyWord(", "w.spark_none"} {
		if !strings.Contains(sess, want) {
			t.Errorf("renderDetail does not use %s", want)
		}
	}
	if !strings.Contains(src, "orderUnits(") || !strings.Contains(src, "pickUnit(") {
		t.Error("renderBurn does not order the units and pick the top one")
	}
	r := loadRules(t)
	for _, k := range []string{"press_again", "spark_none", "no_sessions_5h", "bar_text"} {
		if r.Words[k] == "" {
			t.Errorf("words.%s is missing in rules.json", k)
		}
	}
	if r.Words["press_again"] != "Press again: full view" {
		t.Errorf("press_again = %q", r.Words["press_again"])
	}
	panel := src[strings.Index(src, "  renderPanel(cx) {"):]
	panel = panel[:strings.Index(panel, "  renderNoTokens() {")]
	if !strings.Contains(panel, "w.press_again") {
		t.Error("the compact panel has no hint line")
	}
	foot := src[strings.Index(src, "  renderFoot() {"):]
	foot = foot[:strings.Index(foot, "\n  }\n")]
	// Run B43, item (g): the dead "Open BurnMon Dev" button left the foot; a closed BurnMon Dev is said by the burn
	// line and the Burn empty sentence. The foot holds no button with an empty handler.
	if strings.Contains(foot, "this.button(") || strings.Contains(foot, "() => {}") || strings.Contains(src, "open_dev") {
		t.Error("the foot strip still has a dead button or the Open BurnMon Dev words")
	}
	if _, ok := r.Words["open_dev"]; ok {
		t.Error("rules.json still holds words.open_dev")
	}
}

// The mod reads burn_spark and the recipe names the field of znd live --json.
func TestB41SparkSourceAndRecipe(t *testing.T) {
	src := readFile(t, "main.js")
	if !strings.Contains(src, "doc.burn_spark") {
		t.Error("normDoc does not read burn_spark")
	}
	if !strings.Contains(readFile(t, "RECIPE.md"), "burn_spark") {
		t.Error("RECIPE.md does not name the field burn_spark of znd live --json")
	}
}
