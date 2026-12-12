package statewords

// Run B37, design shell: the units fold under 1400 logical px, Ctrl plus wheel zooms, the rail keeps its
// fixed group, and every compact panel hint is one word-file line.

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"burnmon/internal/testexec"
)

// PressAgain is the one line under every compact panel (run B37, rule 15). The mods' rules.json hold the same line.
const PressAgain = "Press again: full view"

func appFile(t *testing.T, rel string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "herdr-app", filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// jsFunc returns the source of one top-level function of the next-move mod.
func jsFunc(t *testing.T, name string) string {
	t.Helper()
	src := modSource(t, "next-move")
	i := strings.Index(src, "\nfunction "+name+"(")
	if i < 0 {
		t.Fatalf("next-move has no function %s", name)
	}
	j := strings.Index(src[i+1:], "\n}\n")
	if j < 0 {
		t.Fatalf("function %s does not end", name)
	}
	return src[i : i+1+j+3]
}

func nodeJSON(t *testing.T, funcs []string, expr string, out any) {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	js := strings.Join(funcs, "\n") + "\nconsole.log(JSON.stringify(" + expr + "));"
	b, err := testexec.Command(node, "-e", js).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, b)
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(string(b))), out); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
}

func num(v any) float64 { f, _ := v.(float64); return f }

type layoutFile struct {
	Layout      map[string]any     `json:"layout"`
	Breakpoints map[string]float64 `json:"breakpoints"`
	Zoom        map[string]float64 `json:"zoom"`
}

func shellTokens(t *testing.T) layoutFile {
	t.Helper()
	var tf layoutFile
	if err := json.Unmarshal(appFile(t, "tokens/znd.json"), &tf); err != nil {
		t.Fatal(err)
	}
	return tf
}

// Task 1: the sizes of the layout file equal the token file.
func TestLayoutSizesEqualTheTokenFile(t *testing.T) {
	tf := shellTokens(t)
	var node func(m map[string]any, id string) map[string]any
	node = func(m map[string]any, id string) map[string]any {
		if m["id"] == id {
			return m
		}
		kids, _ := m["children"].([]any)
		for _, k := range kids {
			if r := node(k.(map[string]any), id); r != nil {
				return r
			}
		}
		return nil
	}
	var root map[string]any
	if err := json.Unmarshal(appFile(t, "layouts/groundwork.json"), &root); err != nil {
		t.Fatal(err)
	}
	px := func(id string) float64 {
		n := node(root, id)
		if n == nil {
			t.Fatalf("no node %s", id)
		}
		s, _ := n["size"].(map[string]any)
		v, _ := s["px"].(float64)
		return v
	}
	if px("units-col") != num(tf.Layout["units"]) || px("banner") != num(tf.Layout["banner"]) || px("rail") != num(tf.Layout["rail"]) {
		t.Errorf("layout sizes units-col %v banner %v rail %v, token file %v", px("units-col"), px("banner"), px("rail"), tf.Layout)
	}
	if px("side") != num(tf.Layout["rail"])+num(tf.Layout["dock"]) {
		t.Errorf("side %v, want rail plus dock %v", px("side"), num(tf.Layout["rail"])+num(tf.Layout["dock"]))
	}
	if px("burn-line") != 0 && px("burn-line") != num(tf.Layout["burn_line"]) {
		t.Errorf("burn line %v, want %v", px("burn-line"), num(tf.Layout["burn_line"]))
	}
}

// Task 2: the fold rule at the four widths of the spec and the zoom case of the canvas note.
func TestFoldRule(t *testing.T) {
	var got [][2]float64
	nodeJSON(t, []string{jsFunc(t, "foldPx")}, `[[1152,1],[1399,1],[1400,1],[1920,1],[1536,1.2]].map(([w,z]) => { const r = foldPx({ units: 190, units_folded: 48 }, 1400, w, z); return [r.px, r.logical]; })`, &got)
	want := [][2]float64{{48, 1152}, {48, 1399}, {190, 1400}, {190, 1920}, {48, 1280}}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("case %d: got %v want %v", i, got[i], want[i])
		}
	}
	tf := shellTokens(t)
	if num(tf.Layout["units"]) != 190 || num(tf.Layout["units_folded"]) != 48 || tf.Breakpoints["fold"] != 1400 {
		t.Errorf("token file %v %v", tf.Layout, tf.Breakpoints)
	}
}

