package statewords

// Run B40, design views info: Files, Skills, Rules, Machine and Pass on the full view layout v2 and the compact
// panels of run B39. The mods run their pure functions in node; the drawing is checked by source because gpui-kit
// needs Herdr.

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

var infoMods = []string{"znd-files", "skills", "rules", "machine", "hub-pass"}

// rowFuncs names, per mod, the source span of its list row drawing.
var rowSpans = map[string][2]string{
	"skills":    {"  renderRow(skill, index, selIndex) {", "  // renderDetail"},
	"rules":     {"  renderRow(rule, sel) {", "  // renderDetail"},
	"machine":   {"  renderChecks(checks, sel) {", "  // renderLanes"},
	"znd-files": {"  renderOutputs(st, now) {", "  // renderPath"},
	"hub-pass":  {"  renderBriefs(doc, chips, now) {", "  // renderDeadlines"},
}

func TestInfoListColumnIs232300And360AtTheThreeWidths(t *testing.T) {
	var parsed struct {
		Layout any `json:"layout"`
	}
	if err := json.Unmarshal(appFile(t, "tokens/znd.json"), &parsed); err != nil {
		t.Fatal(err)
	}
	lay, _ := json.Marshal(parsed.Layout)
	for _, m := range infoMods {
		var px []float64
		nodeJSON(t, []string{modFunc(t, m, "listColumnPx")}, `[1152, 1536, 1920].map((w) => listColumnPx(`+string(lay)+`, w))`, &px)
		if len(px) != 3 || px[0] != 232 || px[1] != 300 || px[2] != 360 {
			t.Errorf("%s: %v", m, px)
		}
	}
}

func TestInfoFullLayoutKeepsTheListAtEveryWidth(t *testing.T) {
	for _, m := range infoMods {
		fn := modFunc(t, m, "fullLayout")
		for _, need := range []string{".w(parts.listPx).flex_none()", `"-detail").flex_1().min_w(0)`, `"-body").flex_1().min_h(0)`, "moreBelow(parts.listScroll"} {
			if !strings.Contains(fn, need) {
				t.Errorf("%s fullLayout lacks %s", m, need)
			}
		}
		for _, bad := range []string{".hidden()", "display_none"} {
			if strings.Contains(fn, bad) {
				t.Errorf("%s fullLayout hides something: %s", m, bad)
			}
		}
		src := modSource(t, m)
		if !strings.Contains(src, "listPx: listColumnPx(this.base.layout, logicalWidth(") {
			t.Errorf("%s does not read the list width from the token file", m)
		}
	}
}

func TestInfoFirstSelectionIsTheSameInEveryViewMod(t *testing.T) {
	for _, m := range infoMods {
		var o struct {
			Keep, Drop, Empty, None string
		}
		js := []string{modFunc(t, m, "firstSelection")}
		nodeJSON(t, js, `({ Keep: firstSelection(["a","b"], "b"), Drop: firstSelection(["a","b"], "z"), Empty: firstSelection([], "z"), None: firstSelection(["a"], "") })`, &o)
		if o.Keep != "b" || o.Drop != "a" || o.Empty != "" || o.None != "a" {
			t.Errorf("%s: %+v", m, o)
		}
		if modFunc(t, m, "firstSelection") != modFunc(t, "run", "firstSelection") {
			t.Errorf("%s: firstSelection is not byte-equal to the copy in run", m)
		}
	}
}

// Each view picks a first row when rows exist, so the detail never says "No ... selected".
func TestInfoEveryViewSelectsAFirstRow(t *testing.T) {
	want := map[string][2]string{
		"skills":    {"  renderFull(cx) {", "  renderFoot"},
		"rules":     {"  renderFull(cx) {", "  renderFoot"},
		"machine":   {"  renderFull(cx) {", "  column(headText"},
		"znd-files": {"  render(cx) {", "  renderNoTokens"},
		"hub-pass":  {"  render(cx) {", "  renderNoTokens"},
	}
	for m, span := range want {
		body := between(modSource(t, m), span[0], span[1])
		if !strings.Contains(body, "firstSelection(") && !strings.Contains(body, "firstListedSelection(") && !strings.Contains(body, "firstBrief(") {
			t.Errorf("%s does not pick a first selection", m)
		}
	}
}

