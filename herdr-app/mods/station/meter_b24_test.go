package station

// Run B24 (session meter, spec 2026-12-07-herdr-session-meter.md, scope step 6): the inspector shows the
// context fill of the unit of the selected agent as "context 42%", in the warn colour at 80 percent and
// above, with the hover "of the auto-compact window". node runs the real pure function unitContext with
// fake data under TZ=UTC; the tests skip when node is missing.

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
console.log(JSON.stringify(unitContext(rules, ` + meter + `, ` + folder + `, Date.parse("2026-12-10T10:05:00Z"))));`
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

const inspector42 = `{files: 2, sessions: [
  {session_id: "abcdef1234567", project: "burnmon", context_pct: 42, written_at: "2026-12-10T10:00:00Z"},
  {session_id: "zzzz", project: "other", context_pct: 95, written_at: "2026-12-10T10:00:00Z"}]}`

func TestInspectorContextShowsFill(t *testing.T) {
	c := runUnitContext(t, inspector42, `"C:/ZND/50_projects/burnmon"`)
	if c == nil || c.Text != "context 42%" || c.Warn {
		t.Fatalf("context = %+v", c)
	}
	for _, want := range []string{"of the auto-compact window", "abcdef12 42%, 10:00", "claude -p"} {
		if !strings.Contains(c.Tip, want) {
			t.Errorf("hover %q lacks %q", c.Tip, want)
		}
	}
}

func TestInspectorContextWarnAtEighty(t *testing.T) {
	m := `{sessions: [{session_id: "b", project: "X", context_pct: 80, written_at: "2026-12-10T10:00:00Z"}]}`
	if c := runUnitContext(t, m, `"/home/u/x"`); c == nil || c.Text != "context 80%" || !c.Warn {
		t.Fatalf("context = %+v", c)
	}
}

// Finding F2 of the B24.3 blind check: an old session does not set the figure (30 minutes, chosen by lane A,
// for the gate, the rule of the burn line).
func TestInspectorContextIgnoresOldSession(t *testing.T) {
	m := `{sessions: [
	  {session_id: "oldold12", project: "x", context_pct: 95, written_at: "2026-12-10T09:00:00Z"},
	  {session_id: "newnew12", project: "x", context_pct: 10, written_at: "2026-12-10T10:00:00Z"}]}`
	c := runUnitContext(t, m, `"/home/u/x"`)
	if c == nil || c.Text != "context 10%" || c.Warn || strings.Contains(c.Tip, "oldold12") {
		t.Fatalf("context = %+v, want 10 percent, no warn, old session not listed", c)
	}
	only := `{sessions: [{session_id: "oldold12", project: "x", context_pct: 95, written_at: "2026-12-10T09:00:00Z"}]}`
	if c := runUnitContext(t, only, `"/home/u/x"`); c != nil {
		t.Errorf("an old session alone gave %+v, want nothing", c)
	}
}

func TestInspectorContextNothing(t *testing.T) {
	for name, tc := range map[string][2]string{
		"no meter":    {"null", `"/a/burnmon"`},
		"other unit":  {inspector42, `"/a/third"`},
		"no folder":   {inspector42, `""`},
		"null fill":   {`{sessions: [{session_id: "a", project: "burnmon", context_pct: null}]}`, `"/a/burnmon"`},
		"no sessions": {`{files: 1}`, `"/a/burnmon"`},
	} {
		if c := runUnitContext(t, tc[0], tc[1]); c != nil {
			t.Errorf("%s: %+v, want nothing", name, c)
		}
	}
}

// The words live in rules.json (the same words as the rail), and the inspector draws the figure in its state
// row, so the dock keeps its height (rule 6); the meter comes from the slot of the Burn mod.
func TestInspectorContextWiring(t *testing.T) {
	var r struct {
		WarnAt int `json:"context_warn_at"`
		Words  struct {
			Line        string `json:"context_line"`
			Tip         string `json:"context_tip"`
			SessionLine string `json:"context_session_line"`
			Unattended  string `json:"context_unattended"`
		} `json:"words"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatal(err)
	}
	if r.Words.Line != "context {p}%" || r.Words.Tip != "of the auto-compact window" || r.WarnAt != 80 || r.Words.SessionLine == "" || r.Words.Unattended == "" {
		t.Errorf("rules = %+v", r)
	}
	src := readFile(t, "main.js")
	i := strings.Index(src, "  renderInspector(_cx) {")
	j := strings.Index(src[i:], "  // renderLongest:")
	if i < 0 || j < 0 {
		t.Fatal("renderInspector not found")
	}
	body := src[i : i+j]
	for _, want := range []string{"unitContext(", `ctx.warn ? "warn"`, "ctx.tip"} {
		if !strings.Contains(body, want) {
			t.Errorf("renderInspector lacks %q", want)
		}
	}
}
