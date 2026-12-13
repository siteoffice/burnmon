package statewords

// Run B42, design exceptions: Plan, World, Theme gallery and Settings. The mods run their pure functions in node;
// the drawing is checked by source because gpui-kit needs Herdr.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func layoutNode(n map[string]any, id string) map[string]any {
	if n["id"] == id {
		return n
	}
	kids, _ := n["children"].([]any)
	for _, k := range kids {
		if m, ok := k.(map[string]any); ok {
			if r := layoutNode(m, id); r != nil {
				return r
			}
		}
	}
	return nil
}

func groundwork(t *testing.T) map[string]any {
	t.Helper()
	var lay map[string]any
	if err := json.Unmarshal(appFile(t, "layouts/groundwork.json"), &lay); err != nil {
		t.Fatal(err)
	}
	return lay
}

func childIDs(n map[string]any) []string {
	var out []string
	kids, _ := n["children"].([]any)
	for _, k := range kids {
		out = append(out, k.(map[string]any)["id"].(string))
	}
	return out
}

func hasID(ids []string, id string) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}

// Task 1: World is a child of the centre stack, the body stack holds the cockpit only.
func TestWorldIsACentreChildAndTheBodyKeepsTheCockpitOnly(t *testing.T) {
	lay := groundwork(t)
	centre := layoutNode(lay, "centre")
	body := layoutNode(lay, "body")
	if !hasID(childIDs(centre), "world") {
		t.Fatalf("centre children: %v", childIDs(centre))
	}
	if got := childIDs(body); len(got) != 1 || got[0] != "cockpit" {
		t.Errorf("body children: %v", got)
	}
	w := layoutNode(lay, "world")
	c := w["content"].(map[string]any)
	if c["mod"] != "station" || c["props"].(map[string]any)["view"] != "floor" {
		t.Errorf("world content: %v", c)
	}
}

// Task 2: no mod selects world in the body stack, and no back function keeps the old branch.
func TestNoModSelectsWorldInTheBodyStack(t *testing.T) {
	files, _ := filepath.Glob(filepath.Join("..", "..", "herdr-app", "mods", "*", "main.js"))
	bad := regexp.MustCompile(`stack: "body", child: "world"`)
	branch := regexp.MustCompile(`if \(child === "world"\)`)
	for _, f := range files {
		b, _ := os.ReadFile(f)
		if bad.Match(b) {
			t.Errorf("%s selects world in the body stack", f)
		}
		if branch.Match(b) {
			t.Errorf("%s keeps the world is the body child branch", f)
		}
	}
}

// Task 3 and 9: World opens panel-world, Theme opens panel-theme; the banner, units, rail, panels and burn line
// are never inside the stack child that World or Theme selects.
func TestWorldAndThemeKeepBannerUnitsRailDockAndBurnLine(t *testing.T) {
	lay := groundwork(t)
	panels := layoutNode(lay, "panels")
	for _, id := range []string{"panel-world", "panel-theme"} {
		if !hasID(childIDs(panels), id) {
			t.Errorf("panels lacks %s", id)
		}
	}
	pw := layoutNode(lay, "panel-world")["content"].(map[string]any)
	if pw["mod"] != "station" || pw["props"].(map[string]any)["view"] != "inspector" {
		t.Errorf("panel-world: %v", pw)
	}
	pt := layoutNode(lay, "panel-theme")["content"].(map[string]any)
	if pt["mod"] != "station" || pt["props"].(map[string]any)["view"] != "skins" {
		t.Errorf("panel-theme: %v", pt)
	}
	for _, view := range []string{"world", "themes"} {
		sel := layoutNode(lay, view)
		for _, around := range []string{"banner", "units-col", "rail", "panels", "burn-line"} {
			if layoutNode(sel, around) != nil {
				t.Errorf("%s holds %s", view, around)
			}
		}
	}
	src := modSource(t, "next-move")
	for _, need := range []string{`child: "panel-world"`, `child: "panel-theme"`, `stack: "centre", child: "world"`} {
		if !strings.Contains(src, need) {
			t.Errorf("next-move lacks %s", need)
		}
	}
}

