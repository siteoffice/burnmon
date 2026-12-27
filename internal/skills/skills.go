// Package skills is the Skills panel's read side: every skill installed for Claude Code, what its
// listing costs in every session, and whether the BurnMon store shows it used. It reads files and the
// store through Env.Calls, writes nothing and starts nothing. The verdict is a computed word, never an
// action. A skill that matches a wall term of the rules shows no name and no path.
package skills

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"burnmon/internal/fsutil"
	"burnmon/internal/rules"
	"burnmon/internal/settings"
)

// The four verdicts (spec step 4). The words live in statewords.SkillWords as well.
const (
	VerdictInUse  = "in use"
	VerdictIdle   = "idle"
	VerdictUnused = "unused"
	VerdictNoData = "no data"
)

// MaxSkills is the most skills one report lists. The counts keep the real total.
const MaxSkills = 500

// ReadCap is how much of a SKILL.md is read for its listing cost: the frontmatter sits at the top.
const ReadCap = 4096

// descChars is the most characters of the first description line a row carries for the detail.
const descChars = 240

// CallTotal is the use of one tool name, as the store counts it.
type CallTotal struct {
	Tool     string
	Calls    int64
	Sessions int64
}

// Env is where Evaluate looks. Calls answers the calls at or after a time, as store.ToolCallTotals
// does; nil means there is no store, and StoreReason says why. Close, when set, is left for the caller
// to run when the report is done.
type Env struct {
	ClaudeDir       string // %USERPROFILE%\.claude
	ExeDir, DataDir string // rules.json: next to the exe first, then the data folder
	WindowDays      int
	Calls           func(since time.Time) ([]CallTotal, error)
	StoreReason     string
	Close           func()
	Now             func() time.Time
}

// Skill is one installed skill. A private skill has no ID and no Path, and Wall names the wall.
type Skill struct {
	ID             string `json:"id,omitempty"`
	Source         string `json:"source"`
	Path           string `json:"path,omitempty"`
	Desc           string `json:"desc,omitempty"`
	DescBytes      int    `json:"desc_bytes"`
	EstTokens      int    `json:"est_tokens"`
	Capped         bool   `json:"capped"`
	CallsWindow    int64  `json:"calls_window"`
	SessionsWindow int64  `json:"sessions_window"`
	CallsTotal     int64  `json:"calls_total"`
	Verdict        string `json:"verdict"`
	Private        bool   `json:"private"`
	Wall           string `json:"wall,omitempty"`
	// SharedName is true when another row has the same name; CountsHere is true on the row that carries the
	// store count of that name (the first one in the fixed order of discover).
	SharedName bool `json:"shared_name,omitempty"`
	CountsHere bool `json:"counts_here,omitempty"`
	// Off is true when the skill is switched off: its plugin is false in enabledPlugins, or skillOverrides
	// says "off" for a user skill. An off skill stays in the list so Enable can reach it, and its listing
	// is not in TotalTokens.
	Off bool `json:"off,omitempty"`
}

// Report is the document of znd skills --json.
type Report struct {
	Schema      int            `json:"schema"`
	GeneratedAt string         `json:"generated_at"`
	WindowDays  int            `json:"window_days"`
	TotalTokens int            `json:"total_tokens"`
	Count       int            `json:"count"`
	Truncated   bool           `json:"truncated"`
	ByVerdict   map[string]int `json:"by_verdict"`
	Store       string         `json:"store"`
	Skills      []Skill        `json:"skills"`
	// WallsError is set when the walls could not be read: every skill is then private.
	WallsError string   `json:"walls_error,omitempty"`
	Notes      []string `json:"notes"`
}

// found is a skill before the walls are applied.
type found struct {
	name, source, kind, path string
	plugin                   string // plugin name, for the second key form
	modTime                  time.Time
	off                      bool
}

