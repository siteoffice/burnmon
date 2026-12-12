package burn

// Run DA, turn DA.05 (part L4 and the cockpit demo of the cockpit plan
// C:\ZND\10_holding\04_assets\2026-12-07_da_cockpit_plan.md): the burn line of section 4.8 (T9), its
// part of the cockpit demo (T10) and the recipe (T11). Source and data checks only: no JavaScript runs.

import (
	"encoding/json"
	"strings"
	"testing"
)

type da05Rules struct {
	Words struct {
		FiveHourWeek string `json:"five_hour_week"`
		LineLabel    string `json:"line_label"`
		Demo         string `json:"demo"`
		SkinTip      string `json:"skin_tip"`
		WorldView    string `json:"world_view"`
		WorldTip     string `json:"world_tip"`
		Sessions     string `json:"sessions_line"`
		NeedsYou     string `json:"needs_you_line"`
	} `json:"words"`
	DemoTTL int `json:"demo_ttl_ms"`
	Demo    struct {
		FiveHour int    `json:"five_hour_pct"`
		Week     int    `json:"week_pct"`
		Cost     string `json:"cost"`
		Sessions int    `json:"sessions"`
		NeedsYou int    `json:"needs_you"`
		Skin     string `json:"skin"`
	} `json:"cockpit_demo"`
	Bar struct {
		W int `json:"w"`
		H int `json:"h"`
	} `json:"bar"`
	Line struct {
		Gap int `json:"gap"`
		Pad int `json:"pad"`
	} `json:"line"`
}

func loadDA05(t *testing.T) da05Rules {
	t.Helper()
	var r da05Rules
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatal(err)
	}
	return r
}

// T9: the burn line is, left to right: BURN, the 5h and week figure, the cost with its label, "<N> sessions,
// <M> needs you", the source word and age, a gap, the skin name and "World view". The strip and the rate
// moved to the Burn panel. It has no tokens-per-minute text of its own.
func TestDA05T9BurnLine(t *testing.T) {
	r := loadDA05(t)
	if r.Words.FiveHourWeek != "5 h and week: not measured" {
		t.Errorf("five_hour_week = %q", r.Words.FiveHourWeek)
	}
	if r.Words.WorldView != "World" {
		t.Errorf("world_view = %q, want World", r.Words.WorldView)
	}
	if r.Words.Sessions == "" || r.Words.NeedsYou == "" || r.Words.SkinTip == "" || r.Words.WorldTip == "" || r.Words.LineLabel != "BURN" {
		t.Errorf("the words of the line are missing: %+v", r.Words)
	}
	if r.Line.Gap != 22 || r.Line.Pad != 16 {
		t.Errorf("line gap %d and padding %d, want 22 and 16 (plan 4.8)", r.Line.Gap, r.Line.Pad)
	}
	src := readFile(t, "main.js")
	line := fnSlice(t, src, "  renderLine(cx) {", "\n  // renderStrip is")
	// Run B38: the buttons are made first (the error and loading states draw them too) and drawn last with children(buttons);
	// the not measured words come from lineState (view.parts), the slots that give way from lineSlots.
	order := []string{"w.line_label", "skinLabel(", "w.world_view", "view.parts", "costText", "w.sessions_line", "headerWord(r, st, now)", "children(buttons)"}
	last := -1
	for _, need := range order {
		at := strings.Index(line, need)
		if at < 0 {
			t.Errorf("renderLine lacks %q", need)
			continue
		}
		if at < last {
			t.Errorf("renderLine draws %q out of order", need)
		}
		last = at
	}
	for _, need := range []string{"agents()", `"blocked"`, `"state_needs_you"`, `layout.select`, `stack: "body"`, `child: "world"`, `"znd.view"`, `child: "cockpit"`, `child: "themes"`, "this.demoOn()", ".gap(r.line.gap)", ".px(r.line.pad)"} {
		if !strings.Contains(line+fnSlice(t, src, "  showWorld() {", "\n  // showThemes")+fnSlice(t, src, "  showThemes() {", "\n  // terminalCounts"), need) {
			t.Errorf("the burn line code lacks %q", need)
		}
	}
	if strings.Contains(line, "this.renderStrip(") || strings.Contains(line, "tokens_per_minute") {
		t.Error("the burn line still draws the strip or the rate; they moved to the Burn panel (plan 4.6)")
	}
	if !strings.Contains(line, "settings()") && !strings.Contains(src, "settings()") {
		t.Error("the skin name is not read from settings()")
	}
	if !strings.Contains(src, `import { appHome, home, exec, readTextFile, checking, theme, run, props, shared, setShared, terminals, window, spaces, panes, focused, agents, settings, fonts } from "herdr";`) {
		t.Error("main.js does not import agents and settings from herdr")
	}
	// The cost text gives way first, so nothing overlaps at 60 percent width (R12).
	if !strings.Contains(line, ".min_w(0).truncate()") {
		t.Error("the cost text does not give way first (min_w 0, truncate)")
	}
}

// T10: the burn line part of the cockpit demo: 5h 49 percent and week 24 percent as bars, a cost per hour,
// "3 sessions, 1 needs you" and the skin night, with the word "demo". The line reads the shared value that the
// next-move mod sets; its buttons are off with the hover "demo".
func TestDA05T10Demo(t *testing.T) {
	r := loadDA05(t)
	d := r.Demo
	if d.FiveHour != 49 || d.Week != 24 || d.Cost != "EUR 8.21/h" || d.Sessions != 3 || d.NeedsYou != 1 || d.Skin != "night" {
		t.Errorf("the demo cast of the line = %+v, want 49, 24, EUR 8.21/h, 3 sessions, 1 needs you, night", d)
	}
	if r.Words.Demo != "demo" {
		t.Errorf("words.demo = %q", r.Words.Demo)
	}
	if r.DemoTTL != 1800000 {
		t.Errorf("demo_ttl_ms = %d, want 1800000", r.DemoTTL)
	}
	if r.Bar.W <= 0 || r.Bar.H <= 0 {
		t.Errorf("the bar of the 5h and week figure has no size: %+v", r.Bar)
	}
	src := readFile(t, "main.js")
	for _, need := range []string{`const DEMO_SLOT = "znd.cockpit.demo"`, "demoOn(", "demo_ttl_ms", `^on (\d+)$`, "five_hour_pct", "week_pct", `"accent"`} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	line := fnSlice(t, src, "  renderLine(cx) {", "\n  // renderStrip is")
	if !strings.Contains(line, "w.demo") {
		t.Error("the line does not draw the word demo")
	}
	for _, bad := range []string{"writeTextFile", "writeFile"} {
		if strings.Contains(src, bad) {
			t.Errorf("main.js uses %s", bad)
		}
	}
	// A button the demo turns off keeps its reason: the hover says demo.
	btn := fnSlice(t, src, "  button(id, label, onClick, enabled, other, offTip) {", "\n  // The burn line")
	if !strings.Contains(btn, "offTip") || !strings.Contains(btn, "border_1()") {
		t.Error("button() has no second look (1 px line) or no hover for the off look")
	}
}

// T11: the recipe describes the new line and the demo, and its runs and acts lines are as before.
func TestDA05T11Recipe(t *testing.T) {
	rec := readFile(t, "RECIPE.md")
	for _, need := range []string{"5 h and week: not measured", "World", "cockpit demo", "runs: znd live --json", "acts: no"} {
		if !strings.Contains(rec, need) {
			t.Errorf("RECIPE.md does not say %q", need)
		}
	}
	if strings.Contains(rec, "Before install, this zone says") {
		t.Error("RECIPE.md still describes the burn line as it was in step one")
	}
}
