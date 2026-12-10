package gitpanel

// Run B27, turn B27.2, scope step 2: no view puts an action hint at the top of its detail or under its list.
// The action hint "Pick a button on a repo" lives in the foot strip only. Source checks only.

import (
	"strings"
	"testing"
)

const methodEnd = "\n  }\n"

func TestB27GitDetailHasNoActionHint(t *testing.T) {
	src := readFile(t, "main.js")
	i := strings.Index(src, "  renderDetail(repo, st) {")
	if i < 0 {
		t.Fatal("renderDetail not found")
	}
	body := src[i:]
	body = body[:strings.Index(body, methodEnd)]
	if strings.Contains(body, "w.pick)") {
		t.Error("the detail of the Git view still shows the action hint w.pick")
	}
	if !strings.Contains(body, "w.no_repo_selected") {
		t.Error("an empty detail names the state, not an action: w.no_repo_selected")
	}
	strip := src[strings.Index(src, "  renderStrip(repo, cx) {"):]
	strip = strip[:strings.Index(strip, methodEnd)]
	if !strings.Contains(strip, ".child(w.pick)") {
		t.Error("the foot strip keeps the action hint")
	}
}
