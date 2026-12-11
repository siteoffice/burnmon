package statewords

// Run B36, design base: the helper block is one text in every mod, and the count row follows the word file.

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"burnmon/internal/testexec"
)

var baseMods = []string{"burn", "git", "hub-pass", "machine", "next-move", "plan", "rules", "run", "skills", "station", "znd-files", "znd-settings"}

func modSource(t *testing.T, mod string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "herdr-app", "mods", mod, "main.js"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func helperBlock(t *testing.T, mod string) string {
	t.Helper()
	src := modSource(t, mod)
	i := strings.Index(src, "// Base helpers of run B36")
	j := strings.Index(src, "export default class")
	if i < 0 || j < i {
		t.Fatalf("%s: no base helper block before the class", mod)
	}
	return src[i:j]
}

func TestBaseHelpersAreTheSameInEveryMod(t *testing.T) {
	first := helperBlock(t, baseMods[0])
	for _, m := range baseMods[1:] {
		if helperBlock(t, m) != first {
			t.Errorf("the base helpers in %s differ from the ones in %s", m, baseMods[0])
		}
	}
}

func TestEveryModImportsFontsAndReadsTheBase(t *testing.T) {
	for _, m := range baseMods {
		src := modSource(t, m)
		if !strings.Contains(src, ", fonts } from \"herdr\"") {
			t.Errorf("%s does not import fonts from herdr", m)
		}
		if !strings.Contains(src, "applyBase(this.rules, this.base)") {
			t.Errorf("%s does not apply the token base to its rules", m)
		}
	}
}

func TestCountRowFollowsTheWordFile(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	src := helperBlock(t, "rules")
	js := src + `
const h = (off, view, content) => ({ offset: () => ({ y: off }), viewport_size: () => ({ height: view }), content_size: () => ({ height: content }) });
console.log(JSON.stringify([moreBelow(h(0, 90, 300), 30), moreBelow(h(210, 90, 300), 30), moreBelow(h(30, 90, 301), 30), moreBelow(null, 30)]));`
	out, err := testexec.Command(node, "-e", js).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, out)
	}
	want := `["` + MoreBelow(7) + `","","` + MoreBelow(7) + `",""]`
	if strings.TrimSpace(string(out)) != want {
		t.Errorf("got %s, want %s", strings.TrimSpace(string(out)), want)
	}
}

func TestEveryFullViewDrawsTheCountRowAndScrollsInside(t *testing.T) {
	for _, m := range []string{"next-move", "burn", "git", "znd-files", "skills", "rules", "machine", "hub-pass", "plan", "run"} {
		src := modSource(t, m)
		for _, need := range []string{"moreBelow(parts.listScroll", ".overflow_y_scrollbar()", ".track_scroll(parts.listScroll)", "listColumnPx("} {
			if !strings.Contains(src, need) {
				t.Errorf("%s lacks %s", m, need)
			}
		}
	}
}
