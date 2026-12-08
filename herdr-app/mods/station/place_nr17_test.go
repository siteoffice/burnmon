package station

// Night run NR, turn NR.17 (step P.5 for the war room): repairs of the look file NR.16. The kit is read as
// data and the drawing script as source. No JavaScript and no Python run here.

import (
	"strings"
	"testing"
)

// Blocker 2: the main landmark stands in the middle, not under the screen wall.
func TestWarRoomMapTableInTheMiddle(t *testing.T) {
	m := loadWarRoomKit(t)
	for _, raw := range m["landmarks"].([]interface{}) {
		lm := raw.(map[string]interface{})
		if lm["part"] != "map_table" {
			continue
		}
		an := lm["anchor"].(map[string]interface{})
		for _, k := range []string{"row", "rows"} {
			y := an[k].([]interface{})[1].(string)
			if !strings.HasPrefix(y, "centre") {
				t.Errorf("map table anchor %s y is %q, want a centre ref", k, y)
			}
		}
		return
	}
	t.Fatal("no map_table landmark")
}

// Polish 3: the blast door is a square sliding door with a red frame and a slot window, not a second vault.
func TestWarRoomBlastDoorIsNotAVault(t *testing.T) {
	src := readFile(t, "../../../tools/station_atlas/place_war_room_lm.py")
	i := strings.Index(src, "def blast_door")
	j := strings.Index(src[i:], "\ndef bunk")
	body := src[i : i+j]
	if strings.Contains(body, "ellipse") {
		t.Error("blast_door still draws a wheel (ellipse)")
	}
	if !strings.Contains(body, "sliding") {
		t.Error("blast_door comment does not say sliding")
	}
}
