//go:build windows || darwin

package main

import (
	"burnmon/internal/testexec"
	"encoding/json"
	"os/exec"
	"regexp"
	"strings"
	"testing"

	"burnmon/internal/sections"
	"burnmon/internal/timefmt"
)

// nodeRun runs a script in node, or skips the test when node is not installed.
func nodeRun(t *testing.T, js string) string {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	b, err := testexec.Command(node, "-e", js).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, b)
	}
	return strings.TrimSpace(string(b))
}

const nodeStubs = `
function esc(x){ return String(x).replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/"/g,'&quot;'); }
function fmtTokens(n){ return String(n); }
function fmtCost(n){ return 'EUR ' + (n || 0).toFixed(2); }
var secState = { plain:false };
var secReading = { age_seconds:0 };
function ctlAgentFor(){ return null; }
function ctlChips(){ return ''; }
function ctlLines(){ return ''; }
function secCostLine(){ return ''; }
var SES_STATE_WORD = {working:'working', your_turn:'your turn', blocked:'blocked', ended:'ended'};
var AGENT_EST_TIP = 'This tool does not report its process';
`

// D-S1: one list in the section "Sessions, last 30 min". The Sessions pane, the
// Recent unattended runs pane and the bars under the chart are gone.
func TestOneSessionsList(t *testing.T) {
	page := idlePage()
	for _, gone := range []string{`id="sessionCards"`, "function secBodySessions(", "function secBodyRecentUnattended(",
		"function renderSessionCards(", "var SEC_ORDER = ['waits','outcomes','burn','git','agents_map','sessions'",
		`data-sec="recent_unattended"`, "recent_unattended_hours", "No sessions running"} {
		if strings.Contains(page, gone) {
			t.Errorf("page still has %q", gone)
		}
	}
	for _, want := range []string{`id="sessionsList"`, `data-part="sessions_list"`, "function sesListHTML(", "function renderSessionsList(",
		"var SEC_ORDER = ['waits','outcomes','burn','git','agents_map'];"} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	// The list sits after the chart and its legend, before the vendor strip.
	c, l, v := strings.Index(page, `class="burnlegend" id="burnLegend"`), strings.Index(page, `id="sessionsList"`), strings.Index(page, `id="vendorStripPanel"`)
	if !(c > 0 && c < l && l < v) {
		t.Errorf("order in the page: legend %d, list %d, vendor strip %d", c, l, v)
	}
}

func listJS(t *testing.T, rows string) string {
	t.Helper()
	return nodeStubs + "\n" + idleFn(t, "secDur") + "\n" + idleFn(t, "secDurExact") + "\n" + idleFn(t, "secBase") + "\n" + idleFn(t, "sesListHTML") +
		"\nconsole.log(sesListHTML(" + rows + ", false));"
}

// D-S3 and A2: columns state with its time, project, kind, model, turns, tokens
// and price. A model with no rate reads "no price", never 0.00.
func TestSessionsListColumns(t *testing.T) {
	rows := `[{vendor:'anthropic',session_id:'a',project:'burnmon',model:'claude-sonnet-5',kind:'interactive',state:'running',last_turn:new Date(Date.now()-90000).toISOString(),turns:4,tokens:1234,cost_usd:1.5,no_price:false,subagents:2},
 {vendor:'anthropic',session_id:'b',project:'demo',model:'claude-haiku-9-9',kind:'unattended',state:'ended',last_turn:new Date(Date.now()-1200000).toISOString(),turns:2,tokens:99,cost_usd:0,no_price:true,subagents:0}]`
	html := nodeRun(t, listJS(t, rows))
	for _, want := range []string{"<th", ">State<", ">Project<", ">Kind<", ">Model<", ">Turns<", ">Tokens<", "API price equiv.",
		"working", "1 min", "interactive", "unattended", "claude-sonnet-5", "EUR 1.50", "no price", "ended", "20 min"} {
		if !strings.Contains(html, want) {
			t.Errorf("list html lacks %q:\n%s", want, html)
		}
	}
	if strings.Count(html, ">no price<") != 1 || strings.Contains(html, "EUR 0.00") {
		t.Errorf("an unpriced row must read no price, once, and never EUR 0.00:\n%s", html)
	}
	if !strings.Contains(html, "2 subagents") {
		t.Errorf("the parent row says how many subagents it includes on hover:\n%s", html)
	}
	if nodeRun(t, nodeStubs+"\n"+idleFn(t, "secDur")+"\n"+idleFn(t, "secDurExact")+"\n"+idleFn(t, "secBase")+"\n"+idleFn(t, "sesListHTML")+"\nconsole.log(sesListHTML([], false));") == "" {
		t.Error("an empty list says so")
	}
}

