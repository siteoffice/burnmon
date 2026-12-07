package nextmove

// Run DA2, turn DA.18: the agents list under the units rail (decision D1 of the run file
// C:\ZND\10_holding\02_roadmap\2026-12-07_runs_da_db_herdr_to_the_design.md, section 11) and the
// marks for two units with one name (finding U1). Data and source checks only: no JavaScript is run
// (rule A-L6). The unit mark rule is mirrored in Go on fixed cases, as the unit state line is.

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"
)

// The layout: the units column holds the view units on top and a fixed stack unit-agents under it,
// with our own list first and Herdr's own block agents as the second child.
func TestDA18LayoutAgentsStack(t *testing.T) {
	_, by, parent, _ := loadDA(t)
	if c := by["cockpit"]; daKids(c) != "units-col,work,rail,panels" {
		t.Errorf("cockpit children = %s, want units-col,work,rail,panels", daKids(c))
	}
	col := by["units-col"]
	if col.Type != "column" || col.Size["px"] != 232 || col.Background != "chrome" || daKids(col) != "units,unit-agents" {
		t.Errorf("units-col = %s px %d bg %s children %s, want a chrome column of 232 px with units,unit-agents", col.Type, col.Size["px"], col.Background, daKids(col))
	}
	if m, v := daView(by["units"]); m != "next-move" || v != "units" || by["units"].Size["px"] != 0 || parent["units"] != "units-col" {
		t.Errorf("units = %s %s px %d parent %s, want the view units filling the column above the stack", m, v, by["units"].Size["px"], parent["units"])
	}
	st := by["unit-agents"]
	if st.Type != "stack" || st.Active != "agents-own" || st.Size["px"] != 224 || daKids(st) != "agents-own,agents-stock" {
		t.Errorf("unit-agents = %s active %s px %d children %s, want a stack of 224 px on agents-own with agents-own,agents-stock", st.Type, st.Active, st.Size["px"], daKids(st))
	}
	if m, v := daView(by["agents-own"]); m != "next-move" || v != "agents" {
		t.Errorf("agents-own = %s %s, want next-move view agents", m, v)
	}
	if m, _ := by["agents-stock"].Content["mod"].(string); m != "agents" {
		t.Errorf("agents-stock shows mod %q, want Herdr's own block agents", m)
	}
	// Herdr's block agents sits only as that child; no other node shows it.
	for id, x := range by {
		if m, _ := x.Content["mod"].(string); m == "agents" && id != "agents-stock" {
			t.Errorf("node %q shows Herdr's agents block outside agents-stock", id)
		}
	}
}

type da18Rules struct {
	AgentsLabel   string            `json:"agents_label"`
	AgentsMax     int               `json:"agents_max"`
	AgentsNone    string            `json:"agents_none"`
	AgentsNoAgent string            `json:"agents_no_agent"`
	AgentsMore    string            `json:"agents_more"`
	AgentWords    map[string]string `json:"agent_words"`
	AgentsList    struct {
		Key      string            `json:"key"`
		Stack    string            `json:"stack"`
		Children map[string]string `json:"children"`
	} `json:"agents_list"`
	RowPx int `json:"row_px"`
	Demo  struct {
		Agents []struct {
			Name    string `json:"name"`
			Status  string `json:"status"`
			Age     int    `json:"age_seconds"`
			NoAgent bool   `json:"no_agent"`
		} `json:"agents"`
	} `json:"cockpit_demo"`
}

func loadDA18Rules(t *testing.T) da18Rules {
	t.Helper()
	var r da18Rules
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatal(err)
	}
	return r
}

