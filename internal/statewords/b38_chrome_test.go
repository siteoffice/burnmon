package statewords

// Run B38, design chrome: the sentences of the banner, units, agents and burn line in five states each,
// word for word, the units order, and the burn line slots. The mods run their pure functions in node.

import (
	"encoding/json"
	"strings"
	"testing"
)

func modFunc(t *testing.T, mod, name string) string {
	t.Helper()
	src := modSource(t, mod)
	i := strings.Index(src, "\nfunction "+name+"(")
	if i < 0 {
		t.Fatalf("%s has no function %s", mod, name)
	}
	j := strings.Index(src[i+1:], "\n}\n")
	if j < 0 {
		t.Fatalf("function %s does not end", name)
	}
	return src[i : i+1+j+3]
}

func modRules(t *testing.T, mod string) string {
	t.Helper()
	b := appFile(t, "mods/"+mod+"/rules.json")
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	return "const rules = " + string(b) + ";\n"
}

func nextMoveJS(t *testing.T, names ...string) []string {
	out := []string{modRules(t, "next-move"), modFunc(t, "next-move", "fill"), modFunc(t, "next-move", "fmtAge"), modFunc(t, "next-move", "unitLine")}
	for _, n := range names {
		out = append(out, modFunc(t, "next-move", n))
	}
	return out
}

func burnJS(t *testing.T, names ...string) []string {
	out := []string{modRules(t, "burn"), modFunc(t, "burn", "fill"), modFunc(t, "burn", "fmtAge")}
	for _, n := range names {
		out = append(out, modFunc(t, "burn", n))
	}
	return out
}

// The sentences of the spec, word for word (rule 15: one word file; the mods' rules.json hold the same lines).
func TestChromeWordsAreTheSentencesOfTheSpec(t *testing.T) {
	want := map[string]string{
		"banner_empty": "Nothing waits on you", "banner_loading": "reading Foreman", "banner_error": "Foreman not reached",
		"units_empty": "No units yet. Add one with +", "units_loading": "reading", "units_partial": "not measured",
		"units_error": "Herdr snapshot not read", "agents_empty": "No agents in this unit", "agents_unknown": "unknown",
		"agents_loading": "reading", "burn_empty": "No sessions", "burn_loading": "reading BurnMon",
		"burn_partial": "5 h and week: not measured", "burn_error": "BurnMon Dev closed",
	}
	for k, v := range want {
		if ChromeWords[k] != v {
			t.Errorf("ChromeWords[%s] = %q, want %q", k, ChromeWords[k], v)
		}
	}
	// Every error sentence carries a what-to-do part (rule 20).
	for _, k := range []string{"banner_error", "units_error", "burn_error"} {
		if strings.TrimSpace(ChromeWords[k+"_todo"]) == "" {
			t.Errorf("ChromeWords[%s_todo] is empty", k)
		}
	}
}

func TestChromeWordsEqualInTheMods(t *testing.T) {
	seen := map[string]bool{}
	for _, mod := range []string{"next-move", "burn"} {
		var r struct {
			ChromeWords map[string]string `json:"chrome_words"`
		}
		if err := json.Unmarshal(appFile(t, "mods/"+mod+"/rules.json"), &r); err != nil {
			t.Fatal(err)
		}
		if len(r.ChromeWords) == 0 {
			t.Errorf("%s rules.json has no chrome_words block", mod)
		}
		for k, v := range r.ChromeWords {
			seen[k] = true
			if ChromeWords[k] != v {
				t.Errorf("%s chrome_words[%s] = %q, the word file says %q", mod, k, v, ChromeWords[k])
			}
		}
	}
	for k := range ChromeWords {
		if !seen[k] {
			t.Errorf("ChromeWords[%s] is in no mod", k)
		}
	}
}

type bannerOut struct {
	State     string `json:"state"`
	Text      string `json:"text"`
	Secondary string `json:"secondary"`
	Todo      string `json:"todo"`
	Off       bool   `json:"off"`
	Tip       string `json:"tip"`
	Buttons   []struct {
		ID    string `json:"id"`
		Label string `json:"label"`
		Main  bool   `json:"main"`
	} `json:"buttons"`
}

func banner(t *testing.T, expr string) bannerOut {
	t.Helper()
	var o bannerOut
	nodeJSON(t, nextMoveJS(t, "bannerState"), expr, &o)
	return o
}

const specItem = `{ id: "gate:burnmon:spec", project: "burnmon", title: "approve the spec", kind_word: "Gate", age_seconds: 960 }`

