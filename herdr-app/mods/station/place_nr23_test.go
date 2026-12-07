package station

// Night run NR, turn NR.23 (block L, life by the clock). The five keys december, monday_am, lunch,
// long_run and all_done: their numbers are in rules.json (gags), the engine works them out on the data
// tick (placeClockKeys in main.js, mirrored here as the other tests do), and every place carries a life
// entry with an overlay and a hover text for each, plus the desk object of long_run. No JavaScript runs.

import (
	"encoding/json"
	"image"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type nr23Gags struct {
	MondayBefore int `json:"monday_before"`
	LunchFrom    int `json:"lunch_from"`
	LunchTo      int `json:"lunch_to"`
	LongRunS     int `json:"long_run_s"`
}

type nr23Agent struct {
	status string
	ageS   int
}

// nr23ClockKeys mirrors placeClockKeys of main.js. month is 0 to 11, weekday 0 to 6 (1 is Monday).
func nr23ClockKeys(g nr23Gags, list []nr23Agent, month, weekday, hour int) []string {
	var out []string
	if month == 11 {
		out = append(out, "december")
	}
	if weekday == 1 && hour < g.MondayBefore {
		out = append(out, "monday_am")
	}
	if hour >= g.LunchFrom && hour < g.LunchTo {
		out = append(out, "lunch")
	}
	working, done := 0, 0
	long := false
	for _, a := range list {
		if a.status == "working" {
			working++
			if a.ageS >= g.LongRunS {
				long = true
			}
		}
		if a.status == "done" {
			done++
		}
	}
	if long {
		out = append(out, "long_run")
	}
	if working == 0 && done > 0 {
		out = append(out, "all_done")
	}
	return out
}

func nr23Has(keys []string, k string) bool {
	for _, x := range keys {
		if x == k {
			return true
		}
	}
	return false
}

func loadNR23Gags(t *testing.T) nr23Gags {
	t.Helper()
	var r struct {
		Gags nr23Gags `json:"gags"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatalf("rules.json: %v", err)
	}
	return r.Gags
}

func TestNR23RulesHoldTheClockNumbers(t *testing.T) {
	g := loadNR23Gags(t)
	if g.MondayBefore != 10 || g.LunchFrom != 12 || g.LunchTo != 13 || g.LongRunS != 3600 {
		t.Errorf("rules.json gags: monday_before %d, lunch %d to %d, long_run_s %d; want 10, 12 to 13, 3600",
			g.MondayBefore, g.LunchFrom, g.LunchTo, g.LongRunS)
	}
	known := map[string]bool{}
	for _, k := range asList(loadRulesNR07(t).Place["engine_keys"]) {
		known[asStr(k)] = true
	}
	for _, k := range []string{"december", "monday_am", "lunch", "long_run", "all_done"} {
		if !known[k] {
			t.Errorf("rules.json place.engine_keys lacks %q", k)
		}
	}
}

func TestNR23ClockKeysOnAFixedClock(t *testing.T) {
	g := nr23Gags{MondayBefore: 10, LunchFrom: 12, LunchTo: 13, LongRunS: 3600}
	quiet := []nr23Agent{{"idle", 5}}
	cases := []struct {
		name   string
		list   []nr23Agent
		month  int
		wd, hr int
		key    string
		want   bool
	}{
		{"december on 1 Dec", quiet, 11, 2, 15, "december", true},
		{"december on 31 Dec", quiet, 11, 4, 15, "december", true},
		{"no december in November", quiet, 10, 2, 15, "december", false},
		{"no december in January", quiet, 0, 2, 15, "december", false},
		{"monday 09", quiet, 5, 1, 9, "monday_am", true},
		{"monday 00", quiet, 5, 1, 0, "monday_am", true},
		{"monday 10 is over", quiet, 5, 1, 10, "monday_am", false},
		{"tuesday 09", quiet, 5, 2, 9, "monday_am", false},
		{"sunday 09", quiet, 5, 0, 9, "monday_am", false},
		{"lunch 12", quiet, 5, 3, 12, "lunch", true},
		{"lunch 12 of any weekday", quiet, 5, 6, 12, "lunch", true},
		{"no lunch at 11", quiet, 5, 3, 11, "lunch", false},
		{"no lunch at 13", quiet, 5, 3, 13, "lunch", false},
		{"long run at 3600", []nr23Agent{{"working", 3600}}, 5, 3, 15, "long_run", true},
		{"no long run at 3599", []nr23Agent{{"working", 3599}}, 5, 3, 15, "long_run", false},
		{"an idle agent is no long run", []nr23Agent{{"idle", 9000}}, 5, 3, 15, "long_run", false},
		{"one long worker of two", []nr23Agent{{"working", 10}, {"working", 7200}}, 5, 3, 15, "long_run", true},
		{"all done: done and idle", []nr23Agent{{"done", 30}, {"idle", 5}}, 5, 3, 15, "all_done", true},
		{"not all done while one works", []nr23Agent{{"done", 30}, {"working", 5}}, 5, 3, 15, "all_done", false},
		{"not all done with no agent at all", nil, 5, 3, 15, "all_done", false},
		{"not all done with only idle agents", quiet, 5, 3, 15, "all_done", false},
	}
	for _, c := range cases {
		got := nr23Has(nr23ClockKeys(g, c.list, c.month, c.wd, c.hr), c.key)
		if got != c.want {
			t.Errorf("%s: key %s is %v, want %v", c.name, c.key, got, c.want)
		}
	}
}

func TestNR23EngineCodeHasTheKeysAndTheOverlay(t *testing.T) {
	code := readFile(t, "main.js")
	for _, w := range []string{"function placeClockKeys(", "placeClockKeys(this.rules.gags", "e.overlay", "W.long_run", "pr.clock_keys"} {
		if !strings.Contains(code, w) {
			t.Errorf("main.js lacks %q", w)
		}
	}
	for _, k := range []string{`"december"`, `"monday_am"`, `"lunch"`, `"long_run"`, `"all_done"`} {
		if !strings.Contains(code, k) {
			t.Errorf("main.js does not work out the key %s", k)
		}
	}
	var r struct {
		Place struct {
			ClockKeys []string `json:"clock_keys"`
		} `json:"place"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatalf("rules.json: %v", err)
	}
	want := map[string]bool{"night": true, "december": true, "monday_am": true, "lunch": true}
	for _, k := range r.Place.ClockKeys {
		delete(want, k)
	}
	if len(want) != 0 {
		t.Errorf("rules.json place.clock_keys (the keys the demo takes from the real clock) lacks %v", want)
	}
}

var nr23Places = []struct {
	folder string
	main   string
	// coffee: the landmark that wears the monday sign and the lunch food
	coffee string
	// december: the landmark that wears the december overlay
	december string
	// long_run: the part of the desk object
	thing string
}{
	{"site-place", "crane", "picnic", "crane", "thermos"},
	{"office", "coffee corner", "coffee corner", "printer", "takeaway"},
	{"war-room", "map table", "coffee urn", "red button", "pizza_box"},
	{"station-place", "robot arm", "coffee machine", "second airlock", "drink_pouch"},
}

func nr23Load(t *testing.T, folder string) jm {
	t.Helper()
	var m jm
	if err := json.Unmarshal([]byte(readFile(t, "../../scenes/"+folder+"/place.json")), &m); err != nil {
		t.Fatalf("%s place.json: %v", folder, err)
	}
	return m
}

func nr23Landmark(pj jm, name string) jm {
	for _, l := range asList(pj["landmarks"]) {
		if asStr(asMap(l)["name"]) == name {
			return asMap(l)
		}
	}
	return nil
}

func nr23Overlay(lm jm, key string) jm {
	for _, lf := range asList(lm["life"]) {
		e := asMap(lf)
		if asStr(e["key"]) == key && e["overlay"] != nil {
			return e
		}
	}
	return nil
}

func nr23PartFiles(t *testing.T, folder string, pj jm, part string) {
	t.Helper()
	p := asMap(asMap(pj["parts"])[part])
	if p == nil {
		t.Errorf("%s: no part %q", folder, part)
		return
	}
	for s := 1; s <= 6; s++ {
		fn := strings.Replace(asStr(p["file"]), "{s}", string(rune('0'+s)), 1)
		f, err := os.Open(filepath.Join("..", "..", "scenes", folder, fn))
		if err != nil {
			t.Errorf("%s: %v", folder, err)
			continue
		}
		cfg, _, err := image.DecodeConfig(f)
		f.Close()
		if err != nil || cfg.Width != asNum(p["w"])*s || cfg.Height != asNum(p["h"])*s {
			t.Errorf("%s: %s is %dx%d (%v), want %dx%d", folder, fn, cfg.Width, cfg.Height, err, asNum(p["w"])*s, asNum(p["h"])*s)
		}
	}
}

func TestNR23EveryPlaceHasTheFiveLives(t *testing.T) {
	for _, pl := range nr23Places {
		pj := nr23Load(t, pl.folder)
		gags := asMap(pj["gags"])
		check := func(landmark, key string) {
			lm := nr23Landmark(pj, landmark)
			if lm == nil {
				t.Errorf("%s: no landmark %q", pl.folder, landmark)
				return
			}
			e := nr23Overlay(lm, key)
			if e == nil {
				t.Errorf("%s: landmark %q has no overlay life for %s", pl.folder, landmark, key)
				return
			}
			ov := asMap(e["overlay"])
			nr23PartFiles(t, pl.folder, pj, asStr(ov["part"]))
			if h := asStr(e["hover"]); h == "" || asStr(gags[h]) == "" {
				t.Errorf("%s: %s overlay has no hover text in gags (hover %q)", pl.folder, key, h)
			}
		}
		check(pl.december, "december")
		check(pl.coffee, "monday_am")
		check(pl.coffee, "lunch")
		check(pl.main, "all_done")
		if lm := nr23Landmark(pj, pl.main); lm == nil || lm["main"] != true {
			t.Errorf("%s: %q is not the main landmark", pl.folder, pl.main)
		}
	}
}

func TestNR23TheSignsSayTheirWords(t *testing.T) {
	for _, pl := range nr23Places {
		pj := nr23Load(t, pl.folder)
		var texts []string
		for _, p := range asMap(pj["parts"]) {
			for _, tx := range asList(asMap(p)["texts"]) {
				texts = append(texts, strings.Join(strVals(asList(tx)), " "))
			}
		}
		all := strings.Join(texts, "|")
		for _, w := range []string{"queue starts", "nothing is", "on fire"} {
			if !strings.Contains(all, w) {
				t.Errorf("%s: no sign text holds %q", pl.folder, w)
			}
		}
	}
}

func strVals(l []interface{}) []string {
	var out []string
	for _, v := range l {
		if s, ok := v.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func TestNR23LongRunDeskObject(t *testing.T) {
	for _, pl := range nr23Places {
		pj := nr23Load(t, pl.folder)
		w := asMap(pj["workers"])
		lr := asMap(w["long_run"])
		if lr == nil {
			t.Errorf("%s: workers has no long_run", pl.folder)
			continue
		}
		if asNum(lr["after_s"]) != 3600 {
			t.Errorf("%s: long_run after_s is %d, want 3600", pl.folder, asNum(lr["after_s"]))
		}
		if asStr(lr["part"]) != pl.thing {
			t.Errorf("%s: long_run part is %q, want %q", pl.folder, asStr(lr["part"]), pl.thing)
		}
		nr23PartFiles(t, pl.folder, pj, asStr(lr["part"]))
		if asMap(asMap(pj["desk"])["at"])[asStr(lr["at"])] == nil {
			t.Errorf("%s: long_run at %q is not a spot of desk.at", pl.folder, asStr(lr["at"]))
		}
		if h := asStr(lr["hover"]); h == "" || asStr(asMap(pj["gags"])[h]) == "" {
			t.Errorf("%s: long_run has no hover text in gags", pl.folder)
		}
		// the demo shows it: one working demo agent has run for an hour or more
		shown := false
		for _, r := range asList(asMap(pj["demo"])["rooms"]) {
			for _, d := range asList(asMap(r)["desks"]) {
				dm := asMap(d)
				if asStr(dm["status"]) == "working" && asNum(dm["mins"]) >= 60 {
					shown = true
				}
			}
		}
		if !shown {
			t.Errorf("%s: no working demo agent has run 60 minutes, so the demo cannot show long_run", pl.folder)
		}
	}
}
