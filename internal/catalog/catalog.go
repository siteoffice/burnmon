// Package catalog checks herdr-app\catalog.json, the one list of free ZND parts
// (spec 2026-11-24-groundwork-catalog-and-recipe-format.md). It reads files only:
// it starts no program and writes nothing. A mod row also names a RECIPE.md, and
// the check reads that file's "runs:" and "acts:" lines (see recipe.go).
package catalog

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Failure is one broken rule. Part is the catalog id, or "" for the whole file.
type Failure struct {
	Part string
	Msg  string
}

func (f Failure) String() string {
	if f.Part == "" {
		return f.Msg
	}
	return f.Part + ": " + f.Msg
}

type recommend struct {
	ID     string `json:"id"`
	Reason string `json:"reason"`
}

type source struct {
	Repo   string `json:"repo"`
	Folder string `json:"folder"`
}

// part is one catalog row. Presence of the list fields is checked on the raw
// object, because an empty list is allowed and a missing one is not.
type part struct {
	ID         string      `json:"id"`
	Kind       string      `json:"kind"`
	Title      string      `json:"title"`
	Does       string      `json:"does"`
	Needs      []string    `json:"needs"`
	Recommends []recommend `json:"recommends"`
	Source     source      `json:"source"`
	Platforms  []string    `json:"platforms"`
	Recipe     string      `json:"recipe"`
	ThirdParty []string    `json:"third_party"`
}

var (
	required  = []string{"id", "kind", "title", "does", "needs", "recommends", "source", "platforms"}
	kinds     = map[string]bool{"layout": true, "mod": true, "program": true, "skill": true, "pack": true, "app": true}
	repos     = map[string]bool{"burnmon": true, "groundwork": true}
	platforms = map[string]bool{"windows": true, "macos": true}
	kebab     = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
)

// Check loads herdr-app\catalog.json under root and returns its failures.
// The error is only for a file that cannot be read.
func Check(root string) ([]Failure, error) {
	b, err := os.ReadFile(filepath.Join(root, "herdr-app", "catalog.json"))
	if err != nil {
		return nil, err
	}
	return CheckJSON(b, root), nil
}

// CheckJSON applies every rule to a catalog. Recipe paths are relative to root.
func CheckJSON(data []byte, root string) []Failure {
	var raws []map[string]json.RawMessage
	if err := json.Unmarshal(data, &raws); err != nil {
		return []Failure{{Msg: "catalog is not a JSON list of objects: " + err.Error()}}
	}
	var fs []Failure
	add := func(id, format string, a ...any) { fs = append(fs, Failure{id, fmt.Sprintf(format, a...)}) }
	parts := make([]part, len(raws))
	ids := map[string]bool{}
	for i, raw := range raws {
		name := fmt.Sprintf("row %d", i+1)
		var idStr string
		if v, ok := raw["id"]; ok && json.Unmarshal(v, &idStr) == nil && idStr != "" {
			name = idStr
		}
		for _, k := range required {
			if _, ok := raw[k]; !ok {
				add(name, "field %q is missing", k)
			}
		}
		if err := json.Unmarshal(mustJSON(raw), &parts[i]); err != nil {
			add(name, "a field has the wrong type: %v", err)
			continue
		}
		p := parts[i]
		// A field that is present but empty is as bad as a missing one. A
		// missing field is already named above, so only present keys count.
		for _, e := range []struct {
			key   string
			empty bool
		}{
			{"id", p.ID == ""}, {"kind", p.Kind == ""}, {"title", p.Title == ""},
			{"does", p.Does == ""}, {"platforms", len(p.Platforms) == 0},
		} {
			if _, ok := raw[e.key]; ok && e.empty {
				add(name, "field %q is empty", e.key)
			}
		}
		if _, ok := raw["source"]; ok {
			if p.Source.Repo == "" {
				add(name, "source has no repo")
			}
			if p.Source.Folder == "" {
				add(name, "source has no folder")
			}
		}
		if p.ID != "" && ids[p.ID] {
			add(name, "id is not unique")
		}
		ids[p.ID] = true
		checkFields(p, name, add)
		checkASCII(p, name, add)
		if p.Kind == "mod" {
			fs = append(fs, checkRecipe(name, p.Recipe, root)...)
		}
	}
	checkRefs(parts, ids, add)
	checkCycles(parts, add)
	return fs
}

