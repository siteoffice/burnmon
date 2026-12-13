// Package modwidth holds the cross-mod width test of run B47: a compact panel must never widen the dock.
package modwidth

import (
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// dockInner is the dock side row (472 px minus the rail 72 px = 400 px) minus 2 x 12 px of padding.
const dockInner = 376

// panelMethods lists the methods that draw a compact panel or a dock view, per mod folder.
var panelMethods = map[string][]string{
	"burn":      {"renderPanel"},
	"git":       {"renderCompact", "renderReviewCompact"},
	"rules":     {"renderCompact"},
	"skills":    {"renderCompact"},
	"machine":   {"renderCompact"},
	"plan":      {"renderCompact"},
	"hub-pass":  {"renderCompact"},
	"run":       {"renderCompact"},
	"znd-files": {"renderCompact"},
	"next-move": {"renderPanel", "renderPanelCard", "renderSoon"},
	"station":   {"renderFloor", "renderThemes", "renderSkins", "renderSkinPanel", "renderInspector", "renderLongest", "renderQuestion", "renderStrip"},
}

var fixedW = regexp.MustCompile(`\.w\((\d+)\)`)

func methodBody(t *testing.T, src, name string) string {
	t.Helper()
	i := strings.Index(src, "\n  "+name+"(")
	if i < 0 {
		t.Fatalf("method %s not found", name)
	}
	body := src[i+1:]
	if j := strings.Index(body, "\n  }\n"); j >= 0 {
		body = body[:j]
	}
	return body
}

// A text row that is a flex container with truncate does not cut its text, so the row keeps the full text width
// and pushes the dock. A text row must be a flex container whose child is flex_1, min_w(0) and truncate.
func TestCompactPanelsNeverWidenTheDock(t *testing.T) {
	for mod, methods := range panelMethods {
		raw, err := os.ReadFile(mod + "/main.js")
		if err != nil {
			t.Fatal(err)
		}
		src := string(raw)
		for _, m := range methods {
			for n, line := range strings.Split(methodBody(t, src, m), "\n") {
				for _, f := range fixedW.FindAllStringSubmatch(line, -1) {
					if px, _ := strconv.Atoi(f[1]); px > dockInner {
						t.Errorf("%s %s line +%d: fixed .w(%d) is wider than %d px", mod, m, n, px, dockInner)
					}
				}
				if strings.Contains(line, ".flex().items_center().truncate()") {
					t.Errorf("%s %s line +%d: flex() with truncate() does not cut a text row: %s", mod, m, n, strings.TrimSpace(line))
				}
				if strings.Contains(line, "div().flex_none().truncate()") {
					t.Errorf("%s %s line +%d: a flex_none text row never shrinks: %s", mod, m, n, strings.TrimSpace(line))
				}
			}
		}
	}
}
