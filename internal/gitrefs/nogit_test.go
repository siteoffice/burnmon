package gitrefs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Rule 20, row BD22 (run B20): the merge check reads the .git files itself
// and starts no git program, so a laptop without git needs no note.
func TestNoGitProgramStarted(t *testing.T) {
	files, _ := filepath.Glob("*.go")
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(b), `"os/exec"`) {
			t.Errorf("%s imports os/exec: a missing git would then need a note on the map", f)
		}
	}
}
