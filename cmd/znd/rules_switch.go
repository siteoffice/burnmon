package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"burnmon/internal/controls"
	"burnmon/internal/fsutil"
	"burnmon/internal/rules"
)

const rulesSwitchUsage = "usage: znd rules disable|enable <id> (--dry-run | --yes)"

// ruleMove is one hook entry (one matcher group of one event) that Disable takes out of the user settings
// file, with the place it stood.
type ruleMove struct {
	event string
	index int
	group json.RawMessage
}

// runRulesSwitch is znd rules disable|enable. It switches one of the user's own hook rules. Claude Code has
// no key that turns one hook off (row S1 of run B31), so Disable moves the hook entries to rules-disabled.json
// in the data folder (only the groups with their event and position, and the sha256 of the settings file after
// Disable) and Enable moves them back, refusing when a hook entry with the rule's match text already sits in
// the settings file. A dry run prints the change as a snippet and writes nothing.
// --yes writes the audit line, keeps the file as settings.json.prev and writes the change. A rule that
// Herdr may not switch (a plugin or project guard, no guard, a Groundwork rule) is refused with exit 2.
func runRulesSwitch(verb string, args []string, stdout, stderr io.Writer, d deps) int {
	id, dry, yes := "", false, false
	for _, a := range args {
		switch {
		case a == "--dry-run":
			dry = true
		case a == "--yes":
			yes = true
		case strings.HasPrefix(a, "-") || id != "":
			fmt.Fprintf(stderr, "unknown argument %s\n%s\n", a, rulesSwitchUsage)
			return exitUsage
		default:
			id = a
		}
	}
	if id == "" || dry == yes {
		fmt.Fprintln(stderr, rulesSwitchUsage)
		return exitUsage
	}
	if d.rules == nil {
		fmt.Fprintln(stderr, "znd rules has no folders to read here")
		return exitFailed
	}
	env := d.rules()
	var rule *rules.Rule
	rep := rules.Evaluate(env)
	for i := range rep.Rules {
		if rep.Rules[i].ID == id {
			rule = &rep.Rules[i]
			break
		}
	}
	if rule == nil {
		fmt.Fprintf(stderr, "no rule named %s\n", id)
		return exitFailed
	}
	recFile := filepath.Join(env.DataDir, rules.DisabledFile)
	if !rule.Switchable {
		fmt.Fprintln(stderr, byHandText(*rule))
		if rule.Disabled {
			// Its hook entries are in the record, not in the settings file: say where.
			fmt.Fprintf(stderr, "rule %s is off and its hook entries are kept in %s: put them back by hand, or make the rule switchable again in rules.json\n", id, recFile)
		}
		return exitUsage
	}
	rec, err := rules.ReadDisabled(env.DataDir)
	if err != nil {
		fmt.Fprintf(stderr, "refused: %v: nothing is written\n", err)
		return exitRefused
	}
	entry, isOff := rec.Rules[id]
	if verb == "disable" && isOff {
		fmt.Fprintf(stderr, "refused: rule %s is already off\n", id)
		return exitUsage
	}
	if verb == "enable" && !isOff {
		fmt.Fprintf(stderr, "refused: rule %s is not off, so there is nothing to switch on\n", id)
		return exitUsage
	}

	file := filepath.Join(env.ClaudeDir, "settings.json")
	old, seen, err := fsutil.ReadSettings(file, fsutil.EmptyWait)
	if err != nil {
		fmt.Fprintln(stderr, "refused: "+err.Error()+": fix it by hand, nothing is written")
		return exitRefused
	}
	top := map[string]json.RawMessage{}
	if seen.Exists {
		if err := json.Unmarshal(old, &top); err != nil {
			fmt.Fprintln(stderr, err)
			return exitFailed
		}
	}
	hooks, events, ok := readHooks(top)
	if !ok {
		fmt.Fprintf(stderr, "refused: %s has no JSON object of lists under hooks: fix it by hand, nothing is written\n", file)
		return exitRefused
	}

	var next []byte
	var moves []ruleMove
	note := ""
	if verb == "disable" {
		moves = findRuleHooks(hooks, events, rule.Guards)
		if len(moves) == 0 {
			fmt.Fprintf(stderr, "refused: no hook entry in %s holds %s: nothing is written\n", file, guardTexts(rule.Guards))
			return exitUsage
		}
		next, err = removeMoves(top, hooks, moves)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return exitFailed
		}
		entry = rules.DisabledEntry{AfterSHA256: sumHex(next)}
		for _, m := range moves {
			entry.Groups = append(entry.Groups, rules.DisabledGroup{Event: m.event, Index: m.index, Group: m.group})
		}
	} else {
		for _, g := range entry.Groups {
			moves = append(moves, ruleMove{event: g.Event, index: g.Index, group: g.Group})
		}
		if there := findRuleHooks(hooks, events, rule.Guards); len(there) > 0 {
			fmt.Fprintf(stderr, "refused: %s already holds a hook entry with %s (%s entry %d): the hook is on already, so take the entry for %s out of %s to make the rule on again, nothing is written\n", file, guardTexts(rule.Guards), there[0].event, there[0].index, id, recFile)
			return exitUsage
		}
		next, err = insertMoves(top, hooks, moves)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return exitFailed
		}
		if seen.Exists && sumHex(old) == entry.AfterSHA256 {
			note = "the settings file is as Disable left it: the hook entries go back at their place and the layout of the file may differ"
		} else {
			note = "the settings file changed since Disable: the hook entries go back at their place and the layout of the file may differ"
		}
	}

	fmt.Fprintf(stdout, "# runs in: znd\n# file: %s\n", file)
	if verb == "disable" {
		fmt.Fprintf(stdout, "# change: rule %s is off: %d hook entr%s leave%s the file\n", id, len(moves), pluralY(len(moves)), pluralS(len(moves)))
		fmt.Fprintf(stdout, "# they are kept in: %s\n", recFile)
	} else {
		fmt.Fprintf(stdout, "# change: rule %s is on again: %d hook entr%s return%s to the file\n", id, len(moves), pluralY(len(moves)), pluralS(len(moves)))
		fmt.Fprintf(stdout, "# they come from: %s\n", recFile)
		fmt.Fprintf(stdout, "# %s\n", note)
	}
	for _, m := range moves {
		fmt.Fprintf(stdout, "# %s entry %d: %s\n", m.event, m.index, groupCommands(m.group))
	}
	if dry {
		return exitOK
	}

	a := d.audit()
	af, err := controls.OpenAudit(a.Path)
	if err != nil {
		fmt.Fprintln(stderr, "refused: the audit line cannot be written, nothing is written: "+err.Error())
		return exitRefused
	}
	defer af.Close()
	control, command := "rules_"+verb, "rules "+verb+" "+id
	start := controls.AuditLine{Time: a.Now().UTC().Format(time.RFC3339), Control: control, Target: file, Command: command, Phase: "start"}
	if err := controls.WriteAudit(af, start); err != nil {
		fmt.Fprintln(stderr, "refused: the audit line cannot be written, nothing is written: "+err.Error())
		return exitRefused
	}
	result := controls.AuditLine{Time: start.Time, Control: control, Target: file, Command: command}
	code := exitOK
	if err := applyRuleSwitch(verb, id, entry, recFile, file, seen, next); err != nil {
		result.ExitCode, result.Refused = exitRefused, err.Error()
		fmt.Fprintln(stderr, "refused: "+err.Error())
		code = exitRefused
	} else {
		fmt.Fprintf(stdout, "saved: rule %s is %s in %s\n", id, map[string]string{"disable": "off", "enable": "on"}[verb], file)
	}
	result.Time = a.Now().UTC().Format(time.RFC3339)
	if err := controls.WriteAudit(af, result); err != nil {
		fmt.Fprintln(stderr, "the result line could not be written: "+err.Error())
		return exitFailed
	}
	return code
}

