package station

// Night run NR, turn NR.07 (block G): the place engine draws any place from data. No JavaScript runs
// here: main.js is read as source, place.json and rules.json as data, and the Go models below mirror
// the pure functions of main.js (placeRef, placeMoverIndex, placeCountPart, the fit with an inset).

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

var (
	reBlockComment = regexp.MustCompile(`(?s)/\*.*?\*/`)
	reLineComment  = regexp.MustCompile(`(?m)//[^\n]*`)
)

func stripJSComments(s string) string {
	return reLineComment.ReplaceAllString(reBlockComment.ReplaceAllString(s, ""), "")
}

// placeEngineCode is the code of the place engine: the block from "---- the place engine" to the
// class, and the two methods that read place.json (placeRooms, renderPlace), comments removed.
func placeEngineCode(t *testing.T) string {
	t.Helper()
	src := readFile(t, "main.js")
	i := strings.Index(src, "// ---- the place engine")
	j := strings.Index(src, "export default class")
	if i < 0 || j < i {
		t.Fatalf("main.js has no place engine block")
	}
	return stripJSComments(src[i:j] + funcBody(t, src, "\n  placeRooms(") + funcBody(t, src, "\n  renderPlace("))
}

func TestPlaceEngineHasNoSiteWords(t *testing.T) {
	code := strings.ToLower(placeEngineCode(t))
	first := []string{"cabin", "crane", "yard", "generator", "crate", "pigeon"}
	second := []string{"mixer", "fence", "plank", "puddle", "excavator", "toilet", "picnic", "pallets", "jib", `"c2"`, `"c4"`}
	for _, w := range append(first, second...) {
		if strings.Contains(code, w) {
			t.Errorf("the place engine code holds the site word %q (it belongs in place.json)", w)
		}
	}
}

// ---- place.json ----

type jm = map[string]interface{}

func loadPlaceJSON(t *testing.T) jm {
	t.Helper()
	var m jm
	if err := json.Unmarshal([]byte(readFile(t, "../../scenes/site-place/place.json")), &m); err != nil {
		t.Fatalf("place.json: %v", err)
	}
	return m
}

func asMap(v interface{}) jm {
	m, _ := v.(jm)
	return m
}

func asList(v interface{}) []interface{} {
	l, _ := v.([]interface{})
	return l
}

func asStr(v interface{}) string {
	s, _ := v.(string)
	return s
}

func asNum(v interface{}) int {
	f, _ := v.(float64)
	return int(f)
}

type placeRulesNR07 struct {
	Place map[string]interface{} `json:"place"`
}

func loadRulesNR07(t *testing.T) placeRulesNR07 {
	t.Helper()
	var r placeRulesNR07
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatalf("rules.json: %v", err)
	}
	return r
}

