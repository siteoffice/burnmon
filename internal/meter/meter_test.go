package meter

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"
)

var now = time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)

// docsMock is the status line input of the Claude Code docs, plus the fields
// the meter must never copy: a prompt and a transcript path.
const docsMock = `{
 "session_id": "sess-1",
 "cwd": "C:\\ZND\\50_projects\\burnmon",
 "transcript_path": "C:\\Users\\x\\.claude\\projects\\p\\sess-1.jsonl",
 "prompt": "secret words",
 "workspace": {"project_dir": "C:\\ZND\\50_projects\\burnmon"},
 "model": {"id": "claude-opus-5-5", "display_name": "Opus"},
 "context_window": {"used_percentage": 42, "context_window_size": 200000},
 "rate_limits": {
  "five_hour": {"used_percentage": 49, "resets_at": 1796900000},
  "seven_day": {"used_percentage": 24, "resets_at": 1797400000}
 }
}`

func readFile(t *testing.T, p string) (map[string]any, string) {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("%s: %v", p, err)
	}
	return m, string(b)
}

// M2: a mock input writes the file with exactly the eleven fields and gives
// the one line of the spec, well inside 200 ms.
func TestWriteM2(t *testing.T) {
	dir := t.TempDir()
	start := time.Now()
	line, err := Write(dir, []byte(docsMock), now)
	if took := time.Since(start); took > 200*time.Millisecond {
		t.Fatalf("write took %v, want under 200 ms", took)
	}
	if err != nil {
		t.Fatal(err)
	}
	if line != "ctx 42% | 5h 49% | week 24%" {
		t.Fatalf("line = %q", line)
	}
	m, text := readFile(t, filepath.Join(dir, "sess-1.json"))
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	want := []string{"context_pct", "context_size", "cwd", "five_hour_pct", "five_hour_resets_at", "model",
		"project_dir", "session_id", "seven_day_pct", "seven_day_resets_at", "written_at"}
	if !reflect.DeepEqual(keys, want) {
		t.Fatalf("fields = %v, want %v", keys, want)
	}
	if m["written_at"] != "2026-12-10T10:00:00Z" || m["model"] != "claude-opus-5-5" {
		t.Fatalf("written_at/model = %v / %v", m["written_at"], m["model"])
	}
	for _, bad := range []string{"secret words", "transcript", "prompt"} {
		if strings.Contains(text, bad) {
			t.Fatalf("the file holds %q: %s", bad, text)
		}
	}
}

// M3: used_percentage null and rate_limits absent leave those fields out.
func TestWriteM3(t *testing.T) {
	dir := t.TempDir()
	in := `{"session_id":"s2","cwd":"C:\\a","model":{"id":"m"},"context_window":{"used_percentage":null,"context_window_size":1000000}}`
	line, err := Write(dir, []byte(in), now)
	if err != nil {
		t.Fatal(err)
	}
	if line != "" {
		t.Fatalf("line = %q, want none (no figure)", line)
	}
	m, _ := readFile(t, filepath.Join(dir, "s2.json"))
	for _, k := range []string{"context_pct", "five_hour_pct", "five_hour_resets_at", "seven_day_pct", "seven_day_resets_at", "project_dir"} {
		if _, ok := m[k]; ok {
			t.Fatalf("field %s is present: %v", k, m)
		}
	}
	if m["context_size"] != float64(1000000) {
		t.Fatalf("context_size = %v", m["context_size"])
	}
}

// One window can be absent on its own: the line names only what is there.
func TestWriteOneWindowAbsent(t *testing.T) {
	dir := t.TempDir()
	in := `{"session_id":"s3","context_window":{"used_percentage":7.4},"rate_limits":{"seven_day":{"used_percentage":24.6,"resets_at":1797400000}}}`
	line, err := Write(dir, []byte(in), now)
	if err != nil || line != "ctx 7% | week 25%" {
		t.Fatalf("line = %q, err = %v", line, err)
	}
}

// Empty and bad input give an error, no line and no file.
func TestWriteBadInput(t *testing.T) {
	dir := t.TempDir()
	for _, in := range []string{"", "   ", "not json", "[]", `{"session_id":`} {
		line, err := Write(dir, []byte(in), now)
		if err == nil || line != "" {
			t.Fatalf("input %q: line %q, err %v", in, line, err)
		}
	}
	if es, _ := os.ReadDir(dir); len(es) != 0 {
		t.Fatalf("files written for bad input: %v", es)
	}
}

// L5: a session_id that could leave the folder writes no file, but the line stays.
func TestWriteUnsafeSessionID(t *testing.T) {
	for _, id := range []string{"a/b", `a\\b`, "a:b", "..", "x..y", ""} {
		dir := t.TempDir()
		in := `{"session_id":"` + id + `","context_window":{"used_percentage":10}}`
		line, err := Write(dir, []byte(in), now)
		if err != nil || line != "ctx 10%" {
			t.Fatalf("id %q: line %q, err %v", id, line, err)
		}
		if es, _ := os.ReadDir(dir); len(es) != 0 {
			t.Fatalf("id %q wrote %v", id, es)
		}
	}
}

