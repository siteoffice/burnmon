package station

// Run DA2, turn DA.25 (repair of R-B1 and R-B2 of the second diff in
// C:\ZND\10_holding\04_assets\2026-12-07_da_site_diff.md). No JavaScript runs: main.js is read as source and
// stage.json as data, as in stage_da23_test.go.

import (
	"encoding/json"
	"strings"
	"testing"
)

// R-B1: a bubble never covers a figure of another agent. The engine keeps a box for every figure and
// moves a bubble that meets one: sideways while its pointer stays inside, else down or up.
func TestStageBubbleClearsFigures(t *testing.T) {
	js := stageSrc(t)
	at := strings.Index(js, "// bubbles on top")
	if at < 0 {
		t.Fatal("no '// bubbles on top' section")
	}
	sec := js[at:]
	sec = sec[:strings.Index(sec, "// the signal")]
	for _, need := range []string{"figBoxes", "own", "cands"} {
		if !strings.Contains(sec, need) {
			t.Errorf("the bubble section lacks %q", need)
		}
	}
	if !strings.Contains(js, "figBoxes.push(") {
		t.Error("agent() does not keep the box of its figure")
	}
}

// R-B1: the "+N" chip of a full floor stays off the front layers (the brick pile) and is an obstacle too.
func TestStageMoreChipClearsFrontLayers(t *testing.T) {
	js := stageSrc(t)
	at := strings.Index(js, "SL.more_words")
	if at < 0 {
		t.Fatal("no more_words use")
	}
	sec := js[at-400 : at+700]
	for _, need := range []string{"front", "figBoxes"} {
		if !strings.Contains(sec, need) {
			t.Errorf("the +N chip code lacks %q", need)
		}
	}
}

// R-B2: No.Far's line sits below him on the street, so it covers no truck, no hut and no worker.
func TestStageNoFarSaysBelowHim(t *testing.T) {
	var s struct {
		Nofar struct {
			H   float64
			Say struct{ Dy float64 }
		}
	}
	if err := json.Unmarshal([]byte(readFile(t, "../../scenes/building-site/stage.json")), &s); err != nil {
		t.Fatal(err)
	}
	if s.Nofar.Say.Dy < s.Nofar.H {
		t.Errorf("nofar.say.dy %v is above his feet line %v: the line covers the things behind him", s.Nofar.Say.Dy, s.Nofar.H)
	}
}
