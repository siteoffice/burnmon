package station

// Run NR, turn NR.02: the art of run SF (F1 to F5) reaches the real view through five small lines in
// main.js, no more: no loose printer or rack on the floor, the empty desk uses its own chair with the
// hat on it, the gate and the night light pools are drawn. Written before the code. main.js is read as
// source.

import (
	"strings"
	"testing"
)

func TestPlaceNR02EngineLines(t *testing.T) {
	src := readFile(t, "main.js")
	for _, gone := range []string{`img("printer"`, `img("rack"`, `"hat_item"`} {
		if strings.Contains(src, gone) {
			t.Errorf("main.js still draws %s (F2, F3)", gone)
		}
	}
	// the parts are named by place.json now; the engine draws what the data names
	for _, need := range []string{`"chair_empty"`, `"gate_open"`, `"gate_shut"`, `"pool"`, `"glow_door"`} {
		if !strings.Contains(readFile(t, "../../scenes/site-place/place.json"), need) {
			t.Errorf("place.json does not name %s (F3, F4, F5)", need)
		}
	}
	for _, need := range []string{"W.no_agent.part", "G.open", "G.shut", "LP.pool.part", "rd.door_glow.part"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js does not draw %s (F3, F4, F5)", need)
		}
	}
}
