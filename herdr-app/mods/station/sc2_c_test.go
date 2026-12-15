package station

// Chain A3, turn SC.2: the three carried repairs C1 to C3 (look of pull request 95). No
// JavaScript runs: these tests read main.js and rules.json as source and data.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func readSibling(t *testing.T, mod string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", mod, "main.js"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// C1: one slow or failed znd run keeps the last good list and adds "znd is slow, <age>" in
// the muted colour. The red error shows after two failures in a row.
func TestC1StationKeepsLastGoodOnOneFailure(t *testing.T) {
	r := loadRules(t)
	if !strings.Contains(r.Words["slow_text"], "{age}") {
		t.Errorf("rules.json words.slow_text = %q, want a text with {age}", r.Words["slow_text"])
	}
	src := readFile(t, "main.js")
	refresh := fnBody(t, src, "  async refresh(")
	for _, need := range []string{"failStreak", "slow_text", "goodMs"} {
		if !strings.Contains(refresh, need) {
			t.Errorf("refresh lacks %q (C1)", need)
		}
	}
	if !strings.Contains(fnBody(t, src, "  sourceLine("), "state.slow") {
		t.Error("sourceLine does not show the slow note (C1)")
	}
}

// C2: off the Station the inspector ignores the desk selection. The mods that switch the
// centre stack write the shown child to one shared value, and the inspector reads it.
func TestC2InspectorIgnoresSelectionOffStation(t *testing.T) {
	src := readFile(t, "main.js")
	if !strings.Contains(src, `const VIEW_SLOT = "znd.view"`) {
		t.Fatal(`main.js lacks const VIEW_SLOT = "znd.view"`)
	}
	insp := fnBody(t, src, "renderInspector(_cx) {")
	if !strings.Contains(insp, "shared(VIEW_SLOT)") {
		t.Error("renderInspector does not read the shown view (C2)")
	}
	if !strings.Contains(fnBody(t, src, "  selectDesk("), `setShared(VIEW_SLOT, "world")`) {
		t.Error("selectDesk does not keep the world as the shown view (C2)")
	}
	for _, mod := range []string{"station", "next-move", "burn", "znd-settings"} {
		js := readSibling(t, mod)
		// DA.04: only a switch of the centre stack changes the shown view. The body and panels
		// stacks (the world view, the cockpit, the panel column) are not centre children.
		calls := strings.Count(js, `run("layout.select", { stack: "centre"`)
		marks := strings.Count(js, `setShared("znd.view"`) + strings.Count(js, `setShared(VIEW_SLOT`)
		if calls == 0 {
			t.Errorf("%s has no layout.select call, test is stale", mod)
		}
		if marks < calls {
			t.Errorf("%s: %d layout.select calls but %d writes of znd.view (C2)", mod, calls, marks)
		}
	}
}

// C3: a desk with no title of its own has no empty row; the state word moves up. Every
// desk keeps one fixed height (rule 6).
func TestC3TitleRowOnlyWhenThereIsATitle(t *testing.T) {
	desk := fnBody(t, readFile(t, "main.js"), "  renderDesk(")
	if !strings.Contains(desk, ".when(!!title") {
		t.Error("renderDesk draws the title row without a title (C3)")
	}
	if !strings.Contains(desk, "3 * ROW_H") {
		t.Error("renderDesk has no fixed height for three text rows (C3, rule 6)")
	}
}
