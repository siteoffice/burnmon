package burn

// Run B24 (session meter, spec 2026-12-07-herdr-session-meter.md, scope step 5): the burn line draws the
// 5 hour and week bars from the `meter` block of the document, with the percent and "resets HH:MM"; a
// figure older than 30 minutes carries "as of HH:MM"; with no file the line says "5h and week: not
// measured" and the hover says how to switch the meter on (rule 20). node runs the real pure function
// meterView with fake data; the tests skip when node is missing.

import (
	"burnmon/internal/testexec"
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
)

// topFunc returns one top-level function of main.js, from its signature to the closing brace line.
func topFunc(t *testing.T, src, sig string) string {
	t.Helper()
	i := strings.Index(src, sig)
	if i < 0 {
		t.Fatalf("main.js has no %q", sig)
	}
	j := strings.Index(src[i:], "\n}\n")
	if j < 0 {
		t.Fatalf("main.js has no end of %q", sig)
	}
	return src[i:i+j] + "\n}\n"
}

type meterBar struct {
	Name   string `json:"name"`
	Pct    int    `json:"pct"`
	Resets string `json:"resets"`
	AsOf   string `json:"as_of"`
}

type meterOut struct {
	Bars []meterBar `json:"bars"`
	None string     `json:"none"`
	Tip  string     `json:"tip"`
}

// runMeterView runs meterView(rules, meter, now) in node under TZ=UTC and returns its result.
func runMeterView(t *testing.T, meter string, nowISO string) meterOut {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	src := readFile(t, "main.js")
	var fns strings.Builder
	for _, sig := range []string{"function fill(", "function pad2(", "function hhmm(", "function meterView("} {
		fns.WriteString(topFunc(t, src, sig))
	}
	js := `process.env.TZ = "UTC";
const rules = JSON.parse(require("fs").readFileSync("rules.json", "utf8"));
` + fns.String() + `
const out = meterView(rules, ` + meter + `, Date.parse("` + nowISO + `"));
console.log(JSON.stringify(out));`
	out, err := testexec.Command(node, "-e", js).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, out)
	}
	line := strings.TrimSpace(string(out))
	if i := strings.LastIndex(line, "\n"); i >= 0 {
		line = line[i+1:]
	}
	var res meterOut
	if err := json.Unmarshal([]byte(line), &res); err != nil {
		t.Fatalf("node output %q: %v", out, err)
	}
	return res
}

// 1796900000 is 10:53:20 UTC and 1797400000 is 05:46:40 UTC (epoch seconds; the test runs node under TZ=UTC).
const meterFresh = `{files: 1,
  five_hour: {pct: 49, resets_at: 1796900000, written_at: "2026-12-10T10:00:00Z"},
  seven_day: {pct: 24.4, resets_at: 1797400000, written_at: "2026-12-10T10:00:00Z"}, sessions: []}`

// Both bars with their percent and their reset time; fresh figures carry no "as of".
func TestMeterViewFreshBars(t *testing.T) {
	r := runMeterView(t, meterFresh, "2026-12-10T10:10:00Z")
	if len(r.Bars) != 2 {
		t.Fatalf("bars = %+v", r.Bars)
	}
	a, b := r.Bars[0], r.Bars[1]
	if a.Name != "5h" || a.Pct != 49 || a.Resets != "resets 10:53" || a.AsOf != "" {
		t.Errorf("five hour bar = %+v", a)
	}
	if b.Name != "week" || b.Pct != 24 || b.Resets != "resets 05:46" || b.AsOf != "" {
		t.Errorf("week bar = %+v", b)
	}
}

// A figure older than 30 minutes carries "as of HH:MM" of the time it was written; at 30 minutes it does not.
func TestMeterViewOldFiguresCarryAsOf(t *testing.T) {
	r := runMeterView(t, meterFresh, "2026-12-10T10:30:00Z")
	if r.Bars[0].AsOf != "" {
		t.Errorf("30 min old: as_of = %q, want none", r.Bars[0].AsOf)
	}
	r = runMeterView(t, meterFresh, "2026-12-10T10:31:00Z")
	if r.Bars[0].AsOf != "as of 10:00" || r.Bars[1].AsOf != "as of 10:00" {
		t.Errorf("31 min old: %+v", r.Bars)
	}
}

