package catalog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// modCat is a one-mod catalog whose recipe sits at the given path under base.
func modCat(recipe string) []byte {
	r := strings.Replace(row("panel", ""), `"kind":"program"`, `"kind":"mod"`, 1)
	r = strings.TrimSuffix(r, "}") + `,"recipe":"` + recipe + `"}`
	return cat(r)
}

// recipeIn writes a recipe into a temp repo root and returns the root.
func recipeIn(t *testing.T, body string) string {
	t.Helper()
	base := t.TempDir()
	if err := os.WriteFile(filepath.Join(base, "RECIPE.md"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return base
}

func TestRecipeFormatParts(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(root, "herdr-app", "RECIPE_FORMAT.md"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(b)
	at := -1
	for _, name := range []string{"What you see", "How it behaves", "Built from", "Watch out", "Done when"} {
		i := strings.Index(text, name)
		if i < 0 {
			t.Fatalf("RECIPE_FORMAT.md has no part named %q", name)
		}
		if i <= at {
			t.Fatalf("part %q is out of order", name)
		}
		at = i
	}
	for _, line := range []string{"`runs:`", "`acts:`"} {
		if !strings.Contains(text, line) {
			t.Fatalf("RECIPE_FORMAT.md has no %s line", line)
		}
	}
}

func TestRunsActsPresent(t *testing.T) {
	td := filepath.Join("testdata")
	for name, want := range map[string]string{
		"recipes/no_runs.md": "runs:",
		"recipes/no_acts.md": "acts:",
	} {
		fs := CheckJSON(modCat(name), td)
		if len(fs) != 1 || !hasFailure(fs, "panel", want) {
			t.Fatalf("%s: want one failure naming panel and %q, got %v", name, want, fs)
		}
	}
}

func TestActsNoWithActingCommand(t *testing.T) {
	for _, cmd := range []string{"znd git", "znd answer", "znd audit", "znd settings set",
		"znd meter write", "znd meter install", "znd meter uninstall", "znd act worker"} {
		base := recipeIn(t, "runs: "+cmd+" --json\nacts: no\n")
		fs := CheckJSON(modCat("RECIPE.md"), base)
		if !hasFailure(fs, "panel", "acts: no") {
			t.Fatalf("%q with acts: no must fail, got %v", cmd, fs)
		}
	}
	// A read command in the same list does not hide the acting one.
	base := recipeIn(t, "runs: znd live --json, znd git\nacts: no\n")
	if fs := CheckJSON(modCat("RECIPE.md"), base); !hasFailure(fs, "panel", "acts: no") {
		t.Fatalf("a mixed list with acts: no must fail, got %v", fs)
	}
}

func TestActsNoReadOnly(t *testing.T) {
	for _, name := range []string{"recipes/read_only.md", "recipes/read_settings.md"} {
		if fs := CheckJSON(modCat(name), "testdata"); len(fs) != 0 {
			t.Fatalf("%s must pass, got %v", name, fs)
		}
	}
}

// znd act status reads the state of a land or a run.
func TestActsNoWithActStatusPasses(t *testing.T) {
	ok := recipeIn(t, "runs: znd act status 3 --json\nacts: no\n")
	if fs := CheckJSON(modCat("RECIPE.md"), ok); len(fs) != 0 {
		t.Fatalf("act status with acts: no must pass, got %v", fs)
	}
}

// znd live is a read command (the Burn panel runs it with acts: no), so the
// check passes it; a sibling line that names an acting command still fails.
func TestActsNoWithZndLivePasses(t *testing.T) {
	ok := recipeIn(t, "runs: znd live --json\nacts: no\n")
	if fs := CheckJSON(modCat("RECIPE.md"), ok); len(fs) != 0 {
		t.Fatalf("runs: znd live --json with acts: no must pass, got %v", fs)
	}
	bad := recipeIn(t, "runs: znd live --json, znd git save\nacts: no\n")
	if fs := CheckJSON(modCat("RECIPE.md"), bad); len(fs) == 0 {
		t.Fatal("acts: no next to znd git must fail even when znd live is listed")
	}
}

func TestActsYesPasses(t *testing.T) {
	if fs := CheckJSON(modCat("recipes/acts_yes.md"), "testdata"); len(fs) != 0 {
		t.Fatalf("acts: yes with znd git must pass, got %v", fs)
	}
}

// The acting check holds when the command is written another way.
func TestActsNoSpelledOtherWays(t *testing.T) {
	for _, line := range []string{
		"runs: `znd git`",
		"runs: `znd git` --json",
		"runs: znd.exe git",
		"runs: ./znd git",
		`runs: C:\tools\znd.exe answer`,
		"runs: `znd live --json`, `znd git`",
	} {
		base := recipeIn(t, line+"\nacts: no\n")
		if fs := CheckJSON(modCat("RECIPE.md"), base); !hasFailure(fs, "panel", "acts: no") {
			t.Fatalf("%q with acts: no must fail, got %v", line, fs)
		}
	}
	// A read command spelled the same ways still passes.
	for _, line := range []string{"runs: `znd live --json`", "runs: znd.exe waits", "runs: ./znd settings show"} {
		base := recipeIn(t, line+"\nacts: no\n")
		if fs := CheckJSON(modCat("RECIPE.md"), base); len(fs) != 0 {
			t.Fatalf("%q with acts: no must pass, got %v", line, fs)
		}
	}
}

// A runs or acts line written as a list item or in bold is still the line.
func TestRunsActsInMarkdownForms(t *testing.T) {
	for name, body := range map[string]string{
		"bullet":    "- runs: znd live --json\n- acts: no\n",
		"star":      "* runs: znd live --json\n* acts: no\n",
		"bold":      "**runs:** znd live --json\n**acts:** no\n",
		"indented":  "  - runs: znd live --json\n  - acts: no\n",
		"back-tick": "- `runs: znd live --json`\n- `acts: no`\n",
	} {
		if fs := CheckJSON(modCat("RECIPE.md"), recipeIn(t, body)); len(fs) != 0 {
			t.Fatalf("%s: a fair recipe must pass, got %v", name, fs)
		}
	}
	base := recipeIn(t, "- runs: znd git\n- acts: no\n")
	if fs := CheckJSON(modCat("RECIPE.md"), base); !hasFailure(fs, "panel", "acts: no") {
		t.Fatalf("a bullet runs line with an acting command must still fail, got %v", fs)
	}
}

// run, browser, rules and skills change something with their second word only.
func TestActingListKnowsNewCommands(t *testing.T) {
	for _, cmd := range []string{"run start", "run quick", "rules disable", "rules enable", "skills disable", "skills enable",
		"browser start", "browser stop", "browser preview", "browser preview-stop", "browser serve", "browser mcp"} {
		base := recipeIn(t, "runs: znd "+cmd+" --json\nacts: no\n")
		if fs := CheckJSON(modCat("RECIPE.md"), base); !hasFailure(fs, "panel", "acts: no") {
			t.Errorf("znd %s with acts: no must fail, got %v", cmd, fs)
		}
	}
	for _, cmd := range []string{"rules --json", "skills --json", "run list --json", "browser status --json"} {
		base := recipeIn(t, "runs: znd "+cmd+"\nacts: no\n")
		if fs := CheckJSON(modCat("RECIPE.md"), base); len(fs) != 0 {
			t.Errorf("znd %s reads, got %v", cmd, fs)
		}
	}
}
