// Package statewords is the one word file for the state words a person reads (rule 15, one
// word per meaning). The code keeps its state names (the snapshot field names do not change);
// a screen shows the word. It imports nothing, so every package can read it.
package statewords

import "strings"

// Words maps a state name to the word a person reads. Gate 3 of 2026-12-06: the state the code
// calls "blocked" reads "needs you", in red. Run B9 adds "ready": a spec in the Run panel that waits to be started.
var Words = map[string]string{"blocked": "needs you", "ready": "ready"}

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

// BurnWords is the one word of the Burn foot strip that no other map holds: a session that is live, used in
// the "+N more (k live)" line (rule 15). It is not a state of an agent. The Burn mod's rules.json holds the
// same word; a test keeps the two files equal.
var BurnWords = map[string]string{"live": "live"}