// D-S5: the Layout tab lists the panes that exist, with the names of the screen.
// The page's own pane list is the fallback before the first payload; it must be
// the list of sections.Panes, and each pane must have its elements.
func TestLayoutRowsMatchPanes(t *testing.T) {
	page := idlePage()
	start := strings.Index(page, "var PCT_PANES = [")
	end := strings.Index(page[start:], "];")
	block := page[start : start+end]
	re := regexp.MustCompile(`\{ id:'([a-z_0-9]+)', label:'([^']+)', section:'([a-z_0-9]+)', parts:\[([^\]]*)\] \}`)
	m := re.FindAllStringSubmatch(block, -1)
	if len(m) != len(sections.Panes) {
		t.Fatalf("page lists %d panes, sections.Panes has %d", len(m), len(sections.Panes))
	}
	for i, p := range sections.Panes {
		if m[i][1] != p.ID || m[i][2] != p.Label || m[i][3] != p.Section {
			t.Errorf("pane %d: page %v, Go %+v", i, m[i][1:4], p)
		}
		parts := strings.ReplaceAll(strings.ReplaceAll(m[i][4], "'", ""), " ", "")
		if parts != strings.Join(p.Parts, ",") {
			t.Errorf("pane %s parts: page %q, Go %q", p.ID, parts, strings.Join(p.Parts, ","))
		}
	}
	// Each pane has an entry in pctPaneEls, the map of the elements it draws.
	fn := pageFuncBody(t, "pctPaneEls")
	for _, p := range sections.Panes {
		if !strings.Contains(fn, p.ID+":") {
			t.Errorf("pctPaneEls has no entry for pane %s", p.ID)
		}
	}
	for _, key := range regexp.MustCompile(`\b([a-z_0-9]+): \[\[`).FindAllStringSubmatch(fn, -1) {
		if _, ok := sections.PaneNames[key[1]]; !ok {
			t.Errorf("pctPaneEls draws %q, which is no pane", key[1])
		}
	}
}

// D-P1: the same names in the gear and on the screen.
func TestPaneWordsOnPage(t *testing.T) {
	page := idlePage()
	for id, name := range sections.PaneNames {
		if !strings.Contains(page, "id:'"+id+"', label:'"+name+"'") {
			t.Errorf("page fallback lacks pane %s named %q", id, name)
		}
	}
	line := regexp.MustCompile(`var PCT_SECTION_LABEL = \{([^}]*)\}`).FindStringSubmatch(page)
	if line == nil {
		t.Fatal("no PCT_SECTION_LABEL")
	}
	for id, name := range sections.SectionNames {
		if !strings.Contains(line[1], id+":'"+name+"'") {
			t.Errorf("PCT_SECTION_LABEL lacks %s named %q", id, name)
		}
	}
	// The section title above the chart reads the same name.
	if !strings.Contains(page, `<div class="zonelabel">`+sections.SectionNames["sessions_30min"]+`</div>`) {
		t.Error("the zone label is not " + sections.SectionNames["sessions_30min"])
	}
	// The chart's own title, when the page draws one, is the pane name.
	if strings.Contains(page, "Burn last 30 min") {
		t.Error("the old name Burn last 30 min is still on the page")
	}
}

// The numbers of the page fallback are the numbers of Go (DefaultPanesPct).
func TestPageDefaultsEqualGo(t *testing.T) {
	page := idlePage()
	for mode, want := range sections.DefaultPanesPct {
		i := strings.Index(page, "var PCT_DEFAULT_PANES = {")
		blk := page[i:]
		j := strings.Index(blk, mode+": {")
		k := strings.Index(blk[j:], "}")
		seg := blk[j : j+k]
		for id, v := range want {
			b, _ := json.Marshal(v)
			if !strings.Contains(seg, id+":"+string(b)) {
				t.Errorf("%s: page default for %s is not %s: %s", mode, id, b, seg)
			}
		}
	}
}

// D-P2: the header, Outcomes and the Agents map read the same numbers from one function.
func TestOneCountSource(t *testing.T) {
	page := idlePage()
	if !strings.Contains(page, "function secCounts(") {
		t.Fatal("no secCounts")
	}
	if !strings.Contains(pageFuncBody(t, "secCounts"), "agent_counts") {
		t.Error("secCounts does not read snapshot.agent_counts")
	}
	for _, fn := range []string{"secBodyOutcomes", "secBodyAgents", "renderHeaderOpen"} {
		if !strings.Contains(pageFuncBody(t, fn), "agentWords(") && !strings.Contains(pageFuncBody(t, fn), "agentLine(") {
			t.Errorf("%s does not print the words of the count", fn)
		}
	}
	if strings.Contains(pageFuncBody(t, "secBodyOutcomes"), "s.length + '</b> ' +") || strings.Contains(pageFuncBody(t, "secBodyOutcomes"), "' sessions running") {
		t.Error("the header still counts snapshot.sessions by itself")
	}
	if strings.Contains(pageFuncBody(t, "secBodyAgents"), "c.sessions") {
		t.Error("the Agents map still counts c.sessions by itself")
	}
}

