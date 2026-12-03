package vendorstrip

import (
	"reflect"
	"testing"
)

// Rule 20, row BM3 (run B20): a vendor with no row and no session folder on
// this laptop is named as not found, so a silent gap has words.
func TestNotFoundNamesVendorsWithoutFolder(t *testing.T) {
	rows := []Row{{Agent: "claude-code"}}
	present := func(agent string) bool { return agent == "claude-code" || agent == "codex" }
	got := notFound(rows, present)
	want := []string{"Copilot CLI", "Hermes"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
	// A vendor with a row is never listed, even when its folder is gone.
	if got := notFound([]Row{{Agent: "hermes"}}, func(string) bool { return false }); contains(got, "Hermes") {
		t.Fatalf("a vendor with a row was listed: %v", got)
	}
}

func contains(s []string, x string) bool {
	for _, v := range s {
		if v == x {
			return true
		}
	}
	return false
}

func TestBuildFillsNotFound(t *testing.T) {
	old := folderPresent
	folderPresent = func(string) bool { return false }
	defer func() { folderPresent = old }()
	p := payloadNotFound(nil)
	if len(p) != 4 {
		t.Fatalf("want 4 vendors not found with no rows, got %v", p)
	}
}
