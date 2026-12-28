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
	want := "znd dev (7485df6, 2026-12-09)\n"
	if out.String() != want {
		t.Errorf("--version = %q, want %q", out.String(), want)
	}
	commit, buildDate = "", ""
	out.Reset()
	run([]string{"--version"}, &out, &errb, deps{})
	if out.String() != "znd dev (no stamp)\n" {
		t.Errorf("unstamped --version = %q", out.String())
	}
}

// The release version comes in through -ldflags "-X main.version=<tag>". A build without a tag says dev and the
// commit. build.ps1 takes -Version and the packaging workflow passes the tag in.
func TestVersionWithAndWithoutTag(t *testing.T) {
	oldV, oldC, oldD := version, commit, buildDate
	defer func() { version, commit, buildDate = oldV, oldC, oldD }()
	commit, buildDate = "7485df6", "2026-12-09"
	for _, tc := range []struct{ stamp, want string }{
		{"v1.2.3", "znd v1.2.3 (7485df6, 2026-12-09)\n"},
		{"", "znd dev (7485df6, 2026-12-09)\n"},
	} {
		version = tc.stamp
		var out, errb bytes.Buffer
		if code := run([]string{"--version"}, &out, &errb, deps{}); code != exitOK {
			t.Fatalf("exit %d", code)
		}
		if out.String() != tc.want {
			t.Errorf("version %q: --version = %q, want %q", tc.stamp, out.String(), tc.want)
		}
	}
	for file, need := range map[string][]string{
		"../../build.ps1":                     {`[string]$Version`, `-X main.version=$Version `},
		"../../.github/workflows/package.yml": {`.\build.ps1 -Version '${{ inputs.tag }}'`},
	} {
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, n := range need {
			if !strings.Contains(string(b), n) {
				t.Errorf("%s lacks %q", file, n)
			}
		}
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
