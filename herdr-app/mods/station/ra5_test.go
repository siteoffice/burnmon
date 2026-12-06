package station

// Run RA, turn RA.5: repairs of the RA.4 blind check findings F2, F3, F4, F12 and F13
// (C:\ZND\10_holding\04_assets\2026-12-06_ra_blind_check.md). No JavaScript runs: these
// tests read main.js and rules.json as source or data.

import (
	"strings"
	"testing"
)

type ra5Rules struct {
	Desk struct {
		CellW int `json:"cell_w"`
	} `json:"desk"`
	Room struct {
		MaxDesks []struct {
			Columns int `json:"columns"`
			N       int `json:"n"`
		} `json:"max_desks"`
		PlantMaxColumns int `json:"plant_max_columns"`
		PlantMaxDesks   int `json:"plant_max_desks"`
	} `json:"room"`
	Words map[string]string `json:"words"`
}

func loadRA5(t *testing.T) ra5Rules {
	t.Helper()
	var r ra5Rules
	if err := jsonInto(readFile(t, "rules.json"), &r); err != nil {
		t.Fatal(err)
	}
	return r
}

// F2: a room never cuts a desk without a mark. Desks beyond the room's limit become one
// "+n more" cell with a hover; a desk that needs you is kept among the shown ones.
func TestF2HiddenDesksGetAMark(t *testing.T) {
	r := loadRA5(t)
	if len(r.Room.MaxDesks) < 3 {
		t.Fatalf("rules.json room.max_desks has %d bands, want one per column count", len(r.Room.MaxDesks))
	}
	if r.Words["more"] == "" {
		t.Error("rules.json words lacks more (the +n more cell)")
	}
	src := readFile(t, "main.js")
	pick := topBody(t, src, "function pickVisible(")
	for _, need := range []string{`"blocked"`, "hidden", "shown"} {
		if !strings.Contains(pick, need) {
			t.Errorf("pickVisible lacks %q", need)
		}
	}
	room := fnBody(t, src, "  renderRoom(")
	for _, need := range []string{"pickVisible(", "words.more", ".tooltip("} {
		if !strings.Contains(room, need) {
			t.Errorf("renderRoom lacks %q", need)
		}
	}
}

// F3: the plant column is kept only where the room is wide enough; a narrow room gives
// the whole width to its desks.
func TestF3PlantOnlyInWideRooms(t *testing.T) {
	r := loadRA5(t)
	if r.Room.PlantMaxColumns <= 0 || r.Room.PlantMaxDesks <= 0 {
		t.Fatal("rules.json room lacks plant_max_columns or plant_max_desks")
	}
	src := readFile(t, "main.js")
	room := fnBody(t, src, "  renderRoom(")
	for _, need := range []string{"plant_max_columns", "plant_max_desks", "showPlant"} {
		if !strings.Contains(room, need) {
			t.Errorf("renderRoom lacks %q", need)
		}
	}
	if strings.Contains(room, ".pr(r.room.plant_w + 12)") {
		t.Error("renderRoom keeps the plant column for every room")
	}
}

// F4: an empty desk selected does not hide the agent that has needed you longest.
func TestF4EmptySelectionKeepsLongestWaiting(t *testing.T) {
	src := readFile(t, "main.js")
	insp := fnBody(t, src, "renderInspector(_cx) {")
	if strings.Contains(insp, "sel ? null : longestWaiting") {
		t.Error("an empty-desk selection still hides the longest waiting agent")
	}
	if !strings.Contains(insp, "longestWaiting(list)") {
		t.Error("renderInspector lacks the longest waiting fallback")
	}
}

// F12: the state word with its age fits a desk, so "needs you 53 min" is not cut at the unit.
func TestF12DeskWideEnoughForWordAndAge(t *testing.T) {
	r := loadRA5(t)
	if r.Desk.CellW < 104 {
		t.Errorf("desk.cell_w = %d, want 104 or more for \"needs you 53 min\" at 11 px", r.Desk.CellW)
	}
}

// F13: the title line is empty when the title only repeats the desk name.
func TestF13TitleNotRepeatedUnderName(t *testing.T) {
	src := readFile(t, "main.js")
	desk := fnBody(t, src, "  renderDesk(")
	if !strings.Contains(desk, "d.title !== name") {
		t.Error("renderDesk shows the title even when it equals the desk name")
	}
}
