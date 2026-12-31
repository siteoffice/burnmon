package pricing

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A folder counts as found only when it has a projects folder, since nothing
// else is read from a login. The note says which of the two is wrong.
func TestLoginNeedsAProjectsFolder(t *testing.T) {
	p := filepath.Join(t.TempDir(), "burnmon.json")
	login, empty := t.TempDir(), t.TempDir()
	projects := filepath.Join(login, "projects")
	if err := os.Mkdir(projects, 0o755); err != nil {
		t.Fatal(err)
	}
	var got []ClaudeLogin
	for _, d := range []string{login, empty, projects} {
		var err error
		if got, err = EditClaudeLogins(p, "add", d); err != nil {
			t.Fatal(err)
		}
	}
	if !got[0].Found {
		t.Errorf("a login folder = %+v, want found", got[0])
	}
	for _, l := range got[1:] {
		if l.Found || !strings.Contains(l.Note, "no projects folder") {
			t.Errorf("a wrong folder = %+v, want not found with a note", l)
		}
	}
}
