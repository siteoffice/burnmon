package main

// The switch per tool on the pages of BurnMon, in headless Chrome with made-up
// data and the bound functions stood in by the page itself.

import (
	"encoding/json"
	"strings"
	"testing"

	"burnmon/internal/toolswitch"
)

func TestToolSwitchPages(t *testing.T) {
	_, a, st := madeUp(t, 3, "dark")
	st.SetHidden([]string{"codex"})
	rows, err := json.Marshal(toolswitch.Rows([]string{"codex"}))
	if err != nil {
		t.Fatal(err)
	}
	stub := `<head><script>window.bmToolSwitch=function(){return Promise.resolve(` + string(rows) + `)};
window.addEventListener('load',function(){setTimeout(function(){bmPage.go('street');document.getElementById('cc_settings_btn').click();},300);});</script>`
	page := strings.Replace(pageOf(t, a, st, "dark", false, 0), "<head>", stub, 1)
	page = strings.Replace(page, `"window_to":"2026-12-29"`, `"window_to":"2026-12-29","off_line":"Not counted: Codex"`, 1)
	for _, size := range [][2]int{{1536, 864}, {960, 720}} {
		got := probe(t, page, size[0], size[1], `var el=function(i){return document.getElementById(i);};
		var boxes=Array.prototype.slice.call(document.querySelectorAll('#cc_tools input'));
		var lines=Array.prototype.slice.call(document.querySelectorAll('.tools-off')).filter(function(e){return e.textContent==='Not counted: Codex';});
		return [boxes.length,boxes.filter(function(b){return !b.checked;}).map(function(b){return b.getAttribute('data-tool');}).join(),
			lines.length,el('st_off').textContent,el('st_tools').textContent.indexOf('Codex')<0,el('st_cloud').textContent.indexOf('Cowork (Cloud):')===0].join('|');`)
		if got != "7|codex|5|Not counted: Codex|true|true" {
			t.Errorf("at %v: %s", size, got)
		}
	}
}
