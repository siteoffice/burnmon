package nextmove

// Run RP, turn RP.2: the repair list of pull request 83 for the Herdr mods.
// Q1 (rule 13), Q2 (rule 14), Q3 (viewer wrap), Q4, Q11 (rule 20), Q14, Q21 (rule 19).
// The tests read the source text; no JavaScript runs here (backlog H8, I5).

import (
	"strings"
	"testing"
)

// buttonLooks checks that every 24 px button chain names the five looks of rule
// 19: hover, pressed (active), keyboard focus (focus) and a tracked focus handle.
// The off look is the second colour pair of the same chain.
func buttonLooks(t *testing.T, name, src string) {
	t.Helper()
	lines := strings.Split(src, "\n")
	n := 0
	for i, l := range lines {
		// A button is 24 px, or since DA.05 as high as the shared style block says (style.button.min_h).
		if !strings.Contains(l, ".h(24)") && !strings.Contains(l, ".min_h(b.min_h)") {
			continue
		}
		n++
		end := i + 14
		if end > len(lines) {
			end = len(lines)
		}
		chain := strings.Join(lines[i:end], "\n")
		for _, need := range []string{".hover(", ".active(", ".focus(", "track_focus("} {
			if !strings.Contains(chain, need) {
				t.Errorf("%s: the button at line %d lacks %s (rule 19)", name, i+1, need)
			}
		}
	}
	if n == 0 {
		t.Errorf("%s: no 24 px button found", name)
	}
}

func TestRP2Rule19FiveLooks(t *testing.T) {
	buttonLooks(t, "next-move", readFile(t, "main.js"))
	buttonLooks(t, "znd-viewer", readFile(t, "../znd-viewer/main.js"))
}

// Q1: a single click opens. Waits is the one exception: the row click selects,
// the Open button of the row opens.
func TestRP2SingleClickOpens(t *testing.T) {
	src := readFile(t, "main.js")
	if strings.Contains(src, "click_count") {
		t.Error("main.js still reads click_count: no double click may be needed (rule 13)")
	}
	views := src[strings.Index(src, "renderViews(cx) {"):strings.Index(src, "renderDock(cx) {")]
	if !strings.Contains(views, "this.showCentre(v.child)") {
		t.Error("a click on a Views row does not open the view")
	}
	waits := src[strings.Index(src, "renderWaits(cx) {"):strings.Index(src, "renderStrip(cx, items) {")]
	row := waits[strings.Index(waits, ".on_click(() => {"):]
	row = row[:strings.Index(row, "})")]
	if !strings.Contains(row, "setShared(SEL_SLOT, item.id)") || strings.Contains(row, "openItem") {
		t.Error("the Waits row click must only select the row (rule 13 exception)")
	}
	if !strings.Contains(waits, `"btn-open-" + item.id`) || !strings.Contains(waits, "this.openItem(item)") {
		t.Error("a Waits row has no Open button that opens the item")
	}
}

// Q4: Open is off, with the hover "no file for this item", when the item has no file.
func TestRP2OpenOffWithoutFile(t *testing.T) {
	src := readFile(t, "main.js")
	r := rawRules(t)
	if r["no_file_text"] != "no file for this item" {
		t.Errorf("rules.json no_file_text = %v", r["no_file_text"])
	}
	for _, need := range []string{"this.openable(item)", "this.itemFile(item)", "no_file_text", "offTip"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %s", need)
		}
	}
	banner := src[strings.Index(src, "renderBanner(cx) {"):strings.Index(src, "renderViews(cx) {")]
	if !strings.Contains(banner, "this.openable(item)") {
		t.Error("the banner Open button is not off when the item has no file")
	}
	waits := src[strings.Index(src, "renderWaits(cx) {"):strings.Index(src, "renderStrip(cx, items) {")]
	if !strings.Contains(waits, "this.openable(item)") {
		t.Error("the Waits Open button is not off when the item has no file")
	}
	if !strings.Contains(src, "const a = this.agentFor(item);\n    if (a) this.openAgent(a);") {
		t.Error("openItem must still do nothing for an item with neither a file nor an agent")
	}
}

