package station

// Run NR, turn NR.03 (SF.3): the engine repairs F6 to F9 of run SF. Written before the code. No
// JavaScript runs here: main.js and the data files are read as source, and the Go model below mirrors
// the occupancy of placeBuild (fence, cabins, paths) so the scale pick can be measured.

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// occModel is the occupied map of placeBuild for a one row plan of cabins of the given widths at
// whole scale s in a zone of zoneW by zoneH px: the fence ring, a margin round each cabin, and the
// path tiles. It returns the free yard tiles, the zone tiles and whether a rectangle of cw by ch tiles
// is still free (the crane).
func occModel(cabW []int, s, zoneW, zoneH, cw, ch int) (yard, zone int, craneFits bool) {
	const T, cabH = 16, 9
	n := len(cabW)
	pw := 2
	for _, w := range cabW {
		pw += w
	}
	pw += 2 * (n - 1)
	wt := zoneW / (T * s)
	if pw > wt {
		wt = pw
	}
	ht := zoneH / (T * s)
	if ht < 15 {
		ht = 15
	}
	occ := map[[2]int]bool{}
	block := func(x, y, w, h int) {
		for i := x; i < x+w; i++ {
			for j := y; j < y+h; j++ {
				occ[[2]int{i, j}] = true
			}
		}
	}
	for tx := 0; tx < wt; tx++ {
		block(tx, 0, 1, 1)
		block(tx, ht-1, 1, 1)
	}
	for ty := 0; ty < ht; ty++ {
		block(0, ty, 1, 1)
		block(wt-1, ty, 1, 1)
	}
	x := (wt - (pw - 2)) / 2
	y := ht - 15
	var doors []int
	for _, w := range cabW {
		block(x-1, y-1, w+2, cabH+1)
		doors = append(doors, x+w/2-1)
		x += w + 2
	}
	gx := wt / 2
	py := y + cabH
	x0, x1 := doors[0], doors[n-1]+1
	if gx < x0 {
		x0 = gx
	}
	if gx+1 > x1 {
		x1 = gx + 1
	}
	block(x0, py, x1-x0+1, 2)
	for k := 0; k < n-1; k++ {
		// the vertical paths between cabins
		cx := doors[k]
		_ = cx
	}
	block(gx, py+2, 2, ht-2-(py+2)+1)
	free := func(x, y, w, h int) bool {
		for i := x; i < x+w; i++ {
			for j := y; j < y+h; j++ {
				if occ[[2]int{i, j}] {
					return false
				}
			}
		}
		return true
	}
	zone = wt * ht
	yard = zone - len(occ)
	for j := 1; j <= ht-1-ch; j++ {
		for i := 1; i <= wt-1-cw; i++ {
			if free(i, j, cw, ch) {
				craneFits = true
			}
		}
	}
	return
}

// placePickWithReserveModel is the scale pick of NR.03: the largest whole scale at which the plan
// fits, the crane (12 by 4 tiles) has a free place and the yard is at least a third of the zone.
func placePickWithReserveModel(cabW []int, zoneW, zoneH int) int {
	for s := 6; s >= 1; s-- {
		pw := 2 + 2*(len(cabW)-1)
		for _, w := range cabW {
			pw += w
		}
		if pw*16*s > zoneW || 15*16*s > zoneH {
			continue
		}
		yard, zone, ok := occModel(cabW, s, zoneW, zoneH, 12, 4)
		if ok && yard*3 >= zone {
			return s
		}
	}
	return 1
}

// F6: three one-desk cabins on a 3440 px window. The old pick took scale 5, with no room for the
// crane and a yard of a quarter of the zone; the new pick keeps the crane and a third of yard.
func TestPlaceNR03ScalePickKeepsCraneAndYard(t *testing.T) {
	cabs := []int{10, 10, 10}
	if s, _ := placePickLayoutModel([]cabSpec{{10}, {10}, {10}}, 3440, 1392); s != 5 {
		t.Fatalf("the model of the old pick gives %d, expected 5 (the measured NR.01 view)", s)
	}
	yard, zone, ok := occModel(cabs, 5, 3440, 1392, 12, 4)
	if ok || yard*3 >= zone {
		t.Errorf("scale 5 should fail the reserve: crane fits %v, yard %d of %d tiles", ok, yard, zone)
	}
	if s := placePickWithReserveModel(cabs, 3440, 1392); s != 4 {
		t.Errorf("3 one-desk cabins at 3440 by 1392: scale %d, want 4", s)
	}
	yard, zone, ok = occModel(cabs, 4, 3440, 1392, 12, 4)
	if !ok || yard*3 < zone {
		t.Errorf("scale 4: crane fits %v, yard %d of %d tiles, want a crane and a third", ok, yard, zone)
	}
}

