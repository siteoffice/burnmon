package burn

// Night chain A2, turn N3.1: the 30 minute burn strip on the burn line.
// Same method as mod_test.go: data checks, source checks, small Go models of the
// rules. No JavaScript is executed.

import (
	"encoding/json"
	"strings"
	"testing"
)

type stripRules struct {
	Strip struct {
		Bars      int `json:"bars"`
		BarPX     int `json:"bar_px"`
		GapPX     int `json:"gap_px"`
		MaxPX     int `json:"max_px"`
		MinPoints int `json:"min_points"`
	} `json:"strip"`
	Words map[string]string `json:"words"`
}

func loadStrip(t *testing.T) stripRules {
	t.Helper()
	var r stripRules
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatalf("rules.json: %v", err)
	}
	return r
}

// strip_rules: 30 bars, collecting under 5 points, the words of the spec, and a
// bar that fits the 32 px burn line with room to spare.
func TestStripRulesData(t *testing.T) {
	r := loadStrip(t)
	if r.Strip.Bars != 30 || r.Strip.MinPoints != 5 {
		t.Errorf("strip = %+v, want 30 bars (BurnMon chart has 30 slots) and min_points 5", r.Strip)
	}
	if r.Strip.BarPX <= 0 || r.Strip.GapPX < 0 || r.Strip.MaxPX <= 0 || r.Strip.MaxPX > 24 {
		t.Errorf("strip sizes = %+v, the strip must fit the 32 px burn line", r.Strip)
	}
	for k, want := range map[string]string{
		"collecting_history":  "Collecting history",
		"strip_hover":         "last 30 min",
		"points":              "points",
		"history_needs_newer": "History needs a newer BurnMon or znd",
	} {
		if r.Words[k] != want {
			t.Errorf("words.%s = %q, want %q", k, r.Words[k], want)
		}
	}
}

// stripPoints counts the slots with tokens; a slot with none is a gap.
func stripPoints(tokens []int64) int {
	n := 0
	for _, v := range tokens {
		if v > 0 {
			n++
		}
	}
	return n
}

func stripHover(r stripRules, tokens []int64) string {
	return r.Words["strip_hover"] + ", " + itoa(stripPoints(tokens)) + " " + r.Words["points"]
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

// strip_collecting: under 5 points the strip says "Collecting history"; with
// 5 or more it draws bars. A gap is not a point.
func TestStripCollectingRule(t *testing.T) {
	r := loadStrip(t)
	cases := []struct {
		tokens     []int64
		collecting bool
		hover      string
	}{
		{nil, true, "last 30 min, 0 points"},
		{[]int64{0, 5, 0, 7, 9, 0, 1}, true, "last 30 min, 4 points"},
		{[]int64{1, 0, 2, 0, 3, 0, 4, 0, 5}, false, "last 30 min, 5 points"},
	}
	for _, c := range cases {
		if got := stripPoints(c.tokens) < r.Strip.MinPoints; got != c.collecting {
			t.Errorf("%v collecting = %v, want %v", c.tokens, got, c.collecting)
		}
		if got := stripHover(r, c.tokens); got != c.hover {
			t.Errorf("hover = %q, want %q", got, c.hover)
		}
	}
	src := readFile(t, "main.js")
	for _, need := range []string{"s.min_points", "r.words.collecting_history", "r.words.strip_hover", "r.words.points"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
}

// strip_reads_burnmon: the bars come from burn_chart, which BurnMon writes into
// the file and into the collector document (UI rule 16). The mod does not read
// the raw chart or add up tokens itself. Both document shapes keep the list.
func TestStripReadsBurnChart(t *testing.T) {
	src := readFile(t, "main.js")
	for _, need := range []string{"doc.burn_chart", "chart: "} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	for _, bad := range []string{"doc.chart", "by_session", "BySession", "cache_read"} {
		if strings.Contains(src, bad) {
			t.Errorf("main.js reads the raw chart (%q); BurnMon's burn_chart is the one source", bad)
		}
	}
}

// strip_place: the strip sits between the rate and the cost text on the burn
// line, each bar is a sized div, and the strip has a hover (rule 12) and a click
// that opens the Burn view.
func TestStripPlaceAndShape(t *testing.T) {
	src := readFile(t, "main.js")
	// Since DA.05 the strip is in the Burn panel (cockpit plan 4.6), after the rate; the burn line has neither.
	at := strings.Index(src, "renderPanel(cx) {")
	if at < 0 {
		t.Fatal("no renderPanel")
	}
	body := src[at:]
	end := strings.Index(body, "\n  // renderNoTokens:")
	if end < 0 {
		t.Fatal("renderNoTokens not found after renderPanel")
	}
	body = body[:end]
	rate := strings.Index(body, "w.tokens_per_minute")
	strip := strings.Index(body, "this.renderStrip(")
	if rate < 0 || strip < 0 || !(rate < strip) {
		t.Errorf("order in renderPanel: rate %d, strip %d; want rate < strip", rate, strip)
	}
	s := strings.Index(src, "\n  renderStrip(")
	if s < 0 {
		t.Fatal("no renderStrip")
	}
	strips := src[s:]
	if n := strings.Index(strips, "\n  renderBurn("); n > 0 {
		strips = strips[:n]
	}
	for _, need := range []string{".h(", ".max_w(", `.id("burn-strip")`, ".tooltip(", `run("layout.select"`, `child: "burn"`, ".on_click("} {
		if !strings.Contains(strips, need) {
			t.Errorf("renderStrip lacks %q", need)
		}
	}
	if !strings.Contains(strips, "this.tok(") {
		t.Error("renderStrip takes no colour from the token file")
	}
}

// The strip keeps its size: the same width for any data, so no zone moves (rule 6).
func TestStripKeepsItsSize(t *testing.T) {
	src := readFile(t, "main.js")
	for _, need := range []string{"const s = r.strip;", "s.bars *", "s.bar_px", "s.gap_px", "s.max_px"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
}

// strip_recipe: the recipe names the strip in "What you see".
func TestStripInRecipe(t *testing.T) {
	if !strings.Contains(readFile(t, "RECIPE.md"), "30 minute") {
		t.Error("RECIPE.md does not describe the 30 minute strip")
	}
}

// strip_missing_chart: a document without burn_chart (an older BurnMon or znd)
// is not "Collecting history". The strip says what is missing (UI rule 20).
func TestStripSaysWhenChartIsMissing(t *testing.T) {
	src := readFile(t, "main.js")
	s := strings.Index(src, "\n  renderStrip(")
	if s < 0 {
		t.Fatal("no renderStrip")
	}
	strips := src[s:]
	if n := strings.Index(strips, "\n  renderBurn("); n > 0 {
		strips = strips[:n]
	}
	for _, need := range []string{"chart === null", "r.words.history_needs_newer"} {
		if !strings.Contains(strips, need) {
			t.Errorf("renderStrip lacks %q", need)
		}
	}
}
