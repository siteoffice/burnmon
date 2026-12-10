package station

// Run B27, turn B27.2, scope step 6: the scene tiles of the Theme view are at most 280 px wide, the skin
// tiles at most 200 px, both on the grid of 8 (the grid gap), so more fit in a row. Source checks only.

import (
	"regexp"
	"strconv"
	"testing"
)

func constNumber(t *testing.T, src, name string) int {
	t.Helper()
	m := regexp.MustCompile(`(?m)^const ` + name + ` = (\d+);`).FindStringSubmatch(src)
	if m == nil {
		t.Fatalf("main.js has no number constant %s", name)
	}
	n, _ := strconv.Atoi(m[1])
	return n
}

func TestB27TileWidths(t *testing.T) {
	src := readFile(t, "main.js")
	pick, skin := constNumber(t, src, "PICK_W"), constNumber(t, src, "SKIN_W")
	if pick > 280 || pick%8 != 0 {
		t.Errorf("PICK_W = %d: want at most 280 and a multiple of 8", pick)
	}
	if skin > 200 || skin%8 != 0 {
		t.Errorf("SKIN_W = %d: want at most 200 and a multiple of 8", skin)
	}
	if h := constNumber(t, src, "PICK_IMG_H"); h*16 > (pick-16)*9+16*8 {
		t.Errorf("PICK_IMG_H = %d is taller than a 16:9 picture of %d px plus one grid step", h, pick-16)
	}
}
