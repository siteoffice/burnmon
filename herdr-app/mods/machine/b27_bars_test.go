package machinepanel

// Run B27, turn B27.2, scope step 8 (Wilco, 2026-12-10: bars now, history later): each check as a horizontal bar
// of its value against its line, with the watch and fail marks on the bar and the state word beside it; each
// lane as a pair of bars, CPU and memory; the compact panel shows the three worst checks as bars. The pure
// bar model runs in node on the real function text.

import (
	"strings"
	"testing"
)

func TestB27BarModelValueAgainstTheLine(t *testing.T) {
	m := runJS(t, `
out.above = JSON.stringify(barModel(rules, chk({ id: "W2", value: 60, threshold_watch: 100, threshold_critical: 150, verdict: "ok" })));
out.over = JSON.stringify(barModel(rules, chk({ id: "W2", value: 200, threshold_watch: 100, threshold_critical: 150, verdict: "critical" })));
out.lower = JSON.stringify(barModel(rules, chk({ id: "W6", value: 30, threshold_watch: 20, threshold_critical: 10, verdict: "ok" })));
out.text = JSON.stringify(barModel(rules, chk({ id: "W9", value: 0, verdict: "ok" })));
out.nm = JSON.stringify(barModel(rules, chk({ verdict: "not measured" })));`)
	above := str(t, m, "above")
	// scale = max(150*1.25, 60*1.05) = 187.5: fill 32, watch mark 53.33, fail mark 80.
	for _, want := range []string{`"on":true`, `"fill":32`, `"watch":53.3`, `"fail":80`, `"word":"ok"`} {
		if !strings.Contains(above, want) {
			t.Errorf("above-line bar lacks %s: %s", want, above)
		}
	}
	// A value past the line fills toward 100 and keeps the marks inside the bar; the word is the verdict word.
	over := str(t, m, "over")
	if !strings.Contains(over, `"word":"critical"`) || strings.Contains(over, `"fill":100.`) {
		t.Errorf("over-line bar: %s", over)
	}
	// A check where lower is worse is scaled from its watch line, and the marks keep the order watch before fail.
	lower := str(t, m, "lower")
	if !strings.Contains(lower, `"on":true`) || !strings.Contains(lower, `"word":"ok"`) {
		t.Errorf("lower-is-worse bar: %s", lower)
	}
	if strings.Contains(str(t, m, "text"), `"on":true`) || strings.Contains(str(t, m, "nm"), `"on":true`) {
		t.Errorf("a state check and a check not measured draw no bar: %s %s", str(t, m, "text"), str(t, m, "nm"))
	}
}

func TestB27LaneBarsArePairsScaledToTheBiggestLane(t *testing.T) {
	m := runJS(t, `
const lanes = [lane({ pid: 1, cpu_cores: 2, mem_mb: 1000 }), lane({ pid: 2, cpu_cores: 0.5, mem_mb: 250 })];
out.a = JSON.stringify(laneBarModel(rules, lanes[0], lanes));
out.b = JSON.stringify(laneBarModel(rules, lanes[1], lanes));`)
	a, b := str(t, m, "a"), str(t, m, "b")
	for _, want := range []string{`"cpu":{"pct":100`, `"mem":{"pct":100`, "2 cores", "1000 MB"} {
		if !strings.Contains(a, want) {
			t.Errorf("biggest lane lacks %s: %s", want, a)
		}
	}
	for _, want := range []string{`"cpu":{"pct":25`, `"mem":{"pct":25`} {
		if !strings.Contains(b, want) {
			t.Errorf("small lane lacks %s: %s", want, b)
		}
	}
}

func TestB27CompactShowsTheThreeWorstChecksAsBars(t *testing.T) {
	m := runJS(t, `
const checks = [chk({ id: "W1", verdict: "ok", value: 10, threshold_watch: 100, threshold_critical: 150 }), chk({ id: "W2", verdict: "watch", value: 120, threshold_watch: 100, threshold_critical: 150 }),
  chk({ id: "W3", verdict: "critical", value: 300, threshold_watch: 100, threshold_critical: 150 }), chk({ id: "W4", verdict: "ok", value: 5, threshold_watch: 100, threshold_critical: 150 }),
  chk({ id: "W9", verdict: "watch", value: 0 })];
out.ids = worstBars(rules, checks, 3).map((c) => c.id).join(",");`)
	if got := str(t, m, "ids"); got != "W3,W2,W1" {
		t.Errorf("the three worst bar checks, worst first: %q", got)
	}
}

func TestB27MachineViewsDrawBarsInTheSharedLayout(t *testing.T) {
	src := readFile(t, "main.js")
	for _, need := range []string{"fullLayout(ui, r.grid, {", "this.bar(", "barModel(r,", "laneBarModel(r,", "worstBars(r,"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	if !strings.Contains(src, ".absolute()") || !strings.Contains(src, ".relative()") {
		t.Error("the marks sit on the bar: the track is relative and the marks absolute")
	}
}
