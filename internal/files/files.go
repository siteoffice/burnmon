// Package files is the read side of the Files and Outputs panel: the files the agents wrote lately (from the
// BurnMon store), the entries of one project folder, and the first lines of one text file. It writes nothing,
// starts nothing and follows no link. A name that looks like a secret is marked and never previewed. A path
// that holds a wall term of the rules is private: it shows its time and nothing that names it.
package files

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"burnmon/internal/rules"
)

// Limits of the spec (scope steps 1 and 2).
const (
	DefaultSinceHours = 24
	DefaultOutputs    = 200
	MaxListRows       = 500
	PeekBytes         = 64 * 1024
	MaxPeekFileBytes  = 1 << 20
	DefaultPeekLines  = 12
	MaxPeekLines      = 40
)

// ErrOutside is every refusal of a root or a path: the words of scope step 2. No refusal names a path beyond
// the one the caller gave.
var ErrOutside = errors.New("path is outside the project folder")

// SecretPatterns is the one table of names that look like a secret (scope step 3), matched on the lower-case
// name. It is a name filter, not a content scan.
var SecretPatterns = []string{".env", ".env.*", "*.pem", "*.key", "*.pfx", "id_rsa*", "id_ed25519*", "credentials*", "secrets*", "*.kdbx"}

// IsSecretName reports whether a file name matches SecretPatterns, case-insensitively.
func IsSecretName(name string) bool {
	lower := strings.ToLower(name)
	for _, p := range SecretPatterns {
		if ok, _ := filepath.Match(p, lower); ok {
			return true
		}
	}
	return false
}

// Call is the last write call on one path, as the store reports it, and how many calls touched the path.
type Call struct {
	Path      string
	Tool      string
	Agent     string
	SessionID string
	At        time.Time
	Calls     int64
}

// Env is where the commands look. Calls answers the write calls at or after a time; nil means there is no
// store and StoreReason says why. Close, when set, is left for the caller to run when the report is done.
type Env struct {
	Calls       func(since time.Time) ([]Call, error)
	StoreReason string
	Close       func()
	Walls       []rules.Wall
	// WallsError is set when the walls could not be read: every name is then hidden.
	WallsError string
	Now        func() time.Time
}

func (e Env) now() time.Time {
	if e.Now != nil {
		return e.Now()
	}
	return time.Now()
}

// private reports whether a path's name must stay out of a report.
func (e Env) private(path string) bool {
	return e.WallsError != "" || wallOf(e.Walls, path)
}

// wallOf reports whether a path holds a term of a wall, case-insensitively. No term is ever returned.
func wallOf(walls []rules.Wall, path string) bool {
	hay := strings.ToLower(path)
	for _, w := range walls {
		for _, t := range w.Terms {
			if t != "" && strings.Contains(hay, strings.ToLower(t)) {
				return true
			}
		}
	}
	return false
}

// Output is one file an agent wrote or edited. A private row has its time, kind, agent and count, and no
// path, name or dir.
type Output struct {
	Path      string `json:"path,omitempty"`
	Name      string `json:"name,omitempty"`
	Dir       string `json:"dir,omitempty"`
	Kind      string `json:"kind"`
	At        string `json:"at"`
	Agent     string `json:"agent"`
	SessionID string `json:"session_id,omitempty"`
	Calls     int64  `json:"calls"`
	Exists    bool   `json:"exists"`
	Size      *int64 `json:"size,omitempty"`
	Secret    bool   `json:"secret"`
	Private   bool   `json:"private"`
}

// OutputsReport is the document of znd files outputs --json. Store is "read" or the reason it could not be.
type OutputsReport struct {
	Schema     int      `json:"schema"`
	SinceHours int      `json:"since_hours"`
	Limit      int      `json:"limit"`
	Total      int      `json:"total"`
	Truncated  bool     `json:"truncated"`
	Store      string   `json:"store"`
	WallsError string   `json:"walls_error,omitempty"`
	Outputs    []Output `json:"outputs"`
}

