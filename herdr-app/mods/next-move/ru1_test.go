package nextmove

// Run RU, turn RU.1 (RT-F2): a `znd waits` read that started before a forced read (a Confirm)
// and ends after it must not overwrite the forced result in the shared slot, or the list shows
// the item that was just answered. Source checks only: no JavaScript is run (rule A-L6).

import (
	"strings"
	"testing"
)

func TestRU1OlderReadNeverOverwritesNewerSlot(t *testing.T) {
	src := readFile(t, "main.js")
	body := fnBody(t, src, "async waitsRead(", "\n  tok(name)")
	after := body[strings.Index(body, "await zndRun("):]
	cmp := strings.Index(after, "startMs > nowMs")
	write := strings.Index(after, "endMs: Date.now()")
	if cmp < 0 {
		t.Fatal("waitsRead does not compare its start time with the slot after its read ends")
	}
	if write < 0 || cmp > write {
		t.Error("the start-time compare must come before the write of the result to the slot")
	}
	// The older read hands its caller the newer finished result, so one copy cannot show the
	// answered item while the other shows the fresh list.
	if !strings.Contains(after[cmp:write], "return") {
		t.Error("an older read that lost to a newer one must return before it writes the slot")
	}
}
