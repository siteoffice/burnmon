package sessionname

import (
	"testing"
	"time"
)

// TestSessionNames: a night turn shows its own name, a cloud session without a
// title is called by its time, a missing project says "no project".
func TestSessionNames(t *testing.T) {
	night := `You run alone. Run mode: Unattended. Read your rules file C:\ZND\10_holding\02_roadmap\lane_a\rules.md and your turn card C:\ZND\10_holding\02_roadmap\lane_a\turns\F.6.md, and nothing else.`
	for text, want := range map[string]string{
		night: "lane-a-F.6",
		`You run alone. Read your turn card /x/lane_a/turns/L.3.md now`: "lane-a-L.3",
		`Check the turn card C:\a\lane_a\turns\F.6.md for me`:           "",
		"Fix the parser": "",
		"":               "",
	} {
		if got := FromFirstMessage(text); got != want {
			t.Errorf("FromFirstMessage(%.40q) = %q, want %q", text, got, want)
		}
	}
	at := time.Date(2026, 12, 29, 12, 7, 0, 0, time.Local)
	for _, c := range []struct {
		title, agent, surface, id, want string
		at                              time.Time
	}{
		{"Fix the parser", "claude-code", "cli", "s", "Fix the parser", at},
		{"You run alone. Run mode: Unattended. Read your rules file C:\\ZND", "claude-code", "cli", "s", "lane-a night turn 12:07", at},
		{"", "cowork-cloud", "cloud", "s", "Cloud session 12:07", at},
		{"(untitled session)", "cowork-cloud", "cloud", "s", "Cloud session 12:07", at},
		{"", "codex", "cli", "d2fb5902-1111-2222-3333-444455556666", "Codex d2fb5902", at},
		{"", "", "", "abc", "session abc", at},
		{"", "cowork-cloud", "cloud", "s", "Cloud session", time.Time{}},
	} {
		if got := Name(c.title, c.agent, c.surface, c.id, c.at); got != c.want {
			t.Errorf("Name(%q, %q) = %q, want %q", c.title, c.agent, got, c.want)
		}
	}
	if Project("") != "no project" || Project("demo") != "demo" {
		t.Errorf("Project: %q, %q", Project(""), Project("demo"))
	}
}
