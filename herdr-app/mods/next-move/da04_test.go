package nextmove

// Run DA, turn DA.04 (parts L3 and L5 of the cockpit plan
// C:\ZND\10_holding\04_assets\2026-12-07_da_cockpit_plan.md): the units rail (T7), the panel rail (T5),
// the panels in the right column (T8), the Burn panel, the Soon panel and the entries World, Theme and
// Settings. Data and source checks only: no JavaScript is run (rule A-L6). The unit state line is
// mirrored in Go on fixed cases, as the place tests of run NR mirror the clock keys.

import (
	"encoding/json"
	"strings"
	"testing"
)

type daRules struct {
	Rail []struct {
		ID    string `json:"id"`
		Label string `json:"label"`
		Child string `json:"child"`
		Act   string `json:"act"`
		Mod   string `json:"mod"`
	} `json:"rail"`
	Soon           map[string]string `json:"soon"`
	SoonText       string            `json:"soon_text"`
	UnitWords      map[string]string `json:"unit_words"`
	UnitTokens     map[string]string `json:"unit_tokens"`
	UnitsLabel     string            `json:"units_label"`
	UnitsMax       int               `json:"units_max"`
	UnitMore       string            `json:"unit_more"`
	PanelMaxCards  int               `json:"panel_max_cards"`
	PanelTitle     string            `json:"panel_title"`
	NotInstalled   string            `json:"not_installed"`
	NewSpaceTip    string            `json:"new_space_tip"`
	StripRows      int               `json:"strip_rows"`
	PanelMoreCards string            `json:"panel_more"`
}

func loadDARules(t *testing.T) daRules {
	t.Helper()
	var r daRules
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatal(err)
	}
	return r
}

