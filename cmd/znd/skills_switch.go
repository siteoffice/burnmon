package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"burnmon/internal/controls"
	"burnmon/internal/fsutil"
	"burnmon/internal/skills"
)

const skillsSwitchUsage = "usage: znd skills disable|enable <name> (--dry-run | --yes)"

// skillTarget is where one skill is switched: a user skill through its skillOverrides key, a plugin skill
// through the enabledPlugins entry of its plugin (Claude Code ignores skillOverrides for plugin skills).
type skillTarget struct {
	plugin string   // plugin id such as groundwork@mkt, empty for a user skill
	others []string // other skills of the same plugin, which the switch takes with it
}

// runSkillsSwitch is znd skills disable|enable. A dry run prints the change to the Claude Code settings
// file as a snippet and writes nothing. --yes writes the audit line, keeps the file as settings.json.prev
// and writes the change. Enable of a user skill removes its skillOverrides key (chosen by lane A).
func runSkillsSwitch(verb string, args []string, stdout, stderr io.Writer, d deps) int {
	name, dry, yes := "", false, false
	for _, a := range args {
		switch {
		case a == "--dry-run":
			dry = true
		case a == "--yes":
			yes = true
		case strings.HasPrefix(a, "-") || name != "":
			fmt.Fprintf(stderr, "unknown argument %s\n%s\n", a, skillsSwitchUsage)
			return exitUsage
		default:
			name = a
		}
	}
	if name == "" || dry == yes {
		fmt.Fprintln(stderr, skillsSwitchUsage)
		return exitUsage
	}
	if d.skills == nil {
		fmt.Fprintln(stderr, "znd skills has no folders to read here")
		return exitFailed
	}
	env := d.skills()
	if env.Close != nil {
		defer env.Close()
	}
	target, ok := findSkillTarget(env, name)
	if !ok {
		fmt.Fprintf(stderr, "no skill named %s\n", name)
		return exitFailed
	}
	file := filepath.Join(env.ClaudeDir, "settings.json")
	old, _, err := fsutil.ReadSettings(file, fsutil.EmptyWait)
	if err != nil {
		fmt.Fprintln(stderr, "refused: "+err.Error()+": fix it by hand, nothing is written")
		return exitRefused
	}
	section, key, value := "skillOverrides", name, any("off")
	if target.plugin != "" {
		section, key, value = "enabledPlugins", target.plugin, verb == "enable"
	}
	remove := target.plugin == "" && verb == "enable"
	// Planned here to refuse before the audit line, and made again under the lock,
	// so what another program saved in between stays.
	change := func(old []byte, _ bool) ([]byte, error) { return skillsNext(old, section, key, value, remove) }
	if _, err := change(old, true); err != nil {
		fmt.Fprintf(stderr, "refused: %s %v: fix it by hand, nothing is written\n", file, err)
		return exitRefused
	}

	fmt.Fprintf(stdout, "# runs in: znd\n# file: %s\n", file)
	if target.plugin == "" && verb == "enable" {
		fmt.Fprintf(stdout, "# change: %s.%s is removed\n", section, key)
	} else {
		fmt.Fprintf(stdout, "# change: %s.%s -> %v\n", section, key, value)
	}
	if target.plugin != "" {
		fmt.Fprintf(stdout, "# %s is a plugin skill: the switch is the plugin %s\n", name, target.plugin)
		if len(target.others) > 0 {
			fmt.Fprintf(stdout, "# it also takes these skills with it: %s\n", strings.Join(target.others, ", "))
		}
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
	control, command := "skills_"+verb, "skills "+verb+" "+name
	start := controls.AuditLine{Time: a.Now().UTC().Format(time.RFC3339), Control: control, Target: file, Command: command, Phase: "start"}
	if err := controls.WriteAudit(af, start); err != nil {
		fmt.Fprintln(stderr, "refused: the audit line cannot be written, nothing is written: "+err.Error())
		return exitRefused
	}
	result := controls.AuditLine{Time: start.Time, Control: control, Target: file, Command: command}
	code := exitOK
	if err := fsutil.UpdateFile(file, fsutil.Options{}, change); err != nil {
		result.ExitCode, result.Refused = exitRefused, err.Error()
		fmt.Fprintln(stderr, "refused: "+err.Error())
		code = exitRefused
	} else {
		fmt.Fprintf(stdout, "saved: %sd %s in %s\n", verb, name, file)
	}
	result.Time = a.Now().UTC().Format(time.RFC3339)
	if err := controls.WriteAudit(af, result); err != nil {
		fmt.Fprintln(stderr, "the result line could not be written: "+err.Error())
		return exitFailed
	}
	return code
}

// skillsNext is the settings file old with key of section set to value, or
// removed. A section left with no key is dropped. old is empty for no file.
func skillsNext(old []byte, section, key string, value any, remove bool) ([]byte, error) {
	top := map[string]json.RawMessage{}
	if len(old) > 0 {
		if err := json.Unmarshal(old, &top); err != nil {
			return nil, err
		}
	}
	obj := map[string]json.RawMessage{}
	if raw, has := top[section]; has {
		if err := json.Unmarshal(raw, &obj); err != nil {
			return nil, fmt.Errorf("has no JSON object under %s", section)
		}
	}
	if remove {
		delete(obj, key)
	} else {
		b, err := json.Marshal(value)
		if err != nil {
			return nil, err
		}
		obj[key] = b
	}
	if len(obj) == 0 {
		delete(top, section)
	} else {
		raw, err := json.Marshal(obj)
		if err != nil {
			return nil, err
		}
		top[section] = raw
	}
	next, err := json.MarshalIndent(top, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(next, '\n'), nil
}

// findSkillTarget finds the skill in the report, then in the plugin cache (a plugin that settings.json
// switched off is not in the report, and enable must still find it).
func findSkillTarget(env skills.Env, name string) (skillTarget, bool) {
	rep := skills.Evaluate(env)
	for _, s := range rep.Skills {
		if s.ID != name {
			continue
		}
		if id, isPlugin := strings.CutPrefix(s.Source, "plugin:"); isPlugin {
			return skillTarget{plugin: id, others: siblingSkills(rep, s.Source, name)}, true
		}
		return skillTarget{}, true
	}
	matches, _ := filepath.Glob(filepath.Join(env.ClaudeDir, "plugins", "cache", "*", "*", "*", "skills", name, "SKILL.md"))
	if len(matches) == 0 {
		return skillTarget{}, false
	}
	sort.Strings(matches)
	skillsDir := filepath.Dir(filepath.Dir(matches[len(matches)-1]))
	version := filepath.Dir(skillsDir)
	plugin := filepath.Base(filepath.Dir(version))
	market := filepath.Base(filepath.Dir(filepath.Dir(version)))
	var others []string
	if ents, err := os.ReadDir(skillsDir); err == nil {
		for _, e := range ents {
			if e.IsDir() && e.Name() != name {
				others = append(others, e.Name())
			}
		}
	}
	return skillTarget{plugin: plugin + "@" + market, others: others}, true
}

func siblingSkills(rep skills.Report, source, name string) []string {
	var out []string
	for _, s := range rep.Skills {
		if s.Source == source && s.ID != "" && s.ID != name {
			out = append(out, s.ID)
		}
	}
	sort.Strings(out)
	return out
}
