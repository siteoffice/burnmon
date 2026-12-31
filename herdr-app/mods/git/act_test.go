package gitpanel

import (
	"strings"
	"testing"
)

// Run 10, item 4: a land answers with a number, and the panel shows the state of that number.
func TestLandShowsActState(t *testing.T) {
	for _, name := range []string{"actNumber", "actAnswer", "actEnded", "actLine"} {
		found := false
		for _, n := range pureFns {
			found = found || n == name
		}
		if !found {
			pureFns = append(pureFns, name)
		}
	}
	m := runJS(t, `
const status = (state, extra) => ({ code: 0, stdout: JSON.stringify(Object.assign({ number: 7, state: state }, extra || {})) + "\n" });
out.n = actNumber("# recipe: git land\ngit push\n# act 7\nstarted: znd act status 7 --json\n");
out.none = actNumber("step 1 of 1: git fetch\n");
let e = { n: 7, state: "waiting for checks", reason: "" };
out.first = actLine(rules, e);
e = actAnswer(e, status("merging"));
out.merging = actLine(rules, e);
out.kept = actLine(rules, actAnswer(e, { code: -1, stderr: "timeout", rejected: true }));
e = actAnswer(e, status("done"));
out.done = actLine(rules, e);
out.ended = actEnded(e);
out.failed = actLine(rules, actAnswer(e, status("failed", { reason: "step 1 failed with exit 1: no" })));
`)
	if m["n"].(float64) != 7 || m["none"].(float64) != 0 || m["ended"] != true {
		t.Errorf("%v", m)
	}
	for k, v := range map[string]string{
		"first":   "Land: waiting for checks",
		"merging": "Land: merging",
		"kept":    "Land: merging",
		"done":    "Land: done",
		"failed":  "Land failed: step 1 failed with exit 1: no",
	} {
		if got := asString(t, m, k); got != v {
			t.Errorf("%s = %q, want %q", k, got, v)
		}
	}
}

// The number lives in Herdr's shared values, so a panel that was closed and opened again shows the state; the
// status call is the read command znd act status.
func TestActOutlivesThePanel(t *testing.T) {
	src := readFile(t, "main.js")
	for _, want := range []string{
		`const ACT = "znd.git.act";`,
		"setShared(ACT,",
		"shared(ACT)",
		`["act", "status", String(entry.n), "--json"]`,
		"await this.pollActs()",
		"this.rules.land_timeout_ms",
	} {
		if !strings.Contains(src, want) {
			t.Errorf("main.js lacks %q", want)
		}
	}
	if !strings.Contains(readFile(t, "rules.json"), `"land_timeout_ms": 600000`) {
		t.Error("rules.json lacks land_timeout_ms")
	}
}
