package report

import (
	"burnmon/internal/testexec"
	"os/exec"
	"strings"
	"testing"
)

// Rule 20 of the UI standards (B20.2, inventory rows BM2 to BM13 of
// C:\ZND\10_holding\04_assets\2026-12-03_rule20_inventory.md): each screen
// names its data source, and a missing one says so in plain words with what to do.
func TestRule20TemplateWords(t *testing.T) {
	rows := []struct{ id, needle string }{
		{"T-BM2", "Source: the live session trails on this computer."},
		{"T-BM3", "No vendor activity recorded yet. Source: the store"},
		{"T-BM4", "No turns in the last 30 minutes. Source: the live session trails."},
		{"T-BM5", "Source: the scored weeks in the store."},
		{"T-BM6", `id="turn_drawer_src"`},
		{"T-BM7", "Unattended runs are Claude Code runs. The Vendor filter leaves none."},
		{"T-BM8", "No sessions are recorded yet. Source: the session folders of each vendor."},
		{"T-BM9", "Source: the tool counts in the store."},
		{"T-BM10", "The rates come from BurnMon's built-in price book"},
		{"T-BM10", "also reads Codex, Copilot CLI, Copilot in VS Code and Hermes"},
		{"T-BM10", "Add them in burnmon.json."},
		{"T-BM13", "No usage data was loaded.</b> Close BurnMon and start it again"},
	}
	for _, r := range rows {
		if !strings.Contains(tpl, r.needle) {
			t.Errorf("%s: template.html lacks %q", r.id, r.needle)
		}
	}
	for _, gone := range []string{"Update the price table in the extract script", "Run the extract script and republish"} {
		if strings.Contains(tpl, gone) {
			t.Errorf("T-BM10/13: template.html still has the stale advice %q", gone)
		}
	}
}

// T-BM3: with no vendor rows and a vendor folder missing, the strip says which
// vendor was not found on this laptop (run the function in node, fake DOM).
func TestRule20VendorStripNotFound(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	i := strings.Index(tpl, "function renderVendorStrip(")
	if i < 0 {
		t.Fatal("renderVendorStrip not found")
	}
	body := tpl[i:]
	if j := strings.Index(body[1:], "\nfunction "); j > 0 {
		body = body[:j+1]
	}
	js := `var els = {vs_empty:{classList:{remove:function(){this.hid=false},add:function(){this.hid=true},toggle:function(c,on){this.hid=on}},textContent:''}, vs_credits_left:{classList:{add:function(){},remove:function(){}},textContent:''}};
var tbody = {innerHTML:''};
var document = {getElementById:function(i){return els[i]||null}, querySelector:function(){return tbody}};
` + body + `
renderVendorStrip({rows:[], not_found:['Codex','Hermes']});
console.log(els.vs_empty.textContent);`
	out, err := testexec.Command(node, "-e", js).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "Not found on this laptop: Codex, Hermes.") {
		t.Errorf("strip text %q does not name the vendors not found", out)
	}
}
