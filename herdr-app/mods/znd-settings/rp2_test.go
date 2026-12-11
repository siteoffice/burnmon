package zndsettings

// Run RP, turn RP.2: the repair list of pull request 83 for the settings mod.
// Q1 (rule 13), Q2 (rule 14), Q11 (rule 20), Q14, Q21 (rule 19, exit 5 causes).

import (
	"encoding/json"
	"strings"
	"testing"
)

func rawJSON(t *testing.T) map[string]any {
	t.Helper()
	var raw map[string]any
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &raw); err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestRP2Rule19FiveLooks(t *testing.T) {
	src := readFile(t, "main.js")
	lines := strings.Split(src, "\n")
	n := 0
	for i, l := range lines {
		if !strings.Contains(l, ".h(24)") && !strings.Contains(l, ".h(b.h)") && !strings.Contains(l, ".h(this.rules.style.button.h)") {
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
				t.Errorf("the button at line %d lacks %s (rule 19)", i+1, need)
			}
		}
	}
	if n < 2 {
		t.Errorf("found %d 24 px buttons, want the plain and the value button", n)
	}
	if strings.Contains(src, "reduced to three") {
		t.Error("the comment still says the five looks are reduced to three")
	}
}

// Q1: a single click on the file path opens znd.json.
func TestRP2SingleClickOpens(t *testing.T) {
	src := readFile(t, "main.js")
	if strings.Contains(src, "click_count") {
		t.Error("main.js still reads click_count (rule 13)")
	}
	if !strings.Contains(src, ".on_click(() => this.openFile())") {
		t.Error("a single click on the file path does not open the file")
	}
}

// Q2 (J4): window-wide mouse back button.
func TestRP2WindowWideBack(t *testing.T) {
	src := readFile(t, "main.js")
	if !strings.Contains(src, `on_window_mouse_up("back"`) || !strings.Contains(src, `on_mouse_down("back"`) {
		t.Error("the settings page lacks the window-wide or the zone handler of the mouse back button")
	}
	if !strings.Contains(readFile(t, "RECIPE.md"), "on_window_mouse_up") {
		t.Error("RECIPE.md does not name the window-wide hook of rule 14")
	}
}

// Q21: exit 5 of znd settings show reads by its cause.
func TestRP2Exit5ByCause(t *testing.T) {
	raw := rawJSON(t)
	if raw["cannot_read_text"] != "cannot read znd.json" {
		t.Errorf("cannot_read_text = %v", raw["cannot_read_text"])
	}
	if raw["bad_json_text"] != "znd.json is not valid JSON; fix it by hand. Nothing is written." {
		t.Errorf("bad_json_text = %v", raw["bad_json_text"])
	}
	src := readFile(t, "main.js")
	at := strings.Index(src, "r.code === 5")
	if at < 0 {
		t.Fatal("no exit 5 branch")
	}
	branch := src[at : at+400]
	if !strings.Contains(branch, "cannot_read_text") || !strings.Contains(branch, "bad_json_text") || !strings.Contains(branch, "cannot read") {
		t.Error("exit 5 does not pick its words by the cause in stderr")
	}
}

// Q14: plain words plus the first error line, and a timeout reads "znd did not answer in 20 s".
func TestRP2ErrorWords(t *testing.T) {
	raw := rawJSON(t)
	if raw["timeout_text"] != "znd did not answer in 20 s" {
		t.Errorf("timeout_text = %v", raw["timeout_text"])
	}
	src := readFile(t, "main.js")
	for _, need := range []string{"function rejectWords(", "rules.timeout_text", "rules.znd_failed_text"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %s", need)
		}
	}
	if strings.Contains(src, "text = this.rules.no_znd_text") || strings.Contains(src, "text: this.rules.no_znd_text, title") {
		t.Error("the strip still shows the bare no_znd_text for a rejected run")
	}
}

// Q14 (H6): the comment of takeOpen sits above takeOpen, not above renderNoTokens.
func TestRP2CommentOnTakeOpen(t *testing.T) {
	src := readFile(t, "main.js")
	c := strings.Index(src, "The dock button of next-move stamps OPEN_SLOT")
	no := strings.Index(src, "renderNoTokens() {")
	take := strings.Index(src, "takeOpen(cx) {")
	if c < 0 || no < 0 || take < 0 {
		t.Fatal("a marker is missing")
	}
	if c < no || c > take {
		t.Error("the takeOpen comment is not directly above takeOpen")
	}
}

// Q11 (rule 20): the page names znd, and the recipe has a Depends on line.
func TestRP2DependenciesVisible(t *testing.T) {
	if !strings.Contains(readFile(t, "RECIPE.md"), "Depends on:") {
		t.Error("RECIPE.md has no Depends on: line (rule 20)")
	}
	title, _ := rawJSON(t)["title"].(string)
	if !strings.Contains(title, "znd") {
		t.Errorf("the title %q does not name znd", title)
	}
}
