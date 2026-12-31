package claude

import "testing"

// The card path of a night turn stands past the 110 runes a title keeps, so the
// name comes from the whole first message.
func TestNightTurnTitle(t *testing.T) {
	msg := `You run alone. Run mode: Unattended. Read your rules file C:\ZND\10_holding\02_roadmap\lane_a\rules.md and your turn card C:\ZND\10_holding\02_roadmap\lane_a\turns\L.3.md, and nothing else.`
	if got := cleanTitle(msg); got != "lane-a-L.3" {
		t.Errorf("cleanTitle = %q, want lane-a-L.3", got)
	}
}
