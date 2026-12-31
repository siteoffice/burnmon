package report

import (
	"os"
	"strings"
	"testing"
)

// The page has no frame of its own: internal/look gives it, and every page and
// its menu entry is still there. The switch between apps is gone.
func TestShellIsTheSharedFrame(t *testing.T) {
	b, err := os.ReadFile("template.html")
	if err != nil {
		t.Fatal(err)
	}
	page := string(b)
	for _, own := range []string{`class="app"`, `<header class="top`, `class="rail`, `<footer class="foot"`, "30 minutes</button>", ">90 days<", ">Terminals<"} {
		if strings.Contains(page, own) {
			t.Errorf("template.html still has %q", own)
		}
	}
	for _, id := range []string{"street", "last", "sessions", "history", "now", "tools", "about"} {
		if !strings.Contains(page, `id="`+id+`"`) {
			t.Errorf("template.html lost the page %s", id)
		}
		if !strings.Contains(bootJS, "page('"+id+"'") {
			t.Errorf("the menu lost the page %s", id)
		}
	}
}
