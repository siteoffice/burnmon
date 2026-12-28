package main

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"burnmon/internal/schema"
	"burnmon/internal/store"
)

const testRules = `{"owners":[{"match":"C:\\proj\\demo*","owner":"acme","client":"widgets"}]}`

// dataFolderConfig points LOCALAPPDATA at a temp folder that holds body as
// the data folder's burnmon.json, and returns that file's path.
func dataFolderConfig(t *testing.T, body string) string {
	t.Helper()
	lad := t.TempDir()
	t.Setenv("LOCALAPPDATA", lad)
	path := filepath.Join(lad, "burnmon", "burnmon.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// The data folder comes before the current folder, as in the apps.
func TestLoadConfigFindsDataFolder(t *testing.T) {
	want := dataFolderConfig(t, `{"foreman_root":"data"}`)
	cwd := t.TempDir()
	if err := os.WriteFile(filepath.Join(cwd, "burnmon.json"), []byte(`{"foreman_root":"cwd"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(cwd)
	var cfg struct{ root string }
	printed := captureStdout(t, func() {
		c, err := loadConfig("", false)
		if err != nil {
			t.Fatal(err)
		}
		cfg.root = c.ForemanRoot
	})
	if cfg.root != "data" {
		t.Errorf("ForemanRoot = %q, want the data folder's", cfg.root)
	}
	if want := "Using config overrides from " + want + "\n"; printed != want {
		t.Errorf("printed %q, want %q", printed, want)
	}
}

// captureStdout returns what f prints on standard output.
func captureStdout(t *testing.T, f func()) string {
	t.Helper()
	return capture(t, &os.Stdout, f)
}

func capture(t *testing.T, stream **os.File, f func()) string {
	t.Helper()
	tmp, err := os.CreateTemp(t.TempDir(), "out")
	if err != nil {
		t.Fatal(err)
	}
	defer tmp.Close()
	old := *stream
	*stream = tmp
	defer func() { *stream = old }()
	f()
	b, err := os.ReadFile(tmp.Name())
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// "burnmon-cli live" and "waits" keep the current folder as the last place.
func TestRunWaitsFindsConfigInCurrentFolder(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	cwd := t.TempDir()
	body := `{"foreman_root": ` + strconv.Quote(waitsForemanRoot(t)) + `}`
	if err := os.WriteFile(filepath.Join(cwd, "burnmon.json"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(cwd)
	var out, errb bytes.Buffer
	old := waitsStderr
	waitsStderr = &errb
	defer func() { waitsStderr = old }()
	if code := runWaitsTo(&out, nil); code != 0 || !strings.Contains(out.String(), "open gates: 1") {
		t.Fatalf("exit %d, output %s, stderr %s", code, out.String(), errb.String())
	}
}

// storeWithOwner puts one row with owner "acme" in the store under the data
// folder of LOCALAPPDATA, and returns the store's path.
func storeWithOwner(t *testing.T) string {
	t.Helper()
	path, err := store.DefaultPath()
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	err = st.UpsertEvents([]schema.Event{{Vendor: "anthropic", SessionID: "s", RequestID: "r",
		At: time.Now(), Model: "claude-x", Project: `C:\proj\demo`, Input: 1, Output: 1,
		Owner: "acme", Client: "widgets"}})
	if err != nil {
		t.Fatal(err)
	}
	return path
}

func storedOwners(t *testing.T, path string) []string {
	t.Helper()
	st, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	events, err := st.AllEvents()
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range events {
		out = append(out, e.Owner+"/"+e.Client)
	}
	return out
}

// Without one owner rule "reown" exits 1, changes nothing and says where it
// looked.
func TestReownRefusesWithoutRules(t *testing.T) {
	lad := t.TempDir()
	t.Setenv("LOCALAPPDATA", lad)
	t.Chdir(t.TempDir())
	path := storeWithOwner(t)
	var code int
	errText := capture(t, &os.Stderr, func() { code = runReown(nil) })
	if code != 1 {
		t.Errorf("exit %d, want 1", code)
	}
	if !strings.Contains(errText, filepath.Join(lad, "burnmon")) || !strings.Contains(errText, "current folder") {
		t.Errorf("message does not name the places: %q", errText)
	}
	if got := storedOwners(t, path); len(got) != 1 || got[0] != "acme/widgets" {
		t.Errorf("owners = %v, want unchanged", got)
	}
}

// sandboxTrails points every place a collect pass reads at temp folders, with
// one Claude transcript in them, so a test never reads this laptop's own.
func sandboxTrails(t *testing.T) {
	t.Helper()
	home := t.TempDir()
	for _, k := range []string{"HOME", "USERPROFILE", "APPDATA", "XDG_CONFIG_HOME", "CODEX_HOME", "CLAUDE_CONFIG_DIR"} {
		t.Setenv(k, home)
	}
	dir := filepath.Join(home, ".claude", "projects", "demo")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join("..", "..", "internal", "adapter", "claude", "testdata", "basic.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "sess-a.jsonl"), b, 0o644); err != nil {
		t.Fatal(err)
	}
}

// With the rules only in the data folder "export" asks for --owner and writes
// nothing, and "reown" keeps every owner.
func TestExportRulesInDataFolderNeedsOwner(t *testing.T) {
	dataFolderConfig(t, testRules)
	t.Chdir(t.TempDir())
	path := storeWithOwner(t)
	out := filepath.Join(t.TempDir(), "export.json")
	var code int
	errText := capture(t, &os.Stderr, func() { code = runExport([]string{"--out", out}) })
	if code != 1 || !strings.Contains(errText, "--owner is required") {
		t.Errorf("exit %d, message %q", code, errText)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Errorf("export wrote a file: %v", err)
	}
	captureStdout(t, func() { code = runReown(nil) })
	if got := storedOwners(t, path); code != 0 || len(got) != 1 || got[0] != "acme/widgets" {
		t.Errorf("reown exit %d, owners = %v", code, got)
	}
}

// Rows with an owner do not leave without rules, also not with --owner.
func TestExportOwnerRowsWithoutRulesRefused(t *testing.T) {
	dataFolderConfig(t, `{"wsl_scan":"off"}`)
	sandboxTrails(t)
	t.Chdir(t.TempDir())
	storeWithOwner(t)
	for _, extra := range [][]string{nil, {"--owner", "acme"}} {
		out := filepath.Join(t.TempDir(), "export.json")
		var code int
		errText := capture(t, &os.Stderr, func() { code = runExport(append([]string{"--out", out}, extra...)) })
		if code != 1 || !strings.Contains(errText, "no owner rule") || !strings.Contains(errText, "current folder") {
			t.Errorf("%v: exit %d, message %q", extra, code, errText)
		}
		if _, err := os.Stat(out); !os.IsNotExist(err) {
			t.Errorf("%v: export wrote a file: %v", extra, err)
		}
	}
}

// A rule without "match" and "remote" never matches, so "reown" refuses it,
// also when the other rules are right.
func TestReownRefusesRuleThatNeverMatches(t *testing.T) {
	for name, body := range map[string]string{
		"empty rule": `{"owners":[{}]}`,
		"no match":   `{"owners":[{"owner":"acme","client":"widgets"}]}`,
		"typing":     `{"owners":[{"mach":"C:\\proj\\demo*","owner":"acme"}]}`,
		"one of two": `{"owners":[{"match":"C:\\other*","owner":"o"},{"mach":"C:\\proj\\demo*","owner":"acme"}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			dataFolderConfig(t, body)
			t.Chdir(t.TempDir())
			path := storeWithOwner(t)
			var code int
			errText := capture(t, &os.Stderr, func() {
				captureStdout(t, func() { code = runReown(nil) })
			})
			if code != 1 {
				t.Errorf("exit %d, want 1", code)
			}
			want := "rule 1 "
			if name == "one of two" {
				want = "rule 2 "
			}
			if !strings.Contains(errText, want) {
				t.Errorf("message does not name the rule: %q", errText)
			}
			if got := storedOwners(t, path); len(got) != 1 || got[0] != "acme/widgets" {
				t.Errorf("owners = %v, want unchanged", got)
			}
		})
	}
}

// "-json" does not write rows with an owner without rules.
func TestJSONOwnerRowsWithoutRulesRefused(t *testing.T) {
	dataFolderConfig(t, `{"wsl_scan":"off"}`)
	sandboxTrails(t)
	t.Chdir(t.TempDir())
	storeWithOwner(t)
	out := filepath.Join(t.TempDir(), "data.json")
	reports := t.TempDir()
	oldArgs, oldFlags := os.Args, flag.CommandLine
	defer func() { os.Args, flag.CommandLine = oldArgs, oldFlags }()
	os.Args = []string{"burnmon-cli", "-json", out, "-out", reports, "-no-open", "-quiet"}
	flag.CommandLine = flag.NewFlagSet("burnmon-cli", flag.ContinueOnError)
	var code int
	errText := capture(t, &os.Stderr, func() {
		captureStdout(t, func() { code = run() })
	})
	if code != 1 || !strings.Contains(errText, "no owner rule") || !strings.Contains(errText, "current folder") {
		t.Errorf("exit %d, message %q", code, errText)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Errorf("-json wrote a file: %v", err)
	}
}
