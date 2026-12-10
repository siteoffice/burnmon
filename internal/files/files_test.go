package files

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"burnmon/internal/rules"
)

// Run B10, turn B10.2: the read side of the Files and Outputs panel. Fixtures hold made-up names only.

var t0 = time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func callsEnv(calls []Call) Env {
	return Env{Now: func() time.Time { return t0 },
		Calls: func(since time.Time) ([]Call, error) { return calls, nil }}
}

// The secret table: every listed pattern marks a name, a near miss does not (spec step 3).
func TestSecretTable(t *testing.T) {
	for _, name := range []string{".env", ".env.local", "prod.pem", "tls.KEY", "cert.pfx", "id_rsa", "id_rsa.pub", "id_ed25519", "id_ed25519.pub",
		"credentials", "Credentials.json", "secrets", "secrets.yaml", "vault.kdbx", ".ENV"} {
		if !IsSecretName(name) {
			t.Errorf("%q must be a secret name", name)
		}
	}
	for _, name := range []string{"environment.md", "env.md", "keyboard.txt", "pem.txt", "my-credentials-guide.md", "notes.md", "secret.md"} {
		if IsSecretName(name) {
			t.Errorf("%q must not be a secret name", name)
		}
	}
	if len(SecretPatterns) != 10 {
		t.Errorf("%d patterns, the spec lists 10", len(SecretPatterns))
	}
}

// Outputs: one row per path, newest first, the kind from the last call, exists and size from the disk.
func TestOutputsRowsNewestFirstWithKindAndSize(t *testing.T) {
	dir := t.TempDir()
	a, b, gone := filepath.Join(dir, "a.md"), filepath.Join(dir, "b.md"), filepath.Join(dir, "gone.md")
	write(t, a, "12345")
	write(t, b, "12")
	env := callsEnv([]Call{
		{Path: a, Tool: "Edit", Agent: "claude-code", SessionID: "s1", At: t0.Add(-time.Hour), Calls: 3},
		{Path: b, Tool: "Write", Agent: "codex", SessionID: "s2", At: t0.Add(-time.Minute), Calls: 1},
		{Path: gone, Tool: "NotebookEdit", Agent: "claude-code", SessionID: "s3", At: t0.Add(-2 * time.Hour), Calls: 1},
	})
	rep := Outputs(env, 24, 200)
	if rep.Store != "read" || rep.Total != 3 || rep.Truncated || len(rep.Outputs) != 3 || rep.SinceHours != 24 || rep.Limit != 200 {
		t.Fatalf("report %+v", rep)
	}
	got := rep.Outputs
	if got[0].Path != b || got[1].Path != a || got[2].Path != gone {
		t.Fatalf("order %s, %s, %s", got[0].Name, got[1].Name, got[2].Name)
	}
	if got[0].Kind != "written" || got[1].Kind != "edited" || got[2].Kind != "edited" {
		t.Errorf("kinds %s %s %s", got[0].Kind, got[1].Kind, got[2].Kind)
	}
	if got[1].Calls != 3 || got[0].Agent != "codex" || got[0].SessionID != "s2" || got[0].Name != "b.md" || got[0].Dir != dir {
		t.Errorf("fields %+v", got[0])
	}
	if !got[0].Exists || got[0].Size == nil || *got[0].Size != 2 || !got[1].Exists || *got[1].Size != 5 {
		t.Errorf("exists and size %+v %+v", got[0], got[1])
	}
	if got[2].Exists || got[2].Size != nil {
		t.Errorf("a file that is gone keeps its place with exists false and no size: %+v", got[2])
	}
	b0, _ := json.Marshal(got[2])
	if strings.Contains(string(b0), `"size"`) {
		t.Errorf("a gone row prints a size: %s", b0)
	}
}