// applyRuleSwitch writes the two files. Disable writes the record first, so a hook taken out of the
// settings file is never without a record; a settings write that fails takes the record entry out again.
// Enable writes the settings first and takes the entry out of the record after.
func applyRuleSwitch(verb, id string, entry rules.DisabledEntry, recFile, file string, seen fsutil.Seen, next []byte) error {
	if verb == "disable" {
		if err := setRuleRecord(recFile, id, entry); err != nil {
			return err
		}
		if err := writeSettings(file, seen, next); err != nil {
			// Best effort: the error of the settings file is the one to report.
			_ = dropRuleRecord(recFile, id)
			return err
		}
		return nil
	}
	if err := writeSettings(file, seen, next); err != nil {
		return err
	}
	if err := dropRuleRecord(recFile, id); err != nil {
		return fmt.Errorf("the hook is back in %s, but %s could not be updated (%v): take the entry for %s out by hand", file, recFile, err, id)
	}
	return nil
}

// setRuleRecord adds the entry of one rule to the record. It refuses when the rule
// has one already: that one holds the hooks another run took out.
func setRuleRecord(path, id string, entry rules.DisabledEntry) error {
	return changeRuleRecord(path, func(all map[string]json.RawMessage) error {
		if _, there := all[id]; there {
			return fmt.Errorf("rule %s is already off", id)
		}
		raw, err := json.Marshal(entry)
		if err != nil {
			return err
		}
		all[id] = raw
		return nil
	})
}

