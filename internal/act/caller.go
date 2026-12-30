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
	case "herdr-core", "windowsterminal", "code", "explorer":
		return CallerTerminal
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
	case mark && (who == "" || who == CallerTerminal):
		return agentPrefix + "claude"
	case who == "":
		return CallerUnknown
	}
	return who
}

// Caller says who started this program. A window passes CallerWindow itself.
func Caller() string {
	return CallerFrom(controls.ParentNames(), os.Getenv("CLAUDECODE") != "")
}
