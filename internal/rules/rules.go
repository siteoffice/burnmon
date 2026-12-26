// Package rules is the Rules panel's read side: the rules ZND keeps, who guards each one, and what
// it caught. It reads files and starts nothing. A rule names its enforcers; a rule with none rests
// on a person ("by hand"); a rule whose enforcer is not found live reads "hook missing".
package rules

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"burnmon/internal/fsutil"
	"burnmon/internal/settings"
)

// The states a rule can have. "off" is a rule its owner switched off from Herdr (see switch.go).
const (
	StateGuarded     = "guarded"
	StateByHand      = "by hand"
	StateHookMissing = "hook missing"
	StateOff         = "off"
)

// RulesFile is the user file that adds rules and overrides them by id.
const RulesFile = "rules.json"

// MaxRules is the most rules one report lists. The counts keep the real total.
const MaxRules = 100

// MaxRecent is the most recent catches one rule shows.
const MaxRecent = 5

// Enforcer is one thing that guards a rule. Scope is "user" (the user settings file), a plugin id
// ("name@marketplace") or the full path of a project settings file. Event is the hook event; empty
// means any part of the file. Match is the text the hook must hold, for example a file name.
type Enforcer struct {
	Scope string `json:"scope"`
	Event string `json:"event"`
	Match string `json:"match"`
	Found bool   `json:"found"`
	Where string `json:"where"`
}

// Rule is one rule. Terms belong to a wall rule and never leave this package: the output holds the
// wall name and the count only.
type Rule struct {
	ID         string     `json:"id"`
	Sentence   string     `json:"sentence"`
	Kind       string     `json:"kind"`
	SourceFile string     `json:"source"`
	SourceLine int        `json:"source_line"`
	Guards     []Enforcer `json:"guards"`
	Wall       string     `json:"wall"`
	TermCount  int        `json:"term_count"`
	State      string     `json:"state"`
	GuardedBy  string     `json:"guarded_by"`
	Catches    Catches    `json:"catches"`
	Note       string     `json:"note"`
	// Disabled, Switchable and SwitchFile are computed, never read from rules.json. SwitchFile is the
	// file of the first guard: the file to edit by hand when the row has no switch.
	Disabled   bool   `json:"disabled"`
	Switchable bool   `json:"switchable"`
	SwitchFile string `json:"switch_file"`
}

// Catches is what a rule caught in 30 days. State is "no log" while no log of the guards is read.
type Catches struct {
	State  string  `json:"state"`
	Count  int     `json:"count"`
	Last   string  `json:"last"`
	Recent []Catch `json:"recent"`
}

// Catch is one logged catch.
type Catch struct {
	Time   string `json:"time"`
	Tool   string `json:"tool"`
	Target string `json:"target"`
}

// Counts is the count line.
type Counts struct {
	Rules       int `json:"rules"`
	Guarded     int `json:"guarded"`
	ByHand      int `json:"by_hand"`
	HookMissing int `json:"hook_missing"`
	Off         int `json:"off"`
}

// Looked is one place the catches were looked for.
type Looked struct {
	Path     string `json:"path"`
	Exists   bool   `json:"exists"`
	LastLine string `json:"last_line"`
}

// Log says where the catches were looked for. Version 1 reads no log for counts (row R1 failed).
type Log struct {
	Read   bool     `json:"read"`
	Looked []Looked `json:"looked"`
}

// FileError names a rules file that could not be read.
type FileError struct {
	File    string `json:"file"`
	Message string `json:"message"`
}

// Report is the document of znd rules --json.
type Report struct {
	Schema         int        `json:"schema"`
	GeneratedAt    string     `json:"generated_at"`
	Counts         Counts     `json:"counts"`
	Rules          []Rule     `json:"rules"`
	Truncated      bool       `json:"truncated"`
	RulesFile      string     `json:"rules_file"`
	RulesFileError *FileError `json:"rules_file_error"`
	Log            Log        `json:"log"`
	Harness        string     `json:"harness"`
	Notes          []string   `json:"notes"`
}

// Env is where Evaluate looks.
type Env struct {
	ExeDir, DataDir string // rules.json: next to the exe first, then the data folder
	ClaudeDir       string // %USERPROFILE%\.claude
	LogPaths        []string
	Now             func() time.Time
}

// ruleFile is the shape of a rule in a file, with the terms of a wall.
type ruleFile struct {
	Rule
	Terms []string `json:"terms"`
}

// defaults is the list that holds on any laptop: Groundwork's own two rules (spec step 3).
func defaults() []ruleFile {
	return []ruleFile{
		{Rule: Rule{ID: "raw-git", Kind: "command",
			Sentence: "Raw git goes through the siteoffice-git steps, never typed in an agent session.",
			Guards:   []Enforcer{{Scope: "groundwork@groundwork", Event: "PreToolUse", Match: "git_guard.ps1"}}}},
		{Rule: Rule{ID: "delete-and-send", Kind: "command",
			Sentence: "A delete waits for an approval, and nothing is sent without one.",
			Guards:   []Enforcer{{Scope: "groundwork-mods@groundwork", Match: "register.tsx"}}}},
	}
}

