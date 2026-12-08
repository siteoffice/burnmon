package nextmove

// Run RA, turn RA.3: R10 (Terminals button and Back), R11 (the banner and the Waits count
// line) of C:\ZND\10_holding\02_roadmap\2026-12-06_run_ra_station_repairs.md. Source and data
// checks only: no JavaScript runs.

import (
	"encoding/json"
	"strings"
	"testing"
)

type ra3Rules struct {
	EmptyBanner string            `json:"empty_banner"`
	CountWords  map[string]string `json:"count_words"`
	NeedYou     map[string]string `json:"agents_need_you"`
	Words       map[string]string `json:"words"`
}

func loadRA3(t *testing.T) ra3Rules {
	t.Helper()
	var r ra3Rules
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatal(err)
	}
	return r
}

// R11: the Waits count line says "needs you" where it said "blocked"; the snapshot field
// names (wait_counts.blocked) do not change.
func TestR11CountLineSaysNeedsYou(t *testing.T) {
	r := loadRA3(t)
	if r.CountWords["blocked"] != "needs you" || r.CountWords["your_turn"] != "your turn" || r.CountWords["done"] != "done" {
		t.Errorf("count_words = %v, want blocked -> needs you, your_turn -> your turn, done -> done", r.CountWords)
	}
	src := readFile(t, "main.js")
	body := fnBody(t, src, "countLine() {", "\n  renderWaits(")
	if strings.Contains(body, `"blocked "`) {
		t.Error("countLine still prints the word blocked")
	}
	if !strings.Contains(body, "this.rules.count_words") || !strings.Contains(body, "cw.blocked + \" \" + c.blocked") {
		t.Error("countLine does not print count_words.blocked with the blocked count")
	}
}

// agentsLine is the Go model of the banner sentence of R11.
func agentsLine(r ra3Rules, n int, name, age string) string {
	tpl := r.NeedYou["many"]
	if n == 1 {
		tpl = r.NeedYou["one"]
	}
	return strings.ReplaceAll(tpl, "{n}", string(rune('0'+n))) + ": " + name + ", " + age
}

// R11: the banner never says "Nothing waits on you" while an agent needs you. With no
// Foreman item and one or more agents that need you it names the one waiting longest and
// offers Open terminal; a Foreman next move keeps the first place.
func TestR11BannerNamesAgentsThatNeedYou(t *testing.T) {
	r := loadRA3(t)
	if got := agentsLine(r, 1, "Claude Code", "40 min"); got != "1 agent needs you: Claude Code, 40 min" {
		t.Errorf("one agent: %q", got)
	}
	if got := agentsLine(r, 2, "Claude Code", "40 min"); got != "2 agents need you: Claude Code, 40 min" {
		t.Errorf("two agents: %q", got)
	}
	if r.Words["open_terminal"] != "Open terminal" {
		t.Errorf("words.open_terminal = %q", r.Words["open_terminal"])
	}
	src := readFile(t, "main.js")
	for _, name := range []string{"agents", "spaces", "panes", "focused"} {
		if !strings.Contains(src[:strings.Index(src, "\n\nconst CMD_SLOT")], " "+name+",") && !strings.Contains(src[:strings.Index(src, "\n\nconst CMD_SLOT")], " "+name+" }") {
			t.Errorf("main.js does not import %s from herdr", name)
		}
	}
	banner := fnBody(t, src, "renderBanner(cx) {", "\n  renderViews(")
	empty := strings.Index(banner, "this.rules.empty_banner")
	need := strings.Index(banner, "renderAgentsNeedYou(")
	foreman := strings.Index(banner, "const specGate")
	if need < 0 || empty < 0 || foreman < 0 {
		t.Fatalf("banner lacks one of the three branches (agents %d, empty %d, foreman %d)", need, empty, foreman)
	}
	if !(need < empty) {
		t.Error("the empty banner is reached before the agents that need you are looked at")
	}
	if foreman < need && !strings.Contains(banner[:need], "if (!item)") {
		t.Error("the agents branch comes before the Foreman item without the no-item guard")
	}
	agents := fnBody(t, src, "renderAgentsNeedYou(", "\n  renderViews(")
	for _, need := range []string{"agentName(", "fmtAge(", "words.open_terminal", "agents_need_you", "state_needs_you", ".tooltip("} {
		if !strings.Contains(agents, need) {
			t.Errorf("renderAgentsNeedYou lacks %q", need)
		}
	}
	pick := fnBody(t, src, "function longestWaiting(", "\n}\n")
	if !strings.Contains(pick, `"blocked"`) || !strings.Contains(pick, ".since") {
		t.Error("longestWaiting does not pick the blocked agent with the oldest since")
	}
}

// R10: the Terminals button and Back show Terminals and then put the keyboard in a
// terminal (focused(), else the first terminal of the active tab).
func TestR10TerminalsAndBackFocusATerminal(t *testing.T) {
	src := readFile(t, "main.js")
	show := fnBody(t, src, "showCentre(child) {", "\n  // The answer buttons")
	if !strings.Contains(show, `child === "terminals"`) || !strings.Contains(show, "focusTerminal()") {
		t.Error("showCentre does not focus a terminal after it shows Terminals")
	}
	fn := fnBody(t, src, "function focusTerminal(", "\n}\n")
	for _, need := range []string{"focused()", "spaces()", "panes()", `run("pane.focus"`, ".active"} {
		if !strings.Contains(fn, need) {
			t.Errorf("focusTerminal lacks %q", need)
		}
	}
	// Open terminal of the banner shows Terminals before it focuses the agent's terminal.
	open := fnBody(t, src, "openAgent(a) {", "\n  // ")
	show2 := strings.Index(open, `child: "terminals"`)
	focus := strings.Index(open, `run("pane.focus", { terminal: a.address })`)
	if show2 < 0 || focus < 0 || show2 > focus {
		t.Errorf("openAgent order: layout.select %d, pane.focus %d", show2, focus)
	}
}
