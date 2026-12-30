package gitpanel

import "testing"

// The dry run ends with the hash of its plan; the Confirm passes it back.
func TestConfirmPassesSeen(t *testing.T) {
	m := runJS(t, `
const s = stripOnDry(rules, stripPick(rules, repo(), "land"), { code: 0, stdout: "# recipe: git land\n# expect: merged\ngit push\n# plan abc123\n" });
out.seen = s.seen;
out.snippet = s.snippet;
out.argv = buildArgv(rules, "land", repo(), {}, rules.mode_yes, s.seen).join(" ");
out.edited = stripEdit(s, { message: "x" }).seen;
out.changed = exitText(rules, 3, "refused: the plan changed since you looked at it");
`)
	want := map[string]string{
		"seen":    "abc123",
		"snippet": "# recipe: git land\ngit push",
		"argv":    "git land --cwd C:/work/r --yes --seen abc123",
		"edited":  "",
		"changed": "The plan changed, nothing ran: refused: the plan changed since you looked at it",
	}
	for k, v := range want {
		if got := asString(t, m, k); got != v {
			t.Errorf("%s = %q, want %q", k, got, v)
		}
	}
}

// A znd without a plan line takes no --seen: the argument list stays as it was.
func TestOldZndText(t *testing.T) {
	m := runJS(t, `
const s = stripOnDry(rules, stripPick(rules, repo(), "sync"), { code: 0, stdout: "git fetch\n" });
out.seen = s.seen;
out.argv = buildArgv(rules, "sync", repo(), {}, rules.mode_yes, s.seen).join(" ");
`)
	if asString(t, m, "seen") != "" || asString(t, m, "argv") != "git sync --cwd C:/work/r --yes" {
		t.Errorf("%v", m)
	}
}