func TestBannerEmpty(t *testing.T) {
	o := banner(t, `bannerState(rules, { loaded: true, err: null, items: [] }, null, null)`)
	if o.State != "empty" || o.Text != "Nothing waits on you" || o.Secondary != "" {
		t.Errorf("%+v", o)
	}
	o = banner(t, `bannerState(rules, { loaded: true, err: null, items: [], nextLine: "next gate: spec B39, 2026-12-14" }, null, null)`)
	if o.Secondary != "next gate: spec B39, 2026-12-14" {
		t.Errorf("secondary = %q", o.Secondary)
	}
}

func TestBannerLoadingKeepsTheLastMove(t *testing.T) {
	o := banner(t, `bannerState(rules, { loaded: false, err: null, items: [] }, null, `+specItem+`)`)
	if o.State != "loading" || o.Text != "burnmon asks: approve the spec" || o.Secondary != "reading Foreman" {
		t.Errorf("%+v", o)
	}
	o = banner(t, `bannerState(rules, { loaded: false, err: null, items: [] }, null, null)`)
	if o.State != "loading" || o.Secondary != "reading Foreman" {
		t.Errorf("no last move: %+v", o)
	}
}

func TestBannerPartialHasButtonsOffAndTheReasonOnHover(t *testing.T) {
	o := banner(t, `bannerState(rules, { loaded: true, err: null, items: [1], slowNote: "znd is slow, 2 min" }, `+specItem+`, null)`)
	if o.State != "partial" || !o.Off || o.Tip != "znd is slow, 2 min" || o.Text != "burnmon asks: approve the spec" {
		t.Errorf("%+v", o)
	}
	o = banner(t, `bannerState(rules, { loaded: true, err: null, items: [1], staleNote: "stale, 4 min" }, `+specItem+`, null)`)
	if o.State != "partial" || o.Tip != "stale, 4 min" {
		t.Errorf("stale: %+v", o)
	}
}

func TestBannerError(t *testing.T) {
	o := banner(t, `bannerState(rules, { loaded: true, err: { text: "znd failed" }, items: [] }, null, null)`)
	if o.State != "error" || o.Text != "Foreman not reached" || o.Todo == "" {
		t.Errorf("%+v", o)
	}
}

func TestBannerFullNamesMoveUnitAgeAndButtons(t *testing.T) {
	o := banner(t, `bannerState(rules, { loaded: true, err: null, items: [1] }, `+specItem+`, null)`)
	if o.State != "full" || o.Off || o.Text != "burnmon asks: approve the spec" || !strings.Contains(o.Secondary, "Gate") || !strings.Contains(o.Secondary, "16 min") {
		t.Errorf("%+v", o)
	}
	// A spec gate: Approve (the one main action) and Send back; any other item: Open.
	if len(o.Buttons) != 2 || o.Buttons[0].Label != "Approve" || !o.Buttons[0].Main || o.Buttons[1].Label != "Send back" || o.Buttons[1].Main {
		t.Errorf("spec gate buttons %+v", o.Buttons)
	}
	o = banner(t, `bannerState(rules, { loaded: true, err: null, items: [1] }, { id: "sprint:x", project: "p", title: "land", age_seconds: 5 }, null)`)
	if len(o.Buttons) != 1 || o.Buttons[0].Label != "Open" || !o.Buttons[0].Main {
		t.Errorf("other item buttons %+v", o.Buttons)
	}
}

func TestBannerAnswersGoThroughTheDryRunPath(t *testing.T) {
	src := modSource(t, "next-move")
	i := strings.Index(src, "renderBanner(cx) {")
	j := strings.Index(src, "demoTag() {")
	if i < 0 || j < i {
		t.Fatal("renderBanner not found")
	}
	body := src[i:j]
	for _, need := range []string{"bannerState(", "CMD_SLOT", "verdict: b.id", "this.showPanel(\"waits\""} {
		if !strings.Contains(body, need) {
			t.Errorf("renderBanner lacks %s", need)
		}
	}
	if strings.Contains(body, "confirm_argv") || strings.Contains(body, "--yes") {
		t.Error("the banner must never record a verdict itself")
	}
}

type unitRow struct {
	ID    string `json:"id"`
	State string `json:"state"`
	Text  string `json:"text"`
	Token string `json:"token"`
}

type unitsOut struct {
	State string    `json:"state"`
	Text  string    `json:"text"`
	Todo  string    `json:"todo"`
	Rows  []unitRow `json:"rows"`
}