// Evaluate builds the report. It never fails: a problem is a field of the report.
func Evaluate(env Env) Report {
	now := time.Now
	if env.Now != nil {
		now = env.Now
	}
	window := env.WindowDays
	if window < 1 {
		window = settings.DefaultSkillsWindowDays
	}
	r := Report{Schema: 1, GeneratedAt: now().UTC().Format(time.RFC3339), WindowDays: window,
		ByVerdict: map[string]int{VerdictInUse: 0, VerdictIdle: 0, VerdictUnused: 0, VerdictNoData: 0},
		Skills:    []Skill{}, Notes: []string{}}

	list := discover(env.ClaudeDir)
	walls, err := rules.WallTerms(rules.Env{ExeDir: env.ExeDir, DataDir: env.DataDir})
	if err != nil {
		r.WallsError = err.Error()
	}

	windowCalls, totalCalls, storeOK := map[string]CallTotal{}, map[string]CallTotal{}, false
	switch {
	case env.Calls == nil:
		r.Store = env.StoreReason
		if r.Store == "" {
			r.Store = "no usage store was given"
		}
	default:
		w, err1 := env.Calls(now().AddDate(0, 0, -window))
		a, err2 := env.Calls(time.Time{})
		if err := firstErr(err1, err2); err != nil {
			r.Store = "the store could not be read: " + firstLine(err.Error())
		} else {
			storeOK = true
			r.Store = "read"
			for _, c := range w {
				windowCalls[c.Tool] = c
			}
			for _, c := range a {
				totalCalls[c.Tool] = c
			}
		}
	}

	claimed := map[string]bool{}
	nameRows := map[string]int{}
	for _, f := range list {
		nameRows[f.name]++
	}
	cutoff := now().AddDate(0, 0, -window)
	type row struct {
		Skill
		name string
	}
	rows := make([]row, 0, len(list))
	for _, f := range list {
		s := Skill{ID: f.name, Source: f.source, Path: f.path, Off: f.off}
		s.DescBytes, s.Desc, s.Capped = listing(f.path)
		s.EstTokens = (s.DescBytes + 3) / 4
		keys := []string{"skill:" + f.name}
		if f.plugin != "" {
			keys = append(keys, "skill:"+f.plugin+":"+f.name)
		}
		for ki, k := range keys {
			if claimed[k] {
				continue
			}
			claimed[k] = true
			if ki == 0 {
				s.CountsHere = true
			}
			s.CallsWindow += windowCalls[k].Calls
			s.SessionsWindow += windowCalls[k].Sessions
			s.CallsTotal += totalCalls[k].Calls
		}
		switch {
		case !storeOK:
			s.Verdict = VerdictNoData
		case s.CallsWindow > 0:
			s.Verdict = VerdictInUse
		case s.CallsTotal > 0:
			s.Verdict = VerdictIdle
		case f.modTime.Before(cutoff):
			s.Verdict = VerdictUnused
		default:
			// A file made inside the window has had no time to be called: not unused yet.
			s.Verdict = VerdictIdle
		}
		s.SharedName = nameRows[f.name] > 1
		s.CountsHere = s.CountsHere && s.SharedName
		if w := wallOf(walls, f, s.Desc); w != "" || r.WallsError != "" {
			s.Private, s.Wall = true, w
			s.ID, s.Path, s.Desc = "", "", ""
			s.Source = f.kind
			s.SharedName, s.CountsHere = false, false
		}
		rows = append(rows, row{Skill: s, name: f.name})
		if !s.Off {
			r.TotalTokens += s.EstTokens
		}
		r.ByVerdict[s.Verdict]++
	}
	r.Count = len(rows)

	rank := map[string]int{VerdictUnused: 0, VerdictIdle: 1, VerdictInUse: 2, VerdictNoData: 3}
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if rank[a.Verdict] != rank[b.Verdict] {
			return rank[a.Verdict] < rank[b.Verdict]
		}
		if a.Verdict == VerdictUnused && a.EstTokens != b.EstTokens {
			return a.EstTokens > b.EstTokens
		}
		return a.name < b.name
	})
	if len(rows) > MaxSkills {
		rows, r.Truncated = rows[:MaxSkills], true
	}
	for _, x := range rows {
		r.Skills = append(r.Skills, x.Skill)
	}
	return r
}