// dropRuleRecord takes the entry of one rule out of the record.
func dropRuleRecord(path, id string) error {
	return changeRuleRecord(path, func(all map[string]json.RawMessage) error {
		delete(all, id)
		return nil
	})
}

// changeRuleRecord changes the entries of the record under its lock. The entries
// stay raw, so an entry nobody touched keeps what it holds, except a "before"
// field: an old record kept a copy of the settings file there, secrets included.
// The save that strips it keeps no .prev, which would hold that copy still.
func changeRuleRecord(path string, change func(all map[string]json.RawMessage) error) error {
	stripped := false
	err := fsutil.UpdateJSON(path, fsutil.Options{}, func(doc map[string]json.RawMessage, _ bool) error {
		all := map[string]json.RawMessage{}
		if raw, has := doc["rules"]; has {
			if err := json.Unmarshal(raw, &all); err != nil {
				return err
			}
			if all == nil {
				all = map[string]json.RawMessage{}
			}
		}
		if err := change(all); err != nil {
			return err
		}
		for id, raw := range all {
			var fields map[string]json.RawMessage
			if json.Unmarshal(raw, &fields) != nil {
				continue
			}
			if _, has := fields["before"]; !has {
				continue
			}
			delete(fields, "before")
			stripped = true
			b, err := json.Marshal(fields)
			if err != nil {
				return err
			}
			all[id] = b
		}
		rawRules, err := json.Marshal(all)
		if err != nil {
			return err
		}
		doc["rules"] = rawRules
		doc["schema"] = json.RawMessage(strconv.Itoa(rules.DisabledSchema))
		return nil
	})
	if err == nil && stripped {
		// Best effort: the record is saved, so an error here must not undo the switch.
		_ = os.Remove(path + ".prev")
	}
	return err
}

// byHandText is the refusal for a rule that Herdr does not switch. It always says "switch by hand" and
// names the file when there is one.
func byHandText(r rules.Rule) string {
	var why string
	switch {
	case rules.IsGroundworkRule(r.ID):
		why = "is one of Groundwork's own rules"
	case len(r.Guards) == 0:
		why = "has no guard, it is kept by hand"
	default:
		scopes := make([]string, 0, len(r.Guards))
		for _, g := range r.Guards {
			scopes = append(scopes, g.Scope)
		}
		why = "is guarded by " + strings.Join(scopes, ", ") + ", not only by your own user settings"
	}
	where := r.SwitchFile
	if where == "" && len(r.Guards) > 0 {
		where = r.Guards[0].Scope
	}
	if where == "" {
		return fmt.Sprintf("refused: rule %s %s: switch by hand, there is no settings file to edit for it", r.ID, why)
	}
	return fmt.Sprintf("refused: rule %s %s: switch by hand in %s", r.ID, why, where)
}

func guardTexts(gs []rules.Enforcer) string {
	var t []string
	for _, g := range gs {
		t = append(t, fmt.Sprintf("%q", g.Match))
	}
	return strings.Join(t, " or ")
}

