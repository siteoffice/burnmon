package nextmove

// Run DA, turn DA.07: the repairs of the cockpit diff
// C:\ZND\10_holding\04_assets\2026-12-07_da_cockpit_diff.md (B1, P2, P3). Source checks only.

import (
	"encoding/json"
	"strings"
	"testing"
)

// B1: an off button keeps its shape (the fill of a main button, the 1 px line of the others) and is
// only dimmed with the opacity of the style block.
func TestDA07OffButtonKeepsShape(t *testing.T) {
	src := readFile(t, "main.js")
	i := strings.Index(src, "  button(id, label, onClick, enabled, offTip, main) {")
	if i < 0 {
		t.Fatal("button() not found")
	}
	body := src[i : i+2600]
	body = body[:strings.Index(body, "\n  }\n")]
	if strings.Contains(body, `"surface_raised"`) {
		t.Error("button(): the off look still uses a surface_raised fill instead of the shape of the button")
	}
	if !strings.Contains(body, ".opacity(") || !strings.Contains(body, "button_off_opacity") {
		t.Error("button(): the off look does not dim with button_off_opacity")
	}
	if !strings.Contains(body, ".when(other, (el) => el.border_1()") {
		t.Error("button(): a button of the second kind must keep its 1 px line when off")
	}
	var r struct {
		Opacity float64 `json:"button_off_opacity"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatal(err)
	}
	if o := r.Opacity; o <= 0 || o >= 1 {
		t.Errorf("button_off_opacity = %v, want a value between 0 and 1", o)
	}
}

// P2: the "+" of the units rail is a button of the second kind (a line, no bright fill).
func TestDA07PlusIsLined(t *testing.T) {
	src := readFile(t, "main.js")
	i := strings.Index(src, `this.button("units-new"`)
	if i < 0 {
		t.Fatal("units-new button not found")
	}
	line := src[i : i+strings.Index(src[i:], "\n")]
	if !strings.HasSuffix(strings.TrimSpace(strings.Split(line, ".tooltip(")[0]), ", false)") {
		t.Errorf("the + button is not a button of the second kind: %s", line)
	}
}

// P3: the confirm strip reads as part of the panel: the column background and a 1 px line on top.
func TestDA07StripIsPartOfPanel(t *testing.T) {
	src := readFile(t, "main.js")
	i := strings.Index(src, "  renderStrip(cx, items) {")
	if i < 0 {
		t.Fatal("renderStrip not found")
	}
	body := src[i : i+700]
	if strings.Contains(body, `bg(this.tok("surface_raised"))`) {
		t.Error("the strip still has the surface_raised block fill")
	}
	if !strings.Contains(body, "border_t_1()") {
		t.Error("the strip has no 1 px line on top")
	}
}
