package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"burnmon/internal/files"
)

// reviewLayers are the six layers of the Review view, riskiest first. A changed file falls in exactly one,
// the first that matches. The Git mod's rules.json holds the same six words; a test keeps the two equal.
var reviewLayers = []string{"policy", "build", "acting", "code", "tests", "docs"}

// actingTexts is the acting table: 17 texts of the Review spec (scope step 3) and the 11 that Wilco added at
// the spec gate of 2026-12-08. An added line holding one of them as plain text marks its file "acting". It is
// a text match, not a parser: a false match costs one extra look, a missed one leaves the file in "code".
var actingTexts = []string{
	"exec.Command", "os.Remove", "os.RemoveAll", "os.Rename", "os.WriteFile", "http.", "net.Dial",
	"exec(", "run(", "writeTextFile(",
	"Remove-Item", "Start-Process", "Invoke-WebRequest",
	"subprocess", "os.remove", "shutil.rmtree", "requests.",
	"os.Create", "os.OpenFile", "os.Chmod",
	"fetch(", "child_process",
	"Invoke-Expression", "Set-Content", "Out-File", "Invoke-RestMethod",
	"os.system", "urllib",
}

// actingExts are the extensions of a file whose added lines are read for the acting table. The script files
// are read too: their layer stays "build" (first match wins), but their acting lines and the mark come with them.
var actingExts = map[string]bool{".go": true, ".js": true, ".mjs": true, ".cjs": true, ".ts": true, ".py": true,
	".ps1": true, ".sh": true, ".bat": true, ".cmd": true}

// defaultDenylist is the denylist path of siteoffice-git when siteoffice.json sets none.
const defaultDenylist = ".git-denylist"

// addedLine is one added line of a diff with its line number in the new file.
type addedLine struct {
	No   int
	Text string
}

// reviewFile is one changed file of a pull request, as the command reports it.
type reviewFile struct {
	Path        string `json:"path"`
	OldPath     string `json:"old_path,omitempty"`
	Layer       string `json:"layer"`
	Adds        int    `json:"adds"`
	Dels        int    `json:"dels"`
	Secret      bool   `json:"secret"`
	Binary      bool   `json:"binary"`
	ActingLines []int  `json:"acting_lines"`
}

func isTestPath(p string) bool {
	base := path.Base(p)
	if strings.HasSuffix(base, "_test.go") || strings.HasSuffix(base, ".test.js") {
		return true
	}
	return hasFolder(p, "testdata")
}

func isDocsPath(p string) bool {
	if strings.HasSuffix(strings.ToLower(p), ".md") {
		return true
	}
	return hasFolder(p, "docs") || hasFolder(p, "04_assets") || hasFolder(p, "05_docs")
}

// hasFolder reports whether a slash path has the folder name as one of its folders.
func hasFolder(p, name string) bool {
	parts := strings.Split(p, "/")
	for _, f := range parts[:len(parts)-1] {
		if f == name {
			return true
		}
	}
	return false
}

func isPolicyPath(p, denylist string) bool {
	base := path.Base(p)
	switch base {
	case "siteoffice.json", ".gitignore":
		return true
	}
	if p == denylist {
		return true
	}
	if hasFolder(p, ".claude") || hasFolder(p, ".github") {
		return true
	}
	if (base == "rules.json" || base == "mod.json") && hasFolder(p, "mods") {
		return true
	}
	return files.IsSecretName(base)
}

func isBuildPath(p string) bool {
	base := path.Base(p)
	switch base {
	case "go.mod", "go.sum", "package.json":
		return true
	}
	if strings.HasSuffix(base, "-lock.json") || strings.HasSuffix(base, ".lock") || base == "yarn.lock" || base == "pnpm-lock.yaml" {
		return true
	}
	switch strings.ToLower(path.Ext(base)) {
	case ".ps1", ".sh", ".bat", ".cmd":
		return true
	}
	return false
}

// layerOfPath is layerOfPathIn with the default denylist path.
func layerOfPath(p string) string { return layerOfPathIn(p, defaultDenylist) }

