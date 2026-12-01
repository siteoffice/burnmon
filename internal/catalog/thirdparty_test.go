package catalog

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// productNames maps the last element of a direct Go module path (a version
// suffix such as /v4 dropped) to the tool name in THIRD-PARTY.md. The file
// keeps product names only, so the map lives here and not in the file.
var productNames = map[string]string{
	"fsnotify":    "fsnotify",
	"go-webview2": "Go binding for WebView2",
	"gopsutil":    "gopsutil",
	"webview_go":  "Go binding for webview",
	"sys":         "Go x/sys",
	"sqlite":      "SQLite in pure Go",
}

var versionSuffix = regexp.MustCompile(`^v[0-9]+$`)

// directModules lists the module paths of go.mod that are not marked indirect.
func directModules(t *testing.T) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	return directModulesOf(string(b))
}

func directModulesOf(mod string) []string {
	var out []string
	block := "" // the verb of the open "verb (" block, or ""
	for _, line := range strings.Split(mod, "\n") {
		f := strings.Fields(line)
		if len(f) == 0 || strings.HasPrefix(f[0], "//") {
			continue
		}
		indirect := strings.Contains(line, "// indirect")
		switch {
		case block != "" && f[0] == ")":
			block = ""
		case block == "require":
			if len(f) >= 2 && !indirect {
				out = append(out, f[0])
			}
		case block != "":
			// a replace, exclude or retract block lists no module of this build
		case len(f) == 2 && f[1] == "(":
			block = f[0]
		case f[0] == "require" && len(f) >= 3 && !indirect:
			out = append(out, f[1])
		}
	}
	return out
}

// thirdPartyTools returns tool name -> "Installed from" cell of the main table.
func thirdPartyTools(t *testing.T) map[string]string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, "THIRD-PARTY.md"))
	if err != nil {
		t.Fatal(err)
	}
	tools := map[string]string{}
	for _, line := range strings.Split(string(b), "\n") {
		if !strings.HasPrefix(line, "|") || strings.HasPrefix(line, "| Tool") || strings.HasPrefix(line, "|---") {
			continue
		}
		c := strings.Split(strings.Trim(line, "| "), "|")
		if len(c) == 6 {
			tools[strings.TrimSpace(c[0])] = strings.TrimSpace(c[3])
		}
	}
	return tools
}

func TestThirdPartyRows(t *testing.T) {
	tools := thirdPartyTools(t)
	inMod := map[string]bool{}
	for _, m := range directModules(t) {
		parts := strings.Split(m, "/")
		last := parts[len(parts)-1]
		if versionSuffix.MatchString(last) && len(parts) > 1 {
			last = parts[len(parts)-2]
		}
		name, ok := productNames[last]
		if !ok {
			t.Fatalf("direct module %s has no product name in this test", m)
		}
		inMod[name] = true
		if _, ok := tools[name]; !ok {
			t.Errorf("direct module %s has no row %q in THIRD-PARTY.md", m, name)
		}
	}
	for name, from := range tools {
		if strings.HasPrefix(from, "Go module") && !inMod[name] {
			t.Errorf("row %q is installed as a Go module but is not a direct module of go.mod", name)
		}
	}
	for _, name := range []string{"Go toolchain", "Herdr app"} {
		if _, ok := tools[name]; !ok {
			t.Errorf("THIRD-PARTY.md has no row %q", name)
		}
	}
}

func TestNoVendor(t *testing.T) {
	if _, err := os.Stat(filepath.Join(root, "vendor")); !os.IsNotExist(err) {
		t.Fatalf("the repo has a vendor folder (err %v): nothing may be copied in", err)
	}
}

func TestDirectModulesParser(t *testing.T) {
	mod := `module burnmon

go 1.25.0

toolchain go1.25.1

require example.com/one v1.0.0

require (
	example.com/two v1.0.0
	example.com/three v1.0.0 // indirect
	example.com/four/v2 v2.0.0
)

replace example.com/two => ../two

exclude example.com/five v1.0.0

retract (
	v1.0.1
)
`
	got := strings.Join(directModulesOf(mod), ",")
	if want := "example.com/one,example.com/two,example.com/four/v2"; got != want {
		t.Fatalf("direct modules = %q, want %q", got, want)
	}
}
