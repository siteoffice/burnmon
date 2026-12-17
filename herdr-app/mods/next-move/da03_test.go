package nextmove

// Run DA, turn DA.03 (parts L1, L2, L7 of the cockpit plan
// C:\ZND\10_holding\04_assets\2026-12-07_da_cockpit_plan.md): the new layout tree (T1), the shared
// style block (T2), the token rule (T3) and the banner (T6). Data and source checks only: no
// JavaScript is run (rule A-L6).

import (
	"encoding/json"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

type dnode struct {
	ID         string         `json:"id"`
	Type       string         `json:"type"`
	Active     string         `json:"active"`
	Background string         `json:"background"`
	Size       map[string]int `json:"size"`
	Content    map[string]any `json:"content"`
	Children   []dnode        `json:"children"`
}

func loadDA(t *testing.T) (dnode, map[string]dnode, map[string]string, map[string]any) {
	t.Helper()
	raw := readFile(t, root+"/herdr-app/layouts/groundwork.json")
	var n dnode
	if err := json.Unmarshal([]byte(raw), &n); err != nil {
		t.Fatal(err)
	}
	var top map[string]any
	if err := json.Unmarshal([]byte(raw), &top); err != nil {
		t.Fatal(err)
	}
	byID := map[string]dnode{}
	parent := map[string]string{}
	var rec func(x dnode, p string)
	rec = func(x dnode, p string) {
		if x.ID == "" {
			t.Errorf("a node has no id: %+v", x)
		}
		if _, dup := byID[x.ID]; dup {
			t.Errorf("id %q is not unique", x.ID)
		}
		byID[x.ID] = x
		parent[x.ID] = p
		for _, c := range x.Children {
			rec(c, x.ID)
		}
	}
	rec(n, "")
	return n, byID, parent, top
}

func daView(x dnode) (string, string) {
	m, _ := x.Content["mod"].(string)
	props, _ := x.Content["props"].(map[string]any)
	v, _ := props["view"].(string)
	return m, v
}

func daKids(x dnode) string {
	ids := []string{}
	for _, c := range x.Children {
		ids = append(ids, c.ID)
	}
	return strings.Join(ids, ",")
}

// T1: the layout tree of section 2 of the plan, with every id, size, mod and view; the root keeps
// the key "theme" that Herdr wrote (R12); ids are unique (loadDA checks that).
func TestDA03T1LayoutTree(t *testing.T) {
	raw := readFile(t, root+"/herdr-app/layouts/groundwork.json")
	_, by, parent, top := loadDA(t)
	if top["id"] != "root" || top["type"] != "column" || top["background"] != "canvas" {
		t.Errorf("root = %v %v %v, want root, column, canvas", top["id"], top["type"], top["background"])
	}
	th, _ := top["theme"].(map[string]any)
	if th["light"] != "win98" || th["dark"] != "ink" {
		t.Errorf("root key theme = %v, want Herdr's own value kept (R12)", top["theme"])
	}
	if got := daKids(by["root"]); got != "banner,body,burn-line" {
		t.Errorf("root children = %s", got)
	}
	want := []struct {
		id, typ, mod, view string
		px                 int
	}{
		{"banner", "block", "next-move", "banner", 64},
		{"units", "block", "next-move", "units", 0}, // inside the column units-col of 232 px (DA.18)
		{"tabs", "block", "tabs", "", 26},
		{"head", "block", "next-move", "head", 30},
		{"rail", "block", "next-move", "rail", 72},
		{"panel-waits", "block", "next-move", "panel", 0},
		{"panel-burn", "block", "burn", "panel", 0},
		{"panel-soon", "block", "next-move", "soon", 0},
		{"burn", "block", "burn", "burn", 0},
		{"themes", "block", "station", "themes", 0},
		{"world", "block", "station", "floor", 0},
		{"burn-line", "block", "burn", "line", 36},
	}
	for _, w := range want {
		x, ok := by[w.id]
		if !ok {
			t.Errorf("node %q is missing", w.id)
			continue
		}
		m, v := daView(x)
		if x.Type != w.typ || m != w.mod || v != w.view || x.Size["px"] != w.px {
			t.Errorf("node %q = type %s mod %s view %s px %d, want %s %s %s %d", w.id, x.Type, m, v, x.Size["px"], w.typ, w.mod, w.view, w.px)
		}
	}
	if b := by["body"]; b.Type != "stack" || b.Active != "cockpit" || daKids(b) != "cockpit" {
		t.Errorf("body = %s active %s children %s, want a stack on cockpit with cockpit only (World is a centre child, run B42)", b.Type, b.Active, daKids(b))
	}
	// DR.03 (F12): work and the right side sit in the row main, so one line is left to drag
	if c := by["cockpit"]; c.Type != "row" || daKids(c) != "units-col,main" || parent["cockpit"] != "body" {
		t.Errorf("cockpit = %s children %s, want a row of units-col,main", c.Type, daKids(c))
	}
	if m := by["main"]; daKids(m) != "work,side" || parent["work"] != "main" || parent["rail"] != "side" || parent["side-col"] != "side" || parent["panels"] != "side-col" || parent["dock-world"] != "side-col" {
		t.Errorf("main children %s, want work,side with the rail and the column side-col (panels, dock-world) inside side", daKids(m))
	}
	if w := by["work"]; w.Type != "column" || daKids(w) != "tabs,centre" {
		t.Errorf("work = %s children %s, want a column of tabs,centre", w.Type, daKids(w))
	}
	if c := by["centre"]; c.Type != "stack" || c.Active != "terminals" || daKids(c) != "terminals,settings,waits,burn,git,rules,skills,machine,files,browser,review,plan,hub-pass,run,themes,world" {
		t.Errorf("centre = %s active %s children %s", c.Type, c.Active, daKids(c))
	}
	if x := by["terminals"]; x.Type != "column" || daKids(x) != "head,term" || parent["terminals"] != "centre" {
		t.Errorf("terminals = %s children %s, want a column of head,term inside centre", x.Type, daKids(x))
	}
	if x := by["term"]; x.Content["tab"] != "active" {
		t.Errorf("term content = %v, want the active tab", x.Content)
	}
	if p := by["panels"]; p.Type != "stack" || p.Active != "panel-waits" || p.Size["px"] != 0 || daKids(p) != "panel-waits,panel-burn,panel-git,panel-rules,panel-skills,panel-machine,panel-files,panel-browser,panel-review,panel-plan,panel-pass,panel-run,panel-soon,panel-world,panel-theme" {
		t.Errorf("panels = %s active %s px %d children %s", p.Type, p.Active, p.Size["px"], daKids(p))
	}
	for _, id := range []string{"units-col", "rail", "panels"} {
		if by[id].Background != "chrome" {
			t.Errorf("%s background = %q, want chrome", id, by[id].Background)
		}
	}
	// What left the layout: the code of its views stays, the blocks do not.
	for _, id := range []string{"spaces", "agents", "station", "inspector", "views", "dock", "dock-buttons"} { // run B27: "waits" is back as the centre child of the full Waits view
		if _, ok := by[id]; ok {
			t.Errorf("node %q is still in the layout", id)
		}
	}
	for id, x := range by {
		// Herdr's stock agents block returns only as the child agents-stock of the stack unit-agents (DA.18).
		if m, _ := x.Content["mod"].(string); m == "spaces" || (m == "agents" && id != "agents-stock") {
			t.Errorf("node %q still shows Herdr's %s block", id, m)
		}
	}
	// A-L8: no size that Herdr's own main layout uses.
	shipped := map[int]bool{268: true, 46: true, 69: true, 42: true, 368: true, 28: true}
	for id, x := range by {
		if shipped[x.Size["px"]] {
			t.Errorf("node %q uses size %d, which Herdr's own main layout uses", id, x.Size["px"])
		}
	}
	if regexp.MustCompile(`#[0-9a-fA-F]{6}`).MatchString(raw) {
		t.Error("the layout holds a colour value")
	}
}

// The placeholder views of this turn exist in the mods, so the tree draws.
func TestDA03PlaceholderViews(t *testing.T) {
	src := readFile(t, "main.js")
	for _, k := range []string{"units", "head", "rail", "panel", "soon"} {
		if !strings.Contains(src, `case "`+k+`":`) {
			t.Errorf("next-move main.js has no view %q", k)
		}
	}
	burn := readFile(t, "../burn/main.js")
	if !strings.Contains(burn, `case "panel":`) {
		t.Error("burn main.js has no view panel")
	}
}

var styleMods = []string{"next-move", "burn", "station", "znd-settings"}

func styleOf(t *testing.T, mod string) map[string]any {
	t.Helper()
	var r map[string]any
	if err := json.Unmarshal([]byte(readFile(t, "../"+mod+"/rules.json")), &r); err != nil {
		t.Fatalf("%s rules.json: %v", mod, err)
	}
	s, ok := r["style"].(map[string]any)
	if !ok {
		t.Fatalf("%s rules.json has no style block", mod)
	}
	return s
}

// T2: one style block, equal in the four rules.json, with the values of section 5 of the plan.
func TestDA03T2StyleBlock(t *testing.T) {
	var want map[string]any
	const spec = `{
	  "label":    { "size": 11, "mono": true, "caps": true, "colour": "text_muted" },
	  "sentence": { "size": 20, "weight": 600 },
	  "question": { "size": 14 },
	  "body":     { "size": 13 },
	  "meta":     { "size": 11, "mono": true, "colour": "text_muted" },
	  "unit":     { "size": 14, "weight": 500 },
	  "card":     { "line": 1, "pad_y": 12, "pad_x": 14, "gap": 8, "bg": "surface_raised", "line_colour": "line" },
	  "button":   { "pad_x": 12, "weight": 600, "focus_ring": 2 },
	  "button_main":  { "bg": "button", "text": "button_text" },
	  "button_other": { "bg": "", "text": "text", "line_colour": "line" },
	  "rail_entry":   { "min_h": 44, "radius": 6, "size": 11, "mono": true }
	}`
	if err := json.Unmarshal([]byte(spec), &want); err != nil {
		t.Fatal(err)
	}
	for _, m := range styleMods {
		if got := styleOf(t, m); !reflect.DeepEqual(got, want) {
			t.Errorf("%s style block differs from section 5 of the plan:\n got %v\nwant %v", m, got, want)
		}
	}
	// Byte equal in the four files, not only equal as data (rule 19, one shared block).
	re := regexp.MustCompile(`(?s)  "style": \{.*?\n  \}`)
	first := ""
	for _, m := range styleMods {
		blk := re.FindString(readFile(t, "../"+m+"/rules.json"))
		if blk == "" {
			t.Errorf("%s rules.json: the style block is not written as a top-level block of two-space indent", m)
			continue
		}
		if first == "" {
			first = blk
		} else if blk != first {
			t.Errorf("%s style block is not byte equal to the one of next-move", m)
		}
	}
}

// T3: every token name a mod asks for exists in the token file, and no mod file holds a colour value.
func TestDA03T3Tokens(t *testing.T) {
	var tf struct {
		Tokens map[string]string `json:"tokens"`
	}
	if err := json.Unmarshal([]byte(readFile(t, root+"/herdr-app/tokens/znd.json")), &tf); err != nil {
		t.Fatal(err)
	}
	call := regexp.MustCompile(`tok\("([a-z_]+)"`)
	hex := regexp.MustCompile(`#[0-9a-fA-F]{3,8}\b|rgba?\(|hsla?\(`)
	for _, m := range styleMods {
		src := readFile(t, "../"+m+"/main.js")
		for _, c := range call.FindAllStringSubmatch(src, -1) {
			if _, ok := tf.Tokens[c[1]]; !ok {
				t.Errorf("%s main.js asks for token %q, which the token file lacks", m, c[1])
			}
		}
		if hex.MatchString(src) {
			t.Errorf("%s main.js holds a colour value (R3: tokens only)", m)
		}
		if hex.MatchString(readFile(t, "../"+m+"/rules.json")) {
			t.Errorf("%s rules.json holds a colour value (R3: tokens only)", m)
		}
		var walkNames func(v any, key string)
		walkNames = func(v any, key string) {
			switch x := v.(type) {
			case map[string]any:
				for k, c := range x {
					walkNames(c, k)
				}
			case string:
				if (key == "colour" || key == "bg" || key == "text" || key == "line_colour") && x != "" {
					if _, ok := tf.Tokens[x]; !ok {
						t.Errorf("%s style names token %q under %q, which the token file lacks", m, x, key)
					}
				}
			}
		}
		walkNames(styleOf(t, m), "")
	}
}

// T6: the banner of section 4.1: label, sentence "<project> asks: <title>" in 20 px, kind and age,
// the button as built, and a 2 px line under it that is state_needs_you while something waits.
func TestDA03T6Banner(t *testing.T) {
	r := readFile(t, "rules.json")
	var j map[string]any
	if err := json.Unmarshal([]byte(r), &j); err != nil {
		t.Fatal(err)
	}
	if j["banner_label"] != "NEXT MOVE" {
		t.Errorf("banner_label = %v, want NEXT MOVE", j["banner_label"])
	}
	if j["sentence_form"] != "{project} asks: {title}" {
		t.Errorf("sentence_form = %v", j["sentence_form"])
	}
	if j["empty_banner"] != "Nothing waits on you" {
		t.Errorf("empty_banner = %v, want the words as built", j["empty_banner"])
	}
	src := readFile(t, "main.js")
	body := fnBody(t, src, "  renderBanner(cx) {", "\n  // slowChild:")
	for _, need := range []string{
		"this.label(this.rules.banner_label)", "s.sentence", "s.meta", "s.body",
		"this.wordFor(raw)", `"banner-act"`, "this.bannerBar(", `colour: "warn"`,
		"bannerState(", "longestWaiting(",
	} {
		if !strings.Contains(body, need) {
			t.Errorf("renderBanner lacks %q", need)
		}
	}
	line := fnBody(t, src, "  bannerLine() {", "\n  }\n")
	if !strings.Contains(line, `"state_needs_you"`) || !strings.Contains(line, `"line"`) {
		t.Error("bannerLine must pick state_needs_you or line")
	}
	if !strings.Contains(line, "longestWaiting(") || !strings.Contains(line, "items.length") {
		t.Error("bannerLine must switch on a wait item or an agent that needs you")
	}
	bar := fnBody(t, src, "  bannerBar() {", "\n  }\n")
	if !strings.Contains(bar, "border_b(2)") || !strings.Contains(bar, "this.bannerLine()") || !strings.Contains(bar, ".px(16)") || !strings.Contains(bar, ".gap(16)") {
		t.Error("the banner bar is padding 16, gap 16, with a 2 px bottom border in the bannerLine colour")
	}
	// The banner is 64 px in the layout, so its content must not set its own height.
	if strings.Contains(body, ".h(40)") {
		t.Error("the banner still sets 40 px")
	}
}
