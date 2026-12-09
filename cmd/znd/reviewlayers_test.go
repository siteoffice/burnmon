package main

import (
	"reflect"
	"testing"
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
