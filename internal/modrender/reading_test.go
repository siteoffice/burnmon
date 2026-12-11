package modrender

// Run B44, item (i): wherever a view shows "reading <source>", a small moving mark sits next to the words. The
// mark is drawn by the shared helper readingMark (an opacity loop with the period 900 ms), which the stub counts.

import (
	"encoding/json"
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
