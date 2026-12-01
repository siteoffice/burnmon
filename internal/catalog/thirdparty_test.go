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
	var out []string
	for _, line := range strings.Split(string(b), "\n") {
		f := strings.Fields(line)
		if len(f) < 2 || strings.Contains(line, "// indirect") || strings.HasPrefix(line, "module") ||
			strings.HasPrefix(line, "go ") || f[0] == "require" {
			continue
		}
		out = append(out, f[0])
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
