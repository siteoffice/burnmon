package burn

// Run B49, turn B49.2: the burn line loses the skin and World buttons and carries the world status of the
// Station at its right end. The Station writes it to the shared slot znd.world.status after each build.
// The cut order when room is short: the build figures first, then the source; the agent counts are never cut.
// The needs-you count stays in the sessions slot of the line, which lineSlots never cuts (run B38).

import (
	"burnmon/internal/testexec"
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
)

func runStatus(t *testing.T, call string) map[string]any {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	src := readFile(t, "main.js")
	fn := fnSlice(t, src, "function lineStatus(rules, status, room) {", "\n}\n") + "\n}\n"
	js := "const rules = " + readFile(t, "rules.json") + ";\n" + fn + "\nconsole.log(JSON.stringify(" + call + "));"
	out, err := testexec.Command(node, "-e", js).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, out)
	}
	line := strings.TrimSpace(string(out))
	if i := strings.LastIndex(line, "\n"); i >= 0 {
		line = line[i+1:]
	}
	var res map[string]any
	if err := json.Unmarshal([]byte(line), &res); err != nil {
		t.Fatalf("node output %q: %v", out, err)
	}
	return res
}

const statusArg = `{ agents: "3 agents", working: "1 working", build: "build 12 ms, 40 images, site-place", source: "from snapshot" }`

func shown(res map[string]any) string {
	var s []string
	for _, x := range res["shown"].([]any) {
		s = append(s, x.(string))
	}
	return strings.Join(s, ",")
}

// With room enough every part shows: the counts, the source, then the build figures at the right end.
func TestStatusShowsAllWhenThereIsRoom(t *testing.T) {
	res := runStatus(t, "lineStatus(rules, "+statusArg+", 5000)")
	if shown(res) != "counts,source,build" {
		t.Errorf("shown %q, want counts,source,build", shown(res))
	}
	text := res["text"].(string)
	for _, need := range []string{"3 agents", "1 working", "from snapshot", "build 12 ms"} {
		if !strings.Contains(text, need) {
			t.Errorf("text %q lacks %q", text, need)
		}
	}
}

// The cut order: the build figures first, then the source. The agent counts are never cut (7 px a character).
func TestStatusCutOrder(t *testing.T) {
	for _, c := range []struct{ room, want string }{{"5000", "counts,source,build"}, {"320", "counts,source"}, {"200", "counts"}, {"100", "counts"}} {
		res := runStatus(t, "lineStatus(rules, "+statusArg+", "+c.room+")")
		if got := shown(res); got != c.want {
			t.Errorf("room %s: shown %q, want %q", c.room, got, c.want)
		}
	}
}

// No status yet (the Station has not written it): nothing is drawn and nothing fails.
func TestStatusMissingDrawsNothing(t *testing.T) {
	res := runStatus(t, "lineStatus(rules, null, 5000)")
	if shown(res) != "" || res["text"].(string) != "" {
		t.Errorf("got %v, want nothing", res)
	}
}

// The line has no skin button and no World button; it reads the slot the Station writes and draws the status
// right aligned after a spacer.
func TestBurnLineHasNoButtonsAndDrawsTheStatus(t *testing.T) {
	src := readFile(t, "main.js")
	line := fnSlice(t, src, "  renderLine(cx) {", "\n  // renderStrip is")
	for _, bad := range []string{`this.button("line-skin"`, `this.button("line-world"`, "children(buttons)"} {
		if strings.Contains(line, bad) {
			t.Errorf("renderLine still has %q", bad)
		}
	}
	for _, need := range []string{`shared("znd.world.status")`, "lineStatus(", `id("line-status")`, "div().flex_1().min_w(0)"} {
		if !strings.Contains(line, need) {
			t.Errorf("renderLine lacks %q", need)
		}
	}
	// the error and loading states keep the needs-you count and size the status against the sentence (blind check
	// findings 3 and 6 of B49.3)
	errLine := fnSlice(t, line, "if (view.state === \"error\"", "// The 5h and week figure")
	for _, need := range []string{"fill(w.needs_you_line", "tail(said.length"} {
		if !strings.Contains(errLine, need) {
			t.Errorf("the error and loading line lacks %q", need)
		}
	}
	// the spacer comes before the status: the status sits at the right end
	if strings.Index(line, "div().flex_1().min_w(0)") > strings.Index(line, `id("line-status")`) {
		t.Error("the status is drawn before the spacer, so it is not right aligned")
	}
}
