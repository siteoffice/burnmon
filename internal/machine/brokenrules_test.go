package machine

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"burnmon/internal/rules"
)

// A rules.json that cannot be read hides every lane label, and one line names
// the file and the place of the mistake.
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
	in := Input{Procs: []Proc{{PID: 10, Name: "claude.exe", Cmdline: "claude -p --name fixtureterm-run"}}}
	r := Evaluate(in, Config{Walls: walls, WallsError: wallErr.Error(), Now: time.Now()})
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	out := string(b)
	if len(r.Lanes) != 1 || !r.Lanes[0].Private {
		t.Errorf("lane not private: %s", out)
	}
	if strings.Contains(out, "fixtureterm") {
		t.Errorf("a label is shown: %s", out)
	}
	if !strings.Contains(r.WallsError, "rules.json") || !strings.Contains(r.WallsError, "line 3, column 1") {
		t.Errorf("walls_error = %q", r.WallsError)
	}
}
