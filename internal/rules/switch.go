package rules

import (
	"encoding/json"
	"path/filepath"
	"strconv"
	"strings"

	"burnmon/internal/fsutil"
)

// DisabledFile is where a switched-off rule keeps the hook entries taken out of the user settings file.
// Claude Code has no key that turns one hook off (row S1 of run B31), so Disable moves the entries here
// and Enable moves them back. It sits in the BurnMon data folder, beside znd.json.
const DisabledFile = "rules-disabled.json"

// DisabledSchema is the schema number of DisabledFile.
const DisabledSchema = 1

// DisabledGroup is one hook entry (one matcher group of one event) taken out of the settings file, with
// the place it stood.
type DisabledGroup struct {
	Event string          `json:"event"`
	Index int             `json:"index"`
	Group json.RawMessage `json:"group"`
}

// DisabledEntry is what Disable recorded for one rule: the removed groups with their event and position,
// and the sha256 of the settings file just after Disable. Nothing else of the settings file is kept here,
// so a secret in another key (env, for one) never reaches this file. Enable puts the groups back by event
// and position, and uses AfterSHA256 only to say whether the file changed since Disable.
type DisabledEntry struct {
	Groups      []DisabledGroup `json:"groups"`
	AfterSHA256 string          `json:"after_sha256"`
}

// DisabledDoc is the document of DisabledFile.
type DisabledDoc struct {
	Schema int                      `json:"schema"`
	Rules  map[string]DisabledEntry `json:"rules"`
}

// ReadDisabled reads DisabledFile from the data folder by the rule of fsutil.ReadSettings, the one its
// writer follows. A file that does not exist, or stays empty, is an empty record with no error. A file that
// cannot be read or parsed is an empty record with a *fsutil.SettingsError that names the file.
func ReadDisabled(dataDir string) (DisabledDoc, error) {
	doc := DisabledDoc{Schema: DisabledSchema, Rules: map[string]DisabledEntry{}}
	path := filepath.Join(dataDir, DisabledFile)
	data, seen, err := fsutil.ReadSettings(path, fsutil.EmptyWait)
	if err != nil || !seen.Exists {
		return doc, err
	}
	var got DisabledDoc
	if err := json.Unmarshal(data, &got); err != nil {
		return doc, &fsutil.SettingsError{Path: path, Reason: "does not hold a record of rules", Err: err}
	}
	if got.Rules != nil {
		doc.Rules = got.Rules
	}
	return doc, nil
}

// IsGroundworkRule says whether id is one of Groundwork's own two rules. They are never switched from
// here, even when a rules.json overrides them with a user guard.
func IsGroundworkRule(id string) bool { return id == "raw-git" || id == "delete-and-send" }

// Switchable says whether Herdr may switch the rule: it has at least one guard, every guard has scope
// "user" and a match text, and it is not one of the two Groundwork rules.
func Switchable(r Rule) bool {
	if IsGroundworkRule(r.ID) || len(r.Guards) == 0 {
		return false
	}
	for _, g := range r.Guards {
		if g.Scope != "user" || g.Match == "" {
			return false
		}
	}
	return true
}

// orphanNote names the records of DisabledFile whose id has no rule in list, or "" when there is none. Their
// hook entries are out of the settings file and no row shows them, so the report says so.
func orphanNote(off DisabledDoc, list []ruleFile) string {
	known := map[string]bool{}
	for _, rf := range list {
		known[rf.ID] = true
	}
	n := 0
	for id := range off.Rules {
		if !known[id] {
			n++
		}
	}
	switch n {
	case 0:
		return ""
	case 1:
		return "1 switched-off hook in " + DisabledFile + " belongs to no rule: put it back by hand or restore the rule in rules.json"
	}
	return strconv.Itoa(n) + " switched-off hooks in " + DisabledFile + " belong to no rule: put them back by hand or restore the rules in rules.json"
}

// guardFile is the file that holds the guard's hook, or "" when it is not known.
func (c *cache) guardFile(g Enforcer) string {
	switch {
	case g.Scope == "user":
		return filepath.Join(c.claude, "settings.json")
	case g.Scope == "":
		return ""
	case strings.Contains(g.Scope, "@") && !strings.ContainsAny(g.Scope, `\/`):
		if dir := c.pluginDir(g.Scope); dir != "" {
			return filepath.Join(dir, "hooks", "hooks.json")
		}
		return ""
	}
	return g.Scope
}
