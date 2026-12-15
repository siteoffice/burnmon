package hubpasspanel

// Run B47: after each deadlines read the Hub pass panel writes the nearest open date to a shared slot, and it runs
// one read at load, so the banner of the next-move mod can show it under "Nothing waits on you".

import (
	"strings"
	"testing"
)

func TestNextDateLineIsTheNearestDatedRowOrNothing(t *testing.T) {
	m := runJS(t, dlScenarioHead+`
const undated = { date: "", state: "open", project: "teapot", item: "No date", line: 5 };
out.plain = nextDateLine(rules, dlDoc({ rows: [undated, dlDoc().rows[2], dlDoc().rows[1]] }));
out.none = nextDateLine(rules, dlDoc({ rows: [undated] }));
out.empty = nextDateLine(rules, dlDoc({ rows: [] }));
out.nullDoc = nextDateLine(rules, null);`)
	same(t, m, "plain", `"2026-12-10"`)
	same(t, m, "none", `""`)
	same(t, m, "empty", `""`)
	same(t, m, "nullDoc", `""`)
}

// A date before today is not "next": the banner skips it (blind check B47.3, finding 5).
func TestNextDateLineSkipsDatesBeforeToday(t *testing.T) {
	m := runJS(t, dlScenarioHead+`
const doc = dlDoc({ rows: [dlDoc().rows[2], dlDoc().rows[1]] });
out.same = nextDateLine(rules, doc, "2026-12-10");
out.past = nextDateLine(rules, doc, "2099-01-01");
out.early = nextDateLine(rules, doc, "2000-01-01");`)
	same(t, m, "same", `"2026-12-10"`)
	same(t, m, "past", `""`)
	same(t, m, "early", `"2026-12-10"`)
}

func TestHubPassWritesTheSlotAfterEachReadAndReadsOnceAtLoad(t *testing.T) {
	src := readFile(t, "main.js")
	if !strings.Contains(src, `const DEADLINE_SLOT = "znd.deadline.next"`) {
		t.Error("hub-pass lacks the shared slot name znd.deadline.next")
	}
	run := b47Body(t, src, "async runDeadlines() {", "\n  // Redraw:")
	if !strings.Contains(run, "setShared(DEADLINE_SLOT, nextDateLine(") {
		t.Error("runDeadlines does not write the date slot after a read")
	}
	init := b47Body(t, src, "this.focus = cx.focus_handle();", "\n  async loadStatic()")
	if !strings.Contains(init, "await this.maybeRun(true)") {
		t.Error("the panel does not run one read at load")
	}
}

func b47Body(t *testing.T, src, start, end string) string {
	t.Helper()
	i := strings.Index(src, start)
	if i < 0 {
		t.Fatalf("%q not found in main.js", start)
	}
	j := strings.Index(src[i:], end)
	if j < 0 {
		t.Fatalf("%q not found after %q in main.js", end, start)
	}
	return src[i : i+j]
}
