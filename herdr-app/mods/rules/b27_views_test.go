package rulespanel

// Run B27, turn B27.2 (second run), scope steps 1 to 4: every full view draws through fullLayout (head row,
// body, foot strip, scrolling inside the list and the detail), and every full view is on the grid.
// Source checks on the real main.js and rules.json of each mod.

import (
	"encoding/json"
	"strings"
	"testing"
)

// fullViews: the full view of each mod and the method that draws it.
var fullViews = []struct{ mod, method string }{
	{"git", "renderFull"},
	{"git", "renderReview"},
	{"burn", "renderBurn"},
	{"znd-files", "renderFull"},
	{"rules", "renderFull"},
	{"plan", "renderFull"},
	{"hub-pass", "renderFull"},
	{"run", "renderFull"},
	{"skills", "renderFull"},
	{"machine", "renderFull"},
	{"next-move", "renderWaits"},
}

func TestEveryFullViewDrawsThroughFullLayout(t *testing.T) {
	for _, v := range fullViews {
		v := v
		t.Run(v.mod+"."+v.method, func(t *testing.T) {
			src := readFile(t, "../"+v.mod+"/main.js")
			body := methodSource(t, src, v.method)
			layout := "fullLayout("
			if v.mod == "plan" {
				layout = "planLayout(" // flagged exception, run B42: the grid fills the body
			}
			if !strings.Contains(body, layout) {
				t.Errorf("%s.%s does not draw through %s", v.mod, v.method, layout)
			}
			if strings.Contains(body, "overflow_y_scrollbar") {
				t.Errorf("%s.%s scrolls with overflow_y_scrollbar: the layout scrolls the list and the detail, both ways", v.mod, v.method)
			}
		})
	}
}

// The layout needs the foot strip height, the detail width and the one muted line of an empty strip from
// rules.json of the mod, in grid terms.
func TestEveryFullViewModHasLayoutNumbers(t *testing.T) {
	seen := map[string]bool{}
	for _, v := range fullViews {
		if seen[v.mod] {
			continue
		}
		seen[v.mod] = true
		var rj struct {
			Grid struct {
				Row int `json:"row"`
				Gap int `json:"gap"`
			} `json:"grid"`
			FootRows int               `json:"foot_rows"`
			Words    map[string]string `json:"words"`
			// next-move keeps its words at the top of rules.json: its empty strip line is empty_strip.
			EmptyStrip string `json:"empty_strip"`
		}
		if err := json.Unmarshal([]byte(readFile(t, "../"+v.mod+"/rules.json")), &rj); err != nil {
			t.Fatalf("%s rules.json: %v", v.mod, err)
		}
		minFoot := 6
		if v.mod == "plan" {
			minFoot = 2
		}
		if rj.FootRows < minFoot {
			t.Errorf("%s: foot_rows %d, want at least 6", v.mod, rj.FootRows)
		}
		if rj.Grid.Gap == 0 {
			t.Errorf("%s: grid gap is missing", v.mod)
		}
		if rj.Words["foot_empty"] == "" && rj.EmptyStrip == "" {
			t.Errorf("%s: words.foot_empty is missing (the one muted line of an empty foot strip)", v.mod)
		}
		if rj.Grid.Row != 22 || rj.Grid.Gap != 8 {
			t.Errorf("%s: grid row %d gap %d, want 22 and 8", v.mod, rj.Grid.Row, rj.Grid.Gap)
		}
	}
}

// Grid: the foot strip of a full view is footRows whole grid rows, so its height is a multiple of 22. The
// layout function does that; here every view must pass footRows and the grid from its own rules.json.
func TestEveryFullViewPassesGridAndFootRows(t *testing.T) {
	for _, v := range fullViews {
		v := v
		t.Run(v.mod+"."+v.method, func(t *testing.T) {
			body := methodSource(t, readFile(t, "../"+v.mod+"/main.js"), v.method)
			wants := []string{"r.grid", "footRows:", "listPx:", "footEmpty:"}
			if v.mod == "plan" {
				wants = []string{"r.grid", "footRows:", "dayRows:", "footEmpty:"}
			}
			for _, want := range wants {
				if !strings.Contains(body, want) {
					t.Errorf("%s.%s lacks %s in its fullLayout call", v.mod, v.method, want)
				}
			}
		})
	}
}

// Every full view keeps the head row first: Back is the first child of the head.
func TestEveryFullViewHeadStartsWithBack(t *testing.T) {
	for _, v := range fullViews {
		v := v
		t.Run(v.mod+"."+v.method, func(t *testing.T) {
			body := methodSource(t, readFile(t, "../"+v.mod+"/main.js"), v.method)
			i := strings.Index(body, "const head")
			if i < 0 {
				i = strings.Index(body, "head:")
			}
			if i < 0 {
				t.Fatalf("%s.%s has no head row", v.mod, v.method)
			}
			j := strings.Index(body[i:], "back")
			if j < 0 || j > 400 {
				t.Errorf("%s.%s: the head row does not start with the Back button", v.mod, v.method)
			}
		})
	}
}

// The three compact panels of the cockpit picture: Review, Plan and Pass each have a compact method and a
// panel block in the layout that holds it, and a rail child for it.
func TestReviewPlanPassHaveCompactPanels(t *testing.T) {
	cases := []struct{ mod, rail, block string }{
		{"git", "review", "panel-review"},
		{"plan", "plan", "panel-plan"},
		{"hub-pass", "pass", "panel-pass"},
		{"run", "run", "panel-run"},
	}
	var layout map[string]interface{}
	if err := json.Unmarshal([]byte(readFile(t, "../../layouts/groundwork.json")), &layout); err != nil {
		t.Fatal(err)
	}
	flat := readFile(t, "../../layouts/groundwork.json")
	for _, c := range cases {
		if !strings.Contains(flat, `"`+c.block+`"`) {
			t.Errorf("layouts\\groundwork.json has no block %s", c.block)
		}
		src := readFile(t, "../"+c.mod+"/main.js")
		if !strings.Contains(src, "\n  renderCompact") && !strings.Contains(src, "\n  renderReviewCompact") {
			t.Errorf("%s has no compact method", c.mod)
		}
	}
}

// A mod that calls props() must import it from "herdr": `herdr-app check` fails with "props is not defined"
// at init otherwise (found at the check of turn B27.2, Plan and Pass).
func TestEveryModThatCallsPropsImportsIt(t *testing.T) {
	for _, m := range []string{"git", "burn", "znd-files", "rules", "plan", "hub-pass", "run", "next-move", "skills", "machine"} {
		src := readFile(t, "../"+m+"/main.js")
		if !strings.Contains(src, "props()") {
			continue
		}
		imp := ""
		for _, line := range strings.Split(src, "\n") {
			if strings.HasPrefix(line, "import {") && strings.Contains(line, `from "herdr"`) {
				imp = line
			}
		}
		if !strings.Contains(imp, " props,") && !strings.Contains(imp, " props ") {
			t.Errorf("%s calls props() but its import from herdr lacks props: %s", m, imp)
		}
	}
}
