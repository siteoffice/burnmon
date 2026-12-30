package catalog

import (
	"os"
	"path/filepath"
	"strings"
)

// actingCommands are the znd commands that change something or write an audit
// line. Most have two words, because the first word also names a read command:
// "settings show" and "run list" read. "meter write" writes a file, and
// "browser serve" and "browser mcp" start programs, so no panel may name them.
var actingCommands = []string{"answer", "git", "audit", "settings set",
	"meter write", "meter install", "meter uninstall", "act worker",
	"rules disable", "rules enable", "skills disable", "skills enable", "run start", "run quick",
	"browser start", "browser stop", "browser preview", "browser preview-stop", "browser serve", "browser mcp"}

// twoWords are the commands whose second word says whether they act.
var twoWords = map[string]bool{"settings": true, "meter": true, "act": true,
	"rules": true, "skills": true, "run": true, "browser": true}

// checkRecipe reads the RECIPE.md of a mod row and applies the runs and acts
// rules. It reads only the two lines and never starts a program.
func checkRecipe(part, recipe, root string) []Failure {
	fail := func(msg string) []Failure { return []Failure{{part, msg}} }
	if recipe == "" {
		return fail("a mod row needs a recipe path")
	}
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(recipe)))
	if err != nil {
		return fail("recipe " + recipe + " cannot be read: " + err.Error())
	}
	var runs, acts []string
	for _, line := range strings.Split(string(b), "\n") {
		line = recipeLine(line)
		switch {
		case strings.HasPrefix(line, "runs:"):
			runs = append(runs, strings.TrimSpace(strings.TrimPrefix(line, "runs:")))
		case strings.HasPrefix(line, "acts:"):
			acts = append(acts, strings.TrimSpace(strings.TrimPrefix(line, "acts:")))
		}
	}
	var fs []Failure
	if len(runs) != 1 {
		fs = append(fs, Failure{part, "recipe needs exactly one \"runs:\" line"})
	}
	if len(acts) != 1 {
		fs = append(fs, Failure{part, "recipe needs exactly one \"acts:\" line"})
	}
	if len(runs) != 1 || len(acts) != 1 {
		return fs
	}
	if acts[0] != "yes" && acts[0] != "no" {
		return fail("\"acts:\" must be yes or no, not " + acts[0])
	}
	if acts[0] == "no" {
		if cmd := actingIn(runs[0]); cmd != "" {
			return fail("acts: no, but \"runs:\" names the acting command znd " + cmd)
		}
	}
	return nil
}

// recipeLine drops the markdown around a line: a list marker, bold stars and
// backticks. A "runs:" or "acts:" line written as a list item or in bold is
// still that line, and a command in backticks is still that command.
func recipeLine(line string) string {
	line = strings.TrimSpace(line)
	for _, m := range []string{"- ", "* ", "+ "} {
		line = strings.TrimSpace(strings.TrimPrefix(line, m))
	}
	line = strings.ReplaceAll(line, "**", "")
	return strings.ReplaceAll(line, "`", "")
}

// isZnd reports whether a command word is the znd program, spelled znd,
// znd.exe or with a folder in front, in either slash form.
func isZnd(word string) bool {
	word = strings.ReplaceAll(word, `\`, "/")
	word = word[strings.LastIndex(word, "/")+1:]
	return word == "znd" || word == "znd.exe"
}

// actingIn returns the first acting znd command in a "runs:" value, or "".
// It compares the first word after znd, and the first two for the twoWords.
func actingIn(runs string) string {
	for _, c := range strings.Split(runs, ",") {
		f := strings.Fields(c)
		if len(f) < 2 || !isZnd(f[0]) {
			continue
		}
		cmd := f[1]
		if twoWords[f[1]] && len(f) > 2 {
			cmd = f[1] + " " + f[2]
		}
		for _, a := range actingCommands {
			if cmd == a {
				return cmd
			}
		}
	}
	return ""
}
