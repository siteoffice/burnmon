package station

// Run DN, turn DN.18 (repair of the section "Last look" of
// C:\ZND\10_holding\04_assets\2026-12-07_dn_site_diff.md): L1, image and mask elements keep a stable id
// across a build, so a switch of cast or light reuses them; P2, the text on a wait plate is a scene colour;
// P7, the meter keeps the window of its cost figure. No JavaScript runs: main.js is read as source.

import (
	"encoding/json"
	"strings"
	"testing"
)

// L1: every image and mask element carries an id built from its part and place, never random.
func TestDN18ImageElementsHaveStableIds(t *testing.T) {
	src := readFile(t, "main.js")
	img := fnBodyFn(t, src, "  placeImage(it, s) {")
	if !strings.Contains(img, "stageElId(") {
		t.Error("placeImage must give its box a stable id through stageElId")
	}
	item := fnBodyFn(t, src, "  placeItem(it, s) {")
	if !strings.Contains(item, `case "mask": return div().id(stageElId(`) {
		t.Error("the mask box must carry a stable id through stageElId")
	}
	fn := fnBodyFn(t, src, "function stageElId(")
	for _, bad := range []string{"Math.random", "Date.now"} {
		if strings.Contains(fn, bad) {
			t.Errorf("stageElId must be pure, found %s", bad)
		}
	}
	for _, need := range []string{"it.part", "it.x", "it.y"} {
		if !strings.Contains(fn, need) {
			t.Errorf("stageElId must use %s", need)
		}
	}
}

// P2: the text of a filled wait sign and of the lamp plate is a colour of the scene file, not a token that
// turns dark in a dark theme. Both scenes name it; the engine prefers it over the token.
func TestDN18WaitPlateTextIsASceneColour(t *testing.T) {
	for _, dir := range []string{dnScene, "../../scenes/orbital-yard"} {
		var s struct {
			Sign struct {
				TextNeedsCol string `json:"text_needs_col"`
			}
			Signal struct {
				Text struct {
					PlateTextCol string `json:"plate_text_col"`
				}
			}
		}
		if err := json.Unmarshal([]byte(readFile(t, dir+"/stage.json")), &s); err != nil {
			t.Fatal(err)
		}
		if s.Sign.TextNeedsCol == "" {
			t.Errorf("%s: sign.text_needs_col is missing", dir)
		}
		if s.Signal.Text.PlateTextCol == "" {
			t.Errorf("%s: signal.text.plate_text_col is missing", dir)
		}
	}
	fn := fnBodyFn(t, stageSrc(t), "function stageBuild(")
	if !strings.Contains(fn, "G.text_needs_col") || !strings.Contains(fn, "G.text.plate_text_col") {
		t.Error("stageBuild must use text_needs_col and plate_text_col when the scene names them")
	}
}

// P7: with a measured cost the meter's second line starts with the window of the figure.
func TestDN18MeterKeepsTheWindow(t *testing.T) {
	var s struct{ Meter struct{ Window string } }
	if err := json.Unmarshal([]byte(readFile(t, dnScene+"/stage.json")), &s); err != nil {
		t.Fatal(err)
	}
	if s.Meter.Window != "last 5 min" {
		t.Errorf("meter.window = %q, the burn line says %q", s.Meter.Window, "last 5 min")
	}
	fn := fnBodyFn(t, stageSrc(t), "function stageBuild(")
	if !strings.Contains(fn, "M.window") {
		t.Error("stageBuild must put M.window before the sub line when the cast has a measured value")
	}
}
