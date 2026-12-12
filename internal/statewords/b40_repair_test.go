package statewords

// Run B40, turn B40.4: the repairs of the blind check findings F1 to F8 (2026-12-11_design-views-info_blind_check.md).

import (
	"strings"
	"testing"
)

// F1: the Machine list row holds the value against its limit as text; the bar sits in the detail.
func TestMachineRowCarriesTheValueAgainstItsLimit(t *testing.T) {
	var out struct {
		Over, Under, State, Missing string
	}
	nodeJSON(t, modJS(t, "machine", "numText", "verdictWord", "verdictToken", "barModel", "shortValue"),
		`(() => {
  const lw = rules.lower_worse[0];
  const nl = rules.no_line[0];
  const hi = "W1";
  return {
    Over: shortValue(rules, { id: hi, verdict: "watch", value: 12.7, threshold_watch: 5, threshold_critical: 7 }),
    Under: shortValue(rules, { id: lw, verdict: "watch", value: 3, threshold_watch: 4, threshold_critical: 2 }),
    State: shortValue(rules, { id: nl, verdict: "ok", value: 0, threshold_watch: 0, threshold_critical: 0 }),
    Missing: shortValue(rules, { id: hi, verdict: "not measured", value: 0 }),
  };
})()`, &out)
	if out.Over != "12.7/7" || out.Under != "3/4" || out.State != "-" || out.Missing != "-" {
		t.Errorf("short values %+v", out)
	}
	src := modSource(t, "machine")
	checks := between(src, "  renderChecks(checks, sel) {", "  // renderLanes")
	if !strings.Contains(checks, "shortValue(") {
		t.Error("the check row lacks the value cell")
	}
	lanes := between(src, "  renderLanes(m, sel) {", "  // renderDetail")
	if !strings.Contains(lanes, "coresText(l.cpu_cores)") {
		t.Error("the lane row lacks the cores cell")
	}
	detail := between(src, "  renderDetail(check, lane, m) {", "\n}\n")
	if !strings.Contains(detail, "barModel(r, check)") {
		t.Error("the check detail lacks the bar")
	}
}

// F3: loading and error words are drawn in the three znd panels, the error with its reason and its to-do.
func TestInfoNoticesDrawLoadingAndError(t *testing.T) {
	type notice struct{ Head, Tail string }
	for _, m := range []string{"skills", "rules", "machine"} {
		var n struct{ Load, Exit, Missing notice }
		expr := `({ Load: noticeOf(rules, null), Exit: noticeOf(rules, { doc: { skills: [1], rules: [1] }, err: "znd stopped with exit 1: boom" }), Missing: noticeOf(rules, { doc: null, err: rules.words.no_znd + ": cannot find" }) })`
		if m == "machine" {
			expr = `({ Load: noticeOf(rules, null), Exit: noticeOf(rules, { quick: { doc: null, err: "znd stopped with exit 1: boom" } }), Missing: noticeOf(rules, { quick: { doc: null, err: rules.words.no_znd + ": cannot find" } }) })`
		}
		nodeJSON(t, modJS(t, m, "fill", "noticeOf"), expr, &n)
		if !strings.HasPrefix(n.Load.Head, "reading znd ") {
			t.Errorf("%s loading head %q", m, n.Load.Head)
		}
		if !strings.HasSuffix(n.Exit.Head, " not read") || !strings.Contains(n.Exit.Tail, "boom") || strings.Contains(n.Exit.Tail, "Install znd") {
			t.Errorf("%s exit notice %+v", m, n.Exit)
		}
		if !strings.Contains(n.Missing.Tail, "cannot find") || !strings.Contains(n.Missing.Tail, "Install znd from the catalog, then press Refresh") {
			t.Errorf("%s missing notice %+v", m, n.Missing)
		}
	}
	// Files and Pass draw their loading word from view_words, not from the old "reading" word.
	for _, m := range []string{"znd-files", "hub-pass"} {
		if !strings.Contains(modSource(t, m), "view_words.loading") {
			t.Errorf("%s never draws view_words.loading", m)
		}
		if !strings.Contains(modSource(t, m), "view_words.error") {
			t.Errorf("%s never draws view_words.error", m)
		}
	}
}