func TestOutputsLimitTruncatesAndKeepsTheTotal(t *testing.T) {
	var calls []Call
	for i := 0; i < 7; i++ {
		calls = append(calls, Call{Path: filepath.Join(t.TempDir(), "f.md"), Tool: "Write", Agent: "a", At: t0.Add(time.Duration(-i) * time.Minute), Calls: 1})
	}
	rep := Outputs(callsEnv(calls), 24, 5)
	if len(rep.Outputs) != 5 || rep.Total != 7 || !rep.Truncated {
		t.Errorf("rows %d, total %d, truncated %v", len(rep.Outputs), rep.Total, rep.Truncated)
	}
	if rep := Outputs(callsEnv(calls), 24, 0); rep.Limit != 200 || len(rep.Outputs) != 7 {
		t.Errorf("limit 0 must mean the default 200: %+v", rep)
	}
}

func TestOutputsSinceAsksTheStoreForThatManyHours(t *testing.T) {
	var asked time.Time
	env := Env{Now: func() time.Time { return t0 }, Calls: func(since time.Time) ([]Call, error) { asked = since; return nil, nil }}
	Outputs(env, 6, 10)
	if want := t0.Add(-6 * time.Hour); !asked.Equal(want) {
		t.Errorf("asked since %v, want %v", asked, want)
	}
}

func TestOutputsStoreProblemsAreFieldsNotCrashes(t *testing.T) {
	rep := Outputs(Env{StoreReason: "no usage data: open BurnMon Dev once so it writes the store", Now: func() time.Time { return t0 }}, 24, 200)
	if rep.Store != "no usage data: open BurnMon Dev once so it writes the store" || rep.Outputs == nil || len(rep.Outputs) != 0 {
		t.Errorf("a missing store: %+v", rep)
	}
	env := Env{Now: func() time.Time { return t0 }, Calls: func(time.Time) ([]Call, error) { return nil, errors.New("database is locked\nsecond line") }}
	rep = Outputs(env, 24, 200)
	if rep.Store != "the store could not be read: database is locked" {
		t.Errorf("a store error reads %q", rep.Store)
	}
}

func TestOutputsSecretNameIsMarked(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, ".env")
	write(t, p, "TOKEN=x")
	rep := Outputs(callsEnv([]Call{{Path: p, Tool: "Write", Agent: "a", At: t0, Calls: 1}}), 24, 200)
	if !rep.Outputs[0].Secret || rep.Outputs[0].Name != ".env" {
		t.Errorf("row %+v", rep.Outputs[0])
	}
}

// The wall filter: a path with a wall term is private, carries its time and no path, name or dir. No term
// and no path of such a row is in any output.
func TestOutputsWallTermNeverPrinted(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "Zebracorp-plan", "q3.md")
	write(t, p, "x")
	env := callsEnv([]Call{{Path: p, Tool: "Write", Agent: "claude-code", SessionID: "s9", At: t0.Add(-time.Minute), Calls: 2},
		{Path: filepath.Join(dir, "open.md"), Tool: "Edit", Agent: "claude-code", At: t0.Add(-time.Hour), Calls: 1}})
	env.Walls = []rules.Wall{{Name: "one", Terms: []string{"zebracorp"}}}
	rep := Outputs(env, 24, 200)
	b, _ := json.Marshal(rep)
	out := strings.ToLower(string(b))
	if strings.Contains(out, "zebracorp") || strings.Contains(out, "q3.md") {
		t.Errorf("the output names a wall term or a private file: %s", b)
	}
	r := rep.Outputs[0]
	if !r.Private || r.Path != "" || r.Name != "" || r.Dir != "" || r.At == "" || r.Kind != "written" {
		t.Errorf("private row %+v", r)
	}
	if rep.Outputs[1].Private || rep.Outputs[1].Path == "" {
		t.Errorf("a file with no term stays public: %+v", rep.Outputs[1])
	}
	// An absent key hides nothing.
	env.Walls = nil
	if rep := Outputs(env, 24, 200); rep.Outputs[0].Private || rep.Outputs[0].Path == "" {
		t.Errorf("no wall terms: %+v", rep.Outputs[0])
	}
}

