package nextmove

// Run RP, turn RP.4: Q20 (F9), the banner and the Waits view share one
// `znd waits` read per tick. The mod tests read source text and run no JS (H8, I5).

import (
	"strings"
	"testing"
)

func TestRP4WaitsReadIsShared(t *testing.T) {
	src := readFile(t, "main.js")
	for _, need := range []string{
		`const WAITS_SLOT = "znd.next-move.waits-read"`,
		"shared(WAITS_SLOT)",
		"setShared(WAITS_SLOT",
		"async waitsRead(",
	} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	// refresh reads znd waits only through waitsRead, never with its own zndRun.
	start := strings.Index(src, "async refresh()")
	end := strings.Index(src, "async waitsRead(")
	if start < 0 || end < start {
		t.Fatal("cannot find refresh in main.js")
	}
	body := src[start:end]
	if strings.Contains(body, "zndRun(") {
		t.Error("refresh still starts znd waits itself, so two copies run two processes per tick")
	}
	if !strings.Contains(body, "this.waitsRead(") {
		t.Error("refresh does not read through waitsRead")
	}
}
