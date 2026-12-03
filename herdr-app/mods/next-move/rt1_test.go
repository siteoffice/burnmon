package nextmove

// Run RT, turn RT.1 (F2 of RS.4): after RS.3 a finished `znd waits` run serves every tick for
// 15 s, so after a Confirm the row and the banner kept the old item for up to 15 s. A Confirm
// starts one fresh read at once, outside that spacing. Source checks only: no JavaScript is
// run (rule A-L6).

import (
	"strings"
	"testing"
)

func fnBody(t *testing.T, src, start, end string) string {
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

// waitsRead takes a force flag that skips the spacing and the pending shortcut.
func TestRT1WaitsReadCanBeForced(t *testing.T) {
	src := readFile(t, "main.js")
	body := fnBody(t, src, "async waitsRead(", "\n  tok(name)")
	if !strings.Contains(body, "waitsRead(nowMs, force)") {
		t.Error("waitsRead has no force parameter")
	}
	for _, line := range []string{"this.rules.waits_min_interval_ms", "WAITS_PENDING_MS"} {
		i := strings.Index(body, line)
		if i < 0 {
			t.Fatalf("waitsRead lacks %q", line)
		}
		ls := strings.LastIndex(body[:i], "\n") + 1
		le := i + strings.Index(body[i:], "\n")
		if !strings.Contains(body[ls:le], "!force") {
			t.Errorf("the %s shortcut is not skipped when force is set: %q", line, body[ls:le])
		}
	}
}

// refresh passes the flag on, and a force asked while a read is busy is not dropped.
func TestRT1RefreshPassesForce(t *testing.T) {
	src := readFile(t, "main.js")
	body := fnBody(t, src, "async refresh(", "\n  // waitsRead runs")
	for _, need := range []string{"refresh(force)", "waitsRead(now, force)", "this.again"} {
		if !strings.Contains(body, need) {
			t.Errorf("refresh lacks %q", need)
		}
	}
}

// confirm asks for the forced read; the 3 s tick does not.
func TestRT1ConfirmForcesAFreshRead(t *testing.T) {
	src := readFile(t, "main.js")
	body := fnBody(t, src, "  confirm(cx) {", "\n  cancel(cx)")
	if !strings.Contains(body, "this.refresh(true)") {
		t.Error("confirm does not call this.refresh(true)")
	}
	tick := fnBody(t, src, "cx.timer.every(", "\n  }\n")
	if strings.Contains(tick, "refresh(true)") {
		t.Error("the poll tick forces a read, which defeats the 15 s spacing")
	}
}

// The recipe tells the user the Confirm case (rule 20).
func TestRT1RecipeNamesConfirmRead(t *testing.T) {
	r := readFile(t, "RECIPE.md")
	if !strings.Contains(r, "Confirm") || !strings.Contains(r, "at once") {
		t.Error("RECIPE.md does not say that a Confirm reads the list at once")
	}
}
