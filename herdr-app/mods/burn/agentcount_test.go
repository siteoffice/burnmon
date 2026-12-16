package burn

// The one agent count (spec 2026-12-16-burnmon-herdr-one-agent-count.md): the Burn view prints the counts BurnMon
// wrote and counts no session itself. node runs the real pure functions; the tests skip when node is missing.

import (
	"burnmon/internal/testexec"
	"os/exec"
	"strings"
	"testing"
)

func runCountJS(t *testing.T, tail string) string {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	src := readFile(t, "main.js")
	var fns strings.Builder
	for _, sig := range []string{"function fill(", "function openText(", "function countText(", "function detailRows(", "function stripRows(", "function rowName("} {
		fns.WriteString(topFunc(t, src, sig))
	}
	out, err := testexec.Command(node, "-e", `const rules = JSON.parse(require("fs").readFileSync("rules.json", "utf8"));
`+fns.String()+tail).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, out)
	}
	return strings.TrimSpace(string(out))
}

func TestUnitCountText(t *testing.T) {
	got := runCountJS(t, `
console.log([countText(rules, {open_count: 3, ended_count: 11, subagent_count: 0}), countText(rules, {open_count: 3, ended_count: 0, subagent_count: 2, estimated_count: 1}),
  countText(rules, {open_count: 1, ended_count: 0, subagent_count: 1}), countText(rules, {session_count: 14})].join("|"));`)
	want := "3 open, 11 ended|3 open (1 estimated), 0 ended, 2 subagents|1 open, 0 ended, 1 subagent|the agent count needs a newer BurnMon"
	if got != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
}

// Open sessions first, each with its subagents right under it, then the ended ones. An ended session with the most
// tokens stays below, and a subagent whose session is not in the unit comes last.
func TestStripOpenFirstSubagentUnderParent(t *testing.T) {
	got := runCountJS(t, `
const data = {sessions: [], units: [{project: "p", sessions: [
  {id: "old", state: "dormant", tokens: 900, open: false}, {id: "sub2", state: "dormant", tokens: 5, open: false, parent_id: "a"},
  {id: "orphan", state: "coding", tokens: 800, open: false, parent_id: "zz"},
  {id: "a", state: "coding", tokens: 10, open: true}, {id: "sub1", state: "reading", tokens: 700, open: false, active: true, parent_id: "a", agent: "claude-code"},
  {id: "b", state: "waiting", tokens: 1, open: true, estimated: true}]}]};
const s = stripRows(rules, detailRows(data, "p"));
console.log(s.shown.map((x) => x.id + (x.ended ? "-" : "+")).join(",") + "|" + rowName(rules, s.shown[2]) + "|" + s.more);
const few = stripRows(Object.assign({}, rules, {detail_rows: 2}), detailRows(data, "p"));
console.log(few.more);`)
	want := "b+,a+,sub1+,sub2-,old-,orphan-|subagent, claude-code|\n5 more below (1 open)"
	if got != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
}

func TestBurnCountsNoSessionItself(t *testing.T) {
	src := readFile(t, "main.js")
	for _, bad := range []string{"session_count", "w.sessions_line", "w.session_line"} {
		if strings.Contains(src, bad) {
			t.Errorf("main.js still has %q", bad)
		}
	}
	for _, want := range []string{"doc.agent_counts", "countText(r, u)", "ended_opacity"} {
		if !strings.Contains(src, want) {
			t.Errorf("main.js lacks %q", want)
		}
	}
}