// namedParts lists every part name a place.json key points at.
func namedParts(pj jm) []string {
	var out []string
	add := func(v interface{}) {
		if s := asStr(v); s != "" {
			out = append(out, s)
		}
	}
	g := asMap(pj["ground"])
	add(g["day"])
	add(g["night"])
	if o := asMap(pj["outside"]); o != nil {
		add(o["day"])
		add(o["night"])
		for _, e := range asList(o["extra"]) {
			add(asMap(e)["part"])
		}
	}
	e := asMap(pj["edge"])
	for _, k := range []string{"top", "bottom", "side"} {
		for _, kk := range []string{"one", "eight", "night_one", "night_eight"} {
			add(asMap(e[k])[kk])
		}
	}
	if c := asMap(e["corner"]); c != nil {
		for _, v := range c {
			add(v)
		}
	}
	gt := asMap(e["gate"])
	add(gt["open"])
	add(gt["shut"])
	for _, d := range []string{"h", "v"} {
		add(asMap(asMap(pj["paths"])[d])["one"])
		add(asMap(asMap(pj["paths"])[d])["eight"])
	}
	for _, r := range asList(pj["rooms"]) {
		rm := asMap(r)
		add(asMap(rm["picture"])["day"])
		add(asMap(rm["picture"])["night"])
		add(asMap(rm["door_glow"])["part"])
		for _, f := range asList(rm["furniture"]) {
			add(asMap(f)["part"])
		}
	}
	d := asMap(pj["desk"])
	dp := asMap(d["parts"])
	add(dp["desk"])
	add(dp["chair"])
	add(dp["monitor_off"])
	for _, p := range asList(dp["monitor_on"]) {
		add(p)
	}
	for _, l := range asList(d["life"]) {
		add(asMap(l)["part"])
	}
	w := asMap(pj["workers"])
	pat := asStr(w["part"])
	looks := asNum(w["looks"])
	for _, s := range asMap(w["state"]) {
		for _, p := range asList(asMap(s)["poses"]) {
			for i := 0; i < looks; i++ {
				out = append(out, strings.NewReplacer("{look}", strconv.Itoa(i), "{pose}", asStr(p)).Replace(pat))
			}
		}
	}
	add(asMap(w["no_agent"])["part"])
	for _, m := range asMap(pj["marks"]) {
		add(asMap(m)["part"])
	}
	for _, l := range asList(pj["landmarks"]) {
		lm := asMap(l)
		add(lm["part"])
		for _, v := range asMap(lm["variants"]) {
			stem := asStr(asMap(v)["stem"])
			out = append(out, stem+"_0")
			for _, lf := range asList(lm["life"]) {
				for _, sfx := range asList(asMap(lf)["frames"]) {
					out = append(out, stem+asStr(sfx))
				}
			}
		}
		for _, lf := range asList(lm["life"]) {
			le := asMap(lf)
			add(le["swap"])
			add(asMap(le["loop"])["part"])
			if c := asMap(le["count"]); c != nil {
				for i := 1; i <= asNum(c["max"]); i++ {
					out = append(out, asStr(c["stem"])+strconv.Itoa(i))
				}
			}
		}
	}
	pr := asMap(pj["props"])
	for _, ks := range asMap(pr["kinds"]) {
		for _, k := range asList(ks) {
			out = append(out, strings.Replace(asStr(pr["part"]), "{kind}", asStr(k), 1))
		}
	}
	lp := asMap(pj["lamps"])
	add(lp["day"])
	add(lp["night"])
	add(asMap(lp["pool"])["part"])
	for _, f := range asList(asMap(pj["mover"])["frames"]) {
		add(f)
	}
	for _, f := range asList(asMap(pj["nofar"])["frames"]) {
		add(f)
	}
	return out
}

func lifeAndWhenKeys(pj jm) []string {
	var out []string
	for _, l := range asList(pj["landmarks"]) {
		lm := asMap(l)
		if w := asStr(lm["when"]); w != "" {
			out = append(out, w)
		}
		for _, lf := range asList(lm["life"]) {
			out = append(out, asStr(asMap(lf)["key"]))
		}
	}
	for _, lf := range asList(asMap(pj["desk"])["life"]) {
		out = append(out, asStr(asMap(lf)["key"]))
	}
	if k := asStr(asMap(pj["nofar"])["sweep_key"]); k != "" {
		out = append(out, k)
	}
	for _, k := range asList(asMap(pj["demo"])["keys"]) {
		out = append(out, asStr(k))
	}
	return out
}

