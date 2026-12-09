package centre

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"burnmon/internal/filelock"
)

// The three values of the setting git_read (znd.json).
const (
	GitReadOff    = "off"
	GitReadLocal  = "local"
	GitReadGithub = "github"
)

// GitReadFresh is how old the cache file may get before a caller reads again.
const GitReadFresh = 30 * time.Second

// GitReadPRLine is the line of a reading that runs no gh.
const GitReadPRLine = "Pull requests not read. Turn on GitHub in Settings, Git reading."

// GitReadNotRead is the note of the Review and Merged stages in a reading that runs no gh.
const GitReadNotRead = "not read"

// GitReadRepo is one repo of the cache: the list item, its open branches and its worktrees.
type GitReadRepo struct {
	GitRepoItem
	OpenBranches []OpenBranch  `json:"open_branches"`
	Worktrees    []GitWorktree `json:"worktrees"`
}

// GitReadResult is the cache file git_read.json, and what znd git list --json prints.
// Reading is true only in an answer: another process is reading, and the rest is the last cache.
type GitReadResult struct {
	ReadAt  string        `json:"read_at"` // RFC3339 UTC
	Setting string        `json:"setting"`
	Root    string        `json:"root"`
	Line    string        `json:"line"`
	PRLine  string        `json:"pr_line"`
	Repos   []GitReadRepo `json:"repos"`
	Reading bool          `json:"reading,omitempty"`
}

// GitReadOptions is one call of ReadGit. Tests pass their own CachePath, Deps and Now.
type GitReadOptions struct {
	CachePath string // the cache file; the lock is CachePath + ".lock"
	Root      string
	Setting   string // off, local or github
	Refresh   bool
	Deps      GitDeps
	Now       func() time.Time
}

// DefaultGitReadPath is %USERPROFILE%\.burnmon\git_read.json.
func DefaultGitReadPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".burnmon", "git_read.json"), nil
}

// LoadGitReadCache reads the cache file; false when it is missing or not valid.
func LoadGitReadCache(path string) (GitReadResult, bool) {
	var c GitReadResult
	b, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(b, &c) != nil || c.ReadAt == "" {
		return GitReadResult{}, false
	}
	if c.Repos == nil {
		c.Repos = []GitReadRepo{}
	}
	return c, true
}

func (o GitReadOptions) fresh(c GitReadResult) bool {
	if o.Refresh || c.Root != o.Root || c.Setting != o.Setting {
		return false
	}
	at, err := time.Parse(time.RFC3339, c.ReadAt)
	if err != nil {
		return false
	}
	return o.Now().Sub(at) < GitReadFresh
}

// ReadGit is the one reader of the repos under a root. off reads nothing and writes nothing.
// A cache younger than GitReadFresh with the same root and setting is served as is. A new
// reading takes the OS lock on CachePath + ".lock"; a caller that cannot take it gets the last
// cache with Reading true. The cache is written to a temp file and renamed.
func ReadGit(o GitReadOptions) (GitReadResult, error) {
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Setting == GitReadOff {
		return GitReadResult{Setting: GitReadOff, Root: o.Root, Repos: []GitReadRepo{}}, nil
	}
	if c, ok := LoadGitReadCache(o.CachePath); ok && o.fresh(c) {
		return c, nil
	}
	lock := filelock.NewLock(o.CachePath + ".lock")
	got, err := lock.TryAcquire("znd git list")
	if err != nil {
		return GitReadResult{}, err
	}
	if !got {
		c, _ := LoadGitReadCache(o.CachePath)
		if c.Repos == nil {
			c = GitReadResult{Setting: o.Setting, Root: o.Root, Repos: []GitReadRepo{}}
		}
		c.Reading = true
		return c, nil
	}
	defer lock.Release()
	// Another process may have finished a reading while this one waited for the lock.
	if c, ok := LoadGitReadCache(o.CachePath); ok && o.fresh(c) {
		return c, nil
	}
	res := scanForCache(o)
	b, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		return res, err
	}
	if err := os.MkdirAll(filepath.Dir(o.CachePath), 0o755); err != nil {
		return res, err
	}
	tmp := o.CachePath + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return res, err
	}
	if err := os.Rename(tmp, o.CachePath); err != nil {
		os.Remove(tmp)
		return res, err
	}
	return res, nil
}

// scanForCache runs one reading with a scanner of its own. local gives the scanner no gh runner.
func scanForCache(o GitReadOptions) GitReadResult {
	deps := o.Deps
	deps.Now = o.Now
	prsOn := o.Setting == GitReadGithub
	if !prsOn {
		deps.PRs = nil
	}
	sc := NewGitScanner(deps)
	sc.ViewStage(o.Root, prsOn, true, 1, "")
	sc.Wait()
	sc.mu.Lock()
	defer sc.mu.Unlock()
	res := GitReadResult{ReadAt: sc.readAt.UTC().Format(time.RFC3339), Setting: o.Setting, Root: o.Root,
		Line: deps.StatusWhy, PRLine: sc.prLine, Repos: []GitReadRepo{}}
	if deps.Status != nil {
		res.Line = ""
	}
	if !prsOn {
		res.PRLine = GitReadPRLine
	}
	for _, rs := range sc.repos {
		it := rs.item()
		if !prsOn {
			it.Lane = markNotRead(it.Lane)
		}
		wts := append([]GitWorktree{}, rs.worktrees...)
		ob := append([]OpenBranch{}, rs.repo.OpenBranches...)
		res.Repos = append(res.Repos, GitReadRepo{GitRepoItem: it, OpenBranches: ob, Worktrees: wts})
	}
	return res
}

// markNotRead returns a copy of lane whose Review and Merged stages carry the note "not read".
func markNotRead(lane []LaneStage) []LaneStage {
	out := append([]LaneStage(nil), lane...)
	for i := range out {
		if out[i].Stage == "Review" || out[i].Stage == "Merged" {
			out[i].Note = GitReadNotRead
		}
	}
	return out
}
