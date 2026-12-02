package waitscmd

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"burnmon/internal/waits"
)

var noConfigDir = filepath.Join(os.TempDir(), "burnmon-no-config-dir")

var fixedNow = time.Date(2026, 10, 23, 10, 0, 0, 0, time.UTC)

func testEnv(warn *bytes.Buffer) Env {
	// No burnmon.json is found, so a test never reads this laptop's own config.
	return Env{Now: func() time.Time { return fixedNow }, Warn: warn, ExeDir: noConfigDir, DataDir: noConfigDir}
}

func foremanArgs(t *testing.T, extra ...string) []string {
	t.Helper()
	return append(extra, "-config", filepath.Join("testdata", "empty_config.json"),
		"-foreman", foremanRoot(t, filepath.Join("testdata", "flow.json")))
}

// foremanRoot copies the fixture flow into a temp Foreman folder. The folder is
// built at run time because the repo ignores any folder named flows.
func foremanRoot(t *testing.T, fixture string) string {
	t.Helper()
	b, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "flows", "p", "f")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "flow.json"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	return filepath.Dir(filepath.Dir(filepath.Dir(dir)))
}


type jsonOut struct {
	WaitItems    []waits.Item  `json:"wait_items"`
	OutcomeItems []waits.Item  `json:"outcome_items"`
	WaitCounts   *waits.Counts `json:"wait_counts"`
	NextMove     *string       `json:"next_move"`
}

func runJSON(t *testing.T, args []string) jsonOut {
	t.Helper()
	var buf, warn bytes.Buffer
	if code := Run(&buf, args, testEnv(&warn)); code != 0 {
		t.Fatalf("exit %d, stderr %s", code, warn.String())
	}
	var out jsonOut
	if err := json.Unmarshal(buf.Bytes(), &out); err != nil {
		t.Fatalf("not json: %v\n%s", err, buf.String())
	}
	return out
}

// waits_json_counts: the json holds wait_counts equal to waits.CountOf.
func TestWaitsJSONCounts(t *testing.T) {
	out := runJSON(t, foremanArgs(t, "--json"))
	if len(out.WaitItems) != 1 {
		t.Fatalf("want 1 wait item, got %+v", out.WaitItems)
	}
	if out.WaitCounts == nil || *out.WaitCounts != waits.CountOf(out.WaitItems) {
		t.Fatalf("wait_counts = %+v, want %+v", out.WaitCounts, waits.CountOf(out.WaitItems))
	}
}

// waits_json_next_move: the json holds next_move equal to the function result.
func TestWaitsJSONNextMove(t *testing.T) {
	out := runJSON(t, foremanArgs(t, "--json"))
	want := waits.NextMove(out.WaitItems)
	if out.NextMove == nil || want == nil || *out.NextMove != *want {
		t.Fatalf("next_move = %v, want %v", out.NextMove, want)
	}
}

// Both spellings of the flag work, and give the same bytes.
func TestWaitsJSONBothSpellings(t *testing.T) {
	var a, b, warn bytes.Buffer
	if Run(&a, foremanArgs(t, "-json"), testEnv(&warn)) != 0 || Run(&b, foremanArgs(t, "--json"), testEnv(&warn)) != 0 {
		t.Fatal("non-zero exit")
	}
	if a.String() != b.String() {
		t.Fatalf("-json and --json differ:\n%s\n%s", a.String(), b.String())
	}
}

