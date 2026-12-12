package hubpasspanel

// Run B43, repair A6r, item (f): the detail of a brief shows the first lines of the brief under its headline, at most
// 40 lines or 8 KB, read only.

import (
	"strings"
	"testing"
)

func TestB43PreviewIsCappedAtFortyLinesAndEightKB(t *testing.T) {
	m := runJS(t, `
const lines100 = Array.from({ length: 100 }, (_, i) => "line " + (i + 1)).join("\n");
out.hundred = previewLines(rules, lines100);
const big = previewLines(rules, "x".repeat(20 * 1024));
out.bigLen = big.length === 1 ? big[0].length : -1;
out.windows = previewLines(rules, "a\r\nb\r\n\r\n");
out.empty = previewLines(rules, "");
out.nul = previewLines(rules, null);
const wide = previewLines(rules, String.fromCharCode(233).repeat(6000));
out.wideBytes = wide.length === 1 ? Buffer.byteLength(wide[0], "utf8") : -1;
`)
	if h, ok := m["hundred"].([]interface{}); !ok || len(h) != 40 || h[0] != "line 1" || h[39] != "line 40" {
		t.Errorf("hundred lines give %s", j(m, "hundred"))
	}
	same(t, m, "bigLen", "8192")
	same(t, m, "windows", `["a","b"]`)
	same(t, m, "empty", `[]`)
	same(t, m, "nul", `[]`)
	if n, _ := m["wideBytes"].(float64); n < 8000 || n > 8192 {
		t.Errorf("a two byte letter text is cut at %v bytes, want at most 8192", m["wideBytes"])
	}
}

func TestB43PreviewRowsUnderTheHeadline(t *testing.T) {
	m := runJS(t, `
const r = root();
const sel = { kind: "brief", key: briefRows(rules, r)[0].key };
const key = sel.key;
const ok = { key: key, state: "ok", lines: ["# Title", "body"], err: "" };
out.ok = previewRows(rules, ok, key);
out.reading = previewRows(rules, { key: key, state: "reading", lines: [], err: "" }, key);
out.missing = previewRows(rules, { key: key, state: "error", lines: [], err: "file not found" }, key);
out.other = previewRows(rules, ok, "another");
out.none = previewRows(rules, null, key);
const rows = detailRows(rules, r, sel, NOW, ok);
out.labels = rows.map((x) => x[0]);
out.texts = rows.map((x) => x[1]);
`)
	same(t, m, "ok", `[["","# Title","text_muted"],["","body","text_muted"]]`)
	if rd := j(m, "reading"); !strings.Contains(rd, "reading brief") {
		t.Errorf("reading = %s", rd)
	}
	if ms := j(m, "missing"); !strings.Contains(ms, "Brief not read: file not found") || !strings.Contains(ms, `"warn"`) {
		t.Errorf("missing = %s", ms)
	}
	same(t, m, "other", `[]`)
	same(t, m, "none", `[]`)
	// the preview rows follow the HEADLINE row
	texts := j(m, "texts")
	if !strings.Contains(texts, `"Kettle ships the lid","# Title","body"`) {
		t.Errorf("the preview does not follow the headline: %s", texts)
	}
}

func TestB43PreviewReadsOnlyThroughReadTextFile(t *testing.T) {
	src := readFile(t, "main.js")
	if !strings.Contains(src, "readText(briefFile(") {
		t.Error("the preview does not read through readText(briefFile(...))")
	}
	for _, bad := range []string{"writeTextFile(", "exec(\"rm"} {
		if strings.Contains(src, bad) {
			t.Errorf("main.js holds %s", bad)
		}
	}
	rec := readFile(t, "RECIPE.md")
	if strings.Contains(rec, "shows its headline, not its first lines") || !strings.Contains(rec, "first 40 lines or 8 KiB") {
		t.Error("RECIPE.md does not describe the preview (L16 and the files the mod reads)")
	}
}

// F1 of the B43.3 blind check: a brief whose headline the wall hides ("(hidden)") is never read for a preview.
func TestB43HiddenHeadlineReadsNoFile(t *testing.T) {
	m := runJS(t, `
const shown = { rel: "a/b.md", headline: "Kettle ships the lid" };
const hid = { rel: "a/b.md", headline: rules.words.hidden };
out.shown = canPreview(rules, shown);
out.hidden = canPreview(rules, hid);
out.norel = canPreview(rules, { rel: "", headline: "x" });
out.none = canPreview(rules, undefined);
`)
	same(t, m, "shown", "true")
	same(t, m, "hidden", "false")
	same(t, m, "norel", "false")
	same(t, m, "none", "false")
	src := readFile(t, "main.js")
	if !strings.Contains(src, "!canPreview(this.rules, b)") {
		t.Error("wantPreview does not guard the read with canPreview")
	}
}
