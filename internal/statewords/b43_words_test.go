package statewords

// Run B43, repair A6r, item (e): one spelling of "5 h and week: not measured" in the burn line, the Burn view and the
// Station, from the word file; and the word test has no allow-list.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestFiveHourWeekHasOneSpelling(t *testing.T) {
	if FiveHourWeek != "5 h and week: not measured" || ChromeWords["burn_partial"] != FiveHourWeek {
		t.Fatalf("the word file holds %q and %q", FiveHourWeek, ChromeWords["burn_partial"])
	}
	for _, m := range []string{"burn", "station"} {
		if got := wordsOf(t, m)["five_hour_week"]; got != FiveHourWeek {
			t.Errorf("%s words.five_hour_week = %q, want %q", m, got, FiveHourWeek)
		}
	}
	var chrome struct {
		ChromeWords map[string]string `json:"chrome_words"`
	}
	if err := json.Unmarshal(appFile(t, "mods/burn/rules.json"), &chrome); err != nil || chrome.ChromeWords["burn_partial"] != FiveHourWeek {
		t.Errorf("burn chrome_words.burn_partial = %q (%v)", chrome.ChromeWords["burn_partial"], err)
	}
	// No other spelling in any rules or scene file.
	bad := regexp.MustCompile(`5h and week`)
	_ = filepath.Walk(herdrApp(t), func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(p, ".json") {
			return nil
		}
		b, _ := os.ReadFile(p)
		if bad.Match(b) {
			t.Errorf("%s spells the word \"5h and week\"", p)
		}
		return nil
	})
	// The three scenes that name the sub line say the same sentence.
	scenes, _ := filepath.Glob(filepath.Join(herdrApp(t), "scenes", "*", "stage.json"))
	n := 0
	for _, f := range scenes {
		b, _ := os.ReadFile(f)
		if strings.Contains(string(b), "sub_words") {
			n++
			if !strings.Contains(string(b), FiveHourWeek) {
				t.Errorf("%s: sub_words is not %q", f, FiveHourWeek)
			}
		}
	}
	if n < 3 {
		t.Errorf("only %d scenes name sub_words", n)
	}
}

// Station draws the sentence from its word file, not from the scene file.
func TestStationReadsTheFiveHourWeekWordFromItsWordFile(t *testing.T) {
	src := modSource(t, "station")
	i := strings.Index(src, "const subText = ")
	if i < 0 {
		t.Fatal("no subText line in the station mod")
	}
	line := src[i : i+strings.Index(src[i:], "\n")]
	if !strings.Contains(line, "words.five_hour_week") || strings.Contains(line, "M.sub_words") {
		t.Errorf("subText = %s", line)
	}
}

// The word test has no allow-list of its own.
func TestWordTestHasNoAllowList(t *testing.T) {
	b, err := os.ReadFile("b36_base_test.go")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "stateNamesOfMods") {
		t.Error("b36_base_test.go still has the allow-list stateNamesOfMods")
	}
	for _, w := range []string{"idle", "working", "done", "waiting"} {
		if ActivityWords[w] != w {
			t.Errorf("the word file lacks %q", w)
		}
	}
}
