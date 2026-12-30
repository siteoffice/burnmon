package runpanel

import (
	"strings"
	"testing"
)

// Run 10, item 4: a confirmed start or quick job answers with a number; the notice comes when the act has ended.
func TestRunActNotice(t *testing.T) {
	for _, name := range []string{"actNumber", "actEnd"} {
		found := false
		for _, n := range pureFns {
			found = found || n == name
		}
		if !found {
			pureFns = append(pureFns, name)
		}
	}
	m := runJS(t, `
const status = (state, extra) => ({ code: 0, stdout: JSON.stringify(Object.assign({ number: 3, state: state }, extra || {})) });
out.n = actNumber("# act 3\nstarted: znd act status 3 --json\n");
out.running = actEnd(status("running", { exit_code: -1 }));
out.unread = actEnd({ code: -1, stderr: "timeout", rejected: true });
out.done = actNotice(rules, "quick", actEnd(status("done", { exit_code: 0 })), "").text;
out.refused = actNotice(rules, "start", actEnd(status("failed", { exit_code: 1, reason: "no such spec" })), "").text;
out.gone = actNotice(rules, "start", actEnd(status("failed", { exit_code: -1, reason: "the worker stopped" })), "").text;
`)
	if m["n"].(float64) != 3 || m["running"] != nil || m["unread"] != nil {
		t.Errorf("%v", m)
	}
	for k, want := range map[string]string{"done": "Quick job started", "refused": "Foreman refused: no such spec", "gone": "the worker stopped"} {
		if got, _ := m[k].(string); !strings.Contains(got, want) {
			t.Errorf("%s = %q, want %q in it", k, got, want)
		}
	}
	src := readFile(t, "main.js")
	for _, want := range []string{"this.act = { n: act, kind: c.kind };", `["act", "status", String(act.n), "--json"]`, "await this.pollAct()"} {
		if !strings.Contains(src, want) {
			t.Errorf("main.js lacks %q", want)
		}
	}
}