func TestInfoEmptySentencesWordForWord(t *testing.T) {
	want := map[string]string{
		"znd-files": "No outputs in 24 h",
		"skills":    "No skills found",
		"rules":     "No rules found",
		"machine":   "All checks ok",
		"hub-pass":  "Nothing new since the last pass",
	}
	for m, sentence := range want {
		var r struct {
			ViewWords map[string]string `json:"view_words"`
			Words     map[string]string `json:"words"`
		}
		if err := json.Unmarshal(appFile(t, "mods/"+m+"/rules.json"), &r); err != nil {
			t.Fatal(err)
		}
		if r.ViewWords["empty"] != sentence {
			t.Errorf("%s view_words.empty = %q, want %q", m, r.ViewWords["empty"], sentence)
		}
		if !strings.Contains(modSource(t, m), "view_words.empty") {
			t.Errorf("%s never draws view_words.empty", m)
		}
	}
	// The old help text stays as a second, muted line where it says what to do (chosen by lane A, for the gate).
	for _, m := range []string{"znd-files", "skills", "rules"} {
		var r struct {
			Words map[string]string `json:"words"`
		}
		if err := json.Unmarshal(appFile(t, "mods/"+m+"/rules.json"), &r); err != nil {
			t.Fatal(err)
		}
		if strings.TrimSpace(r.Words["empty_help"]) == "" {
			t.Errorf("%s lost the help line of its empty state", m)
		}
	}
}

func TestInfoEveryModHasTheFiveStateWords(t *testing.T) {
	for _, m := range infoMods {
		var r struct {
			ViewWords map[string]string `json:"view_words"`
		}
		if err := json.Unmarshal(appFile(t, "mods/"+m+"/rules.json"), &r); err != nil {
			t.Fatal(err)
		}
		for _, k := range []string{"loading", "partial", "error", "error_todo", "empty"} {
			if strings.TrimSpace(r.ViewWords[k]) == "" {
				t.Errorf("%s view_words lacks %s", m, k)
			}
		}
		if !strings.Contains(r.ViewWords["loading"], "{source}") {
			t.Errorf("%s loading must name its source: %q", m, r.ViewWords["loading"])
		}
	}
}

// A secret file shows "not shown" in the detail, not its first lines.
func TestFilesSecretDetailSaysNotShown(t *testing.T) {
	var text string
	nodeJSON(t, modJS(t, "znd-files", "previewText", "fill"), `previewText(rules, { lines: [], reason: "secret file" })`, &text)
	if text != "not shown" {
		t.Errorf("secret detail %q", text)
	}
	nodeJSON(t, modJS(t, "znd-files", "previewText", "fill"), `previewText(rules, { lines: ["a","b"] })`, &text)
	if text != "a\nb" {
		t.Errorf("plain detail %q", text)
	}
}

// Files: the outputs of 24 h lead and the project files sit behind a filter chip; the foot has Open and Open folder.
func TestFilesOutputsFirstProjectFilesBehindAFilter(t *testing.T) {
	src := modSource(t, "znd-files")
	full := between(src, "  renderFull(cx, roots) {", "  column(cols) {")
	for _, need := range []string{"files-filter", "this.showFiles", "files-open-folder", "w.open_folder"} {
		if !strings.Contains(full, need) {
			t.Errorf("files full view lacks %s", need)
		}
	}
	var r struct {
		Words map[string]string `json:"words"`
	}
	if err := json.Unmarshal(appFile(t, "mods/znd-files/rules.json"), &r); err != nil {
		t.Fatal(err)
	}
	if r.Words["open_folder"] != "Open folder" || r.Words["open"] != "Open" {
		t.Errorf("foot words %q %q", r.Words["open"], r.Words["open_folder"])
	}
}

var wRe = regexp.MustCompile(`\.w\((\d+)\)`)

