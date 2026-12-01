package livecmd

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"burnmon/internal/livecmd/livecmdtest"
	"burnmon/internal/pricing"
	"burnmon/internal/store"
)

var now = livecmdtest.FixedNow

// fixtureStore makes a temp store with three recent sessions in three folders.
// Tests never read the real store or the real session trails: Collect is a
// no-op fake and the store path is a temp file.
func fixtureStore(t *testing.T) string { return livecmdtest.Store(t) }

func testEnv(storePath string) Env {
	return Env{
		Now:       func() time.Time { return now },
		StorePath: storePath,
		Collect:   func(*store.Store, *pricing.Config) error { return nil },
	}
}

func runJSON(t *testing.T, storePath string, args ...string) (map[string]json.RawMessage, string) {
	t.Helper()
	var out, errb bytes.Buffer
	env := testEnv(storePath)
	env.Warn = &errb
	if code := Run(&out, args, env); code != 0 {
		t.Fatalf("exit %d, stderr %s", code, errb.String())
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(out.Bytes(), &doc); err != nil {
		t.Fatalf("output is not one JSON document: %v\n%s", err, out.String())
	}
	return doc, out.String()
}

// live_json_fields: znd live --json holds the five fields of the file
// (schema_version, written_at, tick_seconds, burn, burn_units) and the six
// fields the alias printed before, with their old names, and sessions keeps
// its live shape (session_id, not id).
func TestLiveJSONFields(t *testing.T) {
	doc, _ := runJSON(t, fixtureStore(t), "--json")
	for _, k := range []string{
		"schema_version", "written_at", "tick_seconds", "burn", "burn_units",
		"generated_at", "running_window_seconds", "sessions", "window_start", "bucket_seconds", "chart",
	} {
		if _, ok := doc[k]; !ok {
			t.Fatalf("field %q missing; have %v", k, keysOf(doc))
		}
	}
	var ver int
	json.Unmarshal(doc["schema_version"], &ver)
	var tick int
	json.Unmarshal(doc["tick_seconds"], &tick)
	if ver != 1 || tick != 5 {
		t.Fatalf("schema_version %d tick_seconds %d, want 1 and 5", ver, tick)
	}
	var written string
	json.Unmarshal(doc["written_at"], &written)
	if written != now.Format(time.RFC3339) {
		t.Fatalf("written_at %s, want %s", written, now.Format(time.RFC3339))
	}

	var sessions []map[string]any
	if err := json.Unmarshal(doc["sessions"], &sessions); err != nil || len(sessions) != 3 {
		t.Fatalf("want 3 live sessions, got %d (%v)", len(sessions), err)
	}
	if _, ok := sessions[0]["session_id"]; !ok {
		t.Fatalf("sessions lost the live shape: %v", sessions[0])
	}

	// Two folders named app share one unit; lib is the other. The units equal
	// the sum of the sessions of that folder name (rule 16: one sum).
	var units []struct {
		Project      string `json:"project"`
		SessionCount int    `json:"session_count"`
		Tokens       int64  `json:"tokens"`
	}
	if err := json.Unmarshal(doc["burn_units"], &units); err != nil || len(units) != 2 {
		t.Fatalf("burn_units: %s (%v)", doc["burn_units"], err)
	}
	var app, lib int64
	for _, s := range sessions {
		tok := int64(s["tokens"].(float64))
		if p, _ := s["project"].(string); filepath.Base(filepath.ToSlash(p)) == "lib" || p == `C:\work\lib` {
			lib += tok
		} else {
			app += tok
		}
	}
	for _, u := range units {
		switch u.Project {
		case "app":
			if u.Tokens != app || u.SessionCount != 2 {
				t.Fatalf("unit app %+v, want tokens %d and 2 sessions", u, app)
			}
		case "lib":
			if u.Tokens != lib || u.SessionCount != 1 {
				t.Fatalf("unit lib %+v, want tokens %d and 1 session", u, lib)
			}
		default:
			t.Fatalf("unexpected unit %q", u.Project)
		}
	}
}

func keysOf(m map[string]json.RawMessage) []string {
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	return ks
}

// Both spellings of the flag work: the alias has always taken -json.
func TestLiveAcceptsBothJSONSpellings(t *testing.T) {
	path := fixtureStore(t)
	_, a := runJSON(t, path, "--json")
	_, b := runJSON(t, path, "-json")
	if a != b {
		t.Fatalf("--json and -json differ:\n%s\n%s", a, b)
	}
}

// live_read_only: the body writes no snapshot file and no audit line, and it
// calls Collect exactly once (one pass, like the alias).
func TestLiveCollectsOnceAndWritesNoFile(t *testing.T) {
	path := fixtureStore(t)
	env := testEnv(path)
	calls := 0
	env.Collect = func(*store.Store, *pricing.Config) error { calls++; return nil }
	var out, errb bytes.Buffer
	env.Warn = &errb
	if code := Run(&out, []string{"--json"}, env); code != 0 {
		t.Fatalf("exit %d, stderr %s", code, errb.String())
	}
	if calls != 1 {
		t.Fatalf("Collect called %d times, want 1", calls)
	}
	files, _ := filepath.Glob(filepath.Join(filepath.Dir(path), "*"))
	for _, f := range files {
		base := filepath.Base(f)
		if base == "snapshot.json" || base == "controls-audit.ndjson" {
			t.Fatalf("the read command wrote %s", base)
		}
	}
}

// Without --json the command still prints the document and says so on stderr,
// as the alias did.
func TestLiveWithoutJSONWarns(t *testing.T) {
	var out, errb bytes.Buffer
	env := testEnv(fixtureStore(t))
	env.Warn = &errb
	if code := Run(&out, nil, env); code != 0 {
		t.Fatalf("exit %d", code)
	}
	if errb.Len() == 0 || out.Len() == 0 {
		t.Fatalf("want a note on stderr and the document on stdout; stderr %q", errb.String())
	}
}