func TestPlaceNR03EngineSource(t *testing.T) {
	src := readFile(t, "main.js")
	for _, need := range []string{"function placeBuildAt(", "function placeBuild(", "SCENE_DEFAULT", "flipLite"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %s", need)
		}
	}
	// the pick retries at a smaller scale until the main landmark is placed and a third is open
	body := funcBody(t, src, "function placeBuild(")
	for _, need := range []string{"placeBuildAt(", ".main", ".open"} {
		if !strings.Contains(body, need) {
			t.Errorf("placeBuild does not retry on %s", need)
		}
	}
	// F6: nothing is placed outside the edge ring (props used to land under the bottom fence)
	if !strings.Contains(src, "const inside = ") {
		t.Errorf("placeBuildAt has no inside guard")
	}
	props := src[strings.Index(src, "// props gather round the landmarks"):strings.Index(src, "// lamps at the corners")]
	if !strings.Contains(props, "inside(") {
		t.Errorf("the props loop does not test inside")
	}
	if !strings.Contains(src, "placePickLayout(widths, zoneW, zoneH, cap, L)") {
		t.Errorf("placeBuildAt does not hand its scale cap to placePickLayout")
	}
}

// F7: a demo flip renders in two steps, the first with half the image budget.
func TestPlaceNR03FlipInTwoRenders(t *testing.T) {
	src := readFile(t, "main.js")
	tick := funcBody(t, src, "\n  async tickData(")
	if !strings.Contains(tick, "this.flipLite = true") || !strings.Contains(tick, "this.flipLite = false") {
		t.Errorf("tickData must set flipLite on a flip and clear it on the next poll")
	}
	rp := funcBody(t, src, "\n  renderPlace(")
	if !strings.Contains(rp, "flipLite") || !strings.Contains(rp, "image_budget / 2") {
		t.Errorf("renderPlace must halve the image budget while flipLite is set")
	}
}

// F8: the demo cast gives two count lines, the demo line and the counts, each on its own row.
func TestPlaceNR03CountLinesAreTwoRows(t *testing.T) {
	src := readFile(t, "main.js")
	body := funcBody(t, src, "\n  countLine(")
	demo := body[:strings.Index(body, "const working")]
	if !strings.Contains(demo, "return [this.rules.place.words.demo_line, [") {
		t.Errorf("the demo branch of countLine must return the demo line and the counts as two array entries")
	}
	// Run B49: the rows left the inspector; the status for the burn line takes the last line (the counts).
	if !strings.Contains(funcBody(t, src, "\n  writeStatus("), "lines[lines.length - 1]") {
		t.Errorf("writeStatus must take the counts from the last line of countLine")
	}
}

// F9: the picker lists Site, Station and no rooms scene; the one-place scene is named Site; the
// default scene is site-place. The rooms folder stays in the repo.
func TestPlaceNR03PickerAndDefault(t *testing.T) {
	var idx struct {
		Scenes []string `json:"scenes"`
	}
	b, err := os.ReadFile("../../scenes/index.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &idx); err != nil {
		t.Fatal(err)
	}
	got := strings.Join(idx.Scenes, ",")
	if got != "building-site-v2,orbital-yard,site-place,office,war-room,station-place,cat-cafe,comic-book,day-city,metro,neon-hub,pixel-office,pixel-station,warm-office,evening-office-3d,daylight-city-3d,neon-hub-3d,robot-studio-3d,lighthouse-bay-3d,moon-base-3d,cat-cafe-3d,building-site-3d" {
		t.Errorf("index.json lists %q, want building-site-v2,orbital-yard,site-place,office,war-room,station-place,cat-cafe,comic-book,day-city,metro,neon-hub,pixel-office,pixel-station,warm-office,evening-office-3d,daylight-city-3d,neon-hub-3d,robot-studio-3d,lighthouse-bay-3d,moon-base-3d,cat-cafe-3d,building-site-3d", got)
	}
	if _, err := os.Stat("../../scenes/site/scene.json"); err != nil {
		t.Errorf("the rooms folder must stay in the repo: %v", err)
	}
	// DR.03 (F9): the card of the place reads "Site yard" (scene.json); its place.json keeps "Site"
	for f, title := range map[string]string{"../../scenes/site-place/scene.json": "Site yard", "../../scenes/site-place/place.json": "Site"} {
		var sc struct {
			Title string `json:"title"`
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(b, &sc); err != nil {
			t.Fatal(err)
		}
		if sc.Title != title {
			t.Errorf("%s title = %q, want %q", f, sc.Title, title)
		}
	}
	src := readFile(t, "main.js")
	if !strings.Contains(src, `const SCENE_DEFAULT = "site-place";`) {
		t.Errorf("main.js has no SCENE_DEFAULT site-place")
	}
	if strings.Contains(src, "|| SCENE_FALLBACK)") && strings.Count(src, "shared(SCENE_SLOT) || SCENE_FALLBACK") > 0 {
		t.Errorf("an empty scene slot must read SCENE_DEFAULT, not SCENE_FALLBACK")
	}
}