func sumHex(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

func pluralY(n int) string {
	if n == 1 {
		return "y"
	}
	return "ies"
}

func pluralS(n int) string {
	if n == 1 {
		return "s"
	}
	return ""
}

// readHooks reads the hooks object of the settings file: event -> list of matcher groups. A file with no
// hooks key gives empty maps. ok is false when hooks is not an object of lists.
func readHooks(top map[string]json.RawMessage) (map[string][]json.RawMessage, []string, bool) {
	hooks := map[string][]json.RawMessage{}
	if raw, has := top["hooks"]; has {
		var obj map[string]json.RawMessage
		if err := json.Unmarshal(raw, &obj); err != nil {
			return nil, nil, false
		}
		for ev, v := range obj {
			var list []json.RawMessage
			if err := json.Unmarshal(v, &list); err != nil {
				return nil, nil, false
			}
			hooks[ev] = list
		}
	}
	events := make([]string, 0, len(hooks))
	for ev := range hooks {
		events = append(events, ev)
	}
	sort.Strings(events)
	return hooks, events, true
}

// findRuleHooks finds the matcher groups whose text holds a guard's match, in the guard's event or, with no
// event named, in every event. A group counts once.
func findRuleHooks(hooks map[string][]json.RawMessage, events []string, guards []rules.Enforcer) []ruleMove {
	var out []ruleMove
	seen := map[string]bool{}
	for _, g := range guards {
		evs := events
		if g.Event != "" {
			evs = []string{g.Event}
		}
		for _, ev := range evs {
			for i, grp := range hooks[ev] {
				key := fmt.Sprintf("%s/%d", ev, i)
				if g.Match != "" && bytes.Contains(grp, []byte(g.Match)) && !seen[key] {
					seen[key] = true
					out = append(out, ruleMove{event: ev, index: i, group: grp})
				}
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].event != out[j].event {
			return out[i].event < out[j].event
		}
		return out[i].index < out[j].index
	})
	return out
}

// removeMoves writes the settings file without the moved groups. An event left with no group is dropped,
// and so is a hooks object left with no event.
func removeMoves(top map[string]json.RawMessage, hooks map[string][]json.RawMessage, moves []ruleMove) ([]byte, error) {
	gone := map[string]bool{}
	for _, m := range moves {
		gone[fmt.Sprintf("%s/%d", m.event, m.index)] = true
	}
	for ev, list := range hooks {
		var keep []json.RawMessage
		for i, g := range list {
			if !gone[fmt.Sprintf("%s/%d", ev, i)] {
				keep = append(keep, g)
			}
		}
		if len(keep) == 0 {
			delete(hooks, ev)
		} else {
			hooks[ev] = keep
		}
	}
	return marshalSettings(top, hooks)
}

// insertMoves puts the groups back at their event and index (at the end when the list is shorter now). A
// group that is already there, byte for byte once compacted, is not added twice.
func insertMoves(top map[string]json.RawMessage, hooks map[string][]json.RawMessage, moves []ruleMove) ([]byte, error) {
	sorted := append([]ruleMove(nil), moves...)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].event != sorted[j].event {
			return sorted[i].event < sorted[j].event
		}
		return sorted[i].index < sorted[j].index
	})
	for _, m := range sorted {
		list := hooks[m.event]
		dup := false
		for _, g := range list {
			if sameJSON(g, m.group) {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		pos := m.index
		if pos > len(list) {
			pos = len(list)
		}
		list = append(list, nil)
		copy(list[pos+1:], list[pos:])
		list[pos] = m.group
		hooks[m.event] = list
	}
	return marshalSettings(top, hooks)
}

func sameJSON(a, b json.RawMessage) bool {
	var x, y bytes.Buffer
	if json.Compact(&x, a) != nil || json.Compact(&y, b) != nil {
		return false
	}
	return bytes.Equal(x.Bytes(), y.Bytes())
}

// marshalSettings writes the top-level object the way the skills switch does: 2-space indent, sorted keys.
func marshalSettings(top map[string]json.RawMessage, hooks map[string][]json.RawMessage) ([]byte, error) {
	if len(hooks) == 0 {
		delete(top, "hooks")
	} else {
		raw, err := json.Marshal(hooks)
		if err != nil {
			return nil, err
		}
		top["hooks"] = raw
	}
	b, err := json.MarshalIndent(top, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

// groupCommands lists the commands of one matcher group, so a group that also holds other hooks shows them.
func groupCommands(g json.RawMessage) string {
	var grp struct {
		Hooks []struct {
			Command string `json:"command"`
		} `json:"hooks"`
	}
	if json.Unmarshal(g, &grp) != nil || len(grp.Hooks) == 0 {
		return "(no command found)"
	}
	var cmds []string
	for _, h := range grp.Hooks {
		cmds = append(cmds, h.Command)
	}
	return strings.Join(cmds, "; ")
}
