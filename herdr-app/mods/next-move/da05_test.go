package nextmove

// Run DA, turn DA.05 (parts L4 and L6 and the cockpit demo of the cockpit plan
// C:\ZND\10_holding\04_assets\2026-12-07_da_cockpit_plan.md): the head line (4.3), the wait cards as
// designed (4.5), the cockpit demo (section 7, T10), the state words (T4) and the recipe (T11).
// Data and source checks only: no JavaScript is run (rule A-L6).

import (
	"encoding/json"
	"strings"
	"testing"
)

type da05Rules struct {
	HeadNoAgent string `json:"head_no_agent"`
	HeadWords   map[string]struct {
		Word  string `json:"word"`
		Token string `json:"colour"`
	} `json:"head_words"`
	DemoWord string `json:"demo_word"`
	DemoTTL  int    `json:"demo_ttl_ms"`
	Demo     struct {
		Banner struct {
			Project string `json:"project"`
			Title   string `json:"title"`
			Kind    string `json:"kind_word"`
			Age     int    `json:"age_seconds"`
		} `json:"banner"`
		Units []struct {
			Name     string   `json:"name"`
			Statuses []string `json:"statuses"`
			Active   bool     `json:"active"`
		} `json:"units"`
		Waits []struct {
			ID      string `json:"id"`
			Kind    string `json:"kind_word"`
			Project string `json:"project"`
			Title   string `json:"title"`
			Detail  string `json:"detail"`
			Age     int    `json:"age_seconds"`
		} `json:"waits"`
	} `json:"cockpit_demo"`
}

func loadDA05(t *testing.T) da05Rules {
	t.Helper()
	var r da05Rules
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatal(err)
	}
	return r
}

// T4: the head line shows the focused agent's state word in its colour. The words are the words of
// internal\statewords and the station states (rule 15); the colours are the four state tokens.
func TestDA05T4HeadWords(t *testing.T) {
	r := loadDA05(t)
	want := map[string]struct{ word, token string }{
		"working": {"working", "state_working"},
		"blocked": {"needs you", "state_needs_you"},
		"done":    {"done", "state_done"},
		"idle":    {"idle", "state_idle"},
	}
	for k, w := range want {
		got, ok := r.HeadWords[k]
		if !ok {
			t.Errorf("head_words has no %q", k)
			continue
		}
		if got.Word != w.word || got.Token != w.token {
			t.Errorf("head_words[%s] = %+v, want %q and %s", k, got, w.word, w.token)
		}
	}
	sw := readFile(t, root+"/internal/statewords/statewords.go")
	if !strings.Contains(sw, `"blocked": "needs you"`) {
		t.Error("internal/statewords no longer maps blocked to needs you")
	}
	st := readFile(t, root+"/herdr-app/mods/station/rules.json")
	for k, w := range want {
		if !strings.Contains(st, `"`+k+`": { "word": "`+w.word+`", "colour": "`+w.token+`"`) {
			t.Errorf("station states[%s] does not say %q in %s", k, w.word, w.token)
		}
	}
	if r.HeadNoAgent != "no agent" {
		t.Errorf("head_no_agent = %q, want no agent", r.HeadNoAgent)
	}
}

// L4: the head line, 28 px in the layout: "<program>, <space name>" left, the state word of the focused
// agent right in its state colour, mono. A terminal with no agent shows the program and "no agent".
func TestDA05HeadLine(t *testing.T) {
	src := readFile(t, "main.js")
	if strings.Contains(src, `case "head": return this.renderPlaceholder();`) {
		t.Fatal("the head view still draws its placeholder")
	}
	body := fnBody(t, src, "  renderHead(cx) {", "\n  // renderPanelCard:")
	if !strings.Contains(src, "// renderHead: the head line over the terminals") {
		t.Error("renderHead has no comment")
	}
	for _, need := range []string{
		"focused()", "agents()", "space_name", "agentName(", "head_words", "head_no_agent", "this.tok(",
		"s.label", "toUpperCase()", "border_b(1)", `"line"`, ".truncate()", ".tooltip(", "font_family(s.font_mono)", ".px(12)",
	} {
		if !strings.Contains(body, need) {
			t.Errorf("renderHead lacks %q", need)
		}
	}
	if !strings.Contains(src, `case "head": return this.renderHead(cx);`) {
		t.Error("render() does not route the head view to renderHead")
	}
	// The head follows the focus, so it draws again each tick like the units rail.
	if !strings.Contains(src, `this.kind === "head"`) {
		t.Error("the head view is not in the tick that draws live Herdr state again")
	}
}

