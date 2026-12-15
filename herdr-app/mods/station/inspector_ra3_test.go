package station

// Run RA, turn RA.3: R8, R9 and R10 of
// C:\ZND\10_holding\02_roadmap\2026-12-06_run_ra_station_repairs.md. As in the other test
// files, no JavaScript runs: these tests read main.js, rules.json and the layout as source
// or data.

import (
	"strings"
	"testing"
)

type ra3Rules struct {
	InspectorRowPx      int `json:"inspector_row_px"`
	InspectorCountRowPx int `json:"inspector_count_row_px"`
	InspectorHeight     int `json:"inspector_height_px"`
}

// R8: the count line and the source line are two rows, each with a hover, and the two
// extra rows still fit the 216 px inspector (seven rows, two count rows, 8 px padding).
func TestR8CountAndSourceAreTwoRows(t *testing.T) {
	var r ra3Rules
	if err := jsonInto(readFile(t, "rules.json"), &r); err != nil {
		t.Fatal(err)
	}
	if r.InspectorCountRowPx <= 0 {
		t.Fatal("rules.json lacks inspector_count_row_px")
	}
	if need := 7*r.InspectorRowPx + 2*r.InspectorCountRowPx + 8; need > r.InspectorHeight {
		t.Errorf("seven rows plus two count rows need %d px, the inspector has %d", need, r.InspectorHeight)
	}
	src := readFile(t, "main.js")
	count := fnBody(t, src, "countLine(list) {")
	if strings.Contains(count, "source_words") || strings.Contains(count, "src") {
		t.Error("countLine still carries the source: the counts are the first line only")
	}
	if !strings.Contains(src, "sourceLine() {") {
		t.Fatal("main.js has no sourceLine")
	}
	if !strings.Contains(fnBody(t, src, "sourceLine() {"), "source_words") {
		t.Error("sourceLine does not read source_words")
	}
	// Run B49: the two rows left the inspector. writeStatus puts the counts and the source into the shared slot the
	// burn line reads.
	status := fnBody(t, src, "writeStatus() {")
	for _, need := range []string{"this.sourceLine()", "this.countLine(", "znd.world.status"} {
		if !strings.Contains(status, need) {
			t.Errorf("writeStatus lacks %q", need)
		}
	}
	if strings.Contains(fnBody(t, src, "renderInspector(_cx) {"), "countLine(") {
		t.Error("the inspector still draws the count rows")
	}
}

// longestWaiting is the Go model of the mod's pick for R9: of the agents that need you,
// the one with the oldest since; an agent with no since comes last.
func longestWaiting(list []struct {
	Address string
	Status  string
	Since   int64
}) string {
	best, bestSince := "", int64(0)
	for _, a := range list {
		if a.Status != "blocked" {
			continue
		}
		if best == "" || (a.Since > 0 && (bestSince == 0 || a.Since < bestSince)) {
			best, bestSince = a.Address, a.Since
		}
	}
	return best
}

func TestR9LongestWaitingModel(t *testing.T) {
	type ag = struct {
		Address string
		Status  string
		Since   int64
	}
	if got := longestWaiting([]ag{{"a", "working", 1}, {"b", "blocked", 500}, {"c", "blocked", 100}}); got != "c" {
		t.Errorf("longest waiting = %q, want c", got)
	}
	if got := longestWaiting([]ag{{"a", "idle", 1}}); got != "" {
		t.Errorf("nobody needs you, got %q", got)
	}
}

// R9: with no desk selected the inspector shows the agent that has needed you longest
// (name, age, Open terminal); with nobody waiting it shows the counts only; a selection
// holds (the fallback never writes the selection slot).
func TestR9InspectorFallsBackToLongestWaiting(t *testing.T) {
	src := readFile(t, "main.js")
	pick := topBody(t, src, "function longestWaiting(")
	for _, need := range []string{`"blocked"`, ".since"} {
		if !strings.Contains(pick, need) {
			t.Errorf("longestWaiting lacks %q", need)
		}
	}
	insp := fnBody(t, src, "renderInspector(_cx) {")
	for _, need := range []string{"longestWaiting(list)", "renderLongest(", "rules.words.select_hint"} {
		if !strings.Contains(insp, need) {
			t.Errorf("renderInspector lacks %q", need)
		}
	}
	long := fnBody(t, src, "  renderLongest(box, a, row) {")
	for _, need := range []string{"deskName(", "fmtAge(", "btn-open", "openTerminal("} {
		if !strings.Contains(long, need) {
			t.Errorf("renderLongest lacks %q", need)
		}
	}
	if strings.Contains(long, "setShared(") || strings.Contains(insp, "setShared(") {
		t.Error("the inspector writes the selection slot: a fallback must not become a selection")
	}
	// With a selection that is an agent-less desk the hint stays; with none, the fallback.
	if !strings.Contains(insp, "sel ?") {
		t.Error("renderInspector does not tell a selection from no selection")
	}
}

// R9 (rewritten in DA.03): the inspector block left the layout with the dock column, so it never
// sits inside the centre stack. Its view stays in main.js for the probe pane of the look turns.
func TestR9InspectorOutsideTheStack(t *testing.T) {
	lay := readFile(t, "../../layouts/groundwork.json")
	if !strings.Contains(lay, `"id": "centre"`) {
		t.Fatal("layout lacks centre")
	}
	if strings.Count(lay, `"view": "inspector"`) != 1 || !strings.Contains(lay, `"id": "panel-world"`) || strings.Contains(lay, `"id": "inspector"`) {
		t.Error("the inspector sits once, as the dock child panel-world (run B42)")
	}
	if !strings.Contains(readFile(t, "main.js"), `case "inspector": return this.renderInspector(cx);`) {
		t.Error("main.js no longer draws the view inspector")
	}
}

// R10: Open terminal shows Terminals first and focuses the terminal after it (DOCUMENTED,
// herdr.d.ts: pane.focus {terminal} prefers a visible layout terminal block). Back and the
// mouse back button put the keyboard in a terminal too.
func TestR10FocusAfterTerminalsShows(t *testing.T) {
	src := readFile(t, "main.js")
	open := fnBody(t, src, "openTerminal(a) {")
	tab := strings.Index(open, `run("tab.select", { id: a.tab })`)
	show := strings.Index(open, `run("layout.select", { stack: "centre", child: "terminals" })`)
	focus := strings.Index(open, `run("pane.focus", { terminal: a.address })`)
	if tab < 0 || show < 0 || focus < 0 || !(tab < show && show < focus) {
		t.Errorf("openTerminal order: tab.select %d, layout.select %d, pane.focus %d; want that order", tab, show, focus)
	}
	back := fnBody(t, src, "goBack() {") + fnBody(t, src, "backView(own) {")
	if !strings.Contains(back, "focusTerminal()") {
		t.Error("goBack does not focus a terminal after showing Terminals")
	}
	fn := topBody(t, src, "function focusTerminal(")
	for _, need := range []string{"focused()", "spaces()", "panes()", `run("pane.focus"`, ".active"} {
		if !strings.Contains(fn, need) {
			t.Errorf("focusTerminal lacks %q", need)
		}
	}
	if !herdrImports(src, "focused") {
		t.Error("main.js does not import focused from herdr")
	}
}
