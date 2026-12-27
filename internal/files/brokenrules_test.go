package files

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"burnmon/internal/rules"
)

// A rules.json that cannot be read hides every name, and one line names the
// file and the place of the mistake.
func TestBrokenRulesHideNames(t *testing.T) {
	data := t.TempDir()
	body := "{\"rules\":[\n{\"id\":\"w\",\"wall\":\"client\",\"terms\":[\"fixtureterm\"]},\n]}"
	if err := os.WriteFile(filepath.Join(data, "rules.json"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	walls, wallErr := rules.WallTerms(rules.Env{DataDir: data})
	if wallErr == nil {
		t.Fatal("no error for a trailing comma")
	}
	root := t.TempDir()
	path := filepath.Join(root, "fixtureterm-notes.txt")
	if err := os.WriteFile(path, []byte("fixtureterm line\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	env := Env{Walls: walls, WallsError: wallErr.Error(), Calls: func(time.Time) ([]Call, error) {
		return []Call{{Path: path, Tool: "Write", Agent: "a", At: time.Now(), Calls: 1}}, nil
	}}
	list, err := List(env, root, "")
	if err != nil {
		t.Fatal(err)
	}
	peek, err := Peek(env, root, path, 0)
	if err != nil {
		t.Fatal(err)
	}
	for name, doc := range map[string]any{"outputs": Outputs(env, 0, 0), "list": list, "peek": peek} {
		b, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		out := string(b)
		if strings.Contains(out, "fixtureterm") {
			t.Errorf("%s shows a name: %s", name, out)
		}
		if !strings.Contains(out, "rules.json") || !strings.Contains(out, "line 3, column 1") {
			t.Errorf("%s does not name the file and the place: %s", name, out)
		}
	}
}
