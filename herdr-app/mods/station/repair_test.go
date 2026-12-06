package station

// Run A2, turn N2.5: repairs of the blind check findings F1, F2, F4 and F5. As in the other
// test files, no JavaScript runs: these tests read main.js and rules.json as source.

import (
	"strings"
	"testing"
)

func fnBody(t *testing.T, src, head string) string {
	t.Helper()
	at := strings.Index(src, head)
	if at < 0 {
		t.Fatalf("main.js has no %s", head)
	}
	body := src[at:]
	if end := strings.Index(body, "\n  }\n"); end > 0 {
		body = body[:end]
	}
	return body
}

// F1: a desk that does not fit is cut off, so the room bar counts desks and the ones that
// need you, from words in rules.json.
func TestRoomBarCountsDesksAndNeedYou(t *testing.T) {
	r := loadRules(t)
	for _, k := range []string{"room_desks", "room_need_you"} {
		if r.Words[k] == "" {
			t.Errorf("rules.json words lacks %q", k)
		}
	}
	body := fnBody(t, readFile(t, "main.js"), "  renderRoom(")
	for _, need := range []string{"words.room_desks", "words.room_need_you", `"blocked"`} {
		if !strings.Contains(body, need) {
			t.Errorf("renderRoom lacks %q (F1)", need)
		}
	}
}

// F2: a missing znd shows in the count line before any press of Approve.
func TestCountLineNamesMissingZnd(t *testing.T) {
	src := readFile(t, "main.js")
	if !strings.Contains(fnBody(t, src, "  async refresh("), "st.reject") {
		t.Error("refresh does not keep the rejected znd run (F2)")
	}
	// RA.3 (R8): the source moved from countLine to the second row, sourceLine.
	if !strings.Contains(fnBody(t, src, "  sourceLine("), "this.state.reject") {
		t.Error("sourceLine does not show the rejected znd run (F2)")
	}
}

// F4: the border is 2 px in every state, so a focus ring changes colour and never size.
func TestFocusRingKeepsSize(t *testing.T) {
	src := readFile(t, "main.js")
	btn := fnBody(t, src, "  button(")
	if strings.Contains(btn, ".focus((s) => s.border_2()") {
		t.Error("button focus adds border_2: the button grows (F4)")
	}
	if !strings.Contains(btn, ".border_2()") {
		t.Error("button has no permanent border_2 (F4)")
	}
	desk := fnBody(t, src, "  renderDesk(")
	if !strings.Contains(desk, ".border_2()") || strings.Contains(desk, ".border_1()") {
		t.Error("desk is not a permanent 2 px border (F4)")
	}
}

// F5: desks and buttons are tab stops, and the floor copy takes Esc as Back.
func TestTabStopsAndFloorEsc(t *testing.T) {
	src := readFile(t, "main.js")
	if strings.Count(src, ".tab_index(") < 2 {
		t.Error("desks and buttons need tab_index (F5)")
	}
	floor := fnBody(t, src, "  renderFloor(")
	if !strings.Contains(floor, `"escape"`) {
		t.Error("floor has no Esc handler (F5)")
	}
}
