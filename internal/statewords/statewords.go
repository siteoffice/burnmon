// Package statewords is the one word file for the state words a person reads (rule 15, one
// word per meaning). The code keeps its state names (the snapshot field names do not change);
// a screen shows the word. It imports nothing, so every package can read it.
package statewords

import (
	"strconv"
	"strings"
)

// Words maps a state name to the word a person reads. Gate 3 of 2026-12-06: the state the code
// calls "blocked" reads "needs you", in red. Run B9 adds "ready": a spec in the Run panel that waits to be started.
var Words = map[string]string{"blocked": "needs you", "ready": "ready",
	"not built": "not built", "built": "built", "not measured": "not measured", "unknown": "unknown", "reading": "reading", "in use": "in use"}

// MoreBelowPattern is the count row at the end of a list that does not fit (run B36, rule 15): "{n}" is the
// number of rows below the visible part. The mods draw it from the scroll position.
const MoreBelowPattern = "{n} more below"

// MoreBelow is the count row text for n rows below the view.
func MoreBelow(n int) string { return strings.Replace(MoreBelowPattern, "{n}", strconv.Itoa(n), 1) }

// Word is the word for a state name, or the name itself when it has no entry.
func Word(state string) string {
	if w, ok := Words[state]; ok {
		return w
	}
	return state
}

// Cap is Word with a capital first letter, for the head of a list.
func Cap(state string) string {
	w := Word(state)
	if w == "" {
		return w
	}
	return strings.ToUpper(w[:1]) + w[1:]
}

// RuleWords are the four states of a rule in the Rules panel (rule 15, one word per meaning). "off" is a
// rule its owner switched off from Herdr (run B31). The mod's rules.json holds the same four words; a test
// keeps the two files equal.
var RuleWords = map[string]string{"guarded": "guarded", "by hand": "by hand", "hook missing": "hook missing", "off": "off"}

// SkillWords are the four verdicts of a skill in the Skills panel (rule 15). "needs you" is not one of
// them: it means a person waits. The mod's rules.json holds the same four words; a test keeps the two
// files equal.
var SkillWords = map[string]string{"in use": "in use", "idle": "idle", "unused": "unused", "no data": "no data"}

// MachineWords are the four verdicts of a check and the three lane kinds of the Machine panel (rule 15).
// "critical" is a colour of the panel (needs you), not the word of a waiting person. The mod's rules.json
// holds the same words; a test keeps the two files equal.
var MachineWords = map[string]string{"ok": "ok", "watch": "watch", "critical": "critical", "not measured": "not measured",
	"night lane": "night lane", "test run": "test run", "headless browser": "headless browser"}

// FileWords are the words of a file row in the Files panel: how the last call touched it, and a file that is
// no longer there (rule 15). They are not state words of an agent, because a file has none. The mod's
// rules.json holds the same words; a test keeps the two files equal.
var FileWords = map[string]string{"written": "written", "edited": "edited", "gone": "gone"}

// LayerWords are the six layers of the Review view, riskiest first (rule 15). They name a kind of file, not a
// state of an agent, so no state word is reused. The znd command review and the Git mod's rules.json hold the
// same six words; a test keeps them equal.
var LayerWords = map[string]string{"policy": "policy", "build": "build", "acting": "acting", "code": "code", "tests": "tests", "docs": "docs"}

// HubWords are the words of the Hub pass view that no other map holds: a brief is new or changed, and a pass
// is waiting or late (rule 15). "done" and the muted "Nothing waits" use the words that exist. The mod's
// rules.json holds the same four words; a test keeps the two files equal.
var HubWords = map[string]string{"new": "new", "changed": "changed", "waiting": "waiting", "late": "late"}

// PlanWords are the two words of a date in the Plan view: a date is fixed (a talk, a deadline) or planned (rule 15).
// Neither is the state of an agent, so no state word is reused. The mod's rules.json holds the same two words; a
// test keeps the two files equal.
var PlanWords = map[string]string{"fixed": "fixed", "planned": "planned"}

// BurnWords are the words of the Burn detail that no other map holds: a session that is open or ended, as BurnMon's
// agent count says, a subagent, and "live" for the "+N more (k live)" line of a file without that count (rule 15).
// The Burn mod's rules.json holds the same words; a test keeps the two files equal.
var BurnWords = map[string]string{"live": "live", "open": "open", "ended": "ended", "subagent": "subagent"}

// AgentWords are the names of the six vendors a unit or session shows (run B36: the word test reads them from the
// agent_words block of burn and next-move). They are names, not states.
var AgentWords = map[string]string{"Claude Code": "Claude Code", "Codex": "Codex", "Copilot CLI": "Copilot CLI",
	"Copilot in VS Code": "Copilot in VS Code", "Cowork": "Cowork", "Hermes": "Hermes"}

// ActivityWords are the words a mod shows for what an agent or a unit is doing (run B43: the word test has no
// allow-list, so these live in the word file). The code names the states; the vendor trail names the activity.
var ActivityWords = map[string]string{"waiting": "waiting", "arriving": "arriving", "fetching": "fetching", "planning": "planning",
	"coding": "coding", "running": "running", "thinking": "thinking", "delegating": "delegating", "compacting": "compacting",
	"dormant": "dormant", "working": "working", "done": "done", "idle": "idle"}

// FiveHourWeek is the one sentence for a missing plan meter, in the burn line, the Burn view and the Station
// (run B43, rule 15: one word per meaning). The inventory spells the hour "5 h".
const FiveHourWeek = "5 h and week: not measured"

// ViewWords are the words of a Git stage, the Hub pass count line and the units line that the word test found in
// the mods' rules.json and no other map held (run B36). "{n} needs you" is the count form of "needs you".
var ViewWords = map[string]string{"to do": "to do", "open": "open", "look": "look", "nothing waits": "nothing waits",
	"no agents": "no agents", "{n} needs you": "{n} needs you"}

// ChromeWords are the sentences of the four chrome regions in their five states (run B38, rule 15): the banner,
// the units column, the agents list and the burn line. A key ending in _todo is the what-to-do part of an error
// sentence (rule 20). The next-move and burn mods' rules.json hold the same lines in a chrome_words block; a test
// keeps them equal. "units_error" also serves the agents list: one word for one meaning.
var ChromeWords = map[string]string{
	"banner_empty": "Nothing waits on you", "banner_next": "Next: {line}", "banner_loading": "reading Foreman",
	"banner_error": "Foreman not reached", "banner_error_todo": "Start BurnMon, or set foreman_root in burnmon.json",
	"units_empty": "No units yet. Add one with +", "units_loading": "reading", "units_partial": "not measured",
	"units_error": "Herdr snapshot not read", "units_error_todo": "Restart Herdr, then reload this mod",
	"agents_empty": "No agents in this unit", "agents_unknown": "unknown", "agents_loading": "reading",
	"burn_empty": "No sessions", "burn_loading": "reading BurnMon", "burn_partial": "5 h and week: not measured",
	"burn_error": "BurnMon Dev closed", "burn_error_todo": "Start BurnMon Dev, or put znd on the PATH",
	"burn_closed_todo": "Start BurnMon Dev for live figures",
}
