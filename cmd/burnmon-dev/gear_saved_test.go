//go:build windows || darwin

package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"burnmon/internal/testexec"
)

// The History tab of the gear does not say "Saved": its fields are not stored.
// The other tabs still do.
func TestHistoryTabDoesNotClaimSaved(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	b, err := os.ReadFile("page.html")
	if err != nil {
		t.Fatal(err)
	}
	page := string(b)
	from := strings.Index(page, "function gearRender(tab){")
	to := strings.Index(page, "// The window asks first when it is closed")
	if from < 0 || to < from {
		t.Fatal("page.html lacks gearRender")
	}
	js := `var state = {};
var gearBusy = {}, gearFail = {}, gearFlash = {history:true, lamp:true};
function gearChanges(){ return []; }
function gearReportHeld(){}
var document = {querySelector:function(sel){
  var m = /data-gear-state="(\w+)"/.exec(sel);
  return m ? (state[m[1]] = {}) : null;
}};
` + page[from:to] + `
gearRender('history'); gearRender('lamp');
console.log(state.history.textContent + '|' + state.lamp.textContent);`
	out, err := testexec.Command(node, "-e", js).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, out)
	}
	if got := strings.TrimSpace(string(out)); got != "No changes|Saved" {
		t.Errorf("history|lamp = %q, want No changes|Saved", got)
	}
}
