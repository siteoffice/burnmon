package report

import (
	"regexp"
	"strings"
	"testing"
)

// cssRule returns the declarations of the first rule in the template whose selector is exactly sel.
func cssRule(t *testing.T, sel string) string {
	t.Helper()
	m := regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(sel) + `\{([^}]*)\}`).FindStringSubmatch(tpl)
	if m == nil {
		t.Fatalf("template.html has no rule for %q", sel)
	}
	return m[1]
}

// TestSessionsColumnsFollowTheirData: no column has a fixed width, "What it was" takes what is
// left and keeps 200 px, and the table has no minimum width that would force a horizontal
// scrollbar (UI standard rules 11 and 12). The drawn widths are measured in cmd\burnmon.
func TestSessionsColumnsFollowTheirData(t *testing.T) {
	if !strings.Contains(cssRule(t, "#t_sessions"), "table-layout:auto") {
		t.Error("#t_sessions does not size its columns by their data")
	}
	title := cssRule(t, "#t_sessions th:nth-child(2),#t_sessions td:nth-child(2)")
	if !strings.Contains(title, "width:100%") || !strings.Contains(title, "min-width:200px") {
		t.Errorf("column 2 (What it was) must take the free width and keep 200 px: %q", title)
	}
	if regexp.MustCompile(`#t_sessions [^{}]*nth-child\([^{}]*\{[^}]*[;{]width:\d+px`).MatchString(tpl) {
		t.Error("a Sessions column has a fixed width")
	}
	if strings.Contains(cssRule(t, "#t_sessions"), "min-width") {
		t.Error("#t_sessions has a min-width: it forces a horizontal scrollbar in a narrow window (rule 11)")
	}
}

// TestSessionsTableTextsShowInFullOnHover pins rule 12 for the cut texts of D10: the model pills
// are cut with an ellipsis and the cell carries the full list; the Findings cell carries its
// summary as a title.
func TestSessionsTableTextsShowInFullOnHover(t *testing.T) {
	if !strings.Contains(cssRule(t, "#t_sessions td:nth-child(4) .pill"), "text-overflow:ellipsis") {
		t.Error("the model pills are not shortened with an ellipsis")
	}
	if !strings.Contains(tpl, `cell.title = `) {
		t.Error("the Findings cell does not get its summary as a hover title")
	}
}

// TestSessionsNumberCellsCarryTheirFullValue pins L4 of the Mac leftovers lane: the cells Calls,
// Tokens, Per call and Cost show a shortened number (tok, money with 2 or 3 decimals), so each
// carries the full value as a hover title (UI standard rule 12). The title is unrounded where the
// cell rounds, so the hover says more than the cell.
func TestSessionsNumberCellsCarryTheirFullValue(t *testing.T) {
	for _, want := range []string{
		`'<td title="'+n(s.calls)+'">'+n(s.calls)`,
		`'<td title="'+n(s.tokens)+' tokens">'+tok(s.tokens)`,
		`'<td'+(noPrice ? '' : ' title="'+money(pickCall(s),6)+'"')+'>'`,
		`'<td'+(noPrice ? '' : ' title="'+money(pick(s),4)+'"')+'>'`,
	} {
		if !strings.Contains(tpl, want) {
			t.Errorf("the Sessions row has no number cell written as %s", want)
		}
	}
}

// TestFilterRowFieldsShareOneHeight pins D11: the "Search title" input was taller than the
// selects next to it.
func TestFilterRowFieldsShareOneHeight(t *testing.T) {
	rule := cssRule(t, "#sessions .controls select,#sessions .controls input[type=text]")
	if !regexp.MustCompile(`height:\d+px`).MatchString(rule) {
		t.Errorf("the filter row selects and text input have no common height: %q", rule)
	}
}

// TestSessionsWhatItWasKeepsRoomAtANarrowWindow pins D10 of the Mac retest: Owner and Client
// are hidden below 1100 px of window width, so the title keeps its room there.
func TestSessionsWhatItWasKeepsRoomAtANarrowWindow(t *testing.T) {
	if !regexp.MustCompile(`@media\(max-width:1100px\)\{[^}]*#t_sessions \.col-owner[^}]*display:none`).MatchString(tpl) {
		t.Error("Owner and Client are not hidden at 1100 px of window width and below")
	}
	if !regexp.MustCompile(`#t_sessions th,#t_sessions td\{[^}]*padding:7px 6px`).MatchString(tpl) {
		t.Error("the Sessions table has no tighter cell padding")
	}
}

// TestSessionsClientColumnShowsOnlyForARealClient: the client "unassigned" is what every session
// gets when no owner rule names a client, so it must not make the Client column (and its filter)
// show. The Owner and Client values of a column that is hidden stay in the Harness cell's title.
func TestSessionsClientColumnShowsOnlyForARealClient(t *testing.T) {
	if !strings.Contains(tpl, `var hasClient = (D.sessions||[]).some(function(s){ return !!s.client && s.client !== 'unassigned'; });`) {
		t.Error("hasClient counts the client 'unassigned' as a client")
	}
	if !strings.Contains(tpl, `' / Owner: '+esc(s.owner)`) || !strings.Contains(tpl, `' / Client: '+esc(s.client)`) {
		t.Error("the Harness cell title does not carry Owner and Client, so a hidden column loses them")
	}
}

// TestSessionsUICheckHookExists: tools\uicheck\check_w9.go shows its fixture through this hook,
// because D is private to the page script.
func TestSessionsUICheckHookExists(t *testing.T) {
	if !strings.Contains(tpl, "window.__bmSetSessions = function(list, insights)") {
		t.Error("the page has no window.__bmSetSessions hook for the w9 uicheck case")
	}
}
