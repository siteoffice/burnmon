package statewords

// Run B38, repair round 1: the blind check findings. BurnMon Dev closed is said when the data is not from a fresh
// snapshot, the banner keeps the real cause, the burn line counts every part and the zoom, the unit state line
// leads with needs you and is not cut, and the folded strip has a sentence for empty and error.

import (
	"strings"
	"testing"
)

type repairLine struct {
	State  string `json:"state"`
	Closed string `json:"closed"`
	Cause  string `json:"cause"`
}

func repairLineOf(t *testing.T, expr string) repairLine {
	t.Helper()
	var o repairLine
	nodeJSON(t, burnJS(t, "lineState", "isCollecting"), expr, &o)
	return o
}

// F1: stale snapshot, collector data: the line says BurnMon Dev closed and what to do, in a part that is never cut.
func TestBurnLineSaysClosedWhenTheDataIsNotFromAFreshSnapshot(t *testing.T) {
	o := repairLineOf(t, `lineState(rules, { data: { meter: `+bothBars+` }, source: "collector", err: "" }, 3, Date.parse("2026-12-11T10:01:00Z"))`)
	if o.State != "full" || o.Closed != "BurnMon Dev closed: Start BurnMon Dev for live figures" {
		t.Errorf("collector data: %+v", o)
	}
	o = repairLineOf(t, `lineState(rules, { data: { meter: `+bothBars+` }, source: "file", err: "" }, 3, Date.parse("2026-12-11T10:01:00Z"))`)
	if o.Closed != "" {
		t.Errorf("fresh snapshot must not say closed: %+v", o)
	}
	o = repairLineOf(t, `lineState(rules, { data: null, err: "", collecting: true, lastStartMs: Date.now() }, 0, Date.now())`)
	if o.Closed != "" {
		t.Errorf("loading must not say closed: %+v", o)
	}
}

// F1: the error state keeps the collector's own words as the cause.
func TestBurnLineErrorKeepsTheCause(t *testing.T) {
	o := repairLineOf(t, `lineState(rules, { data: null, err: "znd not found on the PATH" }, 0, Date.now())`)
	if o.State != "error" || o.Cause != "znd not found on the PATH" {
		t.Errorf("%+v", o)
	}
}

func TestBurnLineRenderUsesTheClosedPartAndTheCause(t *testing.T) {
	src := modSource(t, "burn")
	i := strings.Index(src, "renderLine(cx) {")
	j := strings.Index(src, "// renderStrip is the 30 minute strip")
	if i < 0 || j < i {
		t.Fatal("renderLine not found")
	}
	body := src[i:j]
	for _, need := range []string{"view.closed", "view.cause", "lineRoom(", "lineFixedPx("} {
		if !strings.Contains(body, need) {
			t.Errorf("renderLine lacks %s", need)
		}
	}
}

// F3: the room is the logical width (window width over the zoom) less padding and gaps.
func TestBurnLineRoomReadsTheZoom(t *testing.T) {
	var at100, at120, noZoom float64
	js := burnJS(t, "lineRoom")
	nodeJSON(t, js, `lineRoom(rules, 1536, 1)`, &at100)
	nodeJSON(t, js, `lineRoom(rules, 1536, 1.2)`, &at120)
	nodeJSON(t, js, `lineRoom(rules, 1536, 0)`, &noZoom)
	if at100 <= at120 || noZoom != at100 {
		t.Errorf("room at 100%% %v, at 120%% %v, no zoom %v", at100, at120, noZoom)
	}
	if d := at100 - at120; d < 255 || d > 257 {
		t.Errorf("1536 px at 120%% should lose 256 px of room, lost %v", d)
	}
}

// F3: the label, the partial text and the closed part are counted in the fixed width.
func TestBurnLineFixedWidthCountsLabelPartsAndClosed(t *testing.T) {
	var base, withParts, withClosed float64
	js := burnJS(t, "lineFixedPx")
	nodeJSON(t, js, `lineFixedPx(rules, "", "", "")`, &base)
	nodeJSON(t, js, `lineFixedPx(rules, "BURN", "5 h and week: not measured", "")`, &withParts)
	nodeJSON(t, js, `lineFixedPx(rules, "", "", "BurnMon Dev closed: x")`, &withClosed)
	if want := float64((4 + 26) * 7); withParts-base != want {
		t.Errorf("label and parts add %v, want %v", withParts-base, want)
	}
	if want := float64(21 * 7); withClosed-base != want {
		t.Errorf("closed adds %v, want %v", withClosed-base, want)
	}
}

// F2: the banner error keeps its head and takes the what-to-do part from the cause.
func TestBannerErrorTakesTheCauseAsWhatToDo(t *testing.T) {
	o := banner(t, `bannerState(rules, { loaded: true, err: { text: "znd not found on the PATH" }, items: [] }, null, null)`)
	if o.State != "error" || o.Text != "Foreman not reached" || o.Todo != "znd not found on the PATH" {
		t.Errorf("%+v", o)
	}
	o = banner(t, `bannerState(rules, { loaded: true, err: {}, items: [] }, null, null)`)
	if o.Todo != "Start BurnMon, or set foreman_root in burnmon.json" {
		t.Errorf("no cause: %+v", o)
	}
}

// F4: needs you leads the state line, so a cut never hides it.
func TestUnitLineLeadsWithNeedsYou(t *testing.T) {
	var o struct {
		Text  string `json:"text"`
		Token string `json:"token"`
	}
	nodeJSON(t, nextMoveJS(t), `unitLine(rules, ["working", "blocked", "blocked", "done"])`, &o)
	if o.Text != "2 needs you, working, done" || o.Token != "state_needs_you" {
		t.Errorf("%+v", o)
	}
}

// F4: the state line of a unit row wraps in place of a cut (DESIGN never: a cut state word or count).
func TestUnitStateLineIsNotCut(t *testing.T) {
	src := modSource(t, "next-move")
	i := strings.Index(src, "tooltip(line.text)")
	if i < 0 {
		t.Fatal("unit state line not found")
	}
	if strings.Contains(src[i-80:i], "truncate()") {
		t.Error("the state line of a unit row is cut")
	}
}

// F5: the folded strip says empty and error in a cell with the sentence on hover.
func TestFoldedStripHasASentenceForEmptyAndError(t *testing.T) {
	src := modSource(t, "next-move")
	i := strings.Index(src, "renderUnitsFolded(shown, demo, rowOf, view) {")
	if i < 0 {
		t.Fatal("renderUnitsFolded takes no view")
	}
	j := strings.Index(src[i:], "\n  }\n")
	body := src[i : i+j]
	if !strings.Contains(body, "view.text") || !strings.Contains(body, "view.todo") {
		t.Error("the folded strip draws no sentence for empty or error")
	}
	if !strings.Contains(src, "this.renderUnitsFolded(shown, demo, rowOf, view)") {
		t.Error("renderUnits does not pass the view to the folded strip")
	}
}