// The words: the label, the empty line, the no agent form and the cut are rules, not code.
func TestDA18Rules(t *testing.T) {
	r := loadDA18Rules(t)
	if r.AgentsLabel != "AGENTS" || r.AgentsNone != "no agents" || r.AgentsNoAgent != "{name}, no agent" || r.AgentsMore != "+{n} more" {
		t.Errorf("agent words = %q %q %q %q", r.AgentsLabel, r.AgentsNone, r.AgentsNoAgent, r.AgentsMore)
	}
	// Rule 6: the stack is 224 px. The label, the padding and gaps take about 56 px, a row is row_px,
	// and one more line of 16 px: the rows plus the "+N more" line must fit.
	if r.AgentsMax < 1 || 56+r.AgentsMax*r.RowPx+16 > 224 {
		t.Errorf("agents_max %d of %d px rows does not fit the 224 px stack", r.AgentsMax, r.RowPx)
	}
	if r.AgentsList.Key != "agents_list" || r.AgentsList.Stack != "unit-agents" || r.AgentsList.Children["own"] != "agents-own" || r.AgentsList.Children["herdr"] != "agents-stock" {
		t.Errorf("agents_list = %+v", r.AgentsList)
	}
	// Rule 16: one fact, one value. The agent words are the ones of the Burn panel.
	var burn struct {
		AgentWords map[string]string `json:"agent_words"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "../burn/rules.json")), &burn); err != nil {
		t.Fatal(err)
	}
	if len(r.AgentWords) == 0 || len(burn.AgentWords) != len(r.AgentWords) {
		t.Fatalf("agent_words: %v, burn has %v", r.AgentWords, burn.AgentWords)
	}
	for k, v := range burn.AgentWords {
		if r.AgentWords[k] != v {
			t.Errorf("agent_words[%s] = %q, the Burn panel says %q", k, r.AgentWords[k], v)
		}
	}
	// R2: the demo cast of the list, with agents of every state the design shows and one terminal with none.
	if len(r.Demo.Agents) < 3 {
		t.Fatalf("the cockpit demo has %d agent rows, want at least 3", len(r.Demo.Agents))
	}
	none := 0
	for _, a := range r.Demo.Agents {
		if a.NoAgent {
			none++
		}
	}
	if none != 1 {
		t.Errorf("the demo cast has %d rows with no agent, want 1", none)
	}
}

// The view: it lists the terminals of the selected unit, takes the words and colours of the one word
// file (head_words), keeps its height (rule 6), has the looks of rule 19 and answers a click with the
// focus in that terminal.
func TestDA18AgentsViewSource(t *testing.T) {
	src := readFile(t, "main.js")
	if !strings.Contains(src, `case "agents":`) {
		t.Fatal("next-move main.js has no view agents")
	}
	i := strings.Index(src, "  renderAgents(cx) {")
	if i < 0 {
		t.Fatal("renderAgents(cx) not found")
	}
	body := src[i:]
	body = body[:strings.Index(body, "\n  }\n")]
	for _, need := range []string{
		"r.agents_label", "r.agents_max", "r.agents_none", "r.agents_no_agent", "r.agents_more",
		"r.head_words", "r.agent_words", "panes()", "agents()", "spaces()", "this.demoOn()", "r.cockpit_demo.agents",
		"this.demoTag()", "this.openTerminal(", ".track_focus(", ".hover(", ".active(", ".focus(", `"enter"`, "this.tok(", ".tooltip(",
	} {
		if !strings.Contains(body, need) {
			t.Errorf("renderAgents lacks %s", need)
		}
	}
	// Rule 6: no scroll, a fixed number of rows, then one line "+N more".
	if strings.Contains(body, "overflow_y_scrollbar") || !strings.Contains(body, ".slice(0, r.agents_max)") {
		t.Error("renderAgents must cut at agents_max and not scroll")
	}
	// A click shows that terminal with the keyboard in it (the same route as openAgent).
	j := strings.Index(src, "  openTerminal(")
	if j < 0 {
		t.Fatal("openTerminal not found")
	}
	ob := src[j:]
	ob = ob[:strings.Index(ob, "\n  }\n")]
	for _, need := range []string{`run("space.select"`, `run("tab.select"`, `run("layout.select", { stack: "centre", child: "terminals" })`, `run("pane.focus"`} {
		if !strings.Contains(ob, need) {
			t.Errorf("openTerminal lacks %s", need)
		}
	}
	// The tick keeps the list live.
	if !strings.Contains(src, `this.kind === "agents"`) {
		t.Error("the data tick does not redraw the view agents")
	}
}

// The value of the key is read once at the start: an agents view that starts reads
// znd settings show --json and selects the child of the stack for the value herdr.
func TestDA18ApplyAtStart(t *testing.T) {
	src := readFile(t, "main.js")
	i := strings.Index(src, "  async applyAgentsList(")
	if i < 0 {
		t.Fatal("applyAgentsList not found")
	}
	body := src[i:]
	body = body[:strings.Index(body, "\n  }\n")]
	for _, need := range []string{"zndRun(", "settings", "show", "agents_list.key", "agents_list.stack", "agents_list.children", `run("layout.select"`} {
		if !strings.Contains(body, need) {
			t.Errorf("applyAgentsList lacks %s", need)
		}
	}
	if !strings.Contains(src, "this.applyAgentsList(") {
		t.Error("init never calls applyAgentsList")
	}
	rec := readFile(t, "RECIPE.md")
	if !strings.Contains(rec, "\nruns: znd waits --json, znd answer, znd settings show --json\n") || !strings.Contains(rec, "\nacts: yes\n") {
		t.Error("RECIPE.md lacks the fixed lines with znd settings show --json")
	}
	if !strings.Contains(rec, "**Agents list**") || !strings.Contains(rec, "agents_list") {
		t.Error("RECIPE.md does not describe the agents list and its settings key")
	}
}

// markMirror is the Go copy of unitMarks in main.js: for each unit whose name another unit also has, a
// second mark: the last folder of its folder when that differs from the name and no other unit of the
// group has the same one, else its number in the list (from 1). Units with a unique name get "".
func markMirror(names, folders []string) []string {
	out := make([]string, len(names))
	last := func(p string) string {
		p = strings.TrimRight(strings.ReplaceAll(p, "\\", "/"), "/")
		if i := strings.LastIndex(p, "/"); i >= 0 {
			p = p[i+1:]
		}
		return p
	}
	for i, n := range names {
		same := 0
		for _, m := range names {
			if m == n {
				same++
			}
		}
		if same < 2 {
			continue
		}
		f := last(folders[i])
		clash := 0
		for j, m := range names {
			if m == n && last(folders[j]) == f {
				clash++
			}
		}
		if f != "" && f != n && clash == 1 {
			out[i] = f
		} else {
			out[i] = "#" + strconv.Itoa(i+1)
		}
	}
	return out
}

func TestDA18UnitMarks(t *testing.T) {
	cases := []struct {
		names, folders, want []string
	}{
		{[]string{"a", "b"}, []string{"C:\\x\\a", "C:\\x\\b"}, []string{"", ""}},
		{[]string{"burnmon", "burnmon"}, []string{"C:\\ZND\\50_projects\\burnmon", "C:\\ZND\\50_projects\\burnmon-dev"}, []string{"#1", "burnmon-dev"}},
		{[]string{"burnmon", "burnmon"}, []string{"C:\\a\\burnmon", "C:\\b\\burnmon"}, []string{"#1", "#2"}},
		{[]string{"x", "burnmon", "burnmon"}, []string{"", "", ""}, []string{"", "#2", "#3"}},
		{[]string{"docs", "docs"}, []string{"C:\\p\\one\\", "C:\\p\\two"}, []string{"one", "two"}},
	}
	for n, c := range cases {
		got := markMirror(c.names, c.folders)
		if strings.Join(got, "|") != strings.Join(c.want, "|") {
			t.Errorf("case %d: marks = %v, want %v", n, got, c.want)
		}
	}
	src := readFile(t, "main.js")
	if !strings.Contains(src, "function unitMarks(") {
		t.Fatal("main.js has no unitMarks")
	}
	i := strings.Index(src, "  renderUnits(cx) {")
	body := src[i:]
	body = body[:strings.Index(body, "\n  }\n")]
	if !strings.Contains(body, "unitMarks(") || !strings.Contains(body, "text_muted") {
		t.Error("renderUnits does not show the second mark in text_muted")
	}
}
