// Package sessionname gives a session the name a person knows it by. All apps
// call it, so one session reads the same everywhere.
package sessionname

import (
	"regexp"
	"strings"
	"time"

	"burnmon/internal/scan"
	"burnmon/internal/schema"
	"burnmon/internal/waits"
)

// Untitled is what a session without a title was called before.
const Untitled = "(untitled session)"

// IsSkillText is true for such a text. It is never a title.
func IsSkillText(text string) bool {
	return strings.HasPrefix(strings.TrimSpace(text), schema.SkillPrefix)
}

// A night turn starts with one fixed sentence and names its own card file.
const nightStart = "You run alone"

var cardRe = regexp.MustCompile(`lane_a[\\/]turns[\\/]([A-Za-z0-9_-]+(?:\.[A-Za-z0-9_-]+)*?)\.md`)

// FromFirstMessage is "lane-a-<turn>" for the first message of a night turn,
// and "" for any other text.
func FromFirstMessage(text string) string {
	if !strings.HasPrefix(strings.TrimSpace(text), nightStart) {
		return ""
	}
	m := cardRe.FindStringSubmatch(text)
	if m == nil {
		return ""
	}
	return "lane-a-" + m[1]
}

// Name is the name of a session: its title, else "Cloud session 12:07" for a
// cloud session, else the tool and the short id. A stored title that was cut
// before it named its card reads "lane-a night turn 12:07". at is the start of
// the session, shown in local time.
func Name(title, agent, surface, id string, at time.Time) string {
	clock := ""
	if !at.IsZero() {
		clock = " " + at.In(time.Local).Format("15:04")
	}
	switch {
	case strings.HasPrefix(title, nightStart):
		return "lane-a night turn" + clock
	case title != "" && title != Untitled && !IsSkillText(title):
		return title
	case agent == "cowork-cloud" || surface == "cloud":
		return "Cloud session" + clock
	}
	tool := scan.AgentLabel[agent]
	if tool == "" {
		tool = agent
	}
	return waits.SessionTitle("", tool, id)
}

// Project is the project of a session, "no project" when there is none.
func Project(p string) string {
	if p == "" {
		return "no project"
	}
	return p
}