// Two units in each state; ages differ so the oldest comes first.
const twoOfEach = `[
 { id: "i2", name: "I2" }, { id: "d2", name: "D2" }, { id: "w2", name: "W2" }, { id: "n2", name: "N2" },
 { id: "i1", name: "I1" }, { id: "d1", name: "D1" }, { id: "w1", name: "W1" }, { id: "n1", name: "N1" }]`
const twoOfEachAgents = `[
 { id: "a1", space: "n1", status: "blocked", since: 1000 }, { id: "a2", space: "n2", status: "blocked", since: 2000 },
 { id: "a3", space: "w1", status: "working", since: 1000 }, { id: "a4", space: "w2", status: "working", since: 2000 },
 { id: "a5", space: "d1", status: "done", since: 1000 }, { id: "a6", space: "d2", status: "done", since: 2000 },
 { id: "a7", space: "i1", status: "idle", since: 1000 }, { id: "a8", space: "i2", status: "idle", since: 2000 }]`

func TestOrderUnitsNeedsYouWorkingDoneIdleOldestFirst(t *testing.T) {
	var ids []string
	nodeJSON(t, nextMoveJS(t, "orderUnits"), `orderUnits(`+twoOfEach+`, `+twoOfEachAgents+`).map((u) => u.id)`, &ids)
	want := "n1 n2 w1 w2 d1 d2 i1 i2"
	if strings.Join(ids, " ") != want {
		t.Errorf("order %v, want %s", ids, want)
	}
}

func TestFoldedStripUsesTheSameOrder(t *testing.T) {
	src := modSource(t, "next-move")
	i := strings.Index(src, "renderUnits(cx) {")
	j := strings.Index(src, "renderUnitsFolded(shown, demo, rowOf, view) {")
	if i < 0 || j < i {
		t.Fatal("renderUnits not found")
	}
	body := src[i:j]
	o := strings.Index(body, "unitsView(")
	f := strings.Index(body, "this.renderUnitsFolded(")
	if o < 0 || f < 0 || o > f {
		t.Errorf("unitsView (which orders) at %d must come before the folded strip at %d", o, f)
	}
}

func units(t *testing.T, expr string) unitsOut {
	t.Helper()
	var o unitsOut
	nodeJSON(t, nextMoveJS(t, "orderUnits", "unitsView"), expr, &o)
	return o
}

func TestUnitsEmpty(t *testing.T) {
	o := units(t, `unitsView(rules, [], [])`)
	if o.State != "empty" || o.Text != "No units yet. Add one with +" {
		t.Errorf("%+v", o)
	}
}

func TestUnitsLoadingShowsNamesWithReading(t *testing.T) {
	o := units(t, `unitsView(rules, [{ id: "s1", name: "BurnMon" }, { id: "s2", name: "Holding" }], null)`)
	if o.State != "loading" || len(o.Rows) != 2 || o.Rows[0].Text != "reading" || o.Rows[1].Text != "reading" || o.Rows[0].Token == "" {
		t.Errorf("%+v", o)
	}
}

func TestUnitsPartialSaysNotMeasured(t *testing.T) {
	o := units(t, `unitsView(rules, [{ id: "s1", name: "A" }, { id: "s2", name: "B" }], [{ id: "x", space: "s1", status: "weird", since: 1 }, { id: "y", space: "s2", status: "idle", since: 1 }])`)
	if o.State != "partial" {
		t.Errorf("state %q", o.State)
	}
	got := map[string]string{}
	for _, r := range o.Rows {
		got[r.ID] = r.Text
	}
	if got["s1"] != "not measured" || got["s2"] != "idle" {
		t.Errorf("rows %v", got)
	}
}

func TestUnitsErrorNamesTheSnapshotAndWhatToDo(t *testing.T) {
	o := units(t, `unitsView(rules, null, null)`)
	if o.State != "error" || o.Text != "Herdr snapshot not read" || o.Todo == "" {
		t.Errorf("%+v", o)
	}
}

func TestUnitsFullEveryRowHasItsWordAndMark(t *testing.T) {
	o := units(t, `unitsView(rules, `+twoOfEach+`, `+twoOfEachAgents+`)`)
	if o.State != "full" || len(o.Rows) != 8 {
		t.Fatalf("%+v", o)
	}
	for _, r := range o.Rows {
		if r.Text == "" || r.Token == "" {
			t.Errorf("row %+v has no word or no mark colour", r)
		}
	}
	if o.Rows[0].ID != "n1" || o.Rows[0].Text != "1 needs you" || o.Rows[0].Token != "state_needs_you" {
		t.Errorf("the unit that needs you leads: %+v", o.Rows[0])
	}
}

