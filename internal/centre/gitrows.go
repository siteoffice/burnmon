package centre

import (
	"os"
	"strconv"
	"strings"
)

// GitFilesCap is the most changed paths one GitRepoItem lists.
const GitFilesCap = 30

// GitRepoItem is one repo of the snapshot field git_repos[]. Every value
// comes from the scan the Git page reads (lane.go, git.go): no second
// stage rule lives here or in the snapshot writer.
type GitRepoItem struct {
	ID         string      `json:"id"`
	Name       string      `json:"name"`
	Path       string      `json:"path"` // absolute folder of the checkout
	Branch     string      `json:"branch"`
	Detached   bool        `json:"detached"`
	Dirty      int         `json:"dirty"`
	Ahead      int         `json:"ahead"`
	Behind     int         `json:"behind"`
	Conflicts  int         `json:"conflicts"`
	GitHub     string      `json:"github"` // owner/name, "" for none
	PRs        int         `json:"prs"`    // open pull requests, -1 when not read
	Lane       []LaneStage `json:"lane"`
	StopsAt    string      `json:"stops_at"`
	Next       string      `json:"next"`
	Published  bool        `json:"published"`
	Files      []string    `json:"files"`       // at most GitFilesCap changed paths, relative to the repo
	FilesTotal int         `json:"files_total"` // every changed path, so the panel can say "30 of n shown"
	Missing    bool        `json:"missing"`     // the folder is gone since the last reading
}

// statDir checks that a repo folder still exists; a variable so a test needs no file removal.
var statDir = os.Stat

// Items returns the repos of the last reading of root, and starts a new one
// when the Git page rules say it is due (as View does). Before the first
// reading finishes it returns an empty list.
func (s *GitScanner) Items(root string, prsOn bool) []GitRepoItem {
	s.ViewStage(root, prsOn, false, 1, "")
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []GitRepoItem{}
	if !s.read {
		return out
	}
	for _, rs := range s.repos {
		out = append(out, rs.item())
	}
	return out
}

// item is the list item of one scanned repo.
func (rs repoScan) item() GitRepoItem {
	r := rs.repo
	it := GitRepoItem{ID: r.ID, Name: r.Name, Path: rs.abs, Branch: r.Branch, Detached: r.Detached,
		Dirty: r.Dirty, Ahead: r.Ahead, Behind: r.Behind, Conflicts: r.Conflicts, GitHub: r.GitHub, PRs: r.PRs,
		Lane: append([]LaneStage{}, r.Lane...), StopsAt: r.StopsAt, Next: r.Next, Published: r.Published,
		Files: append([]string{}, rs.files...), FilesTotal: rs.filesTotal}
	if _, err := statDir(rs.abs); err != nil && os.IsNotExist(err) {
		it.Missing = true
	}
	return it
}

// ChangedFiles lists the paths of a porcelain v2 status, at most max, and
// counts all of them. Ignored entries are not listed. A rename lists the new
// path. Paths git quoted (spaces are not quoted, other bytes are) come back
// unquoted.
func ChangedFiles(out string, max int) ([]string, int) {
	files := []string{}
	total := 0
	for _, line := range strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n") {
		var p string
		switch {
		case strings.HasPrefix(line, "1 "):
			p = nthField(line, 9)
		case strings.HasPrefix(line, "2 "):
			p = nthField(line, 10)
			if i := strings.IndexByte(p, '\t'); i >= 0 {
				p = p[:i]
			}
		case strings.HasPrefix(line, "u "):
			p = nthField(line, 11)
		case strings.HasPrefix(line, "? "):
			p = line[2:]
		default:
			continue
		}
		if p == "" {
			continue
		}
		total++
		if len(files) < max {
			files = append(files, unquoteGitPath(p))
		}
	}
	return files, total
}

// nthField returns the text from the n-th space separated field on (1 based),
// so a path with spaces stays whole.
func nthField(line string, n int) string {
	rest := line
	for i := 1; i < n; i++ {
		j := strings.IndexByte(rest, ' ')
		if j < 0 {
			return ""
		}
		rest = rest[j+1:]
	}
	return rest
}

// unquoteGitPath undoes git's C-style quoting of a path ("caf\303\251.txt").
func unquoteGitPath(p string) string {
	if len(p) < 2 || p[0] != '"' || p[len(p)-1] != '"' {
		return p
	}
	in := p[1 : len(p)-1]
	var b []byte
	for i := 0; i < len(in); i++ {
		c := in[i]
		if c != '\\' || i+1 >= len(in) {
			b = append(b, c)
			continue
		}
		i++
		switch in[i] {
		case 'n':
			b = append(b, '\n')
		case 't':
			b = append(b, '\t')
		case '"', '\\':
			b = append(b, in[i])
		case '0', '1', '2', '3':
			if i+2 < len(in) {
				if v, err := strconv.ParseUint(in[i:i+3], 8, 8); err == nil {
					b = append(b, byte(v))
					i += 2
					continue
				}
			}
			b = append(b, in[i])
		default:
			b = append(b, '\\', in[i])
		}
	}
	return string(b)
}