// The write goes through a temp file and a rename: a second write replaces the
// first whole, and no temp file stays.
func TestWriteAtomicReplace(t *testing.T) {
	dir := t.TempDir()
	for _, pct := range []string{"10", "20"} {
		in := `{"session_id":"s","context_window":{"used_percentage":` + pct + `}}`
		if _, err := Write(dir, []byte(in), now); err != nil {
			t.Fatal(err)
		}
	}
	m, _ := readFile(t, filepath.Join(dir, "s.json"))
	if m["context_pct"] != float64(20) {
		t.Fatalf("context_pct = %v", m["context_pct"])
	}
	es, _ := os.ReadDir(dir)
	if len(es) != 1 {
		t.Fatalf("folder holds %d entries, want 1: %v", len(es), es)
	}
}

func put(t *testing.T, dir, id string, written time.Time, fields map[string]any) {
	t.Helper()
	fields["session_id"] = id
	fields["written_at"] = written.UTC().Format(time.RFC3339)
	b, _ := json.Marshal(fields)
	if err := os.WriteFile(filepath.Join(dir, id+".json"), b, 0o644); err != nil {
		t.Fatal(err)
	}
}

// Read: the newest file wins per window, the figures carry their reset and
// write times, and a session lists its context fill.
func TestReadNewestWins(t *testing.T) {
	dir := t.TempDir()
	reset5 := now.Add(2 * time.Hour).Unix()
	reset7 := now.Add(48 * time.Hour).Unix()
	put(t, dir, "old", now.Add(-3*time.Hour), map[string]any{"five_hour_pct": 10, "five_hour_resets_at": reset5, "seven_day_pct": 5, "seven_day_resets_at": reset7, "context_pct": 80, "project_dir": `C:\ZND\50_projects\burnmon`})
	put(t, dir, "new", now.Add(-10*time.Minute), map[string]any{"five_hour_pct": 49, "five_hour_resets_at": reset5, "context_pct": 42, "cwd": "/home/u/proj"})
	b := Read(dir, now)
	if b == nil {
		t.Fatal("no block")
	}
	if b.Files != 2 {
		t.Fatalf("files = %d", b.Files)
	}
	if b.FiveHour == nil || b.FiveHour.Pct != 49 || b.FiveHour.ResetsAt != reset5 || b.FiveHour.WrittenAt != "2026-12-10T09:50:00Z" {
		t.Fatalf("five_hour = %+v", b.FiveHour)
	}
	// The newest file has no week figure, so the week comes from the older one.
	if b.SevenDay == nil || b.SevenDay.Pct != 5 || b.SevenDay.WrittenAt != "2026-12-10T07:00:00Z" {
		t.Fatalf("seven_day = %+v", b.SevenDay)
	}
	if len(b.Sessions) != 2 || b.Sessions[0].SessionID != "new" || b.Sessions[0].Project != "proj" ||
		b.Sessions[0].ContextPct != 42 || b.Sessions[1].Project != "burnmon" {
		t.Fatalf("sessions = %+v", b.Sessions)
	}
}

// A file older than 24 hours is not read.
func TestReadOldFilesSkipped(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, "a", now.Add(-24*time.Hour-time.Minute), map[string]any{"five_hour_pct": 9, "five_hour_resets_at": now.Add(time.Hour).Unix(), "context_pct": 1})
	if b := Read(dir, now); b != nil {
		t.Fatalf("block = %+v, want nil", b)
	}
	put(t, dir, "b", now.Add(-24*time.Hour+time.Minute), map[string]any{"context_pct": 3})
	b := Read(dir, now)
	if b == nil || b.Files != 1 || b.FiveHour != nil || len(b.Sessions) != 1 {
		t.Fatalf("block = %+v", b)
	}
}

// A window whose reset time has passed no longer holds, and is left out.
func TestReadDropsPassedWindow(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, "a", now.Add(-time.Hour), map[string]any{"five_hour_pct": 90, "five_hour_resets_at": now.Add(-time.Minute).Unix(), "seven_day_pct": 3, "seven_day_resets_at": now.Add(time.Hour).Unix()})
	b := Read(dir, now)
	if b == nil || b.FiveHour != nil || b.SevenDay == nil {
		t.Fatalf("block = %+v", b)
	}
}

// No folder, an empty folder and junk files give no block and no panic.
func TestReadNothing(t *testing.T) {
	if b := Read(filepath.Join(t.TempDir(), "none"), now); b != nil {
		t.Fatalf("block = %+v", b)
	}
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "junk.json"), []byte("{"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "x.tmp"), []byte("{}"), 0o644)
	if b := Read(dir, now); b != nil {
		t.Fatalf("block = %+v", b)
	}
}

func TestSplitCommand(t *testing.T) {
	cases := map[string][]string{
		`pwsh -NoProfile -File C:/Users/x/s.ps1`:        {"pwsh", "-NoProfile", "-File", "C:/Users/x/s.ps1"},
		`"C:\Program Files\x\a.exe" --flag "two words"`: {`C:\Program Files\x\a.exe`, "--flag", "two words"},
		`  a   b `: {"a", "b"},
		``:         nil,
	}
	for in, want := range cases {
		if got := SplitCommand(in); !reflect.DeepEqual(got, want) {
			t.Fatalf("%q: got %q, want %q", in, got, want)
		}
	}
}