// unitLineMirror is the Go copy of unitLine in main.js: the state line of a unit and the token name
// of its colour, from the statuses of its agents (blocked is the word "needs you").
func unitLineMirror(r daRules, statuses []string) (string, string) {
	n := map[string]int{}
	for _, s := range statuses {
		n[s]++
	}
	if len(statuses) == 0 {
		return r.UnitWords["none"], r.UnitTokens["none"]
	}
	parts := []string{}
	if n["working"] > 0 {
		parts = append(parts, r.UnitWords["working"])
	}
	if n["blocked"] > 0 {
		parts = append(parts, strings.ReplaceAll(r.UnitWords["blocked"], "{n}", itoa(n["blocked"])))
	}
	if n["done"] > 0 {
		parts = append(parts, r.UnitWords["done"])
	}
	tok := r.UnitTokens["idle"]
	switch {
	case n["blocked"] > 0:
		tok = r.UnitTokens["blocked"]
	case n["working"] > 0:
		tok = r.UnitTokens["working"]
	case n["done"] > 0:
		tok = r.UnitTokens["done"]
	}
	if len(parts) == 0 {
		return r.UnitWords["idle"], tok
	}
	return strings.Join(parts, ", "), tok
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

// T7: the unit state line on fixed cases, the words of rules.json, and the view in main.js.
func TestDA04T7Units(t *testing.T) {
	r := loadDARules(t)
	cases := []struct {
		in        []string
		text, tok string
	}{
		{nil, "no agents", "text_muted"},
		{[]string{"idle", "idle"}, "idle", "state_idle"},
		{[]string{"working", "blocked"}, "working, 1 needs you", "state_needs_you"},
		{[]string{"done"}, "done", "state_done"},
		{[]string{"working", "working"}, "working", "state_working"},
		{[]string{"blocked", "blocked", "done"}, "2 needs you, done", "state_needs_you"},
	}
	for _, c := range cases {
		text, tok := unitLineMirror(r, c.in)
		if text != c.text || tok != c.tok {
			t.Errorf("unit line of %v = %q %q, want %q %q", c.in, text, tok, c.text, c.tok)
		}
	}
	if r.UnitsLabel != "UNITS" || r.UnitsMax < 4 || r.UnitMore != "+{n} more" || r.NewSpaceTip != "New space" {
		t.Errorf("units words = %q %d %q %q", r.UnitsLabel, r.UnitsMax, r.UnitMore, r.NewSpaceTip)
	}
	// Rule 15: the word of the blocked state is the word of internal\statewords ("needs you").
	if !strings.Contains(r.UnitWords["blocked"], "needs you") {
		t.Errorf("the blocked word = %q, want it to read needs you", r.UnitWords["blocked"])
	}
	sw := readFile(t, root+"/internal/statewords/statewords.go")
	if !strings.Contains(sw, `"blocked": "needs you"`) {
		t.Error("internal/statewords no longer maps blocked to needs you")
	}
	src := readFile(t, "main.js")
	body := fnBody(t, src, "  renderUnits(cx) {", "\n  // renderPanelCard")
	for _, need := range []string{
		"this.label(this.rules.units_label)", "spaces()", "agents()", `run("space.select"`, `run("space.new"`,
		"unitLine(", "surface_raised", "surface_hover", "surface_selected", "focus(", "units_max", "unit_more",
		"new_space_tip", "this.rules.style.unit", ".truncate()", ".tooltip(",
	} {
		if !strings.Contains(body, need) {
			t.Errorf("renderUnits lacks %q", need)
		}
	}
	fn := fnBody(t, src, "function unitLine(", "\n}\n")
	for _, need := range []string{"working", "blocked", "done", "idle", "unit_words", "unit_tokens"} {
		if !strings.Contains(fn, need) {
			t.Errorf("unitLine lacks %q", need)
		}
	}
}

// T5: twelve rail entries in the order of 4.4, the divider, the Soon table of seven runs.
func TestDA04T5Rail(t *testing.T) {
	r := loadDARules(t)
	want := []string{"waits", "run", "review", "git", "burn", "files", "skills", "rules", "machine", "plan", "pass", "divider", "world", "theme", "settings"}
	if len(r.Rail) != len(want) {
		t.Fatalf("rail has %d rows, want %d (eleven panels, a divider and three entries)", len(r.Rail), len(want))
	}
	labels := map[string]string{"waits": "Waits", "run": "Run", "review": "Review", "git": "Git", "burn": "Burn", "files": "Files", "skills": "Skills", "rules": "Rules", "machine": "Machine", "plan": "Plan", "pass": "Pass", "world": "World", "theme": "Theme", "settings": "Settings"}
	for i, id := range want {
		if r.Rail[i].ID != id {
			t.Errorf("rail row %d = %q, want %q", i, r.Rail[i].ID, id)
		}
		if id != "divider" && r.Rail[i].Label != labels[id] {
			t.Errorf("rail %q label = %q, want %q", id, r.Rail[i].Label, labels[id])
		}
	}
	for _, id := range []string{"waits", "burn"} {
		for _, e := range r.Rail {
			if e.ID == id && !strings.HasPrefix(e.Child, "panel-") {
				t.Errorf("rail %q child = %q, want a panels child", id, e.Child)
			}
		}
	}
	acts := map[string]string{"world": "station", "theme": "station", "settings": "znd-settings", "waits": "next-move", "burn": "burn"}
	for _, e := range r.Rail {
		if m, ok := acts[e.ID]; ok && e.Mod != m {
			t.Errorf("rail %q mod = %q, want %q (off with a hover when it is not installed)", e.ID, e.Mod, m)
		}
	}
	runs := map[string]string{"run": "B9"}
	if len(r.Soon) != 1 {
		t.Errorf("soon table has %d entries, want 1 (plan left it in run B12, git left it in run B5, rules in run B6, skills in run B7, machine in run B8, files in run B10, review in run B11, pass in run B13)", len(r.Soon))
	}
	if _, ok := r.Soon["hooks"]; ok {
		t.Error("soon table still names hooks")
	}
	for k, v := range runs {
		if r.Soon[k] != v {
			t.Errorf("soon %q = %q, want %q", k, r.Soon[k], v)
		}
	}
	if r.SoonText != "Not built yet. It comes with run {run}." || r.NotInstalled != "{mod} not installed" {
		t.Errorf("soon_text %q, not_installed %q", r.SoonText, r.NotInstalled)
	}
	src := readFile(t, "main.js")
	body := fnBody(t, src, "  renderRail(cx) {", "\n  // renderSoon")
	for _, need := range []string{
		`shared("znd.panel")`, "this.rules.rail", "rail_entry", "accent", "text_muted", "surface_raised",
		"surface_hover", "surface_selected", "this.railOn(", "not_installed", "this.pressRail(", "divider",
	} {
		if !strings.Contains(body, need) {
			t.Errorf("renderRail lacks %q", need)
		}
	}
	press := fnBody(t, src, "  pressRail(e, cx) {", "\n  }\n")
	for _, need := range []string{`"znd.panel"`, `stack: "body"`, `"world"`, `"themes"`, `"settings"`, "OPEN_SETTINGS_SLOT", "this.toggleView(", "e.centre"} {
		if !strings.Contains(press, need) {
			t.Errorf("pressRail lacks %q", need)
		}
	}
	soon := fnBody(t, src, "  renderSoon(cx) {", "\n  }\n")
	for _, need := range []string{`shared("znd.panel")`, "this.rules.soon", "soon_text", "this.rules.style.unit"} {
		if !strings.Contains(soon, need) {
			t.Errorf("renderSoon lacks %q", need)
		}
	}
}

// T8: the Waits panel: label, count, cards, at most four, the strip of four rows, one shared read.
func TestDA04T8Panel(t *testing.T) {
	r := loadDARules(t)
	if r.PanelMaxCards != 4 || r.PanelTitle != "WAITS ON YOU" || r.StripRows != 4 || r.PanelMoreCards != "+{n} more" {
		t.Errorf("panel rules = %d %q %d %q", r.PanelMaxCards, r.PanelTitle, r.StripRows, r.PanelMoreCards)
	}
	src := readFile(t, "main.js")
	body := fnBody(t, src, "  renderPanel(cx) {", "\n  // renderRail")
	for _, need := range []string{
		"this.takeCommand(cx)", "panel_title", "this.countLine()", "panel_max_cards", "panel_more", "this.renderPanelCard(",
		"this.renderStrip(cx, st.items)", "empty_banner", "st.err", `"accent"`,
	} {
		if !strings.Contains(body, need) {
			t.Errorf("renderPanel lacks %q", need)
		}
	}
	if strings.Contains(body, "overflow_y_scrollbar") {
		t.Error("the panel must not scroll (rule 11)")
	}
	card := fnBody(t, src, "  renderPanelCard(item) {", "\n  }\n")
	for _, need := range []string{
		"s.card", "this.groupMark(item)", "this.wordFor(item)", "item.project", "this.label(", "s.question", "s.meta", "item.title",
		"fmtAge(", "item.detail", "this.openItem(item)", "this.pressVerdict(", "r.verdicts", "this.isSpecGate(item)", "SEL_SLOT", `"accent"`,
		"max_h(", ".tooltip(",
	} {
		if !strings.Contains(card, need) {
			t.Errorf("renderPanelCard lacks %q", need)
		}
	}
	// One read for all copies (rule 16): the panel refreshes through the same waitsRead slot as the banner.
	init := fnBody(t, src, "  init(initProps, cx) {", "\n  staticMissing() {")
	if strings.Count(init, `this.kind === "panel"`) < 2 {
		t.Error("the panel copy must refresh and watch like the banner (one shared waits slot)")
	}
	if !strings.Contains(src, `const WAITS_SLOT = "znd.next-move.waits-read"`) {
		t.Error("the shared waits slot is gone")
	}
	tc := fnBody(t, src, "  takeCommand(cx) {", "\n  }\n")
	if !strings.Contains(tc, `this.kind !== "panel"`) {
		t.Error("takeCommand must run in the panel copy, the full Waits view has left the layout")
	}
	// The button looks: a main button is filled, the others carry a line.
	btn := fnBody(t, src, "  button(id, label, onClick, enabled, offTip, main) {", "\n  }\n")
	for _, need := range []string{"main === false", "button_other", "line_colour"} {
		if !strings.Contains(btn, need) {
			t.Errorf("button lacks %q", need)
		}
	}
}

// The banner button Answer works on the panel: it selects panels child panel-waits, not the centre.
func TestDA04AnswerGoesToPanel(t *testing.T) {
	src := readFile(t, "main.js")
	banner := fnBody(t, src, "  renderBanner(cx) {", "\n  // slowChild:")
	if strings.Contains(banner, `this.showCentre("waits")`) {
		t.Error("Answer still opens the centre child waits, which left the layout")
	}
	if !strings.Contains(banner, `this.showPanel("waits"`) {
		t.Error("Answer must call showPanel for the waits panel")
	}
	sp := fnBody(t, src, "  showPanel(", "\n  }\n")
	for _, need := range []string{`"znd.panel"`, `stack: "panels"`, `child:`} {
		if !strings.Contains(sp, need) {
			t.Errorf("showPanel lacks %q", need)
		}
	}
}

// The Burn panel (burn mod): one row per unit with its cost, then the card with the 5h and week words.
func TestDA04BurnPanel(t *testing.T) {
	src := readFile(t, "../burn/main.js")
	rules := readFile(t, "../burn/rules.json")
	if !strings.Contains(rules, `"five_hour_week": "5h and week: not measured"`) {
		t.Error("burn rules.json lacks the words 5h and week: not measured")
	}
	body := fnBody(t, src, "  renderPanel(cx) {", "\n  // renderNoTokens")
	for _, need := range []string{
		"this.cur()", "st.data.units", "fmtCost(", "this.label(", "panel_label", "five_hour_week", "this.renderStrip(", "headerWord(",
		"text_muted", "s.card", "r.panel_rows", "unit-row-",
	} {
		if !strings.Contains(body, need) {
			t.Errorf("burn renderPanel lacks %q", need)
		}
	}
	if strings.Contains(body, "overflow_y_scrollbar") {
		t.Error("the Burn panel must not scroll (rule 11)")
	}
	init := fnBody(t, src, "  init(initProps, cx) {", "\n  async loadStatic() {")
	if strings.Contains(init, `if (this.kind === "panel") {`) {
		t.Error("the Burn panel still reads nothing, it must read the shared slot like the line")
	}
	if !strings.Contains(src, `child: "burn"`) {
		t.Error("the strip no longer opens the full Burn view")
	}
	var j map[string]any
	if err := json.Unmarshal([]byte(rules), &j); err != nil {
		t.Fatal(err)
	}
	if _, ok := j["panel_rows"]; !ok {
		t.Error("burn rules.json has no panel_rows")
	}
}

// The floor and the theme picker go back through the cockpit: Back selects body child cockpit.
func TestDA04StationBack(t *testing.T) {
	src := readFile(t, "../station/main.js")
	if !strings.Contains(src, "  showCockpit() {") {
		t.Fatal("station main.js has no showCockpit")
	}
	sc := fnBody(t, src, "  showCockpit() {", "\n  }\n")
	if !strings.Contains(sc, `stack: "body"`) || !strings.Contains(sc, `child: "cockpit"`) {
		t.Error("showCockpit must select body child cockpit")
	}
	// goBack goes through backView (the rail rule), which selects body child cockpit before the centre child.
	gb := fnBody(t, src, "  goBack() {", "\n  }\n")
	bv := fnBody(t, src, "  backView(own) {", "\n  }\n")
	if !strings.Contains(gb, `this.backView("world")`) || !strings.Contains(bv, `{ stack: "body", child: "cockpit" }`) {
		t.Error("goBack must show the cockpit first, through backView")
	}
	ot := fnBody(t, src, "  openTerminal(a) {", "\n  }\n")
	if !strings.Contains(ot, "this.showCockpit()") {
		t.Error("openTerminal must show the cockpit first")
	}
	pp := fnBody(t, src, "  pickPlace(name, cx) {", "\n  }\n")
	if strings.Contains(pp, `child: "station"`) || !strings.Contains(pp, `stack: "body"`) || !strings.Contains(pp, `child: "world"`) {
		t.Error("pickPlace must show body child world, the centre child station left the layout")
	}
	gt := fnBody(t, src, "  goBackThemes() {", "\n  }\n")
	if !strings.Contains(gt, `"world"`) || !strings.Contains(gt, `child: "world"`) {
		t.Error("goBackThemes must return to body child world when the picker was opened from the world")
	}
}