type agentRow struct {
	ID      string `json:"id"`
	Word    string `json:"word"`
	Token   string `json:"token"`
	NoAgent bool   `json:"noAgent"`
}

type agentsOut struct {
	State string     `json:"state"`
	Text  string     `json:"text"`
	Todo  string     `json:"todo"`
	Rows  []agentRow `json:"rows"`
}

func agentsView(t *testing.T, expr string) agentsOut {
	t.Helper()
	var o agentsOut
	nodeJSON(t, nextMoveJS(t, "agentsView"), expr, &o)
	return o
}

func TestAgentsEmpty(t *testing.T) {
	o := agentsView(t, `agentsView(rules, [], { panes: true, agents: true })`)
	if o.State != "empty" || o.Text != "No agents in this unit" {
		t.Errorf("%+v", o)
	}
}

func TestAgentsLoadingRowsRead(t *testing.T) {
	o := agentsView(t, `agentsView(rules, [{ id: "p1", name: "claude", status: "", age: null, noAgent: true }], { panes: true, agents: false })`)
	if o.State != "loading" || len(o.Rows) != 1 || o.Rows[0].Word != "reading" {
		t.Errorf("%+v", o)
	}
}

func TestAgentsMissingSourceIsSaidInWords(t *testing.T) {
	o := agentsView(t, `agentsView(rules, [], { panes: false, agents: false })`)
	if o.State != "error" || o.Text != "Herdr snapshot not read" || o.Todo == "" {
		t.Errorf("%+v", o)
	}
}

func TestAgentsUnknownStatusAndTheLongestNeedFirst(t *testing.T) {
	rows := `[
 { id: "idle", name: "a", status: "idle", age: 50 },
 { id: "work", name: "b", status: "working", age: 10 },
 { id: "weird", name: "c", status: "sleeping", age: 5 },
 { id: "need-new", name: "d", status: "blocked", age: 30 },
 { id: "need-old", name: "e", status: "blocked", age: 900 },
 { id: "done", name: "f", status: "done", age: 20 },
 { id: "bare", name: "g", status: "", age: null, noAgent: true }]`
	o := agentsView(t, `agentsView(rules, `+rows+`, { panes: true, agents: true })`)
	var ids []string
	for _, r := range o.Rows {
		ids = append(ids, r.ID)
	}
	if want := "need-old need-new work done idle weird bare"; strings.Join(ids, " ") != want {
		t.Errorf("order %v, want %s", ids, want)
	}
	for _, r := range o.Rows {
		if r.ID == "weird" && r.Word != "unknown" {
			t.Errorf("unknown status word %q", r.Word)
		}
		if !r.NoAgent && (r.Word == "" || r.Token == "") {
			t.Errorf("row %+v has no word or no mark colour", r)
		}
	}
	if o.State != "full" {
		t.Errorf("state %q", o.State)
	}
}

type slotsOut struct {
	Shown  []string `json:"shown"`
	Hidden []string `json:"hidden"`
}

const slotWidths = `{ bar5: 100, barWeek: 100, eur: 80, sessions: 160, source: 200, fixed: 140 }`

func slots(t *testing.T, pct string) slotsOut {
	t.Helper()
	var o slotsOut
	nodeJSON(t, burnJS(t, "lineSlots"), `lineSlots(rules, 780 * `+pct+`, `+slotWidths+`)`, &o)
	return o
}

func TestBurnLineSlotsKeepTheOrderAtFullRoom(t *testing.T) {
	o := slots(t, "1")
	if got := strings.Join(o.Shown, " "); got != "bar5 barWeek eur sessions source fixed" || len(o.Hidden) != 0 {
		t.Errorf("%+v", o)
	}
}

func TestBurnLineCutsTheSourceFirst(t *testing.T) {
	o := slots(t, "0.8")
	if got := strings.Join(o.Shown, " "); got != "bar5 barWeek eur sessions fixed" || strings.Join(o.Hidden, " ") != "source" {
		t.Errorf("%+v", o)
	}
}

