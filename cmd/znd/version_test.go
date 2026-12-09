package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

// znd --version prints the version with the commit and the date that build.ps1 stamps in (run B26,
// step 11), or says it has no stamp, so a user can tell which build runs.
func TestVersionLineHasCommitAndDate(t *testing.T) {
	oldC, oldD := commit, buildDate
	defer func() { commit, buildDate = oldC, oldD }()
	commit, buildDate = "7485df6", "2026-12-09"
	var out, errb bytes.Buffer
	if code := run([]string{"--version"}, &out, &errb, deps{}); code != exitOK {
		t.Fatalf("exit %d", code)
	}
	want := "znd " + version + " (7485df6, 2026-12-09)\n"
	if out.String() != want {
		t.Errorf("--version = %q, want %q", out.String(), want)
	}
	commit, buildDate = "", ""
	out.Reset()
	run([]string{"--version"}, &out, &errb, deps{})
	if out.String() != "znd "+version+" (no stamp)\n" {
		t.Errorf("unstamped --version = %q", out.String())
	}
}

// build.ps1 stamps znd.exe with the commit and the date, and writes stamp.json into each mod folder.
func TestBuildScriptStampsZndAndMods(t *testing.T) {
	b, err := os.ReadFile("../../build.ps1")
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, need := range []string{"-X main.commit=", "-X main.buildDate=", "stamp.json", `herdr-app\mods`} {
		if !strings.Contains(s, need) {
			t.Errorf("build.ps1 lacks %q", need)
		}
	}
	for i := 0; i < len(s); i++ {
		if s[i] > 127 {
			t.Fatalf("build.ps1 holds a non-ASCII byte at %d", i)
		}
	}
}
