package modrender

// Run B44, item (i): wherever a view shows "reading <source>", a small moving mark sits next to the words. The
// mark is drawn by the shared helper readingMark (an opacity loop with the period 900 ms), which the stub counts.

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"burnmon/internal/testexec"
)

// readingViews are the views that say "reading <source>" or "reading" while their data is not in.
var readingViews = map[string][]string{
	"burn":         {"line"},
	"hub-pass":     {"hub-pass", "panel"},
	"machine":      {"machine", "panel"},
	"next-move":    {"banner", "waits"},
	"plan":         {"plan", "panel"},
	"rules":        {"rules", "panel"},
	"run":          {"run", "panel"},
	"skills":       {"skills", "panel"},
	"station":      {"floor", "themes"},
	"znd-files":    {"files", "panel"},
	"znd-settings": {""},
}

func TestEveryReadingViewDrawsAMovingMark(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	home := appHome(t)
	driver, _ := filepath.Abs(filepath.Join("testdata", "driver.js"))
	fixtures, _ := filepath.Abs(filepath.Join("testdata", "fixtures.json"))
	for mod, views := range readingViews {
		var cases []renderCase
		for _, v := range views {
			cases = append(cases, renderCase{View: v, State: "loading", Live: true, Bare: mod == "next-move" && v == "banner"})
		}
		cj, _ := json.Marshal(cases)
		out, err := testexec.Command(node, driver, home, mod, string(cj), fixtures).CombinedOutput()
		if err != nil {
			t.Fatalf("%s: node: %v\n%s", mod, err, out)
		}
		for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
			var r renderResult
			if json.Unmarshal([]byte(line), &r) != nil {
				t.Fatalf("%s: not a result line: %s", mod, line)
			}
			if r.State == "loading" && r.Marks < 1 {
				t.Errorf("%s view %q while loading draws no moving mark", mod, r.View)
			}
		}
	}
}

// TestReadingMarkEasesOut pins the motion rule of DESIGN.md ("one ease-out curve") on the reading mark helper in
// every mod, and keeps the one comment that names its motion flag (blind check B44.3, finding F6).
func TestReadingMarkEasesOut(t *testing.T) {
	home := appHome(t)
	mods, _ := filepath.Glob(filepath.Join(home, "mods", "*", "main.js"))
	seen := 0
	for _, f := range mods {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		src := string(b)
		i := strings.Index(src, "function readingMark(")
		if i < 0 {
			continue
		}
		seen++
		end := strings.Index(src[i:], "\n}\n")
		body := src[i : i+end]
		if !strings.Contains(body, `easing: "ease-out"`) || strings.Contains(body, "ease-in-out") {
			t.Errorf("%s: the reading mark does not ease out", f)
		}
		// The Station tests look for "this.motion" before a loop; the comment says whose flag it is.
		if !strings.Contains(body, "this.motion") {
			t.Errorf("%s: the reading mark does not say that its loop runs behind this.motion", f)
		}
	}
	if seen < 12 {
		t.Errorf("only %d mods carry the reading mark", seen)
	}
}

// TestDetailReadingSentencesDrawTheMark: the three detail sentences that say "reading ..." (the Review diff, the Pass
// brief preview, the Files preview) go through readingText, so the mark moves beside them (blind check B44.3, F3).
func TestDetailReadingSentencesDrawTheMark(t *testing.T) {
	home := appHome(t)
	for _, c := range []struct{ mod, call string }{
		{"git", "readingText(rw.diff_reading,"},
		{"hub-pass", "child(readingText(l[1],"},
		{"znd-files", "child(readingText(text,"},
	} {
		b, err := os.ReadFile(filepath.Join(home, "mods", c.mod, "main.js"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), c.call) {
			t.Errorf("%s: a detail sentence that says reading does not draw the mark (%s)", c.mod, c.call)
		}
	}
}