// F4: Files picks a first row also when no output is listed and the project files show; Pass picks the first brief.
func TestFilesFirstSelectionRunsForBothLists(t *testing.T) {
	var o struct {
		FromOutput, FromEntry, None string
	}
	nodeJSON(t, modJS(t, "znd-files", "fill", "firstSelection", "outputRow", "entryRow", "selOfOutput", "selOfEntry", "firstListedSelection", "kindWord", "fmtAge", "fmtExact", "ageSec", "pad2", "lastPart", "kindMark", "kindToken", "fmtSize"),
		`(() => {
  const now = Date.parse("2026-12-11T12:00:00Z");
  const outs = [{ name: "a.md", path: "C:\\p\\a.md", dir: "C:\\p", kind: "written", at: "2026-12-11T11:00:00Z", agent: "x", calls: 1, exists: true }];
  const doc = { entries: [{ name: "b.md", path: "C:\\p\\b.md", type: "file", size: 5, mtime: "2026-12-10T11:00:00Z" }] };
  const a = firstListedSelection(rules, outs, doc, "C:\\p", true, now);
  const b = firstListedSelection(rules, [], doc, "C:\\p", true, now);
  const c = firstListedSelection(rules, [], doc, "C:\\p", false, now);
  return { FromOutput: a && a.kind + ":" + a.name, FromEntry: b && b.kind + ":" + b.name, None: c === null ? "null" : "set" };
})()`, &o)
	if o.FromOutput != "output:a.md" || o.FromEntry != "entry:b.md" || o.None != "null" {
		t.Errorf("first selection %+v", o)
	}
	src := between(modSource(t, "znd-files"), "  render(cx) {", "  renderNoTokens")
	if !strings.Contains(src, "firstListedSelection(") {
		t.Error("render does not call firstListedSelection")
	}
}

// F4: Pass picks the first brief through one function a test can run.
func TestPassFirstBriefSelection(t *testing.T) {
	var o struct{ Kind, Key, Empty string }
	nodeJSON(t, modJS(t, "hub-pass", "briefKey", "briefRows", "firstSelection", "firstBrief"),
		`(() => {
  const root = { has_hub: true, new: [{ project: "p", file: "a.md", date: "2026-12-10", headline: "h", rel: "r" }], changed: [] };
  const s = firstBrief(rules, root, null);
  const e = firstBrief(rules, { has_hub: true, new: [], changed: [] }, null);
  return { Kind: s.kind, Key: s.key, Empty: e === null ? "null" : "set" };
})()`, &o)
	if o.Kind != "brief" || o.Key != "p|a.md|new" || o.Empty != "null" {
		t.Errorf("first brief %+v", o)
	}
}

// F5: the two widest state words get a 104 px cell.
func TestStateWordCellsAreWideEnough(t *testing.T) {
	for _, c := range []struct{ mod, from, to string }{
		{"rules", "  renderRow(rule, sel) {", "  // renderDetail"},
		{"machine", "  renderChecks(checks, sel) {", "  // renderLanes"},
	} {
		body := between(modSource(t, c.mod), c.from, c.to)
		if !strings.Contains(body, ".w(104).flex_none()") {
			t.Errorf("%s state word cell is not 104 px", c.mod)
		}
	}
}

// F7: one word for the Files filter, with a selected look.
func TestFilesFilterHasOneWord(t *testing.T) {
	src := modSource(t, "znd-files")
	if strings.Contains(src, "w.hide_files") {
		t.Error("the Files filter still flips its word")
	}
}

// F8: the row hover joins only the parts that are set.
func TestFilesRowHoverJoinsSetParts(t *testing.T) {
	var s string
	nodeJSON(t, modJS(t, "znd-files", "hoverText"), `hoverText(["C:\\p\\a.md", "", ""])+"|"+hoverText(["a", "p", "x"])`, &s)
	if s != "C:\\p\\a.md|a | p | x" {
		t.Errorf("hover %q", s)
	}
}