func TestBurnLineCutsEURNextAndNeverTheNeedsYouCount(t *testing.T) {
	o := slots(t, "0.5")
	if got := strings.Join(o.Shown, " "); got != "bar5 barWeek sessions fixed" || strings.Join(o.Hidden, " ") != "source eur" {
		t.Errorf("%+v", o)
	}
	o = slots(t, "0.05")
	found := false
	for _, s := range o.Shown {
		if s == "sessions" {
			found = true
		}
	}
	if !found {
		t.Errorf("the sessions and needs-you slot was cut: %+v", o)
	}
}

type lineOut struct {
	State string `json:"state"`
	Text  string `json:"text"`
	Todo  string `json:"todo"`
	Parts string `json:"parts"`
}

func line(t *testing.T, expr string) lineOut {
	t.Helper()
	var o lineOut
	nodeJSON(t, burnJS(t, "lineState", "isCollecting"), expr, &o)
	return o
}

const bothBars = `{ five_hour: { pct: 49, written_at: "2026-12-11T10:00:00Z", resets_at: 0 }, seven_day: { pct: 24, written_at: "2026-12-11T10:00:00Z", resets_at: 0 } }`

func TestBurnLineEmpty(t *testing.T) {
	o := line(t, `lineState(rules, { data: { meter: `+bothBars+` }, err: "" }, 0, Date.parse("2026-12-11T10:01:00Z"))`)
	if o.State != "empty" || o.Text != "No sessions" {
		t.Errorf("%+v", o)
	}
}

func TestBurnLineLoading(t *testing.T) {
	o := line(t, `lineState(rules, { data: null, err: "", collecting: true, lastStartMs: Date.now() }, 0, Date.now())`)
	if o.State != "loading" || o.Text != "reading BurnMon" {
		t.Errorf("%+v", o)
	}
}

func TestBurnLinePartialNamesTheMissingParts(t *testing.T) {
	o := line(t, `lineState(rules, { data: { meter: null }, err: "" }, 2, Date.now())`)
	if o.State != "partial" || o.Text != "5 h and week: not measured" {
		t.Errorf("both missing: %+v", o)
	}
	o = line(t, `lineState(rules, { data: { meter: { five_hour: { pct: 49, written_at: new Date().toISOString(), resets_at: 0 } } }, err: "" }, 2, Date.now())`)
	if o.State != "partial" || o.Text != "week: not measured" {
		t.Errorf("one missing: %+v", o)
	}
}

func TestBurnLineError(t *testing.T) {
	o := line(t, `lineState(rules, { data: null, err: "znd could not give data" }, 0, Date.now())`)
	if o.State != "error" || o.Text != "BurnMon Dev closed" || o.Todo == "" {
		t.Errorf("%+v", o)
	}
}

func TestBurnLineFullAndNoZoomButtons(t *testing.T) {
	o := line(t, `lineState(rules, { data: { meter: `+bothBars+` }, err: "" }, 3, Date.parse("2026-12-11T10:01:00Z"))`)
	if o.State != "full" {
		t.Errorf("%+v", o)
	}
	src := modSource(t, "burn")
	i := strings.Index(src, "renderLine(cx) {")
	if i < 0 {
		t.Fatal("renderLine not found")
	}
	j := strings.Index(src, "// renderStrip is the 30 minute strip")
	if j < i {
		t.Fatal("end of renderLine not found")
	}
	body := src[i:j]
	if strings.Contains(strings.ToLower(body), "zoom") {
		t.Error("the burn line has zoom buttons: the canvas zoom buttons are a demo device")
	}
	for _, need := range []string{"lineSlots(", "lineState("} {
		if !strings.Contains(body, need) {
			t.Errorf("renderLine lacks %s", need)
		}
	}
}

// Every state word the four regions draw comes with a mark: no colour token without a word.
func TestChromeStateWordsDrawWithTheirMark(t *testing.T) {
	src := modSource(t, "next-move")
	rules := string(appFile(t, "mods/next-move/rules.json"))
	for _, need := range []string{"state_needs_you", "state_working", "state_done", "state_idle"} {
		if strings.Count(rules, need) < 2 {
			t.Errorf("next-move rules.json names %s fewer than twice (unit_tokens and head_words)", need)
		}
	}
	// The unit and agent rows draw a mark div next to the word.
	for _, fn := range []string{"renderUnits(cx) {", "renderAgents(cx) {"} {
		i := strings.Index(src, fn)
		if i < 0 {
			t.Fatalf("%s missing", fn)
		}
		if !strings.Contains(src[i:i+6000], "this.mark(") {
			t.Errorf("%s draws no state mark", fn)
		}
	}
}
