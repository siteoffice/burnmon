package burn

// Run DA, turn DA.07: the repairs of the cockpit diff
// C:\ZND\10_holding\04_assets\2026-12-07_da_cockpit_diff.md (B1 in this mod, P6). Source checks only.

import (
	"encoding/json"
	"strings"
	"testing"
)

// B1: the button of the burn line keeps its shape when off, as the button of next-move does.
func TestDA07OffButtonKeepsShape(t *testing.T) {
	src := readFile(t, "main.js")
	i := strings.Index(src, "  button(id, label, onClick, enabled, other, offTip) {")
	if i < 0 {
		t.Fatal("button() not found")
	}
	body := src[i:]
	body = body[:strings.Index(body, "\n  }\n")]
	if strings.Contains(body, `"surface_raised"`) {
		t.Error("button(): the off look still uses a surface_raised fill")
	}
	if !strings.Contains(body, ".opacity(") || !strings.Contains(body, "button_off_opacity") {
		t.Error("button(): the off look does not dim with button_off_opacity")
	}
	var r struct {
		Opacity float64 `json:"button_off_opacity"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatal(err)
	}
	if o := r.Opacity; o <= 0 || o >= 1 {
		t.Errorf("button_off_opacity = %v, want a value between 0 and 1", o)
	}
}

// P6: a unit row names its agent with the word of the word file ("Claude Code"), not the raw vendor
// id ("claude-code").
func TestDA07AgentWords(t *testing.T) {
	var r struct {
		Agents map[string]string `json:"agent_words"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatal(err)
	}
	if r.Agents["claude-code"] != "Claude Code" {
		t.Errorf("agent_words[claude-code] = %q, want Claude Code", r.Agents["claude-code"])
	}
	src := readFile(t, "main.js")
	if !strings.Contains(src, "r.agent_words") {
		t.Error("the Burn panel unit row does not read agent_words")
	}
}
