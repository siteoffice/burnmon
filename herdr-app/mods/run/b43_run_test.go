package runpanel

// Run B43, repair A6r, item (c): a refused start shows Foreman's own refusal text in the dry-run strip, and a Run
// with no allowed project says so in one sentence.

import (
	"strings"
	"testing"
)

func TestB43RefusalTextIsForemansOwnLine(t *testing.T) {
	m := runJS(t, `
out.reason = refusalReason("refused: the spec does not end with a valid /sprint line\nsecond line\n");
out.bare = refusalReason("  the project y is not allowed  ");
out.empty = refusalReason("");
out.notice = actNotice(rules, "start", { code: 1, stdout: "", stderr: "refused: the spec does not end with a valid /sprint line\n" }, "on");
out.text = errorText(rules, { code: 1, stdout: "", stderr: "refused: no allowlist" });
`)
	same(t, m, "reason", `"the spec does not end with a valid /sprint line"`)
	same(t, m, "bare", `"the project y is not allowed"`)
	same(t, m, "empty", `""`)
	if n := j(m, "notice"); !strings.Contains(n, `"text":"Foreman refused: the spec does not end with a valid /sprint line"`) || !strings.Contains(n, `"token":"warn"`) {
		t.Errorf("notice = %s", n)
	}
	same(t, m, "text", `"Foreman refused: no allowlist"`)
}

func TestB43NoAllowedProjectIsOneSentence(t *testing.T) {
	m := runJS(t, `
out.named = noProjectText(rules, { projects: [{ name: "a", allowed: false }, { name: "b", allowed: false }] });
out.none = noProjectText(rules, { projects: [] });
out.unknown = noProjectText(rules, { ready: [] });
out.nodoc = noProjectText(rules, null);
`)
	want := `"Foreman allows no project for a quick job"`
	same(t, m, "named", want)
	same(t, m, "none", want)
	same(t, m, "unknown", `"No project: open a terminal in a project folder"`)
	same(t, m, "nodoc", `"No project: open a terminal in a project folder"`)
}

// The strip draws the notice across its three rows, wrapped and in the ui font, and the empty chip row draws the sentence.
func TestB43RunStripDrawsTheRefusalWrapped(t *testing.T) {
	src := readFile(t, "main.js")
	i := strings.Index(src, `rowOf("notice")`)
	if i < 0 {
		t.Fatal("no notice row")
	}
	end := i + 240
	if end > len(src) {
		end = len(src)
	}
	line := src[i-60 : end]
	if !strings.Contains(line, "g * 3") || !strings.Contains(line, "whitespace_normal") || !strings.Contains(line, "this.ui(") {
		t.Errorf("the notice row is not three rows high, wrapped and in the ui font: %s", line)
	}
	if !strings.Contains(src, "noProjectText(r, doc)") {
		t.Error("the empty chip row does not use noProjectText")
	}
}
