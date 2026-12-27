package repocheck

import (
	"strings"
	"testing"
)

// Run B22, turn B22.2: build.ps1 builds znd.exe next to the other programs, with the flags of the
// CLI, and does not copy it anywhere (the copy to %LOCALAPPDATA%\Programs\znd is a hand step that
// the README names).
func TestBuildScriptBuildsZnd(t *testing.T) {
	text := readLF(t, "../../build.ps1")
	for _, want := range []string{
		// Run B26: the flags of the CLI plus the commit and the date that znd --version prints.
		`go build -trimpath -ldflags "-s -w -X main.version=$Version -X main.commit=$stampCommit -X main.buildDate=$stampDate" -o znd.exe .\cmd\znd`,
		"znd.exe",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("build.ps1 lacks %q", want)
		}
	}
	i := strings.LastIndex(text, "Write-Host \"Built")
	if i < 0 || !strings.Contains(text[i:strings.Index(text[i:], "\n")+i], "znd.exe") {
		t.Error("the closing Write-Host of build.ps1 does not name znd.exe")
	}
	if strings.Contains(text, "Copy-Item") && strings.Contains(text, "Programs\\znd") {
		t.Error("build.ps1 must not copy znd.exe to the user folder; that is a hand step")
	}
}

func TestReadmeNamesZndCopyStep(t *testing.T) {
	text := readLF(t, "../../README.md")
	if !strings.Contains(text, "znd.exe") || !strings.Contains(text, `%LOCALAPPDATA%\Programs\znd`) {
		t.Error("README.md does not name znd.exe and the hand copy to %LOCALAPPDATA%\\Programs\\znd")
	}
}

// Scope step 6 of run B22: the line is a hand step of Wilco's, because rule A-L3 keeps every turn
// away from any .gitignore. The test is written and skipped until he adds the line.
func TestGitignoreHoldsUicheckBinary(t *testing.T) {
	text := readLF(t, "../../.gitignore")
	if !strings.Contains(text, "\ntools/uicheck/uicheck\n") && !strings.HasPrefix(text, "tools/uicheck/uicheck\n") {
		t.Skip("waits on Wilco's hand: add the line tools/uicheck/uicheck to .gitignore (rule A-L3 forbids a turn to edit it)")
	}
}