// With no items, next_move is null, not absent, and wait_counts is present.
func TestWaitsJSONEmptyHasNullNextMove(t *testing.T) {
	empty := t.TempDir()
	var buf, warn bytes.Buffer
	args := []string{"--json", "-config", filepath.Join("testdata", "empty_config.json"), "-foreman", empty}
	if code := Run(&buf, args, testEnv(&warn)); code != 0 {
		t.Fatalf("exit %d", code)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(buf.Bytes(), &raw); err != nil {
		t.Fatal(err)
	}
	if string(raw["next_move"]) != "null" {
		t.Fatalf("next_move = %s, want null", raw["next_move"])
	}
	if len(raw["wait_counts"]) == 0 {
		t.Fatalf("wait_counts missing: %s", buf.String())
	}
}

// The snapshot form (no Foreman folder) also carries the counts and the next move.
func TestWaitsJSONSnapshotFormHasCountsAndNextMove(t *testing.T) {
	body := `{"schema_version":1,"wait_items":[{"kind":"session","id":"s-1","title":"t","detail":"d","since":"2026-10-23T09:00:00Z","age_seconds":3600,"source":"session","group":"your_turn","holds":1}]}`
	p := filepath.Join(t.TempDir(), "snapshot.json")
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	out := runJSON(t, []string{"--json", "-config", filepath.Join("testdata", "empty_config.json"), "-snapshot", p})
	if out.WaitCounts == nil || out.WaitCounts.YourTurn != 1 {
		t.Fatalf("wait_counts = %+v", out.WaitCounts)
	}
	if out.NextMove == nil || *out.NextMove != "s-1" {
		t.Fatalf("next_move = %v", out.NextMove)
	}
}

// F2 of the B2.3 check: no Foreman folder and no snapshot file is told apart
// from an empty list. The json carries no_list true; a read snapshot carries no
// such key, and the exit code stays 0.
func TestWaitsJSONNoSnapshotNoForemanSaysNoList(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "snapshot.json")
	var buf, warn bytes.Buffer
	args := []string{"--json", "-config", filepath.Join("testdata", "empty_config.json"), "-snapshot", missing}
	if code := Run(&buf, args, testEnv(&warn)); code != 0 {
		t.Fatalf("exit %d, want 0", code)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(buf.Bytes(), &raw); err != nil {
		t.Fatal(err)
	}
	if string(raw["no_list"]) != "true" {
		t.Fatalf("no_list = %s, want true: %s", raw["no_list"], buf.String())
	}
	if string(raw["next_move"]) != "null" || len(raw["wait_counts"]) == 0 {
		t.Fatalf("next_move and wait_counts stay in the form: %s", buf.String())
	}
}

func TestWaitsJSONReadSnapshotHasNoNoListKey(t *testing.T) {
	p := filepath.Join(t.TempDir(), "snapshot.json")
	if err := os.WriteFile(p, []byte(`{"schema_version":1,"wait_items":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	var buf, warn bytes.Buffer
	args := []string{"--json", "-config", filepath.Join("testdata", "empty_config.json"), "-snapshot", p}
	if code := Run(&buf, args, testEnv(&warn)); code != 0 {
		t.Fatalf("exit %d", code)
	}
	if strings.Contains(buf.String(), "no_list") {
		t.Fatalf("an empty snapshot that exists is a real empty list: %s", buf.String())
	}
}

// The text form does not change: no counts, no next move.
func TestWaitsTextFormUnchanged(t *testing.T) {
	var buf, warn bytes.Buffer
	if code := Run(&buf, foremanArgs(t, ), testEnv(&warn)); code != 0 {
		t.Fatalf("exit %d", code)
	}
	got := buf.String()
	if strings.Contains(got, "next_move") || strings.Contains(got, "wait_counts") {
		t.Fatalf("text form changed:\n%s", got)
	}
	if !strings.Contains(got, "open gates: 1") {
		t.Fatalf("output:\n%s", got)
	}
}

func TestAge(t *testing.T) {
	for in, want := range map[int64]string{45: "45s", 720: "12m", 18000: "5h", 1641600: "19d"} {
		if got := Age(in); got != want {
			t.Errorf("Age(%d) = %q, want %q", in, got, want)
		}
	}
}

// configIn writes burnmon.json with the given foreman_root into dir.
func configIn(t *testing.T, dir, foreman string) string {
	t.Helper()
	b, _ := json.Marshal(map[string]string{"foreman_root": foreman})
	p := filepath.Join(dir, "burnmon.json")
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// config_lookup (Q20): without -config, waits finds burnmon.json next to the
// exe, then in the data folder, and says which file it used on the caller's
// stderr, after any error line.
func TestWaitsFindsConfigInDataFolderAndNamesIt(t *testing.T) {
	data := t.TempDir()
	cfg := configIn(t, data, foremanRoot(t, filepath.Join("testdata", "flow.json")))
	var buf, warn bytes.Buffer
	env := testEnv(&warn)
	env.ExeDir, env.DataDir = t.TempDir(), data
	if code := Run(&buf, []string{"--json"}, env); code != 0 {
		t.Fatalf("exit %d, stderr %s", code, warn.String())
	}
	var out jsonOut
	if err := json.Unmarshal(buf.Bytes(), &out); err != nil || len(out.WaitItems)+len(out.OutcomeItems) == 0 {
		t.Fatalf("foreman_root of the data folder config not used: %s (%v)", buf.String(), err)
	}
	if !strings.Contains(warn.String(), "config: "+cfg) {
		t.Fatalf("stderr %q does not name %s", warn.String(), cfg)
	}
}

func TestWaitsConfigNextToExeBeatsDataFolder(t *testing.T) {
	exe, data := t.TempDir(), t.TempDir()
	good := configIn(t, exe, foremanRoot(t, filepath.Join("testdata", "flow.json")))
	configIn(t, data, filepath.Join(data, "no-such-foreman"))
	var buf, warn bytes.Buffer
	env := testEnv(&warn)
	env.ExeDir, env.DataDir = exe, data
	if code := Run(&buf, []string{"--json"}, env); code != 0 {
		t.Fatalf("exit %d, stderr %s", code, warn.String())
	}
	if !strings.Contains(warn.String(), "config: "+good) {
		t.Fatalf("stderr %q does not name the file next to the exe %s", warn.String(), good)
	}
}

// bad_flag (Q20): a bad flag exits 2 and its message goes to the caller's
// stderr, not to os.Stderr.
func TestWaitsBadFlagExitsTwo(t *testing.T) {
	var buf, warn bytes.Buffer
	if code := Run(&buf, []string{"--nope"}, testEnv(&warn)); code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
	if !strings.Contains(warn.String(), "nope") {
		t.Fatalf("the flag error did not reach the caller's stderr: %q", warn.String())
	}
}

// errors_to_caller (Q20): a config error goes to the caller's stderr, first,
// and the config note comes after it.
func TestWaitsConfigErrorGoesToCallerStderr(t *testing.T) {
	bad := filepath.Join(t.TempDir(), "bad.json")
	os.WriteFile(bad, []byte("{not json"), 0o644)
	var buf, warn bytes.Buffer
	if code := Run(&buf, []string{"--json", "-config", bad}, testEnv(&warn)); code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
	got := warn.String()
	if !strings.HasPrefix(got, "config error:") || !strings.Contains(got, "config: "+bad) {
		t.Fatalf("stderr %q: want the error first and the config note after it", got)
	}
}