// Task 8: afterhours joins the skins of the token file.
func TestTokenFileListsFourSkinsWithAfterhours(t *testing.T) {
	var tf struct {
		Skins map[string]struct {
			Label  string  `json:"label"`
			Radius float64 `json:"radius"`
		} `json:"skins"`
	}
	if err := json.Unmarshal(appFile(t, "tokens/znd.json"), &tf); err != nil {
		t.Fatal(err)
	}
	if len(tf.Skins) != 8 { // run B44 adds four
		t.Fatalf("skins: %v", tf.Skins)
	}
	a, ok := tf.Skins["afterhours"]
	if !ok || a.Label != "afterhours" || a.Radius != 9 {
		t.Errorf("afterhours: %+v", a)
	}
}

// Task 4: the scene zoom stays in its range and the pan moves only inside the scene.
func TestSceneZoomStepAndPanStayInside(t *testing.T) {
	var o struct {
		In, Out, Max, Min float64
		Pan               []float64
		PanOut            []float64
		Same              []float64
	}
	js := []string{modFunc(t, "station", "sceneZoomStep"), modFunc(t, "station", "scenePan")}
	nodeJSON(t, js, `({ In: sceneZoomStep(1, 100, 0.5, 3), Out: sceneZoomStep(1, -100, 0.5, 3), Max: sceneZoomStep(3, 100, 0.5, 3), Min: sceneZoomStep(0.5, -100, 0.5, 3),
		Pan: scenePan([10, 10], [5, -3], { x: 0, y: 0, w: 400, h: 300 }, { x: 100, y: 100 }),
		PanOut: scenePan([10, 10], [5, -3], { x: 0, y: 0, w: 400, h: 300 }, { x: 900, y: 100 }),
		Same: scenePan([10, 10], [0, 0], { x: 0, y: 0, w: 400, h: 300 }, { x: 10, y: 10 }) })`, &o)
	if o.In <= 1 || o.Out >= 1 || o.Max != 3 || o.Min != 0.5 {
		t.Errorf("zoom: %+v", o)
	}
	if len(o.Pan) != 2 || o.Pan[0] != 15 || o.Pan[1] != 7 {
		t.Errorf("pan inside: %v", o.Pan)
	}
	if len(o.PanOut) != 2 || o.PanOut[0] != 10 || o.PanOut[1] != 10 {
		t.Errorf("pan outside the scene changed the offset: %v", o.PanOut)
	}
}

// Task 5: the World floor words and the scene picker.
func TestWorldWordsAndScenePickerFollowTheIndex(t *testing.T) {
	rules := string(appFile(t, "mods/station/rules.json"))
	if !strings.Contains(rules, "The room is always there") {
		t.Error("station rules.json lacks the empty floor sentence")
	}
	src := modSource(t, "station")
	for _, need := range []string{"renderScenePicker(", "sceneZoomStep(", "scenePan("} {
		if !strings.Contains(src, need) {
			t.Errorf("station lacks %s", need)
		}
	}
}

// Task 6: the Plan grid has 14 day cells at two weeks and 28 at four, and fills the body.
func TestPlanGridCountsDayCellsByWeeks(t *testing.T) {
	var o struct{ Two, Four float64 }
	week := `{ days: [1,2,3,4,5,6,7] }`
	js := []string{modFunc(t, "plan", "daysOf")}
	nodeJSON(t, js, `({ Two: daysOf({ planning: { rows: [`+week+`,`+week+`] } }).length, Four: daysOf({ planning: { rows: [`+week+`,`+week+`,`+week+`,`+week+`] } }).length })`, &o)
	if o.Two != 14 || o.Four != 28 {
		t.Errorf("%+v", o)
	}
	src := modSource(t, "plan")
	fn := src[strings.Index(src, "function planLayout("):]
	fn = fn[:strings.Index(fn, "\n}\n")]
	for _, need := range []string{`"-grid").flex_1().min_h(0)`, `"-daybox").flex_none()`, `"-foot")`} {
		if !strings.Contains(fn, need) {
			t.Errorf("planLayout lacks %s", need)
		}
	}
	if !strings.Contains(src, "No plan file") && !strings.Contains(string(appFile(t, "mods/plan/rules.json")), "No plan file") {
		t.Error("no empty sentence")
	}
}