// The roots (spec step 2): absolute paths, no "..", nothing outside the root, a drive or filesystem root alone
// is refused. Each refusal is ErrOutside with the words of the spec.
func TestResolveRefusals(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "sub", "a.txt"), "x")
	other := t.TempDir()
	cases := map[string][2]string{
		"relative root":    {"proj", filepath.Join(root, "sub")},
		"relative path":    {root, "sub"},
		"dotdot in path":   {root, filepath.Join(root, "sub") + string(filepath.Separator) + ".." + string(filepath.Separator) + "sub"},
		"outside the root": {root, other},
		"sibling prefix":   {root, root + "-sibling"},
		"drive root":       {filepath.VolumeName(root) + string(filepath.Separator), filepath.VolumeName(root) + string(filepath.Separator)},
		"empty":            {"", ""},
	}
	for name, c := range cases {
		if _, err := Resolve(c[0], c[1]); !errors.Is(err, ErrOutside) {
			t.Errorf("%s: err %v, want ErrOutside", name, err)
		}
	}
	if ErrOutside.Error() != "path is outside the project folder" {
		t.Errorf("the words are %q", ErrOutside.Error())
	}
	if p, err := Resolve(root, filepath.Join(root, "sub", "a.txt")); err != nil || p != filepath.Join(root, "sub", "a.txt") {
		t.Errorf("a path inside the root: %q %v", p, err)
	}
	if p, err := Resolve(root, root); err != nil || p != root {
		t.Errorf("the root itself: %q %v", p, err)
	}
}

// List: folders first, then files by name, a secret name marked, the cap at 500 with the total.
func TestListFoldersFirstThenFilesByName(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "b.txt"), "bb")
	write(t, filepath.Join(root, "A.txt"), "a")
	write(t, filepath.Join(root, ".env"), "k")
	os.MkdirAll(filepath.Join(root, "zdir"), 0o755)
	os.MkdirAll(filepath.Join(root, "adir"), 0o755)
	rep, err := List(Env{}, root, "")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range rep.Entries {
		names = append(names, e.Type+":"+e.Name)
	}
	want := "dir:adir dir:zdir file:.env file:A.txt file:b.txt"
	if strings.Join(names, " ") != want {
		t.Errorf("order %v, want %s", names, want)
	}
	for _, e := range rep.Entries {
		if e.Name == ".env" && !e.Secret {
			t.Error(".env must be secret")
		}
		if e.Name == "b.txt" && (e.Size != 2 || e.MTime == "" || e.Path != filepath.Join(root, "b.txt")) {
			t.Errorf("b.txt %+v", e)
		}
	}
	if rep.Total != 5 || rep.Truncated {
		t.Errorf("total %d truncated %v", rep.Total, rep.Truncated)
	}
}

func TestListCapsAt500WithTheTotal(t *testing.T) {
	root := t.TempDir()
	for i := 0; i < 503; i++ {
		write(t, filepath.Join(root, "f"+strings.Repeat("0", 3-len(itoa(i)))+itoa(i)+".txt"), "")
	}
	rep, err := List(Env{}, root, "")
	if err != nil || len(rep.Entries) != 500 || rep.Total != 503 || !rep.Truncated {
		t.Errorf("entries %d total %d truncated %v err %v", len(rep.Entries), rep.Total, rep.Truncated, err)
	}
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }

func TestListRefusesDirOutsideTheRoot(t *testing.T) {
	root, other := t.TempDir(), t.TempDir()
	if _, err := List(Env{}, root, other); !errors.Is(err, ErrOutside) {
		t.Errorf("err %v", err)
	}
}

func TestListWallTermGivesPrivateRowsWithNoName(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "zebracorp-notes.md"), "x")
	os.MkdirAll(filepath.Join(root, "ZEBRACORP-dir"), 0o755)
	write(t, filepath.Join(root, "plain.md"), "x")
	env := Env{Walls: []rules.Wall{{Name: "one", Terms: []string{"Zebracorp"}}}}
	rep, err := List(env, root, "")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(rep)
	if strings.Contains(strings.ToLower(string(b)), "zebracorp") {
		t.Errorf("a wall term is in the output: %s", b)
	}
	private := 0
	for _, e := range rep.Entries {
		if e.Private {
			private++
			if e.Name != "" || e.Path != "" || e.MTime == "" {
				t.Errorf("private row %+v", e)
			}
		}
	}
	if private != 2 {
		t.Errorf("%d private rows, want 2", private)
	}
}