// Outputs builds the report: one row per path, newest first, at most limit rows (0 means 200), the kind from
// the last call ("written" for Write, "edited" for Edit and NotebookEdit). A problem with the store is a field
// of the report, never a crash.
func Outputs(env Env, sinceHours, limit int) OutputsReport {
	if sinceHours < 1 {
		sinceHours = DefaultSinceHours
	}
	if limit < 1 {
		limit = DefaultOutputs
	}
	r := OutputsReport{Schema: 1, SinceHours: sinceHours, Limit: limit, Outputs: []Output{}, WallsError: env.WallsError}
	if env.Calls == nil {
		r.Store = env.StoreReason
		if r.Store == "" {
			r.Store = "no usage store was given"
		}
		return r
	}
	calls, err := env.Calls(env.now().Add(-time.Duration(sinceHours) * time.Hour))
	if err != nil {
		r.Store = "the store could not be read: " + firstLine(err.Error())
		return r
	}
	r.Store = "read"
	sort.SliceStable(calls, func(i, j int) bool { return calls[i].At.After(calls[j].At) })
	r.Total = len(calls)
	if len(calls) > limit {
		calls, r.Truncated = calls[:limit], true
	}
	for _, c := range calls {
		o := Output{Kind: "edited", At: c.At.UTC().Format(time.RFC3339), Agent: c.Agent, SessionID: c.SessionID, Calls: c.Calls}
		if c.Tool == "Write" {
			o.Kind = "written"
		}
		info, statErr := os.Stat(c.Path)
		o.Exists = statErr == nil
		if env.private(c.Path) {
			o.Private = true
			r.Outputs = append(r.Outputs, o)
			continue
		}
		o.Path, o.Name, o.Dir = c.Path, filepath.Base(c.Path), filepath.Dir(c.Path)
		o.Secret = IsSecretName(o.Name)
		if statErr == nil {
			size := info.Size()
			o.Size = &size
		}
		r.Outputs = append(r.Outputs, o)
	}
	return r
}

// Resolve checks a path against a root and returns the cleaned path. Both must be absolute, neither may hold
// "..", the root may not be a drive or the filesystem root alone, the path must lie inside the root, and no
// part of it below the root may be a link or a reparse point (a junction shows as ModeIrregular on Windows,
// a symlink as ModeSymlink). A part that does not exist is not a refusal: the caller finds the file gone.
func Resolve(root, path string) (string, error) {
	if root == "" || path == "" || !filepath.IsAbs(root) || !filepath.IsAbs(path) || hasDotDot(root) || hasDotDot(path) {
		return "", ErrOutside
	}
	root, path = filepath.Clean(root), filepath.Clean(path)
	if vol := filepath.VolumeName(root); root == vol || root == vol+string(filepath.Separator) {
		return "", ErrOutside
	}
	rel, err := filepath.Rel(root, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", ErrOutside
	}
	if rel == "." {
		return path, nil
	}
	cur := root
	for _, part := range strings.Split(rel, string(filepath.Separator)) {
		cur = filepath.Join(cur, part)
		fi, err := os.Lstat(cur)
		if err != nil {
			break
		}
		if fi.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
			return "", ErrOutside
		}
	}
	return path, nil
}

func hasDotDot(p string) bool {
	for _, part := range strings.FieldsFunc(p, func(r rune) bool { return r == '/' || r == '\\' }) {
		if part == ".." {
			return true
		}
	}
	return false
}

// Entry is one row of a folder listing. A private row has its time and no name or path. A link row has no
// size: it is never followed.
type Entry struct {
	Name    string `json:"name,omitempty"`
	Path    string `json:"path,omitempty"`
	Type    string `json:"type"`
	Size    int64  `json:"size"`
	MTime   string `json:"mtime"`
	Secret  bool   `json:"secret"`
	Private bool   `json:"private"`
	Link    bool   `json:"link,omitempty"`
}

// ListReport is the document of znd files list --json.
type ListReport struct {
	Schema     int     `json:"schema"`
	Total      int     `json:"total"`
	Truncated  bool    `json:"truncated"`
	WallsError string  `json:"walls_error,omitempty"`
	Entries    []Entry `json:"entries"`
}

