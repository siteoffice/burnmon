// Package jscheck parses the inline scripts of an embedded HTML page with
// node, so a page test fails when a page script has a syntax error. A test
// that only searches the page source for words stays green on a script that
// does not parse (run B20, finding F1).
package jscheck

import (
	"burnmon/internal/testexec"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"
)

var scriptRe = regexp.MustCompile(`(?s)<script([^>]*)>(.*?)</script>`)

// Scripts returns the body of every inline JavaScript script of the page
// (a script with a src or a type other than JavaScript is skipped).
func Scripts(html string) []string {
	var out []string
	for _, m := range scriptRe.FindAllStringSubmatch(html, -1) {
		attrs := m[1]
		if regexp.MustCompile(`\bsrc=`).MatchString(attrs) ||
			regexp.MustCompile(`\btype="(application/json|text/template)"`).MatchString(attrs) {
			continue
		}
		out = append(out, m[2])
	}
	return out
}

// Parse runs "node --check" on each inline script of the page and fails the
// test with node's message for one that does not parse. It skips when node
// is not installed.
func Parse(t *testing.T, html string) {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	scripts := Scripts(html)
	if len(scripts) == 0 {
		t.Fatal("the page has no inline script to check")
	}
	dir := t.TempDir()
	for i, s := range scripts {
		f := filepath.Join(dir, "script"+strconv.Itoa(i)+".js")
		if err := os.WriteFile(f, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
		if b, err := testexec.Command(node, "--check", f).CombinedOutput(); err != nil {
			t.Errorf("inline script %d does not parse: %v\n%s", i, err, b)
		}
	}
}
