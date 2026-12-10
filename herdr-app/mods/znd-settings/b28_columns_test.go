package zndsettings

// Run B28, scope step 1: each value column of the Settings page is as wide as the widest label any row
// puts in that column, plus the button padding, rounded up to the grid. The hint column starts one grid
// gap after the last value column. node runs the real pure function columnWidths of main.js on the real
// settings table of the Go registry (the labels come from internal\settings, only "Pick in Theme" comes
// from rules.json); the tests skip when node is missing. The text width is a measure, not a font
// reading: 0.6 times the font size per character (chosen by lane A, for the gate).

import (
	"encoding/json"
	"math"
	"os/exec"
	"strings"
	"testing"
	"unicode/utf8"

	"burnmon/internal/settings"
	"burnmon/internal/testexec"
)

type b28Rules struct {
	ValueColPx  int     `json:"value_col_px"`
	LabelCharPx float64 `json:"label_char_px"`
	PadPx       int     `json:"pad_px"`
	FocusRingPx int     `json:"focus_ring_px"`
	GridPx     int     `json:"grid_px"`
	ColumnGapPx int     `json:"column_gap_px"`
	PickInTheme string  `json:"pick_in_theme"`
	FontPx      int     `json:"font_px"`
}

type b28Widths struct {
	Cols   []int `json:"cols"`
	GroupW int   `json:"group_w"`
}

func b28Run(t *testing.T) (b28Rules, b28Widths) {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	var r b28Rules
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatal(err)
	}
	table, err := json.Marshal(settings.Table())
	if err != nil {
		t.Fatal(err)
	}
	src := readFile(t, "main.js")
	i := strings.Index(src, "function columnWidths(")
	if i < 0 {
		t.Fatal(`main.js has no "function columnWidths("`)
	}
	j := strings.Index(src[i:], "\n}\n")
	if j < 0 {
		t.Fatal("main.js has no end of columnWidths")
	}
	js := `const rules = JSON.parse(require("fs").readFileSync("rules.json", "utf8"));
` + src[i:i+j] + "\n}\n" + `
console.log(JSON.stringify(columnWidths(rules, ` + string(table) + `)));`
	out, err := testexec.Command(node, "-e", js).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, out)
	}
	line := strings.TrimSpace(string(out))
	if k := strings.LastIndex(line, "\n"); k >= 0 {
		line = line[k+1:]
	}
	var w b28Widths
	if err := json.Unmarshal([]byte(line), &w); err != nil {
		t.Fatalf("node output %q: %v", out, err)
	}
	return r, w
}

// need is the width a label asks for: its characters at the measure, plus the padding on both sides,
// rounded up to the grid. A focused button draws a ring (border_2) inside its fixed width on both sides,
// so the ring counts too (blind check F1 of run B28).
func b28Need(r b28Rules, label string) int {
	w := math.Ceil(float64(utf8.RuneCountInString(label))*r.LabelCharPx) + float64(2*r.PadPx) + float64(2*r.FocusRingPx)
	return int(math.Ceil(w/float64(r.GridPx))) * r.GridPx
}

func TestB28MeasureMatchesTheFontSize(t *testing.T) {
	var r b28Rules
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatal(err)
	}
	if r.FontPx != 12 || r.LabelCharPx < 0.6*float64(r.FontPx) || r.PadPx != 10 || r.FocusRingPx != 2 || r.GridPx != 8 || r.ColumnGapPx != 8 {
		t.Errorf("rules.json measure: %+v, want font_px 12, label_char_px >= 7.2, pad_px 10, grid_px 8, column_gap_px 8", r)
	}
}

func TestB28EveryLabelFitsItsColumn(t *testing.T) {
	r, w := b28Run(t)
	rows := settings.Table()
	most := 0
	for _, s := range rows {
		if len(s.Values) > most {
			most = len(s.Values)
		}
	}
	if len(w.Cols) != most {
		t.Fatalf("columns %v, want %d (the most values of one row)", w.Cols, most)
	}
	for _, s := range rows {
		for i, v := range s.Values {
			if need := b28Need(r, v.Label); w.Cols[i] < need {
				t.Errorf("%s: label %q needs %d px, column %d is %d px", s.Key, v.Label, need, i, w.Cols[i])
			}
		}
		if len(s.Values) == 0 {
			if need := b28Need(r, r.PickInTheme); w.Cols[0] < need {
				t.Errorf("%s: %q needs %d px, column 0 is %d px", s.Key, r.PickInTheme, need, w.Cols[0])
			}
		}
	}
	for i, c := range w.Cols {
		if c%r.GridPx != 0 || c < r.ValueColPx {
			t.Errorf("column %d is %d px: want a multiple of %d and at least %d", i, c, r.GridPx, r.ValueColPx)
		}
	}
}

// The three labels Wilco saw cut, in their own columns.
func TestB28TheCutLabelsNowFit(t *testing.T) {
	r, w := b28Run(t)
	for label, col := range map[string]int{"Read Foreman": 1, "Follow the clock": 0, "Git and GitHub": 2} {
		if need := b28Need(r, label); w.Cols[col] < need {
			t.Errorf("%q needs %d px, column %d is %d px", label, need, col, w.Cols[col])
		}
	}
}

// The hint starts one grid gap after the last value column: the group is the columns plus the gaps.
func TestB28HintStartsOneGapAfterTheLastColumn(t *testing.T) {
	r, w := b28Run(t)
	sum := 0
	for _, c := range w.Cols {
		sum += c
	}
	sum += (len(w.Cols) - 1) * r.ColumnGapPx
	if w.GroupW != sum {
		t.Errorf("group width %d, want the columns %v plus %d px gaps = %d", w.GroupW, w.Cols, r.ColumnGapPx, sum)
	}
	src := readFile(t, "main.js")
	for _, need := range []string{
		"const buttons = h_flex().w(cw.group_w).flex_none().gap(8);", // the row gap before the hint is the same grid gap
		"columnWidths(r, rep.settings)",
		"cols[i]", // a value button takes the width of its column
	} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	if strings.Contains(src, ".w(this.rules.value_col_px)") {
		t.Error("a value button still has the one fixed column width")
	}
}

// The version line scrolls horizontally inside its own row (rule 11) and no longer cuts its text.
func TestB28VersionLineScrollsInItsRow(t *testing.T) {
	src := readFile(t, "main.js")
	i := strings.Index(src, `id("version-line")`)
	if i < 0 {
		t.Fatal("no version-line row")
	}
	line := src[i : i+strings.Index(src[i:], "\n")]
	if !strings.Contains(line, "overflow_x_scrollbar()") {
		t.Errorf("the version line does not scroll: %s", line)
	}
	if strings.Contains(line, "truncate()") {
		t.Errorf("the version line still cuts its text: %s", line)
	}
	if !strings.Contains(line, "whitespace_nowrap()") {
		t.Errorf("the version text can still wrap: %s", line)
	}
}
