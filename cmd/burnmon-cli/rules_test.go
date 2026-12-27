package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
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
