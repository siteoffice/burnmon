// Package modwidth holds the cross-mod width test of run B47: a compact panel must never widen the dock.
package modwidth

import (
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"burnmon/internal/testexec"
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

// On a narrow panel the name gives way, never the state, the age or the count: every mod with a head line holds the
// same copy of splitState and headState, and the split keeps the state whole.
func TestHeadLinesCutTheNameNeverTheState(t *testing.T) {
	var first string
	for _, mod := range []string{"burn", "git", "rules", "skills", "machine", "plan", "run", "znd-files"} {
		raw, err := os.ReadFile(mod + "/main.js")
		if err != nil {
			t.Fatal(err)
		}
		src := strings.ReplaceAll(string(raw), "\r\n", "\n")
		i := strings.Index(src, "// splitState: ")
		if i < 0 || strings.Count(src, ".child(headState(") == 0 {
			t.Errorf("%s: no headState in its panel head", mod)
			continue
		}
		if first == "" {
			first = src[i:]
		} else if src[i:] != first {
			t.Errorf("%s: its copy of splitState and headState differs from the one of burn", mod)
		}
	}
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	js := first + `
const cases = ["stale, 4 min", "from znd skills, usage from BurnMon's store, read 5 min ago", "Foreman, read 6 s ago. 3 need you, 2 ready, 1 working", "x".repeat(90)];
console.log(cases.map((c) => splitState(c).name.length + ":" + splitState(c).state).join("|"));`
	out, err := testexec.Command(node, "-e", js).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, out)
	}
	want := "0:stale, 4 min|44:read 5 min ago|22:3 need you, 2 ready, 1 working|90:"
	if got := strings.TrimSpace(string(out)); got != want {
		t.Errorf("splits %q, want %q", got, want)
	}
}
