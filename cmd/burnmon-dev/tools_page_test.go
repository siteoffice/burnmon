//go:build windows

// tools_page_test.go: the switch per tool, the line that names the tools that
// are off, and the limit and ended runs, at the two widths.
package main

import (
	"encoding/json"
	"testing"
	"time"

	"burnmon/internal/meter"
	"burnmon/internal/toolswitch"
)

func TestToolSwitchGear(t *testing.T) {
	rows, err := json.Marshal(toolswitch.Rows([]string{"codex"}))
	if err != nil {
		t.Fatal(err)
	}
	week := &meter.Block{Files: 1, FiveHourPassed: true, Sessions: []meter.SessionFill{},
		SevenDay: &meter.Limit{Pct: 13, WrittenAt: time.Now().Add(-5 * time.Hour).UTC().Format(time.RFC3339)}}
	o := glassOpts{sessions: 2, runs: 3, meter: week, offLine: "Not counted: Codex", look: "glass", theme: "dark", scene: "lanes"}
	for _, size := range [][2]int{{1536, 864}, {960, 720}} {
		r := glassRun(t, o, size[0], size[1], `window.bdevToolSwitch=function(){return Promise.resolve(`+string(rows)+`)};
r.foot=text('#glass .gl-foot');r.sub=text('#glass #glLimitSub');r.list=text('#glass .gl-list');
q('#glass #glSettings').click();q('#gtab_controls').click();
setTimeout(function(){r.n=String(qa('#secTools input').length);r.off=String(qa('#secTools input:not(:checked)').length);r.tools=text('#secTools');
var row=q('#secSettings .settools').getBoundingClientRect();r.shown=String(row.width>0&&row.right<=innerWidth+1);},500);`)
		has(t, r, "foot", "Not counted: Codex")
		has(t, r, "sub", "of your week used", "the 5 hours have reset")
		has(t, r, "list", "night-1", "night-3")
		has(t, r, "tools", "Claude Code", "Cowork (Cloud)", "Hermes")
		if r["n"] != "7" || r["off"] != "1" || r["shown"] != "true" {
			t.Errorf("at %v: %v switches, %v off, shown %v", size, r["n"], r["off"], r["shown"])
		}
	}
}