// List lists one folder of a project: folders first, then files, by name (case-insensitive), at most 500
// rows. dir "" means the root itself. A refused root or dir is ErrOutside.
func List(env Env, root, dir string) (ListReport, error) {
	if dir == "" {
		dir = root
	}
	if _, err := Resolve(root, root); err != nil {
		return ListReport{}, err
	}
	base, err := Resolve(root, dir)
	if err != nil {
		return ListReport{}, err
	}
	ents, err := os.ReadDir(base)
	if err != nil {
		return ListReport{}, err
	}
	rows := make([]Entry, 0, len(ents))
	for _, d := range ents {
		full := filepath.Join(base, d.Name())
		fi, err := os.Lstat(full)
		if err != nil {
			continue
		}
		e := Entry{Name: d.Name(), Path: full, Type: "file", MTime: fi.ModTime().UTC().Format(time.RFC3339)}
		switch {
		case fi.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0:
			e.Link = true
			if st, err := os.Stat(full); err == nil && st.IsDir() {
				e.Type = "dir"
			}
		case fi.IsDir():
			e.Type = "dir"
		default:
			e.Size = fi.Size()
		}
		e.Secret = IsSecretName(e.Name)
		if env.private(full) {
			e = Entry{Type: e.Type, MTime: e.MTime, Private: true}
		}
		rows = append(rows, e)
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if (rows[i].Type == "dir") != (rows[j].Type == "dir") {
			return rows[i].Type == "dir"
		}
		return strings.ToLower(rows[i].Name) < strings.ToLower(rows[j].Name)
	})
	r := ListReport{Schema: 1, Total: len(rows), Entries: rows, WallsError: env.WallsError}
	if len(rows) > MaxListRows {
		r.Entries, r.Truncated = rows[:MaxListRows], true
	}
	return r, nil
}

// PeekReport is the document of znd files peek --json. Reason is set, and Lines empty, for a folder, a
// missing file, a secret or private file, a file over 1 MiB or a binary file.
type PeekReport struct {
	Schema     int      `json:"schema"`
	Name       string   `json:"name,omitempty"`
	Path       string   `json:"path,omitempty"`
	Size       int64    `json:"size"`
	MTime      string   `json:"mtime,omitempty"`
	Lines      []string `json:"lines"`
	LinesTotal *int     `json:"lines_total,omitempty"`
	Reason     string   `json:"reason,omitempty"`
	Secret     bool     `json:"secret"`
	Private    bool     `json:"private"`
	WallsError string   `json:"walls_error,omitempty"`
}

// Peek returns the first lines (0 means 12, at most 40) of a text file inside root. It reads at most the
// first 64 KiB. A file that is not text, is large, is secret or is private returns no lines and a reason.
func Peek(env Env, root, path string, lines int) (PeekReport, error) {
	if _, err := Resolve(root, root); err != nil {
		return PeekReport{}, err
	}
	full, err := Resolve(root, path)
	if err != nil {
		return PeekReport{}, err
	}
	if lines < 1 {
		lines = DefaultPeekLines
	}
	if lines > MaxPeekLines {
		lines = MaxPeekLines
	}
	r := PeekReport{Schema: 1, Lines: []string{}, WallsError: env.WallsError}
	if env.private(full) {
		r.Private, r.Reason = true, "private file"
		return r, nil
	}
	r.Name, r.Path = filepath.Base(full), full
	r.Secret = IsSecretName(r.Name)
	if r.Secret {
		r.Reason = "secret file"
		return r, nil
	}
	fi, err := os.Stat(full)
	if err != nil {
		r.Reason = "gone"
		return r, nil
	}
	r.Size, r.MTime = fi.Size(), fi.ModTime().UTC().Format(time.RFC3339)
	switch {
	case fi.IsDir():
		r.Reason = "folder"
		return r, nil
	case fi.Size() > MaxPeekFileBytes:
		r.Reason = "over 1 MiB"
		return r, nil
	}
	f, err := os.Open(full)
	if err != nil {
		r.Reason = "cannot be read"
		return r, nil
	}
	defer f.Close()
	buf := make([]byte, PeekBytes)
	n, _ := f.Read(buf)
	buf = buf[:n]
	if n == PeekBytes {
		buf = trimPartialRune(buf)
	}
	if bytes.IndexByte(buf, 0) >= 0 || !utf8.Valid(buf) {
		r.Reason = "binary file"
		return r, nil
	}
	all := strings.Split(strings.ReplaceAll(string(buf), "\r\n", "\n"), "\n")
	if len(all) > 0 && all[len(all)-1] == "" {
		all = all[:len(all)-1]
	}
	if n < PeekBytes {
		total := len(all)
		r.LinesTotal = &total
	}
	if len(all) > lines {
		all = all[:lines]
	}
	r.Lines = all
	return r, nil
}

// trimPartialRune drops the bytes of a character that the 64 KiB cut split in two.
func trimPartialRune(b []byte) []byte {
	for i := 1; i <= utf8.UTFMax && i <= len(b); i++ {
		if utf8.RuneStart(b[len(b)-i]) {
			if !utf8.FullRune(b[len(b)-i:]) {
				return b[:len(b)-i]
			}
			return b
		}
	}
	return b
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return strings.TrimSpace(line)
}