func TestPlaceJsonShape(t *testing.T) {
	pj := loadPlaceJSON(t)
	for _, k := range []string{"ground", "outside", "edge", "paths", "layout", "rooms", "desk", "workers", "marks",
		"landmarks", "props", "lamps", "mover", "nofar", "ink", "demo", "lines", "gags", "parts"} {
		if _, ok := pj[k]; !ok {
			t.Errorf("place.json lacks the key %q", k)
		}
	}
	for _, old := range []string{"cabins", "clusters", "cluster_props", "layouts", "demo_line"} {
		if _, ok := pj[old]; ok {
			t.Errorf("place.json still has the old key %q", old)
		}
	}
	parts := asMap(pj["parts"])
	for _, n := range namedParts(pj) {
		if _, ok := parts[n]; !ok {
			t.Errorf("place.json names the part %q and has no such part", n)
		}
	}
	main, gate := 0, 0
	for _, l := range asList(pj["landmarks"]) {
		lm := asMap(l)
		if lm["main"] == true {
			main++
		}
		if asStr(lm["role"]) == "gate_sign" {
			gate++
		}
		a := asMap(lm["anchor"])
		if a["row"] == nil || a["rows"] == nil {
			t.Errorf("landmark %v has no anchor for row and rows", lm["name"])
		}
		if tl := asList(lm["tiles"]); len(tl) != 2 || asNum(tl[0]) <= 0 || asNum(tl[1]) <= 0 {
			t.Errorf("landmark %v has no tiles", lm["name"])
		}
		if _, ok := lm["order"].(float64); !ok {
			t.Errorf("landmark %v has no order", lm["name"])
		}
	}
	if main != 1 {
		t.Errorf("%d landmarks have main true, want exactly 1", main)
	}
	if gate > 1 {
		t.Errorf("%d landmarks have role gate_sign, want at most 1", gate)
	}
	known := map[string]bool{}
	for _, k := range asList(loadRulesNR07(t).Place["engine_keys"]) {
		known[asStr(k)] = true
	}
	if len(known) == 0 {
		t.Fatalf("rules.json place.engine_keys is missing")
	}
	for _, k := range lifeAndWhenKeys(pj) {
		if !known[k] {
			t.Errorf("place.json uses the key %q that the engine does not know", k)
		}
	}
	rooms := asList(asMap(pj["demo"])["rooms"])
	desks := 0
	seen := map[string]bool{}
	for _, r := range rooms {
		for _, d := range asList(asMap(r)["desks"]) {
			desks++
			if asMap(d)["agent"] == true {
				seen[asStr(asMap(d)["status"])] = true
			}
		}
	}
	if len(rooms) != 3 || desks != 8 {
		t.Errorf("demo cast has %d rooms and %d desks, want 3 and 8", len(rooms), desks)
	}
	for _, st := range []string{"working", "blocked", "done", "idle"} {
		if !seen[st] {
			t.Errorf("demo cast shows no %s desk", st)
		}
	}
	if asStr(pj["name"]) != "site-place" || asNum(pj["schema"]) != 0 {
		t.Errorf("place.json header wrong")
	}
}

func TestRulesPlaceBlockNeutral(t *testing.T) {
	pl := loadRulesNR07(t).Place
	for _, k := range []string{"demo", "landmark_order", "ink"} {
		if _, ok := pl[k]; ok {
			t.Errorf("rules.json place.%s moved to place.json", k)
		}
	}
	nf := asMap(pl["nofar"])
	for _, k := range []string{"key_lines", "sweep_lines"} {
		if _, ok := nf[k]; ok {
			t.Errorf("rules.json place.nofar.%s moved to place.json", k)
		}
	}
	w := asMap(pl["words"])
	if asStr(w["open_room"]) == "" {
		t.Errorf("rules.json place.words.open_room is missing")
	}
	if _, ok := w["open_cabin"]; ok {
		t.Errorf("rules.json place.words.open_cabin should be open_room")
	}
}

// ---- the anchor refs: the site keeps its numbers ----

// placeRefModel is placeRef of main.js: base left/top 0 (plus the inset), right and bottom the size
// of the plan, centre and gate half of it, then +n or -n tiles.
func placeRefModel(ref string, size, inset int) int {
	m := regexp.MustCompile(`^(left|right|top|bottom|centre|gate)?([+-][0-9]+)?$`).FindStringSubmatch(ref)
	if m == nil {
		panic("bad ref " + ref)
	}
	base := 0
	switch m[1] {
	case "left", "top":
		base = inset
	case "right", "bottom":
		base = size - inset
	case "centre", "gate":
		base = size / 2
	}
	n := 0
	if m[2] != "" {
		n, _ = strconv.Atoi(m[2])
	}
	return base + n
}

