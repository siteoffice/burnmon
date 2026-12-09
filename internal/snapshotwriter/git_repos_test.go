package snapshotwriter_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"burnmon/internal/centre"
	"burnmon/internal/snapshotwriter"
)

// gitReposSnapshot writes one snapshot whose git_repos come from a real
// GitScanner over a minimal repo folder with n changed files.
func gitReposSnapshot(t *testing.T, n int) centre.GitRepoItem {
	t.Helper()
	root := t.TempDir()
	gd := filepath.Join(root, "a", ".git")
	if err := os.MkdirAll(gd, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(gd, "HEAD"), []byte("ref: refs/heads/main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	status := "# branch.oid abc\n# branch.head main\n# branch.upstream origin/main\n# branch.ab +0 -0\n"
	for i := 0; i < n; i++ {
		status += "? f" + strings.Repeat("x", i%3) + string(rune('a'+i%26)) + string(rune('a'+i/26)) + ".txt\n"
	}
	sc := centre.NewGitScanner(centre.GitDeps{Status: func(string) (string, error) { return status, nil }})
	gr := snapshotwriter.NewGraphReaders(t.TempDir(), "")
	gr.GitRepos = func() []centre.GitRepoItem { return sc.Items(root, false) }
	gr.GitRepos()
	sc.Wait()
	got := onceRead(t, newWriter(snapshotTestStore(t), filepath.Join(t.TempDir(), "snapshot.json"), noProcesses, gr))
	if len(got.GitRepos) != 1 {
		t.Fatalf("git_repos = %+v, want one repo", got.GitRepos)
	}
	return got.GitRepos[0]
}

// git_repos_present: a written snapshot holds git_repos[] with the fields of
// the spec; git_repos_files_cap: 31 changed files give 30 names.
func TestGitReposPresentAndCapped(t *testing.T) {
	it := gitReposSnapshot(t, 31)
	if it.ID != "a" || it.Name != "a" || it.Branch != "main" || it.Path == "" || it.Dirty != 31 {
		t.Errorf("item fields wrong: %+v", it)
	}
	if len(it.Lane) != 6 || it.StopsAt == "" || it.Next == "" {
		t.Errorf("lane, stops_at or next missing: %+v", it)
	}
	if len(it.Files) != 30 || it.FilesTotal != 31 {
		t.Errorf("files %d, total %d, want 30 and 31", len(it.Files), it.FilesTotal)
	}
}

// Without a source the field is an empty list, never null, so a reader can
// tell a BurnMon that lists repos from one that does not.
func TestGitReposEmptyListWithoutSource(t *testing.T) {
	got := onceRead(t, newWriter(snapshotTestStore(t), filepath.Join(t.TempDir(), "snapshot.json"), noProcesses, nil))
	if got.GitRepos == nil || len(got.GitRepos) != 0 {
		t.Fatalf("git_repos = %#v, want an empty non-nil list", got.GitRepos)
	}
}

// git_repos_no_second_rule: the writer package names no lane stage of its
// own; the stage names live in internal\centre.
func TestGitReposNoSecondRule(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("glob: %v %d", err, len(files))
	}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, stage := range centre.LaneStages {
			if strings.Contains(string(b), `"`+stage+`"`) {
				t.Errorf("%s holds the stage name %q: the lane rule belongs to the centre package", f, stage)
			}
		}
	}
}
