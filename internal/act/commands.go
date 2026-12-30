package act

// Weight says what it takes to confirm a command.
type Weight int

const (
	Light  Weight = iota + 1 // one press, with an undo
	Normal                   // plan, then confirm
	Hard                     // confirm needs the hash of the plan that was shown
)

// Command is one acting command.
type Command struct {
	Name   string
	Weight Weight
}

// Commands is every command that changes something through this package.
// answer, git land and git tag become Hard together with their --seen flag.
//
// Left outside on purpose:
//   - meter write runs at every status line and asks nobody.
//   - audit only writes a line for a caller that ran something itself.
//   - browser serve and browser mcp are started by the browser itself; serve keeps its own start line.
//   - update-mods goes away.
var Commands = []Command{
	{"answer", Normal},
	{"git save", Normal},
	{"git share", Normal},
	{"git land", Normal},
	{"git tag", Normal},
	{"git sync", Normal},
	{"run start", Normal},
	{"run quick", Normal},
	{"settings set", Normal},
	{"rules disable", Normal},
	{"rules enable", Normal},
	{"skills disable", Normal},
	{"skills enable", Normal},
	{"meter install", Normal},
	{"meter uninstall", Normal},
	{"browser start", Normal},
	{"browser stop", Normal},
	{"browser preview", Normal},
	{"browser preview-stop", Normal},
}

func weightOf(name string) (Weight, bool) {
	for _, c := range Commands {
		if c.Name == name {
			return c.Weight, true
		}
	}
	return 0, false
}
