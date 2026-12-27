package skills

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A rules.json that cannot be read hides every skill name and path, and one
// line names the file and the place of the mistake.
func TestBrokenRulesHideNames(t *testing.T) {
	claude, data := t.TempDir(), t.TempDir()
	dir := filepath.Join(claude, "skills", "fixtureterm-skill")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		filepath.Join(dir, "SKILL.md"):    "---\nname: fixtureterm-skill\ndescription: fixtureterm work\n---\n",
		filepath.Join(data, "rules.json"): "{\"rules\":[\n{\"id\":\"w\",\"wall\":\"client\",\"terms\":[\"fixtureterm\"]},\n]}",
	}
	for path, body := range files {
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	r := Evaluate(Env{ClaudeDir: claude, DataDir: data})
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	out := string(b)
	if r.Count != 1 || !r.Skills[0].Private {
		t.Errorf("skill not private: %s", out)
	}
	if strings.Contains(out, "fixtureterm") {
		t.Errorf("a name is shown: %s", out)
	}
	if !strings.Contains(r.WallsError, "rules.json") || !strings.Contains(r.WallsError, "line 3, column 1") {
		t.Errorf("walls_error = %q", r.WallsError)
	}
}