// Each list row: the state or verdict word first in a cell that does not shrink, the title flex_1 min_w(0) truncate in
// the condensed font, and no fixed cell besides the word cell and one short cell.
func TestInfoListRowsHaveWordFirstAndOneShortCell(t *testing.T) {
	for m, span := range rowSpans {
		body := between(modSource(t, m), span[0], span[1])
		if body == "" {
			t.Fatalf("%s: row span not found", m)
		}
		if !strings.Contains(body, ".flex_1().min_w(0)") || !strings.Contains(body, "truncate()") {
			t.Errorf("%s: the title is not flex_1 min_w(0) truncate", m)
		}
		if !strings.Contains(body, "this.cond(") {
			t.Errorf("%s: the title is not in the condensed font", m)
		}
		// The first fixed cell is the word cell: it comes before the title and does not shrink.
		first := wRe.FindStringSubmatchIndex(body)
		if first == nil || !strings.Contains(body[first[0]:first[0]+60], ".flex_none()") {
			t.Errorf("%s: no fixed word cell that does not shrink", m)
		}
		title := strings.Index(body, ".flex_1().min_w(0)")
		if first != nil && title >= 0 && first[0] > title {
			t.Errorf("%s: the word cell must come before the title", m)
		}
		cells := wRe.FindAllStringSubmatch(body, -1)
		if len(cells) > 3 {
			t.Errorf("%s: %d fixed cells in a row, want the word cell, one short cell and at most one bar", m, len(cells))
		}
		for i, c := range cells {
			n, _ := strconv.Atoi(c[1])
			if i == 0 && (n < 72 || n > 104) {
				t.Errorf("%s: word cell %d px", m, n)
			}
			if i > 0 && n > 56 && m != "machine" {
				t.Errorf("%s: short cell %d px is wider than 56", m, n)
			}
		}
	}
}

func TestInfoListRowsDoNotCarryTheOldWideCells(t *testing.T) {
	bad := map[string][]string{
		"skills":    {".w(150)", ".w(110)", "skill.sessions_window", "skill.source)"},
		"rules":     {".w(130)", ".w(150)", "rule.kind", "catchesText(r, rule)"},
		"machine":   {".w(110).flex_none().truncate().tooltip(lineText"},
		"znd-files": {".w(140)", ".w(100)"},
		"hub-pass":  {".w(90)", ".w(80)", ".w(120)"},
	}
	for m, list := range bad {
		body := between(modSource(t, m), rowSpans[m][0], rowSpans[m][1])
		for _, b := range list {
			if strings.Contains(body, b) {
				t.Errorf("%s list row still has %s", m, b)
			}
		}
	}
	lanes := between(modSource(t, "machine"), "  renderLanes(m, sel) {", "  // renderDetail")
	for _, b := range []string{".w(120).flex_none()", ".w(110).flex_none()", "r.bar.w + 60", "r.bar.w + 70"} {
		if strings.Contains(lanes, b) {
			t.Errorf("machine lane row still has %s", b)
		}
	}
}

// The detail carries what left the row.
func TestInfoDetailsCarryWhatLeftTheRow(t *testing.T) {
	var labels []string
	nodeJSON(t, modJS(t, "skills", "fill", "verdictWord", "verdictMark", "verdictToken", "displayName", "tokensText", "detailLines"),
		`detailLines(rules, { id: "s", source: "user", path: "C:\\x", desc: "d", est_tokens: 5, desc_bytes: 20, verdict: "in use", calls_window: 3, sessions_window: 2, calls_total: 9 }, { window_days: 30 }).map((l) => l[0])`, &labels)
	for _, want := range []string{"SOURCE", "PATH", "COST", "USE", "ALL TIME"} {
		if !strings.Contains(strings.Join(labels, ","), want) {
			t.Errorf("skills detail lacks %s: %v", want, labels)
		}
	}
	var files []string
	nodeJSON(t, modJS(t, "znd-files", "overviewRows", "fmtAge", "fmtExact", "fmtSize", "ageSec", "pad2"),
		`overviewRows(rules, { kind: "output", name: "a.md", path: "C:\\p\\a.md", folder: "p", agent: "x", calls: 2, at: "2026-12-11T10:00:00Z", size: 5 }, Date.now()).map((l) => l[0])`, &files)
	if !strings.Contains(strings.Join(files, ","), "FOLDER") {
		t.Errorf("files detail lacks the folder: %v", files)
	}
}

