package nextmove

// Run DA, turn DA.09: S2 of the second diff
// C:\ZND\10_holding\04_assets\2026-12-07_da_cockpit_diff.md. Source checks only.

import (
	"strings"
	"testing"
)

// S2: the strip keeps its size (rule 6) but shows its hint only when a spec gate row is listed.
func TestDA09StripHintOnlyWithSpecGate(t *testing.T) {
	src := readFile(t, "main.js")
	i := strings.Index(src, "  renderStrip(cx, items) {")
	if i < 0 {
		t.Fatal("renderStrip(cx, items) not found: the strip does not know the listed rows")
	}
	body := src[i:]
	body = body[:strings.Index(body, "\n  }\n")]
	if !strings.Contains(body, "this.isSpecGate(") {
		t.Error("renderStrip: the hint does not depend on a spec gate row being listed")
	}
	if !strings.Contains(body, "r.row_px * r.strip_rows") {
		t.Error("renderStrip: the strip must keep its fixed height")
	}
	// Run B27: the full view builds its own foot strip (renderWaitsFoot); the panel still passes its rows to renderStrip.
	if strings.Count(src, "this.renderStrip(cx, ") != 1 || !strings.Contains(src, "this.renderWaitsFoot(cx, chosen)") {
		t.Error("the panel must pass its listed rows to renderStrip and the full view must build its foot strip")
	}
}