// Task 3: one resize per crossing of the line.
func TestOneResizePerCrossing(t *testing.T) {
	var sent int
	nodeJSON(t, []string{jsFunc(t, "foldPx"), jsFunc(t, "foldCrossing")}, `(() => { let side = "wide"; let n = 0; for (const w of [1152, 1300, 1500, 1600, 1300]) { const c = foldCrossing(foldPx({ units: 190, units_folded: 48 }, 1400, w, 1), side); if (c) { side = c; n++; } } return n; })()`, &sent)
	if sent != 3 {
		t.Errorf("resizes = %d, want 3", sent)
	}
}

// Task 4: the folded strip draws initials and the mark, the name only in the hover.
func TestFoldedUnitStrip(t *testing.T) {
	var got []string
	nodeJSON(t, []string{jsFunc(t, "initialsOf")}, `["burnmon","Zero Nonsense","a","", "ab-cd ef"].map(initialsOf)`, &got)
	want := []string{"B", "ZN", "A", "?", "AC"}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("initialsOf %d = %q want %q", i, got[i], want[i])
		}
	}
	src := modSource(t, "next-move")
	for _, need := range []string{"renderUnitsFolded(", "initialsOf(sp.name)", "layout.resize", "units-col"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
}

// Task 5: Ctrl plus wheel maps to a zoom command, clamped to 80 and 150 percent.
func TestZoomCommand(t *testing.T) {
	var got []string
	r := `{min:80,max:150}`
	nodeJSON(t, []string{jsFunc(t, "zoomStepCommand")}, `[zoomStepCommand(1,false,1,`+r+`), zoomStepCommand(1,true,1,`+r+`), zoomStepCommand(-1,true,1,`+r+`), zoomStepCommand(0,true,1,`+r+`), zoomStepCommand(1,true,1.5,`+r+`), zoomStepCommand(-1,true,1.5,`+r+`), zoomStepCommand(-1,true,0.8,`+r+`), zoomStepCommand(1,true,0.8,`+r+`), zoomStepCommand(1,true,1.45,`+r+`)]`, &got)
	want := []string{"", "app.zoom_in", "app.zoom_out", "", "", "app.zoom_out", "", "app.zoom_in", "app.zoom_in"}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("zoomCommand %d = %q want %q", i, got[i], want[i])
		}
	}
	tf := shellTokens(t)
	if tf.Zoom["min"] != 80 || tf.Zoom["max"] != 150 {
		t.Errorf("zoom %v", tf.Zoom)
	}
	if !strings.Contains(modSource(t, "next-move"), "on_scroll_wheel") {
		t.Error("no on_scroll_wheel in next-move")
	}
}

// Task 6: herdr_commands names every run("...") of main.js, the recipe says so too.
func TestNextMoveHerdrCommands(t *testing.T) {
	var r struct {
		Cmds []string `json:"herdr_commands"`
	}
	if err := json.Unmarshal(appFile(t, "mods/next-move/rules.json"), &r); err != nil {
		t.Fatal(err)
	}
	have := map[string]bool{}
	for _, c := range r.Cmds {
		have[c] = true
	}
	for _, c := range []string{"layout.select", "layout.resize", "app.zoom_in", "app.zoom_out", "app.zoom_reset"} {
		if !have[c] {
			t.Errorf("herdr_commands lacks %s", c)
		}
	}
	src := modSource(t, "next-move")
	for _, part := range strings.Split(src, `run("`)[1:] {
		name := part[:strings.Index(part, `"`)]
		if !have[name] {
			t.Errorf("main.js runs %s, not in herdr_commands", name)
		}
	}
	recipe := string(appFile(t, "mods/next-move/RECIPE.md"))
	if !strings.Contains(recipe, "layout.resize") || !strings.Contains(recipe, "app.zoom_in") {
		t.Error("RECIPE.md does not name layout.resize and the zoom commands")
	}
}

