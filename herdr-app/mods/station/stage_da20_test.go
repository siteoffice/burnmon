package station

// Run DA, turn DA.20 (plan C:\ZND\10_holding\04_assets\2026-12-07_da_stage_plan.md, sections 8 and 9,
// tests S4 and S5): the view "parts" of the mod station and the scene folder "building-site". No
// JavaScript runs: main.js, rules.json and the scene files are read as source and data.

import (
	"encoding/json"
	"strings"
	"testing"
)

// S4: the view "parts" exists, reads only stage.json of the scene in use, writes nothing and is not
// in the layout. It is for look turns, through a probe pane.
func TestPartsViewReadsOnlyTheStageFile(t *testing.T) {
	src := readFile(t, "main.js")
	if !strings.Contains(src, `case "parts": return this.renderParts(`) {
		t.Fatal(`render() lacks case "parts" that calls renderParts`)
	}
	body := fnBody(t, src, "  renderParts(")
	for _, need := range []string{"stage.json", "words.parts_count", "words.parts_not_stage", "image(", "svg("} {
		if !strings.Contains(body, need) {
			t.Errorf("renderParts lacks %q", need)
		}
	}
	for _, ban := range []string{"zndRun(", "run(", "setShared(", "snapshot", "writeFile"} {
		if strings.Contains(body, ban) {
			t.Errorf("renderParts holds %q: the view only reads stage.json", ban)
		}
	}
	if strings.Contains(readFile(t, "../../layouts/groundwork.json"), `"parts"`) {
		t.Error(`the layout names a view "parts": it is for a probe pane only`)
	}
	r := loadRules(t)
	for _, k := range []string{"parts_count", "parts_not_stage"} {
		if r.Words[k] == "" {
			t.Errorf("rules.json words lacks %q", k)
		}
	}
	if !strings.Contains(r.Words["parts_count"], "{n}") {
		t.Errorf("words.parts_count %q lacks {n}", r.Words["parts_count"])
	}
}

// The parts view draws the masks tinted with the token they are made for, and no colour is typed in
// the function: tokens only.
func TestPartsViewUsesTokensOnly(t *testing.T) {
	body := fnBody(t, readFile(t, "main.js"), "  renderParts(")
	for _, bad := range []string{"#", "rgb(", "rgba("} {
		if strings.Contains(body, bad) {
			t.Errorf("renderParts holds %q: tokens only", bad)
		}
	}
	if !strings.Contains(body, "this.tok(") {
		t.Error("renderParts does not take its colours from this.tok")
	}
}

// S5: scene.json of the building site is a stage scene with the title of the plan, and the folder is
// not listed before the listing gate (turn DA.25).
func TestBuildingSiteSceneIsAStageAndUnlisted(t *testing.T) {
	var sc struct {
		Schema  int    `json:"schema"`
		Name    string `json:"name"`
		Kind    string `json:"kind"`
		Title   string `json:"title"`
		Stage   string `json:"stage"`
		Preview string `json:"preview"`
		Credits []struct {
			Source  string `json:"source"`
			Licence string `json:"licence"`
		} `json:"credits"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "../../scenes/building-site/scene.json")), &sc); err != nil {
		t.Fatal(err)
	}
	if sc.Schema != 0 || sc.Name != "building-site" || sc.Kind != "stage" || sc.Title != "Building site" {
		t.Errorf("scene.json: %+v", sc)
	}
	if sc.Stage != "stage.json" || sc.Preview != "preview.svg" {
		t.Errorf("scene.json stage %q preview %q", sc.Stage, sc.Preview)
	}
	if len(sc.Credits) == 0 || !strings.Contains(sc.Credits[0].Source, "Scene-Site.svg") || sc.Credits[0].Licence == "" {
		t.Errorf("scene.json credits: %+v", sc.Credits)
	}
	var idx struct {
		Scenes []string `json:"scenes"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "../../scenes/index.json")), &idx); err != nil {
		t.Fatal(err)
	}
	for _, n := range idx.Scenes {
		if n == "building-site" {
			t.Error("index.json lists building-site before its listing gate")
		}
	}
}