// Peek: the first lines of a text file, at most 40, none for binary, large, secret or private files.
func TestPeekLinesAndLimits(t *testing.T) {
	root := t.TempDir()
	var sb strings.Builder
	for i := 1; i <= 100; i++ {
		sb.WriteString("line " + itoa(i) + "\n")
	}
	p := filepath.Join(root, "long.txt")
	write(t, p, sb.String())
	rep, err := Peek(Env{}, root, p, 0)
	if err != nil || len(rep.Lines) != 12 || rep.Lines[0] != "line 1" || rep.Reason != "" || rep.Name != "long.txt" || rep.Size != int64(len(sb.String())) {
		t.Fatalf("default: %+v %v", rep, err)
	}
	if rep.LinesTotal == nil || *rep.LinesTotal != 100 {
		t.Errorf("a small file counts its lines: %v", rep.LinesTotal)
	}
	if rep, _ := Peek(Env{}, root, p, 500); len(rep.Lines) != 40 {
		t.Errorf("--lines 500 gives %d lines, want at most 40", len(rep.Lines))
	}
	if rep, _ := Peek(Env{}, root, p, 3); len(rep.Lines) != 3 {
		t.Errorf("--lines 3 gives %d lines", len(rep.Lines))
	}
}

func TestPeekReasons(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "bin.dat"), "ab\x00cd")
	write(t, filepath.Join(root, ".env"), "TOKEN=value")
	write(t, filepath.Join(root, "Zebracorp.md"), "text")
	write(t, filepath.Join(root, "big.txt"), strings.Repeat("a\n", MaxPeekFileBytes/2+10))
	os.MkdirAll(filepath.Join(root, "dir"), 0o755)
	env := Env{Walls: []rules.Wall{{Name: "one", Terms: []string{"zebracorp"}}}}
	want := map[string]string{"bin.dat": "binary file", ".env": "secret file", "Zebracorp.md": "private file", "big.txt": "over 1 MiB", "dir": "folder", "missing.txt": "gone"}
	for name, reason := range want {
		rep, err := Peek(env, root, filepath.Join(root, name), 12)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if rep.Reason != reason || len(rep.Lines) != 0 {
			t.Errorf("%s: reason %q lines %d, want %q and none", name, rep.Reason, len(rep.Lines), reason)
		}
		b, _ := json.Marshal(rep)
		if strings.Contains(string(b), "TOKEN") || strings.Contains(strings.ToLower(string(b)), "zebracorp") {
			t.Errorf("%s: the output holds text it must not: %s", name, b)
		}
	}
}

func TestPeekPrivateFileHasNoNameOrPath(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "Zebracorp.md"), "text")
	rep, _ := Peek(Env{Walls: []rules.Wall{{Name: "one", Terms: []string{"zebracorp"}}}}, root, filepath.Join(root, "Zebracorp.md"), 12)
	if !rep.Private || rep.Name != "" || rep.Path != "" {
		t.Errorf("%+v", rep)
	}
}

func TestPeekRefusesOutsideTheRootAndEndsWithoutAPartialRune(t *testing.T) {
	root, other := t.TempDir(), t.TempDir()
	write(t, filepath.Join(other, "x.txt"), "x")
	if _, err := Peek(Env{}, root, filepath.Join(other, "x.txt"), 12); !errors.Is(err, ErrOutside) {
		t.Errorf("err %v", err)
	}
	// 64 KiB cut in the middle of a three-byte character is still text.
	body := strings.Repeat("a", PeekBytes-1) + "€" + "tail\n"
	write(t, filepath.Join(root, "cut.txt"), body)
	rep, err := Peek(Env{}, root, filepath.Join(root, "cut.txt"), 12)
	if err != nil || rep.Reason != "" || len(rep.Lines) != 1 {
		t.Errorf("a cut character: %+v %v", rep, err)
	}
	if rep.LinesTotal != nil {
		t.Errorf("a file over the first 64 KiB gives no total: %v", *rep.LinesTotal)
	}
}
