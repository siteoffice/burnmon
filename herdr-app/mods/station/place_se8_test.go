package station

// Run SE, turn SE.8: repairs of the SE.7 blind check findings. Written before the code. No
// JavaScript runs here: main.js and the data files are read as source.

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
)

// Finding 1: the demo switch is the shared value, so every Station copy sees it go on and off.
// A module variable is one per copy and left the other copies on the demo cast.
func TestDemoFlagIsTheSharedValue(t *testing.T) {
	src := readFile(t, "main.js")
	if strings.Contains(src, "let demoRuntime") {
		t.Errorf("the demo flag must not live in a module variable (one per copy)")
	}
	on := funcBody(t, src, "\n  demoOn(")
	if !strings.Contains(on, "shared(DEMO_SLOT)") {
		t.Errorf("demoOn must read shared(DEMO_SLOT)")
	}
	if !strings.Contains(on, "DEMO_TTL_MS") {
		t.Errorf("demoOn must end the demo after DEMO_TTL_MS, so a Herdr restart does not keep it")
	}
	tog := funcBody(t, src, "\n  toggleDemo(")
	if !strings.Contains(tog, "setShared(DEMO_SLOT") || !strings.Contains(tog, "Date.now()") {
		t.Errorf("toggleDemo must write a new stamped word to the shared value each time")
	}
	// a copy redraws when the demo turns on or off, or runs out, even with no new data
	if !strings.Contains(funcBody(t, src, "\n  async tickData("), "demoSeen") {
		t.Errorf("tickData must redraw when the demo state changed")
	}
	if regexp.MustCompile(`writeTextFile\([^)]*demo`).MatchString(src) {
		t.Errorf("the demo flag must not be written to a file")
	}
}

// Findings 3 and 12: the demo line leads the count line (the cut edge takes the counts, not the
// warning), and one agent is "1 agent".
func TestCountLineDemoFirstAndSingular(t *testing.T) {
	src := readFile(t, "main.js")
	body := funcBody(t, src, "\n  countLine(")
	if !strings.Contains(body, "w.agent ") && !strings.Contains(body, "w.agent:") && !strings.Contains(body, "w.agent)") {
		t.Errorf("countLine must use a singular word for one agent")
	}
	demo := body[:strings.Index(body, "const working")]
	iDemo := strings.Index(demo, "demo_line")
	iCount := strings.Index(demo, "w.working")
	if iDemo < 0 || iCount < 0 || iDemo > iCount {
		t.Errorf("the demo line must come before the counts (demo_line at %d, counts at %d)", iDemo, iCount)
	}
	var r struct {
		Words map[string]string `json:"words"`
	}
	b, err := os.ReadFile("rules.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &r); err != nil {
		t.Fatal(err)
	}
	if r.Words["agent"] != "agent" || r.Words["agents"] != "agents" {
		t.Errorf("words agent/agents = %q/%q, want agent/agents", r.Words["agent"], r.Words["agents"])
	}
}

// Finding 6: UI rule 17, an idle plate says how long it has been idle, like a blocked one.
func TestIdlePlateCarriesTime(t *testing.T) {
	src := readFile(t, "main.js")
	body := funcBody(t, src, "\n  placeCabins(")
	if !strings.Contains(body, `"idle"`) {
		t.Errorf("placeCabins must give an idle desk its age in the state word")
	}
}

// Finding 5: in a one-row yard the top band between the crane row and the cabin roofs was bare, so
// the skip, the hole and the picnic table anchor up there (the rule still scans for a free place).
func TestOneRowAnchorsFillTopBand(t *testing.T) {
	src := readFile(t, "main.js")
	body := src
	for _, want := range []string{"skip: [1, 6]", "hole: [Math.floor(wt / 2) + 8, 3]", "picnic: [Math.floor(wt / 2) - 10, 2]"} {
		if !strings.Contains(body, want) {
			t.Errorf("placeBuild one-row anchors lack %q", want)
		}
	}
}

// Finding 10: two scenes, two names. The rooms scene and the one-place scene must not both be "Site".
func TestSceneTitlesDiffer(t *testing.T) {
	want := map[string]string{"../../scenes/site/scene.json": "Site, rooms", "../../scenes/site-place/scene.json": "Site, one place"}
	for path, title := range want {
		var sc struct {
			Title string `json:"title"`
		}
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(b, &sc); err != nil {
			t.Fatal(err)
		}
		if sc.Title != title {
			t.Errorf("%s title = %q, want %q", path, sc.Title, title)
		}
	}
}