// Task 7 and 8: the rail scrolls its work entries, World, Theme and Settings sit outside the scroll, the icons-only toggle sizes.
func TestRailStructureAndIcons(t *testing.T) {
	src := modSource(t, "next-move")
	i := strings.Index(src, "  renderRail(cx) {")
	j := strings.Index(src[i:], "\n  // renderSoon")
	if i < 0 || j < 0 {
		t.Fatal("no renderRail")
	}
	body := src[i : i+j]
	for _, need := range []string{"rail-scroll", "rail-fixed", "overflow_y_scrollbar", "znd.rail.icons"} {
		if !strings.Contains(body+src, need) {
			t.Errorf("rail lacks %q", need)
		}
	}
	if strings.Index(body, "rail-fixed") < strings.Index(body, "rail-scroll") {
		t.Error("the fixed group is drawn before the scroll section")
	}
	var sizes map[string]float64
	nodeJSON(t, []string{jsFunc(t, "railWidths")}, `Object.assign({}, ...[railWidths({ rail: 72, rail_icons_only: 48, dock: 400 }, true)].map((a) => ({ railIcons: a.rail, sideIcons: a.side })), ...[railWidths({ rail: 72, rail_icons_only: 48, dock: 400 }, false)].map((a) => ({ rail: a.rail, side: a.side })))`, &sizes)
	if sizes["railIcons"] != 48 || sizes["sideIcons"] != 448 || sizes["rail"] != 72 || sizes["side"] != 472 {
		t.Errorf("rail sizes %v", sizes)
	}
	var r struct {
		Rail []struct{ ID string }
	}
	if err := json.Unmarshal(appFile(t, "mods/next-move/rules.json"), &r); err != nil {
		t.Fatal(err)
	}
	for _, e := range append(r.Rail, struct{ ID string }{"toggle"}) {
		if e.ID == "divider" {
			continue
		}
		b := appFile(t, "mods/next-move/icons/"+e.ID+".svg")
		for _, c := range b {
			if c > 127 {
				t.Errorf("icon %s is not ASCII", e.ID)
				break
			}
		}
		if !strings.Contains(string(b), "<svg") {
			t.Errorf("icon %s is no svg", e.ID)
		}
	}
}

// Task 9: every compact panel hint is the one word-file line.
func TestPanelHintIsOneLine(t *testing.T) {
	// Run B43: all ten mods that draw a compact panel; Burn and the Waits panel call the key press_again.
	keys := map[string]string{"git": "foot_compact", "hub-pass": "foot_compact", "machine": "foot_compact", "plan": "foot_compact",
		"rules": "foot_compact", "run": "foot_compact", "skills": "foot_compact", "znd-files": "foot_compact", "burn": "press_again", "next-move": "press_again"}
	if len(keys) != 10 {
		t.Fatalf("want ten mods, have %d", len(keys))
	}
	for m, k := range keys {
		var r struct {
			Words map[string]string `json:"words"`
		}
		if err := json.Unmarshal(appFile(t, "mods/"+m+"/rules.json"), &r); err != nil {
			t.Fatal(err)
		}
		if r.Words[k] != PressAgain {
			t.Errorf("%s %s = %q", m, k, r.Words[k])
		}
	}
}

// Task 10: the list column helper reads the logical width (window divided by zoom).
func TestListColumnTakesTheLogicalWidth(t *testing.T) {
	src := modSource(t, "next-move")
	if !strings.Contains(src, "listColumnPx(this.base.layout, this.logicalW())") {
		t.Error("the waits list column does not read the logical width")
	}
	if !strings.Contains(src, "logicalW()") {
		t.Error("no logicalW")
	}
}