// L6: the wait cards as designed. The buttons take the shared button style (min height, radius, weight,
// size), the card label is the kind and the project, and a card shows the cast's kind word in the demo.
func TestDA05WaitCards(t *testing.T) {
	src := readFile(t, "main.js")
	btn := fnBody(t, src, "  button(id, label, onClick, enabled, offTip, main) {", "\n  // bannerLine:")
	for _, need := range []string{"style.button", "b.min_h", "b.radius", "b.size", "b.weight", "b.pad_x", "b.focus_ring", "style.button_main", "style.button_other", ".hover(", ".active(", ".focus(", "track_focus("} {
		if !strings.Contains(btn, need) {
			t.Errorf("button() lacks %q", need)
		}
	}
	card := fnBody(t, src, "  renderPanelCard(item) {", "\n  // renderPanel:")
	for _, need := range []string{"item.kind_word", "this.wordFor(item)", "this.groupMark(item)", "this.label(label)", "s.question", "s.meta", "c.radius", "c.pad_x", "c.pad_y", `"accent"`, "this.demoOn()"} {
		if !strings.Contains(card, need) {
			t.Errorf("renderPanelCard lacks %q", need)
		}
	}
}

// T10: the cockpit demo. The cast of Main.png sits in rules.json; the shared value znd.cockpit.demo holds a
// start stamp, so a restart finds it off; the prop cockpit_demo of a split pane sets it; the banner, the
// units rail and the waits panel draw the cast with the word "demo"; the demo writes no file and runs no
// command; its buttons are off with the hover "demo".
func TestDA05T10Demo(t *testing.T) {
	r := loadDA05(t)
	d := r.Demo
	if r.DemoWord != "demo" {
		t.Errorf("demo_word = %q, want demo", r.DemoWord)
	}
	if r.DemoTTL != 1800000 {
		t.Errorf("demo_ttl_ms = %d, want 1800000 (the same 30 minutes as the scene demo)", r.DemoTTL)
	}
	if d.Banner.Project != "burnmon" || d.Banner.Title != "land pull request 69" || d.Banner.Kind != "accept gate" || d.Banner.Age != 960 {
		t.Errorf("demo banner = %+v, want burnmon, land pull request 69, accept gate, 960 s", d.Banner)
	}
	names := []string{"Holding", "BurnMon", "Groundwork", "Website", "SiteOffice"}
	if len(d.Units) != len(names) {
		t.Fatalf("demo units = %d, want %d", len(d.Units), len(names))
	}
	active := 0
	for i, u := range d.Units {
		if u.Name != names[i] {
			t.Errorf("demo unit %d = %q, want %q", i, u.Name, names[i])
		}
		if u.Active {
			active++
			if u.Name != "BurnMon" {
				t.Errorf("the active demo unit is %q, want BurnMon", u.Name)
			}
		}
	}
	if active != 1 {
		t.Errorf("%d active demo units, want 1", active)
	}
	// The state lines of Main.png: "1 needs you", "working, 1 needs you", "idle", "working", "idle".
	rr := loadDARules(t)
	wantLine := []string{"1 needs you", "working, 1 needs you", "idle", "working", "idle"}
	for i, u := range d.Units {
		if got, _ := unitLineMirror(rr, u.Statuses); got != wantLine[i] {
			t.Errorf("demo unit %s reads %q, want %q", u.Name, got, wantLine[i])
		}
	}
	if len(d.Waits) != 3 {
		t.Fatalf("demo waits = %d, want 3", len(d.Waits))
	}
	if !strings.HasPrefix(d.Waits[0].ID, "gate:") || !strings.HasSuffix(d.Waits[0].ID, ":spec") {
		t.Errorf("the first demo wait %q is not a spec gate id, so it draws no verdict buttons", d.Waits[0].ID)
	}
	if d.Waits[0].Project != "burnmon" || d.Waits[1].Project != "holding" || d.Waits[2].Project != "website" {
		t.Errorf("demo wait projects = %s, %s, %s", d.Waits[0].Project, d.Waits[1].Project, d.Waits[2].Project)
	}

	src := readFile(t, "main.js")
	for _, need := range []string{`const DEMO_SLOT = "znd.cockpit.demo"`, "cockpit_demo", "demoOn()", "toggleDemo(", "demo_ttl_ms", "checking()"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	demo := fnBody(t, src, "  demoOn() {", "\n  // The flag")
	if !strings.Contains(demo, "Date.now()") || !strings.Contains(demo, "demo_ttl_ms") || !strings.Contains(demo, `^on (\d+)$`) {
		t.Error("demoOn must read the stamp of the shared value and end it after demo_ttl_ms")
	}
	for _, c := range []struct{ name, start, end string }{
		{"renderBanner", "  renderBanner(cx) {", "\n  // slowChild:"},
		{"renderUnits", "  renderUnits(cx) {", "\n  // renderHead:"},
		{"renderPanel", "  renderPanel(cx) {", "\n  // renderRail:"},
	} {
		if !strings.Contains(fnBody(t, src, c.start, c.end), "this.demoOn()") {
			t.Errorf("%s does not draw the demo cast", c.name)
		}
	}
	// The demo runs nothing: a verdict, a confirm and a space click are off in the demo.
	for _, c := range []struct{ name, start, end string }{
		{"pressVerdict", "  pressVerdict(item, verdictId, cx) {", "\n  confirm(cx) {"},
		{"confirm", "  confirm(cx) {", "\n  cancel(cx) {"},
	} {
		if !strings.Contains(fnBody(t, src, c.start, c.end), "this.demoOn()") {
			t.Errorf("%s runs in the demo", c.name)
		}
	}
	if !strings.Contains(fnBody(t, src, "  renderPanelCard(item) {", "\n  // renderPanel:"), "demo ? r.demo_tip") {
		t.Error("no demo hover on an off card button")
	}
	// No file write in the mod at all (A-L3), and the demo word shows in each demo view.
	for _, bad := range []string{"writeTextFile", "writeFile"} {
		if strings.Contains(src, bad) {
			t.Errorf("main.js uses %s", bad)
		}
	}
	if !strings.Contains(fnBody(t, src, "  demoTag() {", "\n  // demoOn:"), "this.rules.demo_word") {
		t.Error("demoTag does not draw the word from rules.json")
	}
	if n := strings.Count(src, "this.demoTag()"); n < 3 {
		t.Errorf("the word demo is drawn in %d places, want the banner, the units and the panel (3)", n)
	}
}

// T11: the recipe describes the new views, and its runs and acts lines are as before.
func TestDA05T11Recipe(t *testing.T) {
	rec := readFile(t, "RECIPE.md")
	for _, need := range []string{"Head line", "cockpit demo", "cockpit_demo", "Units rail", "Panel rail", "Waits panel", "Burn line"} {
		if !strings.Contains(rec, need) {
			t.Errorf("RECIPE.md does not describe %q", need)
		}
	}
	if !strings.Contains(rec, "runs: znd waits --json, znd answer, znd settings show --json") || !strings.Contains(rec, "acts: yes") {
		t.Error("the runs and acts lines of the recipe changed")
	}
	if strings.Contains(rec, "No unit state dot in this build") {
		t.Error("RECIPE.md still says the units rail has no state line")
	}
	if strings.Contains(rec, "In this step it says \"Burn panel not installed\"") {
		t.Error("RECIPE.md still describes the burn line as not installed")
	}
}
