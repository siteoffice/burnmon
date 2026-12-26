package fsutil

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// rawWrites are the calls that put a file on disk without the lock, the read
// rule and the .prev of UpdateFile.
var rawWrites = map[string][]string{
	"os":                      {"WriteFile", "Rename", "Create", "CreateTemp", "OpenFile"},
	"burnmon/internal/fsutil": {"WriteFileAtomic"},
}

// allowed is every use of rawWrites outside this package, as
// "<file> <function> <name>", with what the code writes there. A settings file
// is never on this list: its writer is UpdateFile or UpdateJSON.
var allowed = map[string]string{
	"cmd/burnmon-cli/main.go defaultReportDir os.Create":                        "a probe file that says the reports folder takes writes",
	"cmd/burnmon-cli/main.go run os.WriteFile":                                  "a report as JSON, where the person asked",
	"cmd/burnmon-cli/main.go runMerge os.WriteFile":                             "the merged export",
	"cmd/burnmon-cli/main.go writeExport os.WriteFile":                          "the export file the person named",
	"cmd/burnmon-dev/app.go setupLog os.OpenFile":                               "the log",
	"cmd/burnmon-dev/app.go setupLog os.Rename":                                 "the rotated log",
	"cmd/burnmon-dev/export_run.go loadOrCreateRedactSalt os.WriteFile":         "the salt that redacts an export",
	"cmd/burnmon-dev/lamp_child.go previewLampKeys fsutil.WriteFileAtomic":      "lamp-preview.json, a throwaway preview",
	"cmd/burnmon-dev/lamp_window_windows.go saveCardPNG fsutil.WriteFileAtomic": "a card picture",
	"cmd/burnmon-dev/windowstate.go saveWindowState fsutil.WriteFileAtomic":     "burnmon-dev-window.json, one machine-made value",
	"cmd/burnmon/app.go rebuild os.WriteFile":                                   "the HTML page of the window",
	"cmd/burnmon/app.go setupLog os.OpenFile":                                   "the log",
	"cmd/burnmon/app.go setupLog os.Rename":                                     "the rotated log",
	"cmd/burnmon/browser.go newBridgeToken os.WriteFile":                        "the token of the browser bridge",
	"cmd/burnmon/profiling.go startProfiling os.Create":                         "profile dumps",
	"cmd/znd/update.go applyUpdate os.Rename":                                   "mod files set aside before an update",
	"cmd/znd/update.go applyUpdate os.WriteFile":                                "mod files of an update",
	"cmd/znd/update.go mergeInstalled os.WriteFile":                             "the hashes of the installed mod files",
	"internal/browser/browser.go takeLock os.OpenFile":                          "the lock of the browser supervisor",
	"internal/browser/browser.go writeAtomic os.Rename":                         "state of the browser supervisor",
	"internal/browser/browser.go writeAtomic os.WriteFile":                      "state of the browser supervisor",
	"internal/browser/browser.go writeState os.Rename":                          "the list of browser windows",
	"internal/browser/browser.go writeState os.WriteFile":                       "the list of browser windows",
	"internal/browser/mcp.go MCP os.WriteFile":                                  "the record of one browser session",
	"internal/centre/comment.go WriteComment os.Rename":                         "a comment record",
	"internal/centre/comment.go WriteComment os.WriteFile":                      "a comment record and its attachments",
	"internal/centre/gitread.go ReadGit os.Rename":                              "the cache of the git reading",
	"internal/centre/gitread.go ReadGit os.WriteFile":                           "the cache of the git reading",
	"internal/cloudpull/pulllog.go Note os.OpenFile":                            "the pull log",
	"internal/cloudpull/pulllog.go Note os.Rename":                              "the rotated pull log",
	"internal/cloudpull/runner.go Save os.CreateTemp":                           "the state of the cloud pull",
	"internal/cloudpull/runner.go Save os.Rename":                               "the state of the cloud pull",
	"internal/cloudpull/runner.go ensureMCPConfig os.WriteFile":                 "an empty MCP config for the pull",
	"internal/controls/audit.go OpenAudit os.OpenFile":                          "the audit log",
	"internal/controls/service.go openAuditFile os.OpenFile":                    "the audit log",
	"internal/devexport/burnreport.go WriteBurnReportZip os.Create":             "the burn report zip",
	"internal/devexport/burnreport.go WriteBurnReportZip os.Rename":             "the burn report zip",
	"internal/devexport/write.go Write os.WriteFile":                            "export files",
	"internal/export/export.go WriteToDir os.WriteFile":                         "an export file",
	"internal/filelock/lock.go TryAcquire os.OpenFile":                          "a lock file",
	"internal/instance/instance_darwin.go Acquire os.OpenFile":                  "the single instance lock",
	"internal/jscheck/jscheck.go Parse os.WriteFile":                            "scripts in a temp folder, to check their syntax",
	"internal/lamp/anim.go WritePoses fsutil.WriteFileAtomic":                   "pose pictures",
	"internal/lamp/card.go WriteCards fsutil.WriteFileAtomic":                   "card pictures",
	"internal/lamp/ledger.go write fsutil.WriteFileAtomic":                      "the day ledger of the lamp",
	"internal/mergereport/mergereport.go Write os.WriteFile":                    "the merge report",
	"internal/meter/meter.go Write os.Rename":                                   "one meter record",
	"internal/meter/meter.go Write os.WriteFile":                                "one meter record",
	"internal/report/report.go Write os.WriteFile":                              "the report page",
	"internal/snapshot/snapshot.go Write os.CreateTemp":                         "the snapshot",
	"internal/snapshot/snapshot.go Write os.Rename":                             "the snapshot",
	"internal/todo/todo.go saveToken os.Rename":                                 "the sign-in token of To Do",
	"internal/todo/todo.go saveToken os.WriteFile":                              "the sign-in token of To Do",
}

