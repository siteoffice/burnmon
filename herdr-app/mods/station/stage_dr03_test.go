package station

// Run DR, turn DR.03 (plan C:\ZND\10_holding\04_assets\2026-12-08_dr_plan.md, section 5, tests T7 to
// T10): the engine and the data of the stage scenes. F6 the meter is three one-line texts, F7 the demo
// button reads the stage data, F8 the counts stand once, F9 the name of the site yard. No JavaScript
// runs: main.js and the scene files are read as source.

import (
	"encoding/json"
	"strings"
	"testing"
)

const drYard = "../../scenes/orbital-yard"

// T7 (F6): the meter board has a short sub line in the data, and the look branch of stageBuild draws
// the title, the value and one sub line, each on one line, never split in two.
func TestDR03MeterIsThreeOneLineTexts(t *testing.T) {
	for _, dir := range []string{dnScene, drYard} {
		var s struct {
			Meter struct {
				SubShort string `json:"sub_short"`
			}
		}
		if err := json.Unmarshal([]byte(readFile(t, dir+"/stage.json")), &s); err != nil {
			t.Fatal(err)
		}
		if s.Meter.SubShort != "last 5 min" {
			t.Errorf("%s: meter.sub_short = %q, want %q", dir, s.Meter.SubShort, "last 5 min")
		}
	}
	build := fnBodyFn(t, stageSrc(t), "function stageBuild(")
	a := strings.Index(build, "if (ST && ST.meter) {")
	b := strings.Index(build, "} else {\n    txt({ x: M.x")
	if a < 0 || b < a {
		t.Fatal("stageBuild lost the look branch of the meter")
	}
	branch := build[a:b]
	for _, need := range []string{"PM.label_y", "PM.value_y", "subOne", "M.sub_short"} {
		if !strings.Contains(branch, need) {
			t.Errorf("the look branch of the meter lacks %s", need)
		}
	}
	for _, bad := range []string{"stageSplit(", "subLines"} {
		if strings.Contains(branch, bad) {
			t.Errorf("the look branch of the meter must not split the sub line (%s)", bad)
		}
	}
}

// T8 (F7): a scene card shows "Preview with demo agents" when the data has a demo, read from the stage
// file (demo.artboard) or from the kind place. No scene name stands in the loader or the picker.
func TestDR03DemoButtonReadsTheStageData(t *testing.T) {
	src := readFile(t, "main.js")
	load := fnBody(t, src, "  async loadThemes() {")
	if !strings.Contains(load, "st.demo.artboard") || !strings.Contains(load, "demo:") {
		t.Error("loadThemes must set a card flag demo from the stage file's demo.artboard")
	}
	pick := fnBody(t, src, "  renderThemes(")
	if strings.Contains(pick, `t.kind === "place"`) {
		t.Error("the demo button must not depend on the kind place alone")
	}
	if !strings.Contains(pick, "selScene.demo") {
		t.Error("the demo button must follow the card flag demo of the selected scene")
	}
	for _, name := range []string{"building-site", "orbital-yard", "site-place"} {
		if strings.Contains(load, name) || strings.Contains(pick, name) {
			t.Errorf("a scene name (%s) stands in the loader or the picker", name)
		}
	}
	for _, dir := range []string{dnScene, drYard} {
		var s struct{ Demo map[string]json.RawMessage }
		if err := json.Unmarshal([]byte(readFile(t, dir+"/stage.json")), &s); err != nil {
			t.Fatal(err)
		}
		if _, ok := s.Demo["artboard"]; !ok {
			t.Errorf("%s: stage.json has no demo.artboard", dir)
		}
	}
}

// T9 (F8): a stage whose texts hold the source counts for the light in use draws the counts there; the
// world bar then shows the title and the button only. The night of the building site has them, its day
// and the orbital yard have not.
func TestDR03CountsStandOnce(t *testing.T) {
	src := stageSrc(t)
	fn := fnBodyFn(t, src, "function stageFilmHasCounts(")
	for _, need := range []string{`"counts"`, "S.texts", "light"} {
		if !strings.Contains(fn, need) {
			t.Errorf("stageFilmHasCounts lacks %s", need)
		}
	}
	bar := fnBody(t, readFile(t, "main.js"), "  renderStageBar() {")
	if !strings.Contains(bar, "stageFilmHasCounts(") || !strings.Contains(bar, "this.stageLight") {
		t.Error("renderStageBar must ask stageFilmHasCounts for the light in use")
	}
	type text struct{ Set, Source string }
	has := func(dir, light string) bool {
		var s struct{ Texts []text }
		if err := json.Unmarshal([]byte(readFile(t, dir+"/stage.json")), &s); err != nil {
			t.Fatal(err)
		}
		for _, x := range s.Texts {
			if x.Source == "counts" && (x.Set == "" || x.Set == light) {
				return true
			}
		}
		return false
	}
	if !has(dnScene, "night") || has(dnScene, "day") || has(drYard, "day") {
		t.Error("the film counts stand at night of the building site only")
	}
}

// T10 (F9): the picker says "Site yard" for the place, so "Building site" and "Site" are not two names
// for one thing. Only the title changes.
func TestDR03SiteYardTitle(t *testing.T) {
	var s struct {
		Name, Title, Kind string
	}
	if err := json.Unmarshal([]byte(readFile(t, "../../scenes/site-place/scene.json")), &s); err != nil {
		t.Fatal(err)
	}
	if s.Title != "Site yard" || s.Name != "site-place" || s.Kind != "place" {
		t.Errorf("site-place scene = %+v, want title %q with name and kind unchanged", s, "Site yard")
	}
}
