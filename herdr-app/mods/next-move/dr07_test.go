package nextmove

// Run DR, turn DR.07 (run file 2026-12-08, section 5): the corner radius is a token each skin sets.
// The mod reads the skins table of the token file and draws cards, buttons and rail entries with
// the radius of the skin that shows. Source checks only: no JavaScript runs.

import (
	"regexp"
	"strings"
	"testing"
)

func TestDR07RadiiFollowTheSkin(t *testing.T) {
	src := readFile(t, "main.js")
	for _, need := range []string{"radius_ref", "tf.skins", "settings()", "  rad(base)"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	if !regexp.MustCompile(`import \{[^}]*\bsettings\b[^}]*\} from "herdr"`).MatchString(src) {
		t.Error("main.js does not import settings from herdr")
	}
	// Card, button and rail entry radii go through rad(): never the bare number of the style block.
	for _, bad := range []string{".rounded(b.radius)", ".rounded(s.card.radius)", ".rounded(c.radius)", ".rounded(re.radius)"} {
		if strings.Contains(src, bad) {
			t.Errorf("main.js still draws %s without the skin radius", bad)
		}
	}
	for _, want := range []string{".rounded(this.rad(b.radius))", ".rounded(this.rad(s.card.radius))", ".rounded(this.rad(c.radius))", ".rounded(this.rad(re.radius))"} {
		if !strings.Contains(src, want) {
			t.Errorf("main.js lacks %s", want)
		}
	}
}
