package centre

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// fakeRepoRoot makes root\a with a minimal .git folder, enough for FindRepos
// and ReadRepoFiles; the status text comes from the fake Status dep.
func fakeRepoRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	gd := filepath.Join(root, "a", ".git")
	if err := os.MkdirAll(gd, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(gd, "HEAD"), []byte("ref: refs/heads/main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func statusWithFiles(n int) string {
	var b strings.Builder
	b.WriteString("# branch.oid abc\n# branch.head main\n# branch.upstream origin/main\n# branch.ab +0 -0\n")
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "? file%02d.txt\n", i)
	}
	return b.String()
}

func readItems(s *GitScanner, root string) []GitRepoItem {
	s.Items(root, false)
	s.Wait()
	return s.Items(root, false)
}

// git_repos_match_lane: the item holds the lane, stops_at and next the Git
// page rows hold, because it is built from the same scan.
func TestGitItemsMatchLane(t *testing.T) {
	root := fakeRepoRoot(t)
	s := NewGitScanner(GitDeps{Status: func(string) (string, error) { return statusWithFiles(2), nil }})
	items := readItems(s, root)
	view := readView(s, root, false, false)
	if len(items) != 1 || len(view.Repos) != 1 {
		t.Fatalf("items %d, view repos %d, want 1 and 1", len(items), len(view.Repos))
	}
	r, it := view.Repos[0], items[0]
	if !reflect.DeepEqual(it.Lane, r.Lane) || it.StopsAt != r.StopsAt || it.Next != r.Next || it.Published != r.Published {
		t.Errorf("item lane differs from the Git page row:\n item %+v\n row  %+v", it, r)
	}
	if it.ID != r.ID || it.Name != "a" || it.Branch != "main" || it.Dirty != 2 || it.Path != filepath.Join(root, "a") {
		t.Errorf("item fields wrong: %+v", it)
	}
	if it.Lane == nil || it.Files == nil {
		t.Errorf("lane and files must be empty lists, never null: %+v", it)
	}
}

// git_repos_files_cap: 31 changed files give 30 names and a total of 31.
func TestGitItemsFilesCap(t *testing.T) {
	root := fakeRepoRoot(t)
	s := NewGitScanner(GitDeps{Status: func(string) (string, error) { return statusWithFiles(31), nil }})
	it := readItems(s, root)[0]
	if len(it.Files) != GitFilesCap || it.FilesTotal != 31 {
		t.Fatalf("files %d, total %d, want %d and 31", len(it.Files), it.FilesTotal, GitFilesCap)
	}
	if it.Files[0] != "file00.txt" {
		t.Errorf("first file = %q", it.Files[0])
	}
}

func TestGitItemsBeforeFirstReadAreEmptyList(t *testing.T) {
	s := NewGitScanner(GitDeps{Status: func(string) (string, error) { return "", nil }})
	items := s.Items(t.TempDir(), false)
	if items == nil || len(items) != 0 {
		t.Fatalf("items = %#v, want an empty non-nil list", items)
	}
	s.Wait()
}

func TestChangedFiles(t *testing.T) {
	out := "# branch.head main\n" +
		"1 .M N... 100644 100644 100644 aaa bbb docs/a b.md\n" +
		"2 R. N... 100644 100644 100644 aaa bbb R100 new.txt\told.txt\n" +
		"u UU N... 100644 100644 100644 100644 a b c conflict.go\n" +
		"? \"caf\\303\\251.txt\"\n" +
		"? plain.txt\n" +
		"! ignored.txt\n"
	got, total := ChangedFiles(out, 30)
	want := []string{"docs/a b.md", "new.txt", "conflict.go", "café.txt", "plain.txt"}
	if !reflect.DeepEqual(got, want) || total != 5 {
		t.Fatalf("ChangedFiles = %q (%d), want %q (5)", got, total, want)
	}
	got, total = ChangedFiles(out, 2)
	if len(got) != 2 || total != 5 {
		t.Fatalf("cap 2 gave %d files, total %d", len(got), total)
	}
}

// git_repos_missing: a repo of the last reading whose folder is gone now is marked missing, so the panel
// shows "folder missing" until the next reading drops it. The folder check is a package variable, so the
// test needs no file removal.
func TestGitItemsMissingFolder(t *testing.T) {
	root := fakeRepoRoot(t)
	s := NewGitScanner(GitDeps{Status: func(string) (string, error) { return statusWithFiles(1), nil }})
	if it := readItems(s, root)[0]; it.Missing {
		t.Fatalf("an existing folder is not missing: %+v", it)
	}
	old := statDir
	defer func() { statDir = old }()
	statDir = func(string) (os.FileInfo, error) { return nil, os.ErrNotExist }
	if it := readItems(s, root)[0]; !it.Missing {
		t.Fatalf("a gone folder must be marked missing: %+v", it)
	}
}
