package main

import (
	"os"
	"strings"
	"testing"
)

// F11 and full screen come from internal/fullscreen in both programs; the
// cases of the key itself are in that package.
func TestF11FollowsTheFront(t *testing.T) {
	for file, want := range map[string]string{
		"window_windows.go":             "fs.InstallF11()",
		"../burnmon/window_windows.go":  "fs.InstallF11()",
		"../burnmon/binding_names.go":   `"bmToggleFullscreen"`,
		"../burnmon-dev/windowstate.go": "*fullscreen.Window",
	} {
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), want) {
			t.Errorf("%s lacks %q", file, want)
		}
	}
}
