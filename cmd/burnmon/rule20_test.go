package main

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"burnmon/internal/cloudpull"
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

// T-BM11 (run B20): the cloud pull block of the settings dialog shows the
// state of the pull in words, with what to do when it failed.
func TestCloudPullStateWords(t *testing.T) {
	at := time.Date(2026, 12, 3, 9, 30, 0, 0, time.Local)
	cases := []struct {
		name string
		on   bool
		s    cloudpull.Status
		want []string
	}{
		{"off", false, cloudpull.Status{}, []string{"off"}},
		{"ok", true, cloudpull.Status{OK: true, LastPulledAt: at}, []string{"on", "2026-12-03 09:30"}},
		{"ok no copy", true, cloudpull.Status{OK: true}, []string{"on", "no copy made yet"}},
		{"partial", true, cloudpull.Status{OK: true, Unread: 3, UnreadReason: "sign in again"}, []string{"3 sessions", "sign in again"}},
		{"failed", true, cloudpull.Status{Reason: "claude: not found"}, []string{"failed", "claude: not found", "Claude Code"}},
	}
	for _, c := range cases {
		got := cloudPullStateWords(c.on, c.s)
		for _, w := range c.want {
			if !strings.Contains(got, w) {
				t.Errorf("%s: %q lacks %q", c.name, got, w)
			}
		}
	}
}

// T-X1, finding F8 (run B20): a store path that cannot be resolved shows a message.
func TestStorePathFailureShowsMessage(t *testing.T) {
	b, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "fatalbox.StorePathMessage(windowTitle, err)") {
		t.Error("main.go shows no message when the store path cannot be resolved")
	}
}

// BM1, finding F7 (run B20): an unknown failure of the first read says what to
// do, and with an old dashboard on screen the failure still reaches the person
// as a script for the page, with the text escaped.
func TestStartupFailureDefaultAndStaleDashboard(t *testing.T) {
	msg := startupFailureMessage(errors.New("disk full"))
	if !strings.Contains(msg, "disk full") || !strings.Contains(msg, "Close BurnMon and start it again") {
		t.Errorf("default failure text %q lacks the cause or the action", msg)
	}
	js := staleDashboardFailureJS(`it said "no" and\ left`)
	if !strings.HasPrefix(js, "window.ccRefreshFailed && window.ccRefreshFailed(") || !strings.Contains(js, `\"no\"`) {
		t.Errorf("script %q does not carry the escaped text to ccRefreshFailed", js)
	}
}

// A config file that does not load reaches the person in a window before the
// app stops, not only the log.
func TestRule20ConfigErrorShowsAWindow(t *testing.T) {
	for file, name := range map[string]string{"main.go": "windowTitle", "main_other.go": `"BurnMon"`} {
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		_, branch, ok := strings.Cut(string(b), `log.Println("config error:", err)`)
		if !ok {
			t.Fatalf("%s has no config error branch", file)
		}
		branch, _, ok = strings.Cut(branch, "return")
		want := "fatalbox.Show(" + name + ", fatalbox.ConfigMessage(" + name + ", err))"
		if !ok || !strings.Contains(branch, want) {
			t.Errorf("%s: the config error branch lacks %s", file, want)
		}
	}
}
