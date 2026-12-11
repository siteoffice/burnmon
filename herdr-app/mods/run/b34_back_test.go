package runpanel

// Morning repair B34.1 (c), Wilco's call of 2026-12-11 (blind check B9.8, finding F3): Run joins the Back lists
// of the other panels, so Back from a view opened from Run returns to Run, and Run's own Back list holds Waits,
// so Back from Run after Waits returns to Waits. Each mod holds its copy of the list (a mod cannot call another),
// so the test reads each copy.

import (
	"regexp"
	"strings"
	"testing"
)

// backListMods are the mods that hold a list of the views Back can return to. The list is the array literal
// in front of .indexOf(v), or the array of backChild in the Git mod.
var backListMods = []string{"burn", "git", "hub-pass", "machine", "next-move", "plan", "rules", "skills", "station", "znd-files", "znd-viewer"}

var arrayBeforeIndexOf = regexp.MustCompile(`\[("[a-z-]+"(, )?)+\]\.indexOf\(v\)`)

func TestB34EveryBackListKnowsRun(t *testing.T) {
	for _, mod := range backListMods {
		src := readFile(t, herdrRoot+"/mods/"+mod+"/main.js")
		lists := arrayBeforeIndexOf.FindAllString(src, -1)
		if mod == "git" {
			// The Git mod keeps one list for the review view (backChild) and one for the Git view.
			i := strings.Index(src, "const known = [")
			if i < 0 {
				t.Fatalf("git: backChild list not found")
			}
			lists = append(lists, src[i:i+strings.Index(src[i:], "\n")])
		}
		if len(lists) == 0 {
			t.Errorf("%s: no Back list found", mod)
		}
		for _, l := range lists {
			if !strings.Contains(l, `"run"`) {
				t.Errorf("%s: a Back list does not know the run view: %s", mod, l)
			}
		}
	}
}

func TestB34RunBackKnowsWaitsAndNeverItself(t *testing.T) {
	src := readFile(t, "main.js")
	back := src[strings.Index(src, "  back() {"):]
	back = back[:strings.Index(back, "\n  }\n")]
	if !strings.Contains(back, `v !== VIEW`) {
		t.Error("Run's Back must never return to Run itself")
	}
	list := arrayBeforeIndexOf.FindString(back)
	if !strings.Contains(list, `"waits"`) {
		t.Errorf("Run's Back list does not know the Waits view: %s", list)
	}
	if strings.Contains(list, `"run"`) {
		t.Errorf("Run's Back list holds run itself: %s", list)
	}
}
