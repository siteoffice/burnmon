//go:build windows

package testexec

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCommandHidesWindow(t *testing.T) {
	cmd := Command("cmd", "/c", "exit", "0")
	if cmd.SysProcAttr == nil || !cmd.SysProcAttr.HideWindow || cmd.SysProcAttr.CreationFlags&createNoWindow == 0 {
		t.Fatalf("Command must set HideWindow and CREATE_NO_WINDOW, got %+v", cmd.SysProcAttr)
	}
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
}

// allowedRaw lists the only raw exec calls a test file may keep, as
// "relative/path.go:function-called". Each starts a window the test checks.
var allowedRaw = map[string]bool{
	// The lamp test starts the GUI lamp and reads whether its window is
	// visible, so hiding the window would defeat the test.
	"cmd/burnmon-dev/lamp_attr_windows_test.go:Command(exe, \"lamp\")": true,
}

// skipRawExecDir reports whether the raw exec scan leaves a folder out:
// every folder whose name starts with "_" or ".", as go test ./... does, plus
// the vendored and generated folders. Scratch tests in a gitignored _log
// folder are not part of the build and must not fail the scan.
func skipRawExecDir(name string) bool {
	if strings.HasPrefix(name, "_") || strings.HasPrefix(name, ".") {
		return true
	}
	switch name {
	case "node_modules", "graphify-out", "testdata":
		return true
	}
	return false
}

func TestSkipRawExecDir(t *testing.T) {
	for _, name := range []string{"_log", "_scratch", ".git", ".groundwork", "node_modules", "graphify-out", "testdata"} {
		if !skipRawExecDir(name) {
			t.Errorf("%q must be skipped", name)
		}
	}
	for _, name := range []string{"internal", "cmd", "log", "b5_3", "tools"} {
		if skipRawExecDir(name) {
			t.Errorf("%q must be scanned", name)
		}
	}
}

// TestNoRawExecInTests fails when a *_test.go file (or the jscheck helper
// that tests call) starts a child through exec.Command or exec.CommandContext
// instead of this package, because that child flashes a console window.
func TestNoRawExecInTests(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if skipRawExecDir(d.Name()) {
				return fs.SkipDir
			}
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		if !strings.HasSuffix(path, "_test.go") && rel != "internal/jscheck/jscheck.go" {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		f, err := parser.ParseFile(fset, path, src, 0)
		if err != nil {
			return err
		}
		execName := ""
		for _, imp := range f.Imports {
			if imp.Path.Value == `"os/exec"` {
				execName = "exec"
				if imp.Name != nil {
					execName = imp.Name.Name
				}
			}
		}
		if execName == "" {
			return nil
		}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if id, ok := sel.X.(*ast.Ident); !ok || id.Name != execName {
				return true
			}
			if sel.Sel.Name != "Command" && sel.Sel.Name != "CommandContext" {
				return true
			}
			first := ""
			if len(call.Args) > 0 {
				if b, ok := call.Args[0].(*ast.BasicLit); ok {
					first = b.Value
				} else if id, ok := call.Args[0].(*ast.Ident); ok {
					first = id.Name
				}
			}
			if len(call.Args) > 1 {
				if b, ok := call.Args[1].(*ast.BasicLit); ok {
					first += ", " + b.Value
				}
			}
			key := rel + ":Command(" + first + ")"
			if allowedRaw[key] {
				return true
			}
			t.Errorf("%s: raw exec.%s starts a visible console window; use testexec.%s",
				fset.Position(call.Pos()), sel.Sel.Name, sel.Sel.Name)
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
