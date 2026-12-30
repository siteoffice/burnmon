package recipes

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The save lines run in a real repository: the commit holds the named files
// only, and what another session had staged stays staged.
func TestSaveCommitsNamedFilesOnly(t *testing.T) {
	gitExe, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git not found")
	}
	dir := t.TempDir()
	none := filepath.Join(t.TempDir(), "none")
	git := func(a ...string) string {
		t.Helper()
		c := exec.Command(gitExe, a...)
		c.Dir = dir
		c.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+none, "GIT_CONFIG_NOSYSTEM=1",
			"GIT_AUTHOR_NAME=a", "GIT_AUTHOR_EMAIL=a@example.com", "GIT_COMMITTER_NAME=a", "GIT_COMMITTER_EMAIL=a@example.com")
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v: %s", a, err, out)
		}
		return string(out)
	}
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git("init", "-q")
	write("gone.txt", "1")
	write("other.txt", "1")
	git("add", "--", "gone.txt", "other.txt")
	git("commit", "-q", "-m", "first")
	write("other.txt", "2")
	git("add", "--", "other.txt") // another session staged this
	write("new file.txt", "n")
	if err := os.Remove(filepath.Join(dir, "gone.txt")); err != nil {
		t.Fatal(err)
	}

	p, err := Build(Request{Recipe: "save", Cwd: dir, Files: []string{"new file.txt", "gone.txt"}, Message: "two files"}, Tools{Git: gitExe})
	if err != nil {
		t.Fatal(err)
	}
	for _, argv := range p.Argv {
		git(argv[1:]...)
	}
	got := git("show", "--name-status", "--format=", "HEAD")
	if want := "D\tgone.txt\nA\tnew file.txt\n"; got != want {
		t.Errorf("commit holds %q, want %q", got, want)
	}
	if st := git("status", "--porcelain"); !strings.Contains(st, "M  other.txt") {
		t.Errorf("the other file is no longer staged: %q", st)
	}
}

// A name that starts with a colon is a pathspec of git, not a file.
func TestSaveRefusesColonName(t *testing.T) {
	for _, f := range []string{":/", ":(top)x", ":!a"} {
		_, err := Build(Request{Recipe: "save", OS: "mac", Cwd: "/w/r", Files: []string{f}, Message: "m"}, tools())
		if err == nil || !strings.Contains(err.Error(), "must not start with a colon") {
			t.Errorf("%q not refused: %v", f, err)
		}
	}
}
