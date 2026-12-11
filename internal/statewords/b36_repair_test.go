package statewords

// Run B36, repair round 1: a button draws while off, only the main action is a tint, the helper block
// has a layout fallback, and no size of the token file is kept next to it.

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"burnmon/internal/testexec"
)

// buttonMethod returns the text of the button method of a mod, from its signature to the closing brace.
func buttonMethod(t *testing.T, mod string) string {
	t.Helper()
	src := modSource(t, mod)
	i := strings.Index(src, "\n  button(id, label, onClick, enabled")
	if i < 0 {
		t.Fatalf("%s: no button method", mod)
	}
	j := strings.Index(src[i:], "\n  }\n")
	if j < 0 {
		t.Fatalf("%s: button method does not end", mod)
	}
	return strings.TrimSpace(src[i : i+j+4])
}

// buttonHarness runs the button method of a mod against a chainable stub and prints the names of the calls it made.
func buttonHarness(t *testing.T, mod, callArgs string) []string {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	js := `
const log = [];
const chain = () => new Proxy(function () {}, { get: (_t, p) => {
  if (p === "when") return (c, f) => { if (c) f(chain()); return chain(); };
  return (...a) => { log.push(String(p)); return chain(); };
} });
const div = () => chain();
const textUi = (el, st, size, col) => el.text_size(size).font_family("ui").text_color(col);
const tint = (c, a, f) => "#112233" + a;
const self = {
  rules: { button_off_opacity: 0.4, style: { button: { h: 24, min_w: 72, pad_x: 12, radius: 5, size: 12, min_h: 24, weight: 400, focus_ring: 2 }, button_other: { line_colour: "line", text: "text" }, button_main: {} } },
  tok: () => "#445566", fh: () => ({}), rad: (n) => n,
};
const button = function ` + strings.TrimPrefix(buttonMethod(t, mod), "button") + `;
try { button.call(self, ` + callArgs + `); console.log(JSON.stringify(log)); } catch (e) { console.log("THROW " + e.message); }`
	out, err := testexec.Command(node, "-e", js).CombinedOutput()
	if err != nil {
		t.Fatalf("%s: node: %v\n%s", mod, err, out)
	}
	line := strings.TrimSpace(string(out))
	if strings.HasPrefix(line, "THROW") {
		t.Fatalf("%s: %s", mod, line)
	}
	var calls []string
	if err := json.Unmarshal([]byte(line), &calls); err != nil {
		t.Fatalf("%s: %v: %s", mod, err, line)
	}
	return calls
}

func has(calls []string, name string) bool {
	for _, c := range calls {
		if c == name {
			return true
		}
	}
	return false
}

// An off button draws with and without a hover text (F1: znd-settings read an undeclared offTip).
func TestOffButtonDrawsInEveryMod(t *testing.T) {
	for _, m := range baseMods {
		buttonHarness(t, m, `"b", "Label", () => {}, false`)
		buttonHarness(t, m, `"b", "Label", () => {}, false, "tip", "tip", "tip"`)
	}
}

// Where a button is a tint unless the caller says otherwise, the caller must name the main action.
// station, znd-settings and next-move are quiet by default; the main argument is the 6th, 7th and 6th.
func TestOnlyTheMainButtonIsATint(t *testing.T) {
	cases := []struct{ mod, quiet, main string }{
		{"station", `"b", "L", () => {}, true`, `"b", "L", () => {}, true, "", true`},
		{"znd-settings", `"b", "L", () => {}, true`, `"b", "L", () => {}, true, undefined, "", true`},
		{"next-move", `"b", "L", () => {}, true`, `"b", "L", () => {}, true, "", true`},
	}
	for _, c := range cases {
		if has(buttonHarness(t, c.mod, c.quiet), "bg") {
			t.Errorf("%s: a button with no main argument is a tint", c.mod)
		}
		if !has(buttonHarness(t, c.mod, c.main), "bg") {
			t.Errorf("%s: the main button is not a tint", c.mod)
		}
	}
}

// Every Back button is the quiet kind (the fifth argument true) in the mods that take an other argument.
func TestBackButtonsAreQuiet(t *testing.T) {
	re := regexp.MustCompile(`this\.button\("[a-z-]*back", [^\n]*`)
	for _, m := range []string{"burn", "git", "hub-pass", "machine", "plan", "rules", "run", "skills", "znd-files"} {
		for _, line := range re.FindAllString(modSource(t, m), -1) {
			if !strings.Contains(line, "true, true)") {
				t.Errorf("%s: a Back button is a tint: %s", m, line)
			}
		}
	}
}

// F4: with no layout block in the token file the helper still gives every size. A test keeps the fallback equal to the token file.
func TestHelperFallsBackWhenTheTokenFileHasNoLayout(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	js := helperBlock(t, "rules") + `
const r = { style: { button: { pad_x: 12 }, chip: {}, card: { pad_x: 14 } }, strip: {} };
applyBase(r, baseOf({}));
console.log(JSON.stringify({ row_px: r.row_px, h: r.style.button.h, min_w: r.style.button.min_w, radius: r.style.button.radius, size: r.style.button.size, card: r.style.card.radius, chips_px: r.chips_px }));`
	out, err := testexec.Command(node, "-e", js).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, out)
	}
	var got struct {
		RowPx   int `json:"row_px"`
		H       int `json:"h"`
		MinW    int `json:"min_w"`
		Radius  int `json:"radius"`
		Size    int `json:"size"`
		Card    int `json:"card"`
		ChipsPx int `json:"chips_px"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(string(out))), &got); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	tfBytes, err := os.ReadFile(filepath.Join(herdrApp(t), "tokens", "znd.json"))
	if err != nil {
		t.Fatal(err)
	}
	var tf struct {
		Layout map[string]json.RawMessage `json:"layout"`
	}
	if err := json.Unmarshal(tfBytes, &tf); err != nil {
		t.Fatal(err)
	}
	L := map[string]int{}
	for k, v := range tf.Layout {
		var n int
		if json.Unmarshal(v, &n) == nil {
			L[k] = n
		}
	}
	want := [][2]int{{got.RowPx, L["grid_row"]}, {got.H, L["button_h"]}, {got.MinW, L["button_min_w"]}, {got.Radius, L["radius_sm"]}, {got.Size, L["button_text"]}, {got.Card, L["radius_card"]}, {got.ChipsPx, L["button_h"] + L["grid_gap"]}}
	for i, w := range want {
		if w[0] == 0 || w[0] != w[1] {
			t.Errorf("fallback value %d is %d, the token file says %d", i, w[0], w[1])
		}
	}
}

// F5: no rules.json keeps the card radius, which is the radius_card of the token file.
func TestRulesJSONKeepNoCardRadius(t *testing.T) {
	files, _ := filepath.Glob(filepath.Join(herdrApp(t), "mods", "*", "rules.json"))
	card := regexp.MustCompile(`"card"\s*:\s*\{[^}]*"radius"`)
	for _, f := range files {
		b, _ := os.ReadFile(f)
		if card.Match(b) {
			t.Errorf("%s keeps a card radius", f)
		}
	}
}

// F5: the value buttons of Settings and the burn strip take size and radius from the button style.
func TestSettingsValueButtonAndBurnStripReadTheButtonStyle(t *testing.T) {
	for _, m := range []string{"znd-settings", "burn"} {
		src := modSource(t, m)
		if strings.Contains(src, ".rounded(4)") || strings.Contains(src, ".h(24).px(10)") {
			t.Errorf("%s keeps a literal button size or radius", m)
		}
	}
}