// Machine: a short bar where the value is measured; the foot has Copy fix next to Show fix and Show stop.
func TestMachineListHasTheBarAndCopyFix(t *testing.T) {
	src := modSource(t, "machine")
	checks := between(src, "  renderChecks(checks, sel) {", "  // renderLanes")
	if !strings.Contains(checks, "shortValue(") || strings.Contains(checks, "this.bar(") {
		t.Error("machine check rows hold the value text and not the bar (the bar sits in the detail)")
	}
	full := between(src, "  renderFull(cx) {", "  column(headText")
	for _, need := range []string{"machine-copy-fix", "w.copy_fix", "write_to_clipboard"} {
		if !strings.Contains(full, need) && !strings.Contains(src, need) {
			t.Errorf("machine foot lacks %s", need)
		}
	}
	var ok, no bool
	nodeJSON(t, modJS(t, "machine", "allOk"), `allOk([{verdict:"ok"},{verdict:"ok"}], [])`, &ok)
	nodeJSON(t, modJS(t, "machine", "allOk"), `allOk([{verdict:"ok"},{verdict:"watch"}], [])`, &no)
	if !ok || no {
		t.Errorf("allOk: ok=%v watch=%v", ok, no)
	}
}

// Pass: the list holds project, word and age; the foot says Open in viewer; the deadlines section keeps its own layout.
func TestPassListAndFoot(t *testing.T) {
	var r struct {
		Words map[string]string `json:"words"`
	}
	if err := json.Unmarshal(appFile(t, "mods/hub-pass/rules.json"), &r); err != nil {
		t.Fatal(err)
	}
	if r.Words["open_brief"] != "Open in viewer" {
		t.Errorf("foot word %q", r.Words["open_brief"])
	}
	dl := between(modSource(t, "hub-pass"), "  renderDeadlines(doc, sh, now) {", "  // renderDetail")
	for _, need := range []string{`"hub-deadlines").h(r.deadlines_px)`, "overflow_y_scrollbar", "ds.footer"} {
		if !strings.Contains(dl, need) {
			t.Errorf("the deadlines section lost %s", need)
		}
	}
}

// The compact panels: state word plus mark in a cell that does not shrink, the hint on one line, no cut count or time.
func TestInfoCompactCellsAreNotCut(t *testing.T) {
	spans := map[string][2]string{
		"skills":    {"  renderCompact(cx) {", "  // renderFull"},
		"rules":     {"  renderCompact(cx) {", "  // renderFull"},
		"machine":   {"  renderCompact(cx) {", "  // renderFull"},
		"znd-files": {"  renderCompact(cx) {", "  // renderFull"},
		"hub-pass":  {"  renderCompact(cx, chips, sh) {", "  // renderFull"},
	}
	for m, span := range spans {
		body := between(modSource(t, m), span[0], span[1])
		if body == "" {
			t.Fatalf("%s: compact span not found", m)
		}
		if !strings.Contains(body, "w.foot_compact") {
			t.Errorf("%s compact lacks the hint", m)
		}
		// no flex_none cell that is also truncated: that is a cut state word, count or time
		if regexp.MustCompile(`flex_none\(\)\.truncate\(\)\.tooltip\((rule|skill|compactCheck|row|p)\.`).MatchString(body) {
			t.Errorf("%s compact truncates a state word, count or time", m)
		}
	}
	var r struct {
		Words map[string]string `json:"words"`
	}
	for _, m := range infoMods {
		if err := json.Unmarshal(appFile(t, "mods/"+m+"/rules.json"), &r); err != nil {
			t.Fatal(err)
		}
		if r.Words["foot_compact"] != "Press again: full view" {
			t.Errorf("%s compact hint %q", m, r.Words["foot_compact"])
		}
	}
}
