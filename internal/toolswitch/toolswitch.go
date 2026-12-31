// Package toolswitch holds the switch per tool: which tools BurnMon reads and
// counts. The list of tools that are off is the key tools_off in burnmon.json,
// shared by BurnMon and BurnMon Dev. The store hides their rows (SetHidden)
// and ingest skips their files. Stored history is never removed by a switch.
package toolswitch

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"burnmon/internal/pricing"
	"burnmon/internal/scan"
)

// Agents are the tools with a switch, in the order the settings show them.
var Agents = []string{"claude-code", "cowork", "cowork-cloud", "codex", "copilot-cli", "copilot-vscode", "hermes"}

// Every is how often an app reads the list again, so a switch saved in the
// other app counts here too.
const Every = 30 * time.Second

// Target takes the list of tools that are off; store.Store is one.
type Target interface {
	SetHidden(agents []string) bool
}

// Row is one switch of the settings.
type Row struct {
	Agent string `json:"agent"`
	Label string `json:"label"`
	On    bool   `json:"on"`
}

// Rows are the switches, given the list of tools that are off.
func Rows(off []string) []Row {
	out := make([]Row, 0, len(Agents))
	for _, a := range Agents {
		out = append(out, Row{Agent: a, Label: scan.AgentLabel[a], On: !slices.Contains(off, a)})
	}
	return out
}

// Labels names the known tools that are off, in the order of Agents.
func Labels(off []string) []string {
	var out []string
	for _, r := range Rows(off) {
		if !r.On {
			out = append(out, r.Label)
		}
	}
	return out
}

// OffLine is the line under the totals, "" when every tool is on.
func OffLine(off []string) string {
	l := Labels(off)
	if len(l) == 0 {
		return ""
	}
	return "Not counted: " + strings.Join(l, ", ")
}

// Apply reads tools_off from path into st and reports a change. A file that
// cannot be read or parsed leaves the switches as they are.
func Apply(path string, st Target) bool {
	off, ok := pricing.ReadToolsOff(path)
	return ok && st.SetHidden(off)
}

// Follow applies the file every Every until ctx ends, and calls changed after
// a switch moved. Call Apply once before the first read of any tool.
func Follow(ctx context.Context, path string, st Target, changed func()) {
	t := time.NewTicker(Every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if Apply(path, st) && changed != nil {
				changed()
			}
		}
	}
}

// Switch turns agent on or off in the file at path and in st, and returns the
// switches. An empty agent only reads them. Names the list holds that are not
// known stay.
func Switch(path string, st Target, agent string, on bool) ([]Row, error) {
	off, ok := pricing.ReadToolsOff(path)
	if !ok {
		return nil, fmt.Errorf("the settings file cannot be read: %s", path)
	}
	if agent == "" {
		return Rows(off), nil
	}
	if !slices.Contains(Agents, agent) {
		return nil, fmt.Errorf("unknown tool %q", agent)
	}
	off = slices.DeleteFunc(off, func(a string) bool { return a == agent })
	if !on {
		off = append(off, agent)
	}
	if off == nil {
		off = []string{}
	}
	if err := pricing.WriteConfigKey(path, "tools_off", off); err != nil {
		return nil, err
	}
	st.SetHidden(off)
	return Rows(off), nil
}