// layerOfPathIn is the layer a path falls in before its content is read: policy, build, tests, docs, else code.
// A code file whose added lines match the acting table moves to "acting" in classifyFile. denylist is the
// denylist path of the repo, relative to its root (repoDenylist).
func layerOfPathIn(p, denylist string) string {
	p = strings.ReplaceAll(p, "\\", "/")
	switch {
	case isPolicyPath(p, denylist):
		return "policy"
	case isBuildPath(p):
		return "build"
	case isTestPath(p):
		return "tests"
	case isDocsPath(p):
		return "docs"
	}
	return "code"
}

// actingLines are the numbers of the added lines that hold a text of the acting table. A test file, a doc
// and a file that is not a code file never have any.
func actingLines(p string, added []addedLine) []int {
	p = strings.ReplaceAll(p, "\\", "/")
	out := []int{}
	if isTestPath(p) || isDocsPath(p) || !actingExts[strings.ToLower(path.Ext(p))] {
		return out
	}
	for _, l := range added {
		for _, t := range actingTexts {
			if strings.Contains(l.Text, t) {
				out = append(out, l.No)
				break
			}
		}
	}
	return out
}

// classifyFile gives the layer of a file with its added lines. A secret name is policy and carries no acting
// lines: its text is never read.
func classifyFile(p string, added []addedLine) reviewFile {
	return classifyFileIn(p, added, defaultDenylist)
}

// classifyFileIn is classifyFile for a repo whose denylist path is denylist.
func classifyFileIn(p string, added []addedLine, denylist string) reviewFile {
	p = strings.ReplaceAll(p, "\\", "/")
	f := reviewFile{Path: p, Layer: layerOfPathIn(p, denylist), ActingLines: []int{}}
	f.Secret = files.IsSecretName(path.Base(p))
	if f.Secret {
		return f
	}
	f.ActingLines = actingLines(p, added)
	if f.Layer == "code" && len(f.ActingLines) > 0 {
		f.Layer = "acting"
	}
	return f
}

var hunkHead = regexp.MustCompile(`^@@ -\d+(?:,\d+)? \+(\d+)(?:,\d+)? @@`)

// parseAddedLines reads a unified diff of one or more files and returns the added lines with the line number
// in the new file. A removed line is never returned.
func parseAddedLines(diff string) []addedLine {
	var out []addedLine
	no := 0
	inHunk := false
	for _, line := range strings.Split(diff, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if m := hunkHead.FindStringSubmatch(line); m != nil {
			no, _ = strconv.Atoi(m[1])
			inHunk = true
			continue
		}
		if strings.HasPrefix(line, "diff --git ") {
			inHunk = false
			continue
		}
		if !inHunk || line == "" {
			continue
		}
		switch line[0] {
		case '+':
			out = append(out, addedLine{No: no, Text: line[1:]})
			no++
		case '-':
		case '\\':
		default:
			no++
		}
	}
	return out
}

// repoDenylist is the denylist path of a repo: settings.git.denylist of its siteoffice.json when that is a
// relative path inside the repo (the rule of siteoffice-git), else the default. Any read or parse fault gives
// the default, as the engine does.
func repoDenylist(repo string) string {
	b, err := os.ReadFile(filepath.Join(repo, "siteoffice.json"))
	if err != nil {
		return defaultDenylist
	}
	var raw struct {
		Settings struct {
			Git struct {
				Denylist json.RawMessage `json:"denylist"`
			} `json:"git"`
		} `json:"settings"`
	}
	if json.Unmarshal(bytes.TrimPrefix(b, []byte("\xef\xbb\xbf")), &raw) != nil {
		return defaultDenylist
	}
	var v string
	if json.Unmarshal(raw.Settings.Git.Denylist, &v) != nil {
		return defaultDenylist
	}
	v = strings.ReplaceAll(v, "\\", "/")
	if strings.TrimSpace(v) == "" || strings.HasPrefix(v, "/") || (len(v) >= 2 && v[1] == ':') {
		return defaultDenylist
	}
	for _, part := range strings.Split(v, "/") {
		if part == ".." {
			return defaultDenylist
		}
	}
	return path.Clean(v)
}
