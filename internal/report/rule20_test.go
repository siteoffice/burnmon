package report

import (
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
