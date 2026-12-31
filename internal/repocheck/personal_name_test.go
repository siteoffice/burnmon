package repocheck

import (
	"go/scanner"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// pageComments matches the comments of a page: block, HTML, and a line comment
// that starts a line or follows a space (so the slashes of a URL stay).
var pageComments = regexp.MustCompile(`(?s)/\*.*?\*/|<!--.*?-->|(?m:(^|\s)//[^\n]*)`)

// Another user reads every message and screen, so none names one person.
// Comments, tests, the licence and the copyright line do not count.
func TestNoPersonalName(t *testing.T) {
	const name = "Wilco"
	root := filepath.Join("..", "..")
	read := 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		n := d.Name()
		if d.IsDir() {
			if path != root && (strings.HasPrefix(n, ".") && n != ".claude-plugin" || n == "testdata" || n == "tests" || n == "node_modules" || n == "graphify-out" || n == "dist" || n == "reports" || n == "flows") {
				return fs.SkipDir
			}
			return nil
		}
		ext := filepath.Ext(n)
		if ext != ".go" && ext != ".js" && ext != ".html" && ext != ".css" || strings.HasSuffix(n, "_test.go") {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		read++
		if ext != ".go" {
			if strings.Contains(pageComments.ReplaceAllString(string(b), "$1"), name) {
				t.Errorf("%s: a screen names %s", path, name)
			}
			return nil
		}
		var s scanner.Scanner
		files := token.NewFileSet()
		f := files.AddFile(path, files.Base(), len(b))
		s.Init(f, b, nil, 0)
		for {
			pos, tok, lit := s.Scan()
			if tok == token.EOF {
				return nil
			}
			if tok == token.STRING && strings.Contains(lit, name) {
				t.Errorf("%s: a message names %s: %s", files.Position(pos), name, lit)
			}
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if read < 100 {
		t.Fatalf("only %d files read", read)
	}
}
