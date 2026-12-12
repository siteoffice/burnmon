package statewords

// Run B37, repair round 1 (blind check findings F1 to F4, F6, F8, F9): the rail icons name their mod folder, the fold
// and rail sides start unknown, every full view reads the logical width, the zoom wheel sits on every root of the
// cockpit, and the zoom range comes from the token file.

import (
	"encoding/json"
	"strings"
	"testing"
)

var fullViewMods = []string{"burn", "git", "hub-pass", "machine", "plan", "rules", "run", "skills", "znd-files"}

// F1: svg() paths resolve against the app root, so the rail icons name mods/next-move/icons.
func TestRailIconPathNamesTheModFolder(t *testing.T) {
	src := modSource(t, "next-move")
	if strings.Contains(src, `svg("icons/`) {
		t.Error(`next-move draws svg("icons/...), a folder that does not exist at the app root`)
	}
	if strings.Count(src, `svg("mods/next-move/icons/`) < 2 {
		t.Error("the rail entry and the toggle must both draw svg(\"mods/next-move/icons/...\")")
	}
}

// F4: the first frame sends one resize because the side starts unknown.
func TestFoldAndRailSidesStartUnknown(t *testing.T) {
	src := modSource(t, "next-move")
	for _, need := range []string{`this.foldSide = "";`, `this.railSide = "";`} {
		if !strings.Contains(src, need) {
			t.Errorf("next-move does not start with %s", need)
		}
	}
	var got []string
	nodeJSON(t, []string{jsFunc(t, "foldPx"), jsFunc(t, "foldCrossing")},
		`[foldCrossing(foldPx({units:190,units_folded:48}, 1400, 1152, 1), ""), foldCrossing(foldPx({units:190,units_folded:48}, 1400, 1920, 1), ""), foldCrossing(foldPx({units:190,units_folded:48}, 1400, 1920, 1), "wide")]`, &got)
	if len(got) != 3 || got[0] != "folded" || got[1] != "wide" || got[2] != "" {
		t.Errorf("fold crossing from an unknown side: got %v", got)
	}
}

// F2: every full view sizes its list column from the window width divided by the zoom.
func TestEveryFullViewReadsTheLogicalWidth(t *testing.T) {
	for _, m := range fullViewMods {
		if m == "plan" {
			continue // run B42: the Plan grid fills the body, it has no list column
		}
		src := modSource(t, m)
		if strings.Contains(src, "listColumnPx(this.base.layout, this.winW)") {
			t.Errorf("%s sizes the list column from the pane width, not the logical window width", m)
		}
		if !strings.Contains(src, "listColumnPx(this.base.layout, logicalWidth(window, settings, this.winW))") {
			t.Errorf("%s does not read logicalWidth(window, settings, ...) for the list column", m)
		}
		if !strings.Contains(src, "settings") || !strings.Contains(strings.SplitN(src, "from \"herdr\"", 2)[0], "settings") {
			t.Errorf("%s does not import settings from herdr", m)
		}
	}
	var got []float64
	nodeJSON(t, []string{helperBlock(t, "next-move")},
		`[logicalWidth({viewport_size: () => ({width: 1536})}, () => ({zoom: 1.2}), 0), logicalWidth({viewport_size: () => ({width: 0})}, () => ({zoom: 1}), 900), logicalWidth({viewport_size: () => { throw new Error("x"); }}, () => ({}), 800), logicalWidth({viewport_size: () => ({width: 1000})}, () => { throw new Error("y"); }, 0)]`, &got)
	want := []float64{1280, 900, 800, 1000}
	for i := range want {
		if len(got) != 4 || got[i] < want[i]-0.01 || got[i] > want[i]+0.01 {
			t.Fatalf("logicalWidth: got %v, want %v", got, want)
		}
	}
}

