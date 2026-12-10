package gitpanel

// Run B26, turn B26.4 (finding F4): the full Git view shows the list on the left and the detail of the
// selected repo in the right half: the six stages, the open branches and the worktrees.

import (
	"strings"
	"testing"
)

func TestDetailExtraListsBranchesAndWorktrees(t *testing.T) {
	m := runJS(t, `
const r = repo({ open_branches: [{ name: "work/x", kind: "branch", note: "stops at Shared" }, { name: "wt1", kind: "worktree", note: "" }],
  worktrees: [{ name: "r", main: true, branch: "main", detached: false, dirty: 0, missing: false, sessions: [] },
              { name: "wt1", main: false, branch: "", detached: true, dirty: 3, missing: false, sessions: ["claude agent ab12"] },
              { name: "gone", main: false, branch: "old", detached: false, dirty: 0, missing: true, sessions: [] }] });
out.d = detailExtra(rules, r);
out.empty = detailExtra(rules, repo());`)
	d := m["d"].(map[string]interface{})
	br := d["branches"].([]interface{})
	wt := d["worktrees"].([]interface{})
	if len(br) != 2 || len(wt) != 3 {
		t.Fatalf("branches %d worktrees %d, want 2 and 3: %v", len(br), len(wt), d)
	}
	text := func(v interface{}) string { return v.(map[string]interface{})["text"].(string) + " | " + v.(map[string]interface{})["note"].(string) }
	if !strings.Contains(text(br[0]), "work/x") || !strings.Contains(text(br[0]), "stops at Shared") {
		t.Errorf("branch line %q lacks the name or where it stops", text(br[0]))
	}
	if !strings.Contains(text(wt[1]), "3") || !strings.Contains(text(wt[1]), "claude agent ab12") {
		t.Errorf("dirty worktree line %q lacks the changed count or the session", text(wt[1]))
	}
	if !strings.Contains(text(wt[2]), rulesWord(t, "worktree_missing")) {
		t.Errorf("missing worktree line %q lacks the missing word", text(wt[2]))
	}
	e := m["empty"].(map[string]interface{})
	if len(e["branches"].([]interface{})) != 1 || len(e["worktrees"].([]interface{})) != 1 {
		t.Errorf("an empty repo gets one plain line each, got %v", e)
	}
}

func rulesWord(t *testing.T, key string) string {
	t.Helper()
	m := runJS(t, `out.w = rules.words[`+"`"+key+"`"+`] || "";`)
	w, _ := m["w"].(string)
	if w == "" {
		t.Fatalf("rules.json words.%s is missing", key)
	}
	return w
}

func TestFullViewHasListLeftDetailRight(t *testing.T) {
	src := readFile(t, "main.js")
	full := src[strings.Index(src, "  renderFull("):strings.Index(src, "  renderColumns(")]
	if !strings.Contains(full, "fullLayout(") || !strings.Contains(full, `id: "git"`) {
		t.Error("the full view must put the list and the detail side by side through fullLayout (id git)")
	}
	detail := src[strings.Index(src, "  renderDetail("):strings.Index(src, "  renderStrip(")]
	for _, want := range []string{"detailExtra(", "w.open_branches_label", "w.worktrees_label"} {
		if !strings.Contains(detail, want) {
			t.Errorf("renderDetail lacks %s", want)
		}
	}
}
