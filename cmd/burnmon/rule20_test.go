package main

import (
	"os"
	"strings"
	"testing"

	"burnmon/internal/dataset"
)

// Rule 20 of the UI standards (B20.2, inventory rows BM1 to BM13 and X1 of
// C:\ZND\10_holding\04_assets\2026-12-03_rule20_inventory.md).

// T-BM1: the folder line lists every vendor BurnMon reads, and each failure
// text says what to do.
func TestRule20FoldersLineListsEveryVendor(t *testing.T) {
	for _, goos := range []string{"windows", "darwin", "linux"} {
		line := sourceFoldersLine(goos)
		for _, want := range []string{"Copilot CLI", "Copilot in VS Code", "Hermes"} {
			if !strings.Contains(line, want) {
				t.Errorf("%s: folders line lacks %q: %s", goos, want, line)
			}
		}
	}
}

func TestRule20StartupFailureTextsSayWhatToDo(t *testing.T) {
	for name, err := range map[string]error{"no files": dataset.ErrNoFiles, "no sessions": dataset.ErrNoSessions} {
		msg := startupFailureMessage(err)
		if !strings.Contains(msg, "Start a session") {
			t.Errorf("%s: no action in %q", name, msg)
		}
	}
}

// T-BM12 and T-X1: the refresh failure carries its cause to the page, and the
// store failure reaches a message box. Source tests: the callers need a window.
func TestRule20SourceWords(t *testing.T) {
	read := func(name string) string {
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	app, mainGo := read("app.go"), read("main.go")
	for _, want := range []string{"window.ccRefreshFailed = function(why)", "btn.title = why"} {
		if !strings.Contains(app, want) {
			t.Errorf("T-BM12: app.go lacks %q", want)
		}
	}
	if !strings.Contains(mainGo, "ccRefreshFailed(\" + whyJS(err) + \")") {
		t.Error("T-BM12: main.go does not pass the cause to ccRefreshFailed")
	}
	if !strings.Contains(mainGo, "fatalbox.Show(windowTitle, fatalbox.StoreOpenMessage(windowTitle, storePath, err))") {
		t.Error("T-X1: main.go shows no message when the store does not open")
	}
}