// Without a block the words say "not measured" and the hover says how to switch the meter on (rule 20).
func TestMeterViewNoFile(t *testing.T) {
	for _, m := range []string{"null", "undefined"} {
		r := runMeterView(t, m, "2026-12-10T10:10:00Z")
		if len(r.Bars) != 0 || r.None != "5 h and week: not measured" {
			t.Errorf("%s: %+v", m, r)
		}
		for _, want := range []string{"znd meter install --dry-run", "znd meter install --yes"} {
			if !strings.Contains(r.Tip, want) {
				t.Errorf("%s: hover %q lacks %q", m, r.Tip, want)
			}
		}
	}
}

// Files with no limit figure (a team or API account, spec A3) read "not measured" with a hover that says why.
func TestMeterViewFilesWithoutLimits(t *testing.T) {
	r := runMeterView(t, `{files: 2, sessions: [{session_id: "s", project: "p", context_pct: 5}]}`, "2026-12-10T10:10:00Z")
	if len(r.Bars) != 0 || r.None != "5 h and week: not measured" || !strings.Contains(r.Tip, "Pro, Max or Ultra") {
		t.Errorf("%+v", r)
	}
}

// One window can be absent on its own: the bar of the other still draws.
func TestMeterViewOneWindow(t *testing.T) {
	r := runMeterView(t, `{files: 1, seven_day: {pct: 80, resets_at: 1797400000, written_at: "2026-12-10T10:00:00Z"}}`, "2026-12-10T10:05:00Z")
	if len(r.Bars) != 1 || r.Bars[0].Name != "week" || r.Bars[0].Pct != 80 {
		t.Errorf("%+v", r)
	}
}

// A percent outside 0 to 100 is held inside the bar.
func TestMeterViewClampsPercent(t *testing.T) {
	r := runMeterView(t, `{files: 1, five_hour: {pct: 130, resets_at: 1796900000, written_at: "2026-12-10T10:00:00Z"}}`, "2026-12-10T10:05:00Z")
	if len(r.Bars) != 1 || r.Bars[0].Pct != 100 {
		t.Errorf("%+v", r)
	}
}

// The words and the one number live in rules.json, and the document carries the block to the line.
func TestMeterWordsAndWiring(t *testing.T) {
	var r struct {
		MeterStaleMin int               `json:"meter_stale_min"`
		Words         map[string]string `json:"words"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatal(err)
	}
	if r.MeterStaleMin != 30 {
		t.Errorf("meter_stale_min = %d, want 30", r.MeterStaleMin)
	}
	for _, k := range []string{"meter_resets", "meter_as_of", "meter_tip", "meter_no_limits"} {
		if r.Words[k] == "" {
			t.Errorf("words.%s is missing", k)
		}
	}
	src := readFile(t, "main.js")
	if !strings.Contains(fnSlice(t, src, "function normDoc(doc) {", "\n}\n"), "meter: doc.meter") {
		t.Error("normDoc does not carry doc.meter")
	}
	line := fnSlice(t, src, "  renderLine(cx) {", "\n  // renderStrip is")
	if !strings.Contains(line, "meterView(") {
		t.Error("renderLine does not draw the bars from meterView")
	}
}

// The cockpit demo keeps its two fixed bars (49 and 24 percent) whatever the meter says.
func TestMeterDemoBarsStay(t *testing.T) {
	src := readFile(t, "main.js")
	line := fnSlice(t, src, "  renderLine(cx) {", "\n  // renderStrip is")
	if !strings.Contains(line, "dm.five_hour_pct") || !strings.Contains(line, "dm.week_pct") {
		t.Error("the demo bars are gone from renderLine")
	}
}
