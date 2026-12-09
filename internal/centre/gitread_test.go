package centre

import (
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"burnmon/internal/filelock"
)

// readDeps counts the calls of the fake git and gh runners.
type readDeps struct {
	status, prs atomic.Int32
	clock       *testClock
}

func (d *readDeps) deps() GitDeps {
	return GitDeps{
		Status: func(string) (string, error) { d.status.Add(1); return "", nil },
		PRs:    func(string) ([]GitPR, error) { d.prs.Add(1); return nil, nil },
		Now:    d.clock.now,
	}
}

func newReadDeps() *readDeps { return &readDeps{clock: newTestClock()} }

func readOpts(t *testing.T, root string, d *readDeps, setting string) GitReadOptions {
	t.Helper()
	return GitReadOptions{CachePath: filepath.Join(t.TempDir(), "git_read.json"), Root: root, Setting: setting,
		Deps: d.deps(), Now: d.clock.now}
}

func TestReadGitCacheFreshIsServed(t *testing.T) {
	root := gitFixtures(t)
	d := newReadDeps()
	o := readOpts(t, root, d, GitReadLocal)
	first, err := ReadGit(o)
	if err != nil || len(first.Repos) == 0 {
		t.Fatalf("first read = %+v, %v", first, err)
	}
	n := d.status.Load()
	d.clock.add(10 * time.Second)
	second, err := ReadGit(o)
	if err != nil {
		t.Fatal(err)
	}
	if d.status.Load() != n {
		t.Errorf("git ran again inside 30 s: %d calls, want %d", d.status.Load(), n)
	}
	if second.ReadAt != first.ReadAt || len(second.Repos) != len(first.Repos) {
		t.Errorf("fresh cache not served as is: %q vs %q", second.ReadAt, first.ReadAt)
	}
}

func TestReadGitOldCacheReadAgain(t *testing.T) {
	root := gitFixtures(t)
	d := newReadDeps()
	o := readOpts(t, root, d, GitReadLocal)
	if _, err := ReadGit(o); err != nil {
		t.Fatal(err)
	}
	n := d.status.Load()
	d.clock.add(GitReadFresh + time.Second)
	if _, err := ReadGit(o); err != nil {
		t.Fatal(err)
	}
	if d.status.Load() == n {
		t.Error("a cache older than 30 s was served, want a new reading")
	}
}

func TestReadGitRootSettingAndRefreshReadAgain(t *testing.T) {
	root := gitFixtures(t)
	d := newReadDeps()
	o := readOpts(t, root, d, GitReadLocal)
	if _, err := ReadGit(o); err != nil {
		t.Fatal(err)
	}
	n := d.status.Load()
	o.Setting = GitReadGithub
	if _, err := ReadGit(o); err != nil {
		t.Fatal(err)
	}
	if d.status.Load() == n {
		t.Error("a setting change was served from the cache")
	}
	n = d.status.Load()
	o.Refresh = true
	if _, err := ReadGit(o); err != nil {
		t.Fatal(err)
	}
	if d.status.Load() == n {
		t.Error("--refresh was served from the cache")
	}
	o.Refresh = false
	n = d.status.Load()
	o.Root = filepath.Join(root, "projects")
	r, err := ReadGit(o)
	if err != nil {
		t.Fatal(err)
	}
	if d.status.Load() == n || r.Root != o.Root {
		t.Errorf("a root change was served from the cache: root %q", r.Root)
	}
}

func TestReadGitOffRunsNothing(t *testing.T) {
	root := gitFixtures(t)
	d := newReadDeps()
	o := readOpts(t, root, d, GitReadOff)
	r, err := ReadGit(o)
	if err != nil {
		t.Fatal(err)
	}
	if d.status.Load() != 0 || d.prs.Load() != 0 {
		t.Errorf("off ran git %d and gh %d times", d.status.Load(), d.prs.Load())
	}
	if r.Setting != GitReadOff || len(r.Repos) != 0 {
		t.Errorf("off result = %+v", r)
	}
	if _, err := os.Stat(o.CachePath); err == nil {
		t.Error("off wrote a cache file")
	}
}

func TestReadGitLocalRunsNoGhAndGithubDoes(t *testing.T) {
	root := gitFixtures(t)
	d := newReadDeps()
	o := readOpts(t, root, d, GitReadLocal)
	r, err := ReadGit(o)
	if err != nil {
		t.Fatal(err)
	}
	if d.status.Load() == 0 {
		t.Error("local ran no git")
	}
	if d.prs.Load() != 0 {
		t.Errorf("local ran gh %d times, want 0", d.prs.Load())
	}
	if r.Setting != GitReadLocal || r.PRLine == "" {
		t.Errorf("local result: setting %q pr_line %q, want a pr_line that says the pull requests are not read", r.Setting, r.PRLine)
	}
	o.Setting = GitReadGithub
	if _, err := ReadGit(o); err != nil {
		t.Fatal(err)
	}
	if d.prs.Load() == 0 {
		t.Error("github ran no gh")
	}
}