// Evaluate builds the report. It reads files only and never fails: a problem is a field of the
// report.
func Evaluate(env Env) Report {
	now := time.Now
	if env.Now != nil {
		now = env.Now
	}
	r := Report{Schema: 1, GeneratedAt: now().UTC().Format(time.RFC3339), Harness: "Claude Code",
		Rules: []Rule{}, Notes: []string{}}
	list := defaults()
	file, exists, _ := settings.LocateFile(RulesFile, env.ExeDir, env.DataDir)
	if exists {
		r.RulesFile = file
		user, err := readUser(file)
		if err != nil {
			r.RulesFileError = &FileError{File: file, Message: "rules.json is not valid JSON"}
		}
		for _, u := range user {
			if u.ID == "" || u.Sentence == "" {
				r.Notes = append(r.Notes, "a rule in "+file+" has no id or no sentence and was skipped")
				continue
			}
			replaced := false
			for i := range list {
				if list[i].ID == u.ID {
					list[i], replaced = u, true
					break
				}
			}
			if !replaced {
				list = append(list, u)
			}
		}
	}
	cache := newCache(env.ClaudeDir)
	off, err := ReadDisabled(env.DataDir)
	if err != nil {
		r.Notes = append(r.Notes, DisabledFile+" cannot be read, so no rule shows as off")
	}
	for _, rf := range list {
		x := rf.Rule
		x.TermCount = len(rf.Terms)
		if x.Kind == "" {
			x.Kind = "text"
		}
		if x.Guards == nil {
			x.Guards = []Enforcer{}
		}
		x.Catches = Catches{State: "no log", Recent: []Catch{}}
		// The guard column comes only from the guards, never from a guarded_by written in rules.json.
		x.GuardedBy = ""
		_, x.Disabled = off.Rules[x.ID]
		x.Switchable = Switchable(x)
		x.SwitchFile = ""
		if len(x.Guards) > 0 {
			x.SwitchFile = cache.guardFile(x.Guards[0])
		}
		allFound := true
		firstMissing := -1
		for i := range x.Guards {
			g := &x.Guards[i]
			if x.Disabled {
				// A switched-off rule has no live guard to look for: its hook is in rules-disabled.json.
				g.Where = x.SwitchFile
				continue
			}
			g.Found, g.Where = cache.check(*g)
			if !g.Found && firstMissing < 0 {
				firstMissing = i
			}
			allFound = allFound && g.Found
		}
		switch {
		case x.Disabled:
			x.State = StateOff
		case len(x.Guards) == 0:
			x.State = StateByHand
		case allFound:
			x.State = StateGuarded
			x.GuardedBy = guardName(x.Guards[0])
		default:
			// A hook missing row names the enforcer that is missing.
			x.State = StateHookMissing
			x.GuardedBy = guardName(x.Guards[firstMissing])
		}
		switch x.State {
		case StateOff:
			r.Counts.Off++
		case StateGuarded:
			r.Counts.Guarded++
		case StateByHand:
			r.Counts.ByHand++
		default:
			r.Counts.HookMissing++
		}
		r.Counts.Rules++
		if len(r.Rules) < MaxRules {
			r.Rules = append(r.Rules, x)
		} else {
			r.Truncated = true
		}
	}
	// A record whose id has no rule any more still holds hook entries that nothing shows. Say so.
	if note := orphanNote(off, list); note != "" {
		r.Notes = append(r.Notes, note)
	}
	for _, p := range env.LogPaths {
		r.Log.Looked = append(r.Log.Looked, lookAt(p))
	}
	if r.Log.Looked == nil {
		r.Log.Looked = []Looked{}
	}
	return r
}

func guardName(g Enforcer) string {
	m := strings.ReplaceAll(g.Match, "\\", "/")
	return m[strings.LastIndex(m, "/")+1:]
}

// readUser reads the rules of a user file. The wall terms stay in the returned values only.
func readUser(path string) ([]ruleFile, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var doc struct {
		Rules []ruleFile `json:"rules"`
	}
	if err := json.Unmarshal(fsutil.TrimBOM(b), &doc); err != nil {
		return nil, err
	}
	return doc.Rules, nil
}

// cache reads each settings and hooks file once per run.
type cache struct {
	claude  string
	files   map[string][]byte
	enabled map[string]bool
	paths   map[string]string
	loaded  bool
}

func newCache(claudeDir string) *cache {
	return &cache{claude: claudeDir, files: map[string][]byte{}}
}

func (c *cache) read(path string) []byte {
	if b, ok := c.files[path]; ok {
		return b
	}
	b, _ := os.ReadFile(path)
	b = fsutil.TrimBOM(b)
	c.files[path] = b
	return b
}

