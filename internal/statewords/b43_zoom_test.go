package statewords

// Run B43, design repair, item (d): the wheel is gathered into steps, and the Waits and Burn compact panels carry
// the same one-line hint as the other eight.

import (
	"strings"
	"testing"
)

// The wheel handler adds up the deltas: one step per 120 px (or one line notch), at most one step per 100 ms.
func TestZoomWheelGathersDeltasIntoSteps(t *testing.T) {
	expr := `(() => {
  const cx = { stop_propagation() {} };
  const ev = (y, lines, ctrl) => ({ delta: { y: y }, delta_lines: lines === undefined ? undefined : { y: lines }, modifiers: { control: ctrl !== false } });
  const mk = () => { const o = { calls: [], t: 0 }; o.h = zoomWheelHandler(() => ({ zoom: 1 }), { min: 80, max: 150 }, (c) => o.calls.push(c), () => o.t); return o; };
  const out = {};
  let a = mk(); for (let i = 0; i < 10; i++) { a.t = i * 5; a.h(ev(12), cx); } out.ten_small = a.calls;
  a = mk(); for (let i = 0; i < 9; i++) { a.t = i * 5; a.h(ev(12), cx); } out.nine_small = a.calls;
  a = mk(); a.t = 0; a.h(ev(120, 1), cx); a.t = 50; a.h(ev(120, 1), cx); out.two_notches_50 = a.calls;
  a = mk(); a.t = 0; a.h(ev(120, 1), cx); a.t = 150; a.h(ev(120, 1), cx); out.two_notches_150 = a.calls;
  a = mk(); a.t = 0; a.h(ev(0, -1), cx); a.t = 200; a.h(ev(0, 1), cx); out.in_and_out = a.calls;
  a = mk(); a.t = 0; a.h(ev(120, 1, false), cx); out.no_ctrl = a.calls;
  a = mk(); a.t = 0; a.h(ev(240), cx); out.big_pixel = a.calls;
  a = mk(); a.t = 0; for (let i = 0; i < 5; i++) a.h(ev(-12), cx); a.t = 10; for (let i = 0; i < 10; i++) a.h(ev(12), cx); out.flip = a.calls;
  return out; })()`
	var got map[string][]string
	nodeJSON(t, []string{"const zoomGathers = new Map();", jsFunc(t, "zoomStepCommand"), jsFunc(t, "zoomWheelHandler")}, expr, &got)
	want := map[string][]string{
		"ten_small":       {"app.zoom_in"},
		"nine_small":      nil,
		"two_notches_50":  {"app.zoom_in"},
		"two_notches_150": {"app.zoom_in", "app.zoom_in"},
		"in_and_out":      {"app.zoom_out", "app.zoom_in"},
		"no_ctrl":         nil,
		"big_pixel":       {"app.zoom_in"},
		"flip":            {"app.zoom_in"},
	}
	for k, w := range want {
		if strings.Join(got[k], ",") != strings.Join(w, ",") {
			t.Errorf("%s: got %v, want %v", k, got[k], w)
		}
	}
}

// The Waits panel draws the hint under its cards (the word file check is TestPanelHintIsOneLine).
func TestWaitsPanelDrawsTheHint(t *testing.T) {
	src := modSource(t, "next-move")
	i := strings.Index(src, "  renderPanel(cx) {")
	j := strings.Index(src, "  renderRail(cx) {")
	if i < 0 || j < i || !strings.Contains(src[i:j], "words.press_again") {
		t.Error("the next-move Waits panel does not draw words.press_again")
	}
}
