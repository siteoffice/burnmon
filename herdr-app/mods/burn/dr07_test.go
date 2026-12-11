package burn

// Run DR, turn DR.07 (run file 2026-12-08, section 5): the corner radius is a token each skin sets,
// and the burn line names the skin night, paper or arcade. Source checks only: no JavaScript runs.

import (
	"strings"
	"testing"
)

func TestDR07RadiiAndNameFollowTheSkin(t *testing.T) {
	src := readFile(t, "main.js")
	for _, need := range []string{"radius_ref", "tf.skins", "  rad(base)", "  skinLabel()"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	if strings.Contains(src, ".rounded(s.card.radius)") {
		t.Error("main.js still draws the card with the bare radius of the style block")
	}
	if !strings.Contains(src, ".rounded(this.rad(s.card.radius))") {
		t.Error("the card does not use the skin radius")
	}
	if !strings.Contains(src, ".items_center().justify_center().flex_none().rounded(this.rad(b.radius)).track_focus(this.fh(id))") {
		t.Error("the buttons of the burn line do not use the skin radius")
	}
	// The burn line shows the label of the skin (night, paper, arcade), not the file name.
	if !strings.Contains(src, `this.button("line-skin", demo ? dm.skin : this.skinLabel()`) {
		t.Error("the burn line does not show the skin label")
	}
}