func TestPlaceAnchorsKeepTheSite(t *testing.T) {
	pj := loadPlaceJSON(t)
	old := func(rows bool, wt, ht int) map[string][2]int {
		gx := wt / 2
		if !rows {
			return map[string][2]int{"crane": {1, 1}, "container": {wt - 8, 1}, "pallets": {wt - 7, 4}, "skip": {1, 6}, "excavator": {wt - 9, ht - 4},
				"hole": {wt/2 + 8, 3}, "mixer": {wt/2 - 1, 1}, "picnic": {wt/2 - 10, 2}, "toilet": {7, ht - 4}, "coffee": {11, ht - 3},
				"generator": {gx - 6, ht - 4}, "crate": {gx + 5, ht - 3}, "puddle": {gx + 8, ht - 5}, "gate_board": {gx + 7, ht - 3},
				"xmas tree": {gx - 6, ht - 3}}
		}
		return map[string][2]int{"crane": {1, 1}, "container": {wt - 7, 1}, "pallets": {wt - 6, 4}, "skip": {1, 9}, "excavator": {wt - 8, ht - 4},
			"hole": {wt - 6, ht - 9}, "mixer": {wt - 5, ht - 13}, "picnic": {1, ht - 4}, "toilet": {1, ht - 8}, "coffee": {5, ht - 3},
			"generator": {1, ht - 12}, "crate": {wt - 9, ht - 3}, "puddle": {wt - 8, 7}, "gate_board": {gx + 7, ht - 3},
			"xmas tree": {gx - 6, ht - 3}}
	}
	for _, c := range []struct {
		key    string
		rows   bool
		wt, ht int
	}{{"row", false, 43, 15}, {"rows", true, 24, 21}, {"row", false, 60, 15}} {
		want := old(c.rows, c.wt, c.ht)
		got := 0
		for _, l := range asList(pj["landmarks"]) {
			lm := asMap(l)
			a := asList(asMap(lm["anchor"])[c.key])
			x, y := placeRefModel(asStr(a[0]), c.wt, 0), placeRefModel(asStr(a[1]), c.ht, 0)
			w := want[asStr(lm["name"])]
			if [2]int{x, y} != w {
				t.Errorf("%s wt %d ht %d: %v anchors at %d,%d, the site had %v", c.key, c.wt, c.ht, lm["name"], x, y, w)
			}
			got++
		}
		if got != len(want) {
			t.Errorf("%s: %d landmarks, the site had %d", c.key, got, len(want))
		}
	}
}

// ---- the mover ----

// placeMoverIndexModel is placeMoverIndex of main.js: the spot stays for `stay` data ticks, then goes to
// another one: the index is a sum of hashed steps, each 1 to n-1 spots.
func placeMoverIndexModel(tick, n, stay int) int {
	if n < 2 {
		return 0
	}
	bucket := tick
	if bucket < 0 {
		bucket = 0
	}
	bucket /= stay
	i := 0
	for b := 1; b <= bucket; b++ {
		h := uint32(uint32(b) * 2654435761)
		i = (i + 1 + int(h%uint32(n-1))) % n
	}
	return i
}

func TestPlaceMoverSpots(t *testing.T) {
	pj := loadPlaceJSON(t)
	mv := asMap(pj["mover"])
	spots := asList(mv["spots"])
	if len(spots) != 1 || asStr(asMap(spots[0])["edge"]) != "top" || asNum(asMap(spots[0])["from"]) != 2 || asNum(asMap(spots[0])["every"]) != 4 {
		t.Fatalf("the site mover needs the spot {edge top, from 2, every 4}: %v", spots)
	}
	stay := asNum(mv["stay_ticks"])
	if stay != 10 {
		t.Fatalf("stay_ticks = %d, want 10", stay)
	}
	for _, wt := range []int{24, 43, 60} {
		var posts []int
		for x := asNum(asMap(spots[0])["from"]); x <= placeRefModel(asStr(asMap(spots[0])["to"]), wt, 0); x += asNum(asMap(spots[0])["every"]) {
			posts = append(posts, x)
		}
		for tick := 0; tick < 300; tick++ {
			old := placePigeonPostModel(tick, wt)
			got := posts[placeMoverIndexModel(tick, len(posts), stay)]
			if got != old {
				t.Fatalf("wt %d tick %d: mover at %d, the pigeon stood at %d", wt, tick, got, old)
			}
		}
	}
	src := readFile(t, "main.js")
	for _, want := range []string{"function placeMoverIndex(", "free_desk", "spot.landmark", "spot.edge"} {
		if !strings.Contains(src, want) {
			t.Errorf("main.js lacks %q (the three kinds of mover spot)", want)
		}
	}
}