// discover lists the installed skills in a fixed order: the user folder, the synced folders, then the
// enabled plugins. The order decides which row a shared key counts on.
func discover(claudeDir string) []found {
	var out []found
	root := filepath.Join(claudeDir, "skills")
	overrides := skillOverrides(claudeDir)
	add := func(dir, source, kind, plugin string, off bool) {
		file := filepath.Join(dir, "SKILL.md")
		fi, err := os.Stat(file)
		if err != nil || fi.IsDir() {
			return
		}
		out = append(out, found{name: filepath.Base(dir), source: source, kind: kind, path: file,
			plugin: plugin, modTime: fi.ModTime(), off: off})
	}
	for _, d := range subdirs(root) {
		switch filepath.Base(d) {
		case ".trash", "synced":
			continue
		}
		add(d, "user", "user", "", overrides[filepath.Base(d)] == "off")
	}
	for _, id := range subdirs(filepath.Join(root, "synced")) {
		for _, d := range subdirs(id) {
			add(d, "synced", "synced", "", overrides[filepath.Base(d)] == "off")
		}
	}
	for _, p := range rules.EnabledPlugins(claudeDir) {
		for _, d := range subdirs(filepath.Join(p.Dir, "skills")) {
			add(d, "plugin:"+p.ID, "plugin", p.Name, false)
		}
	}
	for _, p := range rules.DisabledPlugins(claudeDir) {
		for _, d := range subdirs(filepath.Join(p.Dir, "skills")) {
			add(d, "plugin:"+p.ID, "plugin", p.Name, true)
		}
	}
	return out
}

// skillOverrides reads the skillOverrides object of the user settings file: skill name to a state word.
// Claude Code applies it to user skills only, never to plugin skills.
func skillOverrides(claudeDir string) map[string]string {
	var us struct {
		Overrides map[string]string `json:"skillOverrides"`
	}
	b, _ := os.ReadFile(filepath.Join(claudeDir, "settings.json"))
	json.Unmarshal(fsutil.TrimBOM(b), &us)
	return us.Overrides
}

// subdirs lists the folders in dir, sorted by name; a missing dir gives none.
func subdirs(dir string) []string {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range ents {
		if e.IsDir() {
			out = append(out, filepath.Join(dir, e.Name()))
		}
	}
	return out
}

// listing reads the first 4 KiB of a SKILL.md and returns the bytes of its name and description
// lines (what Claude Code lists in every session), the start of the description, and whether the cap
// cut one of those two lines.
func listing(path string) (bytesN int, desc string, capped bool) {
	f, err := os.Open(path)
	if err != nil {
		return 0, "", false
	}
	defer f.Close()
	buf := make([]byte, ReadCap)
	n, _ := f.Read(buf)
	buf = buf[:n]
	lines := bytes.Split(buf, []byte("\n"))
	if len(lines) == 0 || strings.TrimRight(string(lines[0]), "\r") != "---" {
		return 0, "", false
	}
	cut := n == ReadCap // the last element of lines may be the start of a longer line
	for i := 1; i < len(lines); i++ {
		line := strings.TrimRight(string(lines[i]), "\r")
		if line == "---" {
			break
		}
		isName, isDesc := strings.HasPrefix(line, "name:"), strings.HasPrefix(line, "description:")
		if !isName && !isDesc {
			continue
		}
		bytesN += len(line)
		if cut && i == len(lines)-1 {
			capped = true
		}
		if isDesc {
			desc = strings.TrimSpace(strings.TrimPrefix(line, "description:"))
			if utf8.RuneCountInString(desc) > descChars {
				desc = string([]rune(desc)[:descChars])
			}
		}
	}
	return bytesN, desc, capped
}

// wallOf returns the name of the first wall whose term appears in the skill's name, description, source or
// the part of its path below the .claude folder. The home folder is left out: its name says who owns the
// laptop, not what the skill is, and one match there would make every skill private.
func wallOf(walls []rules.Wall, f found, desc string) string {
	hay := strings.ToLower(f.name + "\n" + desc + "\n" + belowClaude(f.path) + "\n" + f.source)
	for _, w := range walls {
		for _, t := range w.Terms {
			if t != "" && strings.Contains(hay, strings.ToLower(t)) {
				return w.Name
			}
		}
	}
	return ""
}

// belowClaude is the path from the first .claude folder on, or the whole path when it has none.
func belowClaude(path string) string {
	slash := filepath.ToSlash(path)
	if i := strings.Index(slash, "/.claude/"); i >= 0 {
		return slash[i+1:]
	}
	return slash
}

func firstErr(errs ...error) error {
	for _, e := range errs {
		if e != nil {
			return e
		}
	}
	return nil
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return strings.TrimSpace(line)
}

// JSON is the report as indented JSON, the shape znd skills --json prints.
func (r Report) JSON() ([]byte, error) { return json.MarshalIndent(r, "", "  ") }