func TestReadGitSecondCallerGetsReading(t *testing.T) {
	root := gitFixtures(t)
	d := newReadDeps()
	o := readOpts(t, root, d, GitReadLocal)
	if _, err := ReadGit(o); err != nil {
		t.Fatal(err)
	}
	// Another process holds the lock while the cache is old.
	other := filelock.NewLock(o.CachePath + ".lock")
	if ok, err := other.TryAcquire("other"); err != nil || !ok {
		t.Fatalf("other lock = %v, %v", ok, err)
	}
	defer other.Release()
	d.clock.add(GitReadFresh + time.Second)
	n := d.status.Load()
	r, err := ReadGit(o)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Reading {
		t.Error("a second caller during a reading got reading false")
	}
	if len(r.Repos) == 0 {
		t.Error("the second caller got no last cache")
	}
	if d.status.Load() != n {
		t.Error("the second caller read git itself")
	}
}

func TestReadGitCacheShapeAndFiles(t *testing.T) {
	root := gitFixtures(t)
	d := newReadDeps()
	o := readOpts(t, root, d, GitReadLocal)
	r, err := ReadGit(o)
	if err != nil {
		t.Fatal(err)
	}
	if r.ReadAt == "" || r.Root != root || r.Setting != GitReadLocal {
		t.Errorf("header = %+v", r)
	}
	c, ok := LoadGitReadCache(o.CachePath)
	if !ok || c.ReadAt != r.ReadAt || len(c.Repos) != len(r.Repos) {
		t.Errorf("cache file = %+v, %v", c, ok)
	}
	for _, rp := range r.Repos {
		if rp.OpenBranches == nil || rp.Worktrees == nil {
			t.Errorf("repo %s has nil open_branches or worktrees", rp.ID)
		}
	}
	if _, err := os.Stat(o.CachePath + ".tmp"); err == nil {
		t.Error("the temp file was left behind")
	}
}

func TestReadGitNeverWritesHomeBurnmon(t *testing.T) {
	root := gitFixtures(t)
	d := newReadDeps()
	home := t.TempDir()
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOME", home)
	o := readOpts(t, root, d, GitReadLocal)
	if _, err := ReadGit(o); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(home, ".burnmon")); err == nil {
		t.Error("a test with its own cache path wrote .burnmon in the home folder")
	}
}

// The test repo shape of Wilco's zz-git-test (run B26, step 9): a normal repo `work` with a bare repo
// `origin.git` beside it, three levels under the root. The list holds `work` and not the bare repo.
func TestReadGitListsWorkRepoBesideBareOrigin(t *testing.T) {
	root := t.TempDir()
	mk := func(rel, body string) {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mk("50_projects/zz-git-test/work/.git/HEAD", "ref: refs/heads/main\n")
	mk("50_projects/zz-git-test/work/.git/config", "[remote \"origin\"]\n\turl = ../origin.git\n")
	mk("50_projects/zz-git-test/origin.git/HEAD", "ref: refs/heads/main\n")
	mk("50_projects/zz-git-test/origin.git/config", "[core]\n\tbare = true\n")
	d := newReadDeps()
	r, err := ReadGit(readOpts(t, root, d, GitReadLocal))
	if err != nil {
		t.Fatal(err)
	}
	ids := []string{}
	for _, rp := range r.Repos {
		ids = append(ids, rp.ID)
	}
	if len(ids) != 1 || ids[0] != "50_projects/zz-git-test/work" {
		t.Errorf("repos = %v, want only 50_projects/zz-git-test/work", ids)
	}
}

// B26.4, F11: in local the Review and Merged stages say "not read" in their own note, as the pull request
// line does, so the list never shows a quiet stage that was not looked at. github keeps the real notes.
func TestReadGitLocalMarksReviewAndMergedNotRead(t *testing.T) {
	root := gitFixtures(t)
	d := newReadDeps()
	local, err := ReadGit(readOpts(t, root, d, GitReadLocal))
	if err != nil || len(local.Repos) == 0 {
		t.Fatalf("local read = %+v, %v", local, err)
	}
	for _, r := range local.Repos {
		for _, s := range r.Lane {
			isPR := s.Stage == "Review" || s.Stage == "Merged"
			if isPR && s.Note != GitReadNotRead {
				t.Errorf("%s: stage %s note %q, want %q", r.Name, s.Stage, s.Note, GitReadNotRead)
			}
			if !isPR && s.Note == GitReadNotRead {
				t.Errorf("%s: stage %s must not say not read", r.Name, s.Stage)
			}
		}
	}
	gh, err := ReadGit(readOpts(t, root, newReadDeps(), GitReadGithub))
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range gh.Repos {
		for _, s := range r.Lane {
			if s.Note == GitReadNotRead {
				t.Errorf("github: %s stage %s says not read", r.Name, s.Stage)
			}
		}
	}
}