// ---- life keys and the growing stack ----

func placeCountPartModel(stem string, max, n int) string {
	if n > max {
		n = max
	}
	return stem + strconv.Itoa(n)
}

func TestPlaceStackCount(t *testing.T) {
	for n, want := range map[int]string{0: "pizza_0", 3: "pizza_3", 5: "pizza_5", 9: "pizza_5"} {
		if got := placeCountPartModel("pizza_", 5, n); got != want {
			t.Errorf("working_count %d: %s, want %s", n, got, want)
		}
	}
	src := readFile(t, "main.js")
	if !strings.Contains(src, "function placeCountPart(") || !strings.Contains(src, "working_count") {
		t.Errorf("main.js lacks placeCountPart or the key working_count")
	}
}

func TestPlaceLifeKeys(t *testing.T) {
	code := placeEngineCode(t)
	for _, k := range []string{"any_working", "all_working", "all_idle", "working_count"} {
		if !strings.Contains(code, k) {
			t.Errorf("the engine does not work out the key %s", k)
		}
	}
	// the engine keys of rules.json are the ones the engine works out or reads from the clock
	got := []string{}
	for _, k := range asList(loadRulesNR07(t).Place["engine_keys"]) {
		got = append(got, asStr(k))
	}
	sort.Strings(got)
	want := []string{"all_done", "all_idle", "all_working", "any_working", "burn_high", "december", "done_just_now", "friday_late", "long_run", "lunch",
		"monday_am", "night", "no_agents", "working_count"}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("engine_keys = %v, want %v", got, want)
	}
	// a life entry that names a key the engine lacks must fail here, not be skipped at run time
	if strings.Contains(code, "unknown key") {
		t.Errorf("an unknown life key is a test failure, not a run time skip")
	}
}

// ---- outside and inset ----

func placePlanModel(w, h, inset int) (int, int) { return w + 2*inset, h + 2*inset }

func TestPlaceOutsideAndInset(t *testing.T) {
	if w, h := placePlanModel(20, 15, 2); w != 24 || h != 19 {
		t.Errorf("inset 2 adds 4 tiles to the plan: %d by %d", w, h)
	}
	pj := loadPlaceJSON(t)
	if pj["outside"] != nil {
		t.Errorf("the site has outside null (no space beyond the edge)")
	}
	if asNum(asMap(pj["edge"])["inset"]) != 0 {
		t.Errorf("the site edge has inset 0")
	}
	code := placeEngineCode(t)
	for _, want := range []string{"P.outside", "inset", "E = P.edge", "E.gate", "E.corner"} {
		if !strings.Contains(code, want) {
			t.Errorf("the engine code lacks %s", want)
		}
	}
}

func TestPlaceLoaderReadsRooms(t *testing.T) {
	src := stripJSComments(readFile(t, "main.js"))
	body := funcBody(t, src, "\n  async syncScene(")
	if !strings.Contains(body, "!pl.rooms") || strings.Contains(body, "!pl.cabins") {
		t.Errorf("the loader must require rooms, not cabins")
	}
	for _, want := range []string{"function placeRoomFor(", "function placeRef(", "placeRooms("} {
		if !strings.Contains(src, want) {
			t.Errorf("main.js lacks %q", want)
		}
	}
}