// D-P3: every time follows rule 17, the largest whole unit; the exact value is on hover.
func TestTimeFormatRule17(t *testing.T) {
	js := idleFn(t, "secDur") + "\n" + idleFn(t, "secDurExact") + "\nvar out = [];"
	secs := []int64{0, 1, 59, 60, 61, 125, 610, 3599, 3600, 3720, 7200, 86399, 86400, 90000, 200000}
	for _, s := range secs {
		b, _ := json.Marshal(s)
		js += "out.push([secDur(" + string(b) + "), secDurExact(" + string(b) + ")]);"
	}
	js += "console.log(JSON.stringify(out));"
	var got [][2]string
	if err := json.Unmarshal([]byte(nodeRun(t, js)), &got); err != nil {
		t.Fatal(err)
	}
	for i, s := range secs {
		if got[i][0] != timefmt.Short(s) || got[i][1] != timefmt.Exact(s) {
			t.Errorf("%d s: page %v, timefmt %q and %q", s, got[i], timefmt.Short(s), timefmt.Exact(s))
		}
	}
	for _, old := range []string{"18 min 10 s ago", "min' + (s ?"} {
		if strings.Contains(idlePage(), old) {
			t.Errorf("page still builds the old time format %q", old)
		}
	}
}

func waitRowJS(t *testing.T, item string) string {
	t.Helper()
	return nodeStubs + `
var SEC_KIND = { gate:['gate','Decision needed'], your_turn:['your turn','Your turn'], prompt:['permission prompt','Approval needed'] };
var SEC_FOREMAN = { gate:1, sprint:1, close_out:1, can_close:1, branch_gone:1, finished:1, failed_check:1, question:0 };
` + idleFn(t, "secDur") + "\n" + idleFn(t, "secDurExact") + "\n" + idleFn(t, "secItemRow") +
		"\nconsole.log(secItemRow(" + item + ", false));"
}

// D-P4: the wait row has three columns, what, where and since. "no spec" and
// "no result yet" show only for a Foreman item.
func TestWaitRowColumns(t *testing.T) {
	turn := nodeRun(t, waitRowJS(t, `{kind:'your_turn',group:'your_turn',id:'session:anthropic:x',title:'ZND d2fb5902',detail:'',age_seconds:7200}`))
	for _, want := range []string{"secwhat", "secwhere", "secsince", ">2 h<", `title="2 h"`, "ZND d2fb5902", "your turn"} {
		if !strings.Contains(turn, want) {
			t.Errorf("your turn row lacks %q:\n%s", want, turn)
		}
	}
	if strings.Contains(turn, "no spec") || strings.Contains(turn, "no result yet") {
		t.Errorf("a session that can never have a spec shows no spec:\n%s", turn)
	}
	if strings.Contains(turn, ">waiting") {
		t.Errorf("the row says the age twice:\n%s", turn)
	}
	gate := nodeRun(t, waitRowJS(t, `{kind:'gate',group:'blocked',id:'g1',title:'flow-1',detail:'G2',age_seconds:60}`))
	for _, want := range []string{"secwhat", "secwhere", "secsince", "no spec", "no result yet"} {
		if !strings.Contains(gate, want) {
			t.Errorf("gate row lacks %q:\n%s", want, gate)
		}
	}
}

// D-P10: the plus sign of "111.9M+" has hover text.
func TestPlusSignTip(t *testing.T) {
	body := pageFuncBody(t, "vendorCell")
	if !strings.Contains(body, "PLUS_TIP") {
		t.Error("vendorCell sets no hover text for the plus sign")
	}
	if !strings.Contains(idlePage(), "var PLUS_TIP = ") {
		t.Error("no PLUS_TIP sentence")
	}
}

// D-P11: the cloud note sits inside the Vendor strip pane, on one line cut with
// hover text.
func TestVendorNoteInPane(t *testing.T) {
	page := idlePage()
	a, n, z := strings.Index(page, `id="vendorStripPanel"`), strings.Index(page, `id="vendorStripNote"`), strings.Index(page, `<div class="splitrow" id="activityHeatmapRow">`)
	if !(a > 0 && a < n && n < z) {
		t.Fatalf("panel %d, note %d, next pane %d", a, n, z)
	}
	i := strings.Index(page, `id="vendorStripNote"`)
	tag := page[i : i+strings.Index(page[i:], ">")]
	if strings.Contains(tag, "white-space:normal") || !strings.Contains(tag, "text-overflow:ellipsis") || !strings.Contains(tag, "white-space:nowrap") {
		t.Errorf("the note is not one cut line: %s", tag)
	}
	between := page[a:n]
	if strings.Count(between, "</div>") != strings.Count(between, "<div")-0 && strings.Count(between, "<div") < strings.Count(between, "</div>")+1 {
		t.Log("note sits after the table inside the panel")
	}
}