func mustJSON(raw map[string]json.RawMessage) []byte {
	b, _ := json.Marshal(raw)
	return b
}

func checkFields(p part, name string, add func(string, string, ...any)) {
	if p.ID != "" && !kebab.MatchString(p.ID) {
		add(name, "id is not kebab case")
	}
	if p.Kind != "" && !kinds[p.Kind] {
		add(name, "kind %q is not layout, mod, program, skill, pack or app", p.Kind)
	}
	if len(p.Title) > 40 {
		add(name, "title is %d characters, the limit is 40", len(p.Title))
	}
	if len(p.Does) > 100 {
		add(name, "does is %d characters, the limit is 100", len(p.Does))
	}
	if p.Source.Repo != "" && !repos[p.Source.Repo] {
		add(name, "source repo %q is not burnmon or groundwork", p.Source.Repo)
	}
	for _, pl := range p.Platforms {
		if !platforms[pl] {
			add(name, "platform %q is not windows or macos", pl)
		}
	}
	for _, r := range p.Recommends {
		if r.Reason == "" {
			add(name, "recommends %q has no reason", r.ID)
		}
		if len(r.Reason) > 80 {
			add(name, "reason of %q is %d characters, the limit is 80", r.ID, len(r.Reason))
		}
	}
}

// checkASCII fails any string of the row that holds a byte above 127.
func checkASCII(p part, name string, add func(string, string, ...any)) {
	strs := []string{p.ID, p.Kind, p.Title, p.Does, p.Source.Repo, p.Source.Folder, p.Recipe}
	strs = append(append(append(strs, p.Needs...), p.Platforms...), p.ThirdParty...)
	for _, r := range p.Recommends {
		strs = append(strs, r.ID, r.Reason)
	}
	for _, s := range strs {
		for i := 0; i < len(s); i++ {
			if s[i] > 127 {
				add(name, "a string is not pure ASCII: %q", s)
				return
			}
		}
	}
}

func checkRefs(parts []part, ids map[string]bool, add func(string, string, ...any)) {
	for _, p := range parts {
		for _, n := range p.Needs {
			if !ids[n] {
				add(p.ID, "needs %q, which is not in the catalog", n)
			}
		}
		for _, r := range p.Recommends {
			if !ids[r.ID] {
				add(p.ID, "recommends %q, which is not in the catalog", r.ID)
			}
		}
	}
}

// checkCycles reports each cycle in "needs" once, naming every part on it.
func checkCycles(parts []part, add func(string, string, ...any)) {
	needs := map[string][]string{}
	var order []string
	for _, p := range parts {
		needs[p.ID] = p.Needs
		order = append(order, p.ID)
	}
	sort.Strings(order)
	state := map[string]int{} // 1 on the path, 2 done
	seen := map[string]bool{}
	var path []string
	var walk func(id string)
	walk = func(id string) {
		state[id] = 1
		path = append(path, id)
		for _, n := range needs[id] {
			if _, ok := needs[n]; !ok {
				continue
			}
			if state[n] == 1 {
				i := len(path) - 1
				for path[i] != n {
					i--
				}
				cyc := append([]string(nil), path[i:]...)
				sort.Strings(cyc)
				key := strings.Join(cyc, ",")
				if !seen[key] {
					seen[key] = true
					add(cyc[0], "needs form a cycle: %s", strings.Join(path[i:], " -> ")+" -> "+n)
				}
			} else if state[n] == 0 {
				walk(n)
			}
		}
		path = path[:len(path)-1]
		state[id] = 2
	}
	for _, id := range order {
		if state[id] == 0 {
			walk(id)
		}
	}
}