// settingsFileNames are the files with one writer.
var settingsFileNames = []string{"burnmon.json", "burnmon-dev.json", "burnmon-dev-view.json", "znd.json",
	"controlcentre.json", "settings.json", "rules-disabled.json"}

// scanWrites returns each use of rawWrites in one Go file, called or not. The
// function is "-" at package level.
func scanWrites(file, src string) ([]string, error) {
	f, err := parser.ParseFile(token.NewFileSet(), file, src, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	imported := map[string]string{} // name in this file to import path
	for _, imp := range f.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			return nil, err
		}
		name := path.Base(p)
		if imp.Name != nil {
			name = imp.Name.Name
		}
		imported[name] = p
	}
	var hits []string
	for _, decl := range f.Decls {
		function := "-"
		if fd, ok := decl.(*ast.FuncDecl); ok {
			function = fd.Name.Name
		}
		ast.Inspect(decl, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if x, ok := sel.X.(*ast.Ident); ok && slices.Contains(rawWrites[imported[x.Name]], sel.Sel.Name) {
				hits = append(hits, file+" "+function+" "+path.Base(imported[x.Name])+"."+sel.Sel.Name)
			}
			return true
		})
	}
	return hits, nil
}

func TestSettingsFilesHaveOneWriter(t *testing.T) {
	root := filepath.Join("..", "..")
	found := map[string]bool{}
	for _, top := range []string{"cmd", "internal"} {
		err := filepath.WalkDir(filepath.Join(root, top), func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(root, p)
			if err != nil {
				return err
			}
			rel = filepath.ToSlash(rel)
			if d.IsDir() {
				if rel == "internal/fsutil" {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(rel, ".go") || strings.HasSuffix(rel, "_test.go") {
				return nil
			}
			src, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			hits, err := scanWrites(rel, string(src))
			for _, h := range hits {
				found[h] = true
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	for use := range found {
		if _, ok := allowed[use]; !ok {
			t.Errorf("new raw file write: %q. A settings file goes through fsutil.UpdateFile or UpdateJSON; anything else is added to allowed", use)
		}
	}
	for use, writes := range allowed {
		if !found[use] {
			t.Errorf("allowed holds %q, which matches nothing", use)
		}
		for _, name := range settingsFileNames {
			if strings.Contains(writes, name) {
				t.Errorf("allowed lets %q write %s", use, name)
			}
		}
	}
}

// The control of the walk: a source with two raw writes gives two hits.
func TestSourceWalkCanFail(t *testing.T) {
	const src = `package x

import "os"

var rename = os.Rename

func save() { _ = os.WriteFile("burnmon.json", nil, 0o600) }
`
	got, err := scanWrites("x.go", src)
	want := []string{"x.go - os.Rename", "x.go save os.WriteFile"}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("hits = %q, err %v, want %q", got, err, want)
	}
}
