package nextmove

// Run B24 (session meter, spec 2026-12-07-herdr-session-meter.md, scope step 6): the units rail shows the
// context fill of the sessions of a unit as "context 42%", in the colour of warn at 80 percent and above,
// with the hover "of the auto-compact window". node runs the real pure function unitContext with fake
// data under TZ=UTC; the tests skip when node is missing.

import (
	"burnmon/internal/testexec"
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
)

func meterTopFunc(t *testing.T, src, sig string) string {
	t.Helper()
	i := strings.Index(src, sig)
	if i < 0 {
		t.Fatalf("main.js has no %q", sig)
	}
	j := strings.Index(src[i:], "\n}\n")
	if j < 0 {
		t.Fatalf("main.js has no end of %q", sig)
	}
	return src[i:i+j] + "\n}\n"
}

type unitCtx struct {
	Text string `json:"text"`
	Warn bool   `json:"warn"`
	Tip  string `json:"tip"`
}

// runUnitContext runs unitContext(rules, meter, folder) and returns the result, or nil for null.
func runUnitContext(t *testing.T, meter, folder string) *unitCtx {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	src := readFile(t, "main.js")
	var fns strings.Builder
	for _, sig := range []string{"function fill(", "function pad2(", "function hhmm(", "function lastFolder(", "function unitContext("} {
		fns.WriteString(meterTopFunc(t, src, sig))
	}
	js := `process.env.TZ = "UTC";
const rules = JSON.parse(require("fs").readFileSync("rules.json", "utf8"));
` + fns.String() + `
console.log(JSON.stringify(unitContext(rules, ` + meter + `, ` + folder + `)));`
	out, err := testexec.Command(node, "-e", js).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, out)
	}
	line := strings.TrimSpace(string(out))
	if i := strings.LastIndex(line, "\n"); i >= 0 {
		line = line[i+1:]
	}
	if line == "null" {
		return nil
	}
	var res unitCtx
	if err := json.Unmarshal([]byte(line), &res); err != nil {
		t.Fatalf("node output %q: %v", out, err)
	}
	return &res
}

const rail42 = `{files: 2, sessions: [
  {session_id: "abcdef1234567", project: "burnmon", context_pct: 42, written_at: "2026-12-10T10:00:00Z"},
  {session_id: "zzzz", project: "other", context_pct: 95, written_at: "2026-12-10T10:00:00Z"}]}`

// The unit whose folder name equals the project of a session shows "context 42%", and the hover says what it
// measures and lists the session with the time of its figure.
func TestUnitContextShowsFill(t *testing.T) {
	c := runUnitContext(t, rail42, `"C:/ZND/50_projects/burnmon/"`)
	if c == nil || c.Text != "context 42%" || c.Warn {
		t.Fatalf("context = %+v", c)
	}
	for _, want := range []string{"of the auto-compact window", "abcdef12 42%, 10:00", "claude -p"} {
		if !strings.Contains(c.Tip, want) {
			t.Errorf("hover %q lacks %q", c.Tip, want)
		}
	}
}

// With several sessions in one unit the highest fill shows; 80 percent and above takes the warn colour.
func TestUnitContextHighestAndWarn(t *testing.T) {
	m := `{sessions: [{session_id: "a", project: "x", context_pct: 30, written_at: "2026-12-10T10:00:00Z"},
	  {session_id: "b", project: "X", context_pct: 80, written_at: "2026-12-10T10:00:00Z"}]}`
	c := runUnitContext(t, m, `"/home/u/x"`)
	if c == nil || c.Text != "context 80%" || !c.Warn {
		t.Fatalf("context = %+v", c)
	}
	m79 := `{sessions: [{session_id: "a", project: "x", context_pct: 79.4, written_at: "2026-12-10T10:00:00Z"}]}`
	if c := runUnitContext(t, m79, `"/home/u/x"`); c == nil || c.Text != "context 79%" || c.Warn {
		t.Fatalf("79.4: %+v", c)
	}
}

// No meter, no session of the unit, or a null fill gives nothing: no figure, no guess.
func TestUnitContextNothing(t *testing.T) {
	for name, tc := range map[string][2]string{
		"no meter":    {"null", `"/a/burnmon"`},
		"no sessions": {`{files: 1}`, `"/a/burnmon"`},
		"other unit":  {rail42, `"/a/third"`},
		"no folder":   {rail42, `""`},
		"null fill":   {`{sessions: [{session_id: "a", project: "burnmon", context_pct: null}]}`, `"/a/burnmon"`},
	} {
		if c := runUnitContext(t, tc[0], tc[1]); c != nil {
			t.Errorf("%s: %+v, want nothing", name, c)
		}
	}
}

// The words and the number live in rules.json; the rail draws the figure after the unit name, in the warn
// colour when over the line; the data comes from the slot of the Burn mod, so no read of its own is added.
func TestUnitContextWiring(t *testing.T) {
	var r struct {
		ContextLine string `json:"context_line"`
		ContextTip  string `json:"context_tip"`
		Unattended  string `json:"context_unattended"`
		SessionLine string `json:"context_session_line"`
		WarnAt      int    `json:"context_warn_at"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatal(err)
	}
	if r.ContextLine != "context {p}%" || r.ContextTip != "of the auto-compact window" || r.WarnAt != 80 || r.Unattended == "" || r.SessionLine == "" {
		t.Errorf("rules = %+v", r)
	}
	src := readFile(t, "main.js")
	rail := fnBody(t, src, "  renderUnits(cx) {", "\n  // openTerminal:")
	for _, want := range []string{"unitContext(", `ctx.warn ? "warn"`, "ctx.tip"} {
		if !strings.Contains(rail, want) {
			t.Errorf("renderUnits lacks %q", want)
		}
	}
	if !strings.Contains(src, `shared("znd.burn.state")`) {
		t.Error("the rail does not read the meter from the slot of the Burn mod")
	}
}
