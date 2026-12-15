package station

// Run DR, turn DR.07 (run file 2026-12-08, section 5): the picker names the three skins night, paper
// and arcade (labels from the skins table of the token file), keeps the stock Herdr skins under
// their own names, and draws its cards with the radius of the skin that shows. Source checks only.

import (
	"strings"
	"testing"
)

func TestDR07PickerNamesAndRadius(t *testing.T) {
	src := readFile(t, "main.js")
	for _, need := range []string{"radius_ref", "tf.skins", "  rad(base)", "  skinLabel(name)"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	body := fnBody(t, src, "  renderSkins(")
	if !strings.Contains(body, "this.skinLabel(c.name)") {
		t.Error("renderSkins does not name a card through skinLabel")
	}
	if !strings.Contains(body, "this.rad(4)") {
		t.Error("renderSkins does not draw the card with the skin radius")
	}
	r := loadSK2Rules(t)
	if got := strings.Join(r.SkinZndFirst, ","); got != "znd-dark,znd-light,arcade,afterhours,blueprint,hi-vis,orbit,comic" {
		t.Errorf("skin_znd_first = %s, want the eight ZND skins in order", got)
	}
}