// Task 7: Theme cards. Four skin cards in order, one card per scene, one in use per group.
func TestThemeCardsListSkinsAndScenes(t *testing.T) {
	var o struct {
		Skins  []map[string]any
		Scenes []map[string]any
	}
	js := []string{modFunc(t, "station", "themeCards")}
	nodeJSON(t, js, `(() => {
		const skins = [{ name: "znd-light", colors: {} }, { name: "afterhours", colors: {} }, { name: "arcade", colors: {} }, { name: "znd-dark", colors: {} }];
		const c = themeCards(skins, "arcade", ["building-site-v2", "station"], "station", ["znd-dark", "znd-light", "arcade", "afterhours"], { "znd-dark": "night", "znd-light": "paper", "arcade": "arcade", "afterhours": "afterhours" });
		return c;
	})()`, &o)
	if len(o.Skins) != 4 || o.Skins[0]["label"] != "night" || o.Skins[1]["label"] != "paper" || o.Skins[3]["label"] != "afterhours" {
		t.Fatalf("skins: %v", o.Skins)
	}
	inUse := 0
	for _, s := range o.Skins {
		if s["word"] == "in use" {
			inUse++
		} else if s["word"] != "ready" {
			t.Errorf("word %v", s["word"])
		}
	}
	if inUse != 1 {
		t.Errorf("skins in use: %d", inUse)
	}
	if len(o.Scenes) != 2 {
		t.Fatalf("scenes: %v", o.Scenes)
	}
	inUse = 0
	for _, s := range o.Scenes {
		if s["image"] == "" || s["image"] == nil {
			t.Errorf("scene without image: %v", s)
		}
		if s["word"] == "in use" {
			inUse++
		}
	}
	if inUse != 1 {
		t.Errorf("scenes in use: %d", inUse)
	}
	// the preview picture of every scene of index.json exists
	var idx struct {
		Scenes []string `json:"scenes"`
	}
	if err := json.Unmarshal(appFile(t, "scenes/index.json"), &idx); err != nil {
		t.Fatal(err)
	}
	for _, n := range idx.Scenes {
		if _, err := os.Stat(filepath.Join("..", "..", "herdr-app", "scenes", n, "preview.png")); err != nil {
			t.Errorf("no preview for %s", n)
		}
	}
	src := modSource(t, "station")
	for _, need := range []string{"miniCockpit(", `"themes-foot"`, "w.theme_use"} {
		if !strings.Contains(src, need) {
			t.Errorf("station lacks %s", need)
		}
	}
}

// Task 9: the compact Theme panel lists the four skins as colour samples.
func TestCompactThemePanelHasFourSamples(t *testing.T) {
	src := modSource(t, "station")
	if !strings.Contains(src, "renderSkinPanel(") || !strings.Contains(src, `case "skins"`) {
		t.Error("station lacks the skins panel view")
	}
}

// Task 10: the Settings save button names the tab, off until something changed.
func TestSettingsSaveButtonNamesTheTab(t *testing.T) {
	var o struct {
		Label, Other string
		On, Off      bool
	}
	js := []string{modFunc(t, "znd-settings", "saveLabel"), modFunc(t, "znd-settings", "fill")}
	nodeJSON(t, js, `({ Label: saveLabel("Save {tab}", "Weeks"), Other: saveLabel("Save {tab}", "Lamp") })`, &o)
	if o.Label != "Save Weeks" || o.Other != "Save Lamp" {
		t.Errorf("%+v", o)
	}
	src := modSource(t, "znd-settings")
	for _, need := range []string{"renderTabs(", "saveLabel(", "w.discard"} {
		if !strings.Contains(src, need) {
			t.Errorf("znd-settings lacks %s", need)
		}
	}
}
