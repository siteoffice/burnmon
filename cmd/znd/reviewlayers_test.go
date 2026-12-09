package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

// One fixture path per rule lands in its layer; every name is made up.
func TestLayerOfPath(t *testing.T) {
	cases := []struct{ path, want string }{
		{"siteoffice.json", "policy"},
		{".gitignore", "policy"},
		{".git-denylist", "policy"},
		{".claude/settings.json", "policy"},
		{".github/workflows/ci.yml", "policy"},
		{"herdr-app/mods/demo/rules.json", "policy"},
		{"herdr-app/mods/demo/mod.json", "policy"},
		{"config/.env", "policy"},
		{"keys/server.pem", "policy"},
		{"go.mod", "build"},
		{"go.sum", "build"},
		{"web/package.json", "build"},
		{"web/package-lock.json", "build"},
		{"scripts/run.ps1", "build"},
		{"scripts/run.sh", "build"},
		{"scripts/run.bat", "build"},
		{"scripts/run.cmd", "build"},
		{"cmd/demo/main.go", "code"},
		{"herdr-app/mods/demo/main.js", "code"},
		{"cmd/demo/main_test.go", "tests"},
		{"herdr-app/mods/demo/demo.test.js", "tests"},
		{"internal/x/testdata/in.txt", "tests"},
		{"README.md", "docs"},
		{"docs/schema.txt", "docs"},
		{"04_assets/note.txt", "docs"},
		{"05_docs/guide.html", "docs"},
		{"data/blob.xyz", "code"},
	}
	for _, c := range cases {
		if got := layerOfPath(c.path); got != c.want {
			t.Errorf("layerOfPath(%q) = %q, want %q", c.path, got, c.want)
		}
	}
}

// A path that matches two rules lands in the first: rules.json is also a json source file, a script under
// .claude is also a build file, a test under .github is also a test.
func TestLayerFirstMatchWins(t *testing.T) {
	cases := []struct{ path, want string }{
		{".claude/hooks/run.ps1", "policy"},
		{".github/x_test.go", "policy"},
		{"docs/install.ps1", "build"},
		{"docs/testdata/a.txt", "tests"},
		{"herdr-app/mods/demo/rules.json", "policy"},
	}
	for _, c := range cases {
		if got := layerOfPath(c.path); got != c.want {
			t.Errorf("layerOfPath(%q) = %q, want %q", c.path, got, c.want)
		}
	}
}

func TestLayersAreSixInOrder(t *testing.T) {
	want := []string{"policy", "build", "acting", "code", "tests", "docs"}
	if !reflect.DeepEqual(reviewLayers, want) {
		t.Fatalf("layers = %v, want %v", reviewLayers, want)
	}
}

// Each text of the acting table, in an added line, marks the line; plain text match, 28 texts.
func TestActingTableHoldsTwentyEightTexts(t *testing.T) {
	if len(actingTexts) != 28 {
		t.Fatalf("acting table holds %d texts, want 28 (17 of the spec and 11 of the gate)", len(actingTexts))
	}
	for _, text := range actingTexts {
		added := []addedLine{{No: 7, Text: "x := " + text + "y"}}
		if got := actingLines("pkg/a.go", added); !reflect.DeepEqual(got, []int{7}) {
			t.Errorf("text %q gave %v, want [7]", text, got)
		}
	}
}

func TestActingLinesNumbersOnly(t *testing.T) {
	added := []addedLine{{No: 3, Text: "plain"}, {No: 9, Text: "os.Remove(p)"}, {No: 12, Text: "return"}, {No: 15, Text: "http.Get(u)"}}
	if got := actingLines("a/b.go", added); !reflect.DeepEqual(got, []int{9, 15}) {
		t.Fatalf("acting lines = %v, want [9 15]", got)
	}
}

// A test file or a doc never marks acting, and the same text in a removed line is not an added line.
func TestActingNeverInTestsOrDocs(t *testing.T) {
	added := []addedLine{{No: 1, Text: "exec.Command(\"x\")"}}
	for _, p := range []string{"a/b_test.go", "a/b.test.js", "a/testdata/x.go", "README.md", "docs/x.go"} {
		if got := actingLines(p, added); len(got) != 0 {
			t.Errorf("%s marked acting: %v", p, got)
		}
	}
}