// F3: Ctrl plus wheel zooms from every root of the cockpit, not only the units and the rail.
func TestZoomWheelSitsOnEveryRoot(t *testing.T) {
	for _, m := range fullViewMods {
		src := modSource(t, m)
		if !strings.Contains(src, ".on_scroll_wheel((e, cx) => { if (parts.onWheel) parts.onWheel(e, cx); })") {
			t.Errorf("%s: the full view root has no zoom wheel handler", m)
		}
		if !strings.Contains(src, "onWheel: zoomWheelHandler(settings, this.base.zoom, run)") {
			t.Errorf("%s: the full view does not pass onWheel", m)
		}
	}
	panels := map[string]string{"burn": "burn-panel", "git": "git-panel", "hub-pass": "hub-panel", "machine": "machine-panel", "plan": "plan-panel",
		"rules": "rules-panel", "run": "run-panel", "skills": "skills-panel", "znd-files": "files-panel", "znd-settings": "settings-root", "station": "station-root"}
	for m, id := range panels {
		src := modSource(t, m)
		i := strings.Index(src, `id("`+id+`")`)
		if i < 0 {
			t.Errorf("%s: no element %s", m, id)
			continue
		}
		end := i + 200
		if end > len(src) {
			end = len(src)
		}
		if !strings.Contains(src[i:end], "zoomWheelHandler(settings, this.base.zoom, run)") {
			t.Errorf("%s: %s has no zoom wheel handler", m, id)
		}
	}
	nm := modSource(t, "next-move")
	if strings.Count(nm, "this.zoomWheel()") != 1 {
		t.Errorf("next-move attaches the wheel handler %d times, want once, on the root of render()", strings.Count(nm, "this.zoomWheel()"))
	}
}

// F6: the clamp comes from the zoom block of the token file; BASE_ZOOM is its fallback and equals it.
func TestZoomRangeComesFromTheTokenFile(t *testing.T) {
	var tf struct {
		Zoom map[string]float64 `json:"zoom"`
	}
	if err := json.Unmarshal(appFile(t, "tokens/znd.json"), &tf); err != nil {
		t.Fatal(err)
	}
	var base map[string]float64
	nodeJSON(t, []string{helperBlock(t, "next-move")}, `BASE_ZOOM`, &base)
	for _, k := range []string{"min", "max", "step"} {
		if base[k] != tf.Zoom[k] {
			t.Errorf("BASE_ZOOM %s = %v, token file %v", k, base[k], tf.Zoom[k])
		}
	}
	var got []string
	nodeJSON(t, []string{helperBlock(t, "next-move")},
		`[zoomStepCommand(1, true, 1, {min: 80, max: 150}), zoomStepCommand(1, true, 1.5, {min: 80, max: 150}), zoomStepCommand(-1, true, 0.8, {min: 80, max: 150}), zoomStepCommand(-1, true, 0.9, {min: 90, max: 150}), zoomStepCommand(1, false, 1, {min: 80, max: 150}), zoomStepCommand(1, true, 1.2, {min: 80, max: 120})]`, &got)
	want := []string{"app.zoom_in", "", "", "", "", ""}
	for i := range want {
		if len(got) != len(want) || got[i] != want[i] {
			t.Fatalf("zoomStepCommand: got %q, want %q", got, want)
		}
	}
	if strings.Contains(modSource(t, "next-move"), "1.5 - 0.001") {
		t.Error("next-move still has the zoom range in code")
	}
}

// F8 and F9: the rail toggle runs on Enter and Space; a rail with no divider keeps every entry once.
func TestRailToggleKeyboardAndMissingDivider(t *testing.T) {
	src := modSource(t, "next-move")
	i := strings.Index(src, `id("rail-toggle")`)
	j := strings.Index(src, `svg("mods/next-move/icons/toggle.svg")`)
	if i < 0 || j < i || !strings.Contains(src[i:j], "on_key_down") {
		t.Error("the rail toggle has no on_key_down for Enter and Space")
	}
	if !strings.Contains(src, "cut < 0") {
		t.Error("the rail split has no guard for a missing divider")
	}
}