// Q2 (J4, rule 14): the mouse back button acts window-wide while Waits shows in the centre.
// DOCUMENTED in gpui-kit.d.ts (on_window_mouse_up) and AGENTS.md of the app home; the zone handler stays.
func TestRP2WindowWideBack(t *testing.T) {
	src := readFile(t, "main.js")
	if !strings.Contains(src, `on_window_mouse_up("back"`) {
		t.Error("Waits has no window-wide handler for the mouse back button")
	}
	if !strings.Contains(src, `on_mouse_down("back"`) {
		t.Error("the zone handler of the mouse back button is gone")
	}
	if !strings.Contains(readFile(t, "RECIPE.md"), "on_window_mouse_up") {
		t.Error("RECIPE.md does not name the window-wide hook of rule 14")
	}
}

// Q14: every znd error shows plain words plus the first error line; a timeout
// reads "znd did not answer in 20 s", not "not found"; Waits says "reading"
// until its first read names the source.
func TestRP2ErrorWords(t *testing.T) {
	r := rawRules(t)
	if r["timeout_text"] != "znd did not answer in 20 s" {
		t.Errorf("timeout_text = %v", r["timeout_text"])
	}
	if s, _ := r["znd_failed_text"].(string); strings.TrimSpace(s) == "" {
		t.Error("rules.json lacks znd_failed_text")
	}
	words, _ := r["source_words"].(map[string]any)
	if words["reading"] != "reading" {
		t.Errorf("source_words.reading = %v", words["reading"])
	}
	src := readFile(t, "main.js")
	for _, need := range []string{"function rejectWords(", "rules.timeout_text", "rules.znd_failed_text", "!this.state.loaded", "w.reading"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %s", need)
		}
	}
	// The strip must not show the bare no_znd_text for a rejected run any more.
	if strings.Contains(src, "text: this.rules.no_znd_text") || strings.Contains(src, "text = this.rules.no_znd_text") {
		t.Error("the confirm strip still shows the bare no_znd_text for a rejected run")
	}
	// The banner shows the first error line next to the words.
	banner := src[strings.Index(src, "renderBanner(cx) {"):strings.Index(src, "renderViews(cx) {")]
	if !strings.Contains(banner, "st.err.detail") {
		t.Error("the banner does not show the first error line")
	}
}

// Q11 (rule 20): the recipes say which app each panel needs.
func TestRP2DependenciesVisible(t *testing.T) {
	if !strings.Contains(readFile(t, "RECIPE.md"), "Depends on:") {
		t.Error("RECIPE.md has no Depends on: line (rule 20)")
	}
	if !strings.Contains(readFile(t, "../znd-viewer/RECIPE.md"), "Depends on:") {
		t.Error("znd-viewer RECIPE.md has no Depends on: line (rule 20)")
	}
}

// Q3 (J1, F6): the viewer wraps long lines and each row grows to fit.
func TestRP2ViewerWraps(t *testing.T) {
	src := readFile(t, "../znd-viewer/main.js")
	row := src[strings.Index(src, `div().id("l" + i)`):]
	row = row[:strings.Index(row, "\n")]
	for _, need := range []string{".min_h(18)", ".whitespace_normal()", ".w_full()"} {
		if !strings.Contains(row, need) {
			t.Errorf("a viewer row lacks %s", need)
		}
	}
	if strings.Contains(row, ".h(18)") {
		t.Error("a viewer row has a fixed height: wrapped lines draw over each other (J1)")
	}
	if strings.Contains(row, ".truncate()") {
		t.Error("a viewer row is cut instead of wrapped")
	}
}

// Q14 (H7): the viewer's no-token state has a Close button.
func TestRP2ViewerNoTokenClose(t *testing.T) {
	src := readFile(t, "../znd-viewer/main.js")
	start := strings.Index(src, "renderNoTokens() {")
	body := src[start : start+strings.Index(src[start:], "\n  }\n")]
	if !strings.Contains(body, "closeButton(") {
		t.Error("renderNoTokens has no Close button")
	}
}
