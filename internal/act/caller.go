package act

import (
	"os"
	"strings"

	"burnmon/internal/controls"
)

// Who asked, as it stands in the log. An agent is "agent " and its name.
const (
	CallerWindow   = "window"
	CallerHerdr    = "herdr"
	CallerTerminal = "terminal"
	CallerUnknown  = "not known"
	agentPrefix    = "agent "
)

// known is who a program name stands for, "" for a program that says nothing
// (a shell, a helper).
func known(exe string) string {
	n := strings.TrimSuffix(strings.ToLower(exe), ".exe")
	switch {
	case n == "claude" || n == "copilot":
		return agentPrefix + n
	case strings.HasPrefix(n, "codex"):
		return agentPrefix + "codex"
	}
	switch n {
	case "burnmon", "burnmon-dev", "controlcentre", "controlcentre-new":
		return CallerWindow
	case "herdr":
		return CallerHerdr
	case "herdr-core", "windowsterminal", "explorer":
		return CallerTerminal
	// An agent of VS Code runs in its terminal, where nobody can tell it from a
	// person.
	case "code", "code - insiders":
		return CallerUnknown
	}
	return ""
}

// CallerFrom says who asked, from the names of the parent processes (nearest
// first) and the mark that Claude Code sets for its own commands. The nearest
// known program decides. The mark counts when no program was found or the
// nearest one only hosts a terminal; Herdr and a window can inherit it from the
// session that started them.
func CallerFrom(parents []string, mark bool) string {
	who := ""
	for _, p := range parents {
		if who = known(p); who != "" {
			break
		}
	}
	switch {
	case mark && (who == "" || who == CallerTerminal || who == CallerUnknown):
		return agentPrefix + "claude"
	case who == "":
		return CallerUnknown
	}
	return who
}

// Person says whether the console on standard input counts as a person. The
// terminal of an editor does not.
func Person(parents []string, console bool) bool {
	for _, p := range parents {
		if who := known(p); who != "" {
			return console && who != CallerUnknown
		}
	}
	return console
}

// Caller says who started this program. A window passes CallerWindow itself.
func Caller() string {
	return CallerFrom(controls.ParentNames(), os.Getenv("CLAUDECODE") != "")
}
