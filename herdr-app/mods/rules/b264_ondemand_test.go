package rulespanel

// Run B26, turn B26.4 (finding F5): Burn, Waits and the station floor read only while one of their views
// shows. The banner and the burn line keep their timers, so the needs-you colour comes on with no panel open
// (O1, Wilco, 2026-12-09).

import (
	"encoding/json"
	"os/exec"
	"strings"
	"testing"

	"burnmon/internal/testexec"
)

func runFnJS(t *testing.T, mod, fn, scenario string) map[string]interface{} {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	src := readFile(t, "../"+mod+"/main.js")
	js := fnSource(t, src, fn) + "\nlet out = {};\n" + scenario + "\nconsole.log(JSON.stringify(out));"
	res, err := testexec.Command(node, "-e", js).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, res)
	}
	line := strings.TrimSpace(string(res))
	if i := strings.LastIndex(line, "\n"); i >= 0 {
		line = line[i+1:]
	}
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(line), &m); err != nil {
		t.Fatalf("node output %q: %v", res, err)
	}
	return m
}

func wantBools(t *testing.T, m map[string]interface{}, want map[string]bool) {
	t.Helper()
	for k, w := range want {
		if got, _ := m[k].(bool); got != w {
			t.Errorf("case %s = %v, want %v", k, got, w)
		}
	}
}

func TestBurnReadsOnlyWhileShown(t *testing.T) {
	m := runFnJS(t, "burn", "burnReads", `out.line = burnReads("line", "", ""); out.panelOn = burnReads("panel", "burn", "terminals");
out.panelOff = burnReads("panel", "waits", "burn"); out.fullOn = burnReads("burn", "waits", "burn"); out.fullOff = burnReads("burn", "burn", "terminals");`)
	wantBools(t, m, map[string]bool{"line": true, "panelOn": true, "panelOff": false, "fullOn": true, "fullOff": false})
	src := readFile(t, "../burn/main.js")
	timer := src[strings.Index(src, "  startTimer(cx)"):strings.Index(src, "  cur() {")]
	if !strings.Contains(timer, "burnReads(") {
		t.Error("the Burn data timer must check burnReads before it reads")
	}
	if !strings.Contains(src, "wakeRead(") {
		t.Error("Burn must read once when a view starts to show (wakeRead)")
	}
}

func TestWaitsReadOnlyWhileShown(t *testing.T) {
	m := runFnJS(t, "next-move", "waitsReads", `out.banner = waitsReads("banner", "", ""); out.panelOn = waitsReads("panel", "waits", "terminals");
out.panelOff = waitsReads("panel", "git", "terminals"); out.waitsView = waitsReads("waits", "", "waits"); out.waitsHidden = waitsReads("waits", "", "terminals");`)
	wantBools(t, m, map[string]bool{"banner": true, "panelOn": true, "panelOff": false, "waitsView": true, "waitsHidden": false})
	src := readFile(t, "../next-move/main.js")
	w := src[strings.Index(src, "  startWatching(cx)"):strings.Index(src, "  // force: a Confirm")]
	if !strings.Contains(w, "waitsReads(") {
		t.Error("the Waits data tick must check waitsReads before it reads")
	}
	if !strings.Contains(src, "wakeRead(") {
		t.Error("Waits must read once when its panel starts to show (wakeRead)")
	}
}

func TestStationFloorReadsOnlyInTheWorldView(t *testing.T) {
	m := runFnJS(t, "station", "floorReads", `out.on = floorReads("world"); out.off = floorReads("terminals"); out.none = floorReads(undefined);`)
	wantBools(t, m, map[string]bool{"on": true, "off": false, "none": false})
	src := readFile(t, "../station/main.js")
	i := strings.Index(src, "The data tick of the floor")
	if i < 0 || !strings.Contains(src[i:i+700], "floorReads(") {
		t.Error("the station floor data tick must check floorReads before it reads")
	}
}