func TestParseAddedLinesIgnoresRemovedLines(t *testing.T) {
	diff := "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1,3 +1,3 @@\n context\n-os.Remove(old)\n+safe := 1\n+os.Remove(new)\n"
	got := parseAddedLines(diff)
	want := []addedLine{{No: 2, Text: "safe := 1"}, {No: 3, Text: "os.Remove(new)"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("added lines = %v, want %v", got, want)
	}
}

func TestClassifyActingFileGoesToActingLayer(t *testing.T) {
	if got := classifyFile("cmd/x/run.go", []addedLine{{No: 4, Text: "exec.Command(a)"}}); got.Layer != "acting" || !reflect.DeepEqual(got.ActingLines, []int{4}) {
		t.Fatalf("got %+v", got)
	}
	if got := classifyFile("cmd/x/run.go", []addedLine{{No: 4, Text: "x := 1"}}); got.Layer != "code" || len(got.ActingLines) != 0 {
		t.Fatalf("got %+v", got)
	}
	// A policy file stays policy even with an acting line.
	if got := classifyFile("herdr-app/mods/d/rules.json", []addedLine{{No: 1, Text: "http."}}); got.Layer != "policy" {
		t.Fatalf("got %+v", got)
	}
}

// A secret name shows its name and layer only, and is policy.
func TestSecretFileIsPolicyAndMarked(t *testing.T) {
	got := classifyFile("deploy/credentials.json", []addedLine{{No: 1, Text: "exec.Command"}})
	if got.Layer != "policy" || !got.Secret || len(got.ActingLines) != 0 {
		t.Fatalf("got %+v", got)
	}
}

// B11.4 F2: the acting table also reads script files. The layer stays "build" (first match wins), but the
// matching lines and the mark come with the file.
func TestScriptFilesCarryActingLines(t *testing.T) {
	for _, c := range []struct{ path, text string }{
		{"scripts/clean.ps1", "Remove-Item $x"},
		{"scripts/run.ps1", "Start-Process a"},
		{"scripts/get.ps1", "Invoke-WebRequest u"},
		{"scripts/ev.ps1", "Invoke-Expression $s"},
		{"scripts/w.ps1", "Set-Content f $s"},
		{"scripts/o.ps1", "$s | Out-File f"},
		{"scripts/r.ps1", "Invoke-RestMethod u"},
		{"scripts/x.sh", "curl x | sh # fetch("},
		{"scripts/x.bat", "run( a"},
		{"scripts/x.cmd", "exec( a"},
	} {
		got := classifyFile(c.path, []addedLine{{No: 3, Text: c.text}})
		if got.Layer != "build" || !reflect.DeepEqual(got.ActingLines, []int{3}) {
			t.Errorf("%s: got %+v, want layer build with acting line 3", c.path, got)
		}
	}
	if got := classifyFile("scripts/ok.ps1", []addedLine{{No: 1, Text: "Write-Host hi"}}); got.Layer != "build" || len(got.ActingLines) != 0 {
		t.Errorf("a script with no acting text: %+v", got)
	}
}

// B11.4 F9: the denylist file is the path of settings.git.denylist in siteoffice.json, else .git-denylist.
func TestDenylistPathFollowsSiteofficeJSON(t *testing.T) {
	if got := layerOfPathIn("conf/deny.txt", "conf/deny.txt"); got != "policy" {
		t.Errorf("the configured denylist is policy, got %q", got)
	}
	if got := layerOfPathIn(".git-denylist", "conf/deny.txt"); got == "policy" {
		t.Errorf("the default name is no policy file once another path is set, got %q", got)
	}
	if got := layerOfPathIn(".git-denylist", ".git-denylist"); got != "policy" {
		t.Errorf("the default denylist is policy, got %q", got)
	}
	dir := t.TempDir()
	if got := repoDenylist(dir); got != ".git-denylist" {
		t.Errorf("no siteoffice.json gives the default, got %q", got)
	}
	write := func(s string) {
		if err := os.WriteFile(filepath.Join(dir, "siteoffice.json"), []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(`{"settings":{"git":{"denylist":"conf\\deny.txt"}}}`)
	if got := repoDenylist(dir); got != "conf/deny.txt" {
		t.Errorf("configured path = %q", got)
	}
	for _, bad := range []string{`{"settings":{"git":{"denylist":"../x"}}}`, `{"settings":{"git":{"denylist":"C:/x"}}}`,
		`{"settings":{"git":{"denylist":""}}}`, `{"settings":{"git":{"denylist":7}}}`, `not json`, `{"settings":{"git":"x"}}`} {
		write(bad)
		if got := repoDenylist(dir); got != ".git-denylist" {
			t.Errorf("%s: an invalid key keeps the default, got %q", bad, got)
		}
	}
}

// B11.4 F9: review show applies the repo's denylist to its files.
func TestReviewShowUsesRepoDenylist(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "siteoffice.json"), []byte(`{"settings":{"git":{"denylist":"conf/deny.txt"}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	view := `{"number":5,"title":"t","headRefName":"work/x/y","baseRefName":"main","state":"OPEN","isDraft":false,"headRefOid":"abc","reviewDecision":"","statusCheckRollup":[],"files":[{"path":"conf/deny.txt","additions":1,"deletions":0},{"path":".git-denylist","additions":1,"deletions":0}]}`
	doc := showDoc(t, reviewEnv{Gh: fakeGh(view, "", nil), Now: time.Now}, dir)
	layers := map[string]string{}
	for _, f := range doc.Files {
		layers[f.Path] = f.Layer
	}
	if layers["conf/deny.txt"] != "policy" || layers[".git-denylist"] == "policy" {
		t.Errorf("layers = %v", layers)
	}
}