// load reads the user settings (enabled plugins) and installed_plugins.json once.
func (c *cache) load() {
	if c.loaded {
		return
	}
	c.loaded = true
	c.enabled = map[string]bool{}
	c.paths = map[string]string{}
	var us struct {
		Enabled map[string]bool `json:"enabledPlugins"`
	}
	json.Unmarshal(c.read(filepath.Join(c.claude, "settings.json")), &us)
	if us.Enabled != nil {
		c.enabled = us.Enabled
	}
	var ip struct {
		Plugins map[string][]struct {
			InstallPath string `json:"installPath"`
		} `json:"plugins"`
	}
	json.Unmarshal(c.read(filepath.Join(c.claude, "plugins", "installed_plugins.json")), &ip)
	for id, v := range ip.Plugins {
		if len(v) > 0 && v[0].InstallPath != "" {
			c.paths[id] = v[0].InstallPath
		}
	}
}

// pluginDir finds the folder of a plugin from its id alone: installed_plugins.json first, the cache
// folder cache\<marketplace>\<name>\<newest version> second.
func (c *cache) pluginDir(id string) string {
	c.load()
	if p := c.paths[id]; p != "" {
		if fi, err := os.Stat(p); err == nil && fi.IsDir() {
			return p
		}
	}
	name, market, ok := strings.Cut(id, "@")
	if !ok || name == "" || market == "" {
		return ""
	}
	base := filepath.Join(c.claude, "plugins", "cache", market, name)
	ents, err := os.ReadDir(base)
	if err != nil {
		return ""
	}
	best := ""
	for _, e := range ents {
		if e.IsDir() && (best == "" || versionLess(best, e.Name())) {
			best = e.Name()
		}
	}
	if best == "" {
		return ""
	}
	return filepath.Join(base, best)
}

// versionLess compares dotted versions part by part, numbers as numbers.
func versionLess(a, b string) bool {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(pa) && i < len(pb); i++ {
		na, ea := strconv.Atoi(pa[i])
		nb, eb := strconv.Atoi(pb[i])
		if ea == nil && eb == nil {
			if na != nb {
				return na < nb
			}
			continue
		}
		if pa[i] != pb[i] {
			return pa[i] < pb[i]
		}
	}
	return len(pa) < len(pb)
}

// check decides whether one enforcer is live: the file that holds it exists and its hook text
// holds the match. Where names the file looked at.
func (c *cache) check(g Enforcer) (bool, string) {
	var path string
	switch {
	case g.Scope == "user":
		path = filepath.Join(c.claude, "settings.json")
	case strings.Contains(g.Scope, "@") && !strings.ContainsAny(g.Scope, `\/`):
		c.load()
		dir := c.pluginDir(g.Scope)
		if dir == "" {
			return false, "plugin " + g.Scope + " not found"
		}
		if !c.enabled[g.Scope] {
			return false, "plugin " + g.Scope + " is not enabled"
		}
		path = filepath.Join(dir, "hooks", "hooks.json")
	default:
		path = g.Scope
	}
	b := c.read(path)
	if b == nil {
		return false, path + " cannot be read"
	}
	text := b
	if g.Event != "" {
		var doc struct {
			Hooks map[string]json.RawMessage `json:"hooks"`
		}
		if json.Unmarshal(b, &doc) != nil {
			return false, path + " is not valid JSON"
		}
		text = doc.Hooks[g.Event]
	}
	if g.Match == "" || !bytes.Contains(text, []byte(g.Match)) {
		return false, path
	}
	return true, path
}

// lookAt reads the date of the last line of a log, from its last 16 KiB.
func lookAt(path string) Looked {
	l := Looked{Path: path}
	f, err := os.Open(path)
	if err != nil {
		return l
	}
	defer f.Close()
	l.Exists = true
	fi, err := f.Stat()
	if err != nil {
		return l
	}
	size := int64(16 << 10)
	if fi.Size() < size {
		size = fi.Size()
	}
	buf := make([]byte, size)
	if _, err := f.ReadAt(buf, fi.Size()-size); err != nil {
		return l
	}
	lines := strings.Split(strings.TrimRight(string(buf), "\r\n"), "\n")
	var rec struct {
		TS string `json:"ts"`
	}
	if json.Unmarshal([]byte(strings.TrimSpace(lines[len(lines)-1])), &rec) == nil {
		l.LastLine = rec.TS
	}
	return l
}

// SortForView orders rules as the panel does: hook missing first, then by hand, then guarded, then off.
func SortForView(rs []Rule) {
	rank := map[string]int{StateHookMissing: 0, StateByHand: 1, StateGuarded: 2, StateOff: 3}
	sort.SliceStable(rs, func(i, j int) bool { return rank[rs[i].State] < rank[rs[j].State] })
}
