package main

import (
	"encoding/json"
	"fmt"
	"io"
	"time"

	"burnmon/internal/machine"
	"burnmon/internal/rules"
	"burnmon/internal/settings"
)

const machineUsage = "usage: znd machine --json [--full]   (read command)"

// machineEnv is what the read command machine needs: how to read the machine, the lines of the checks, the
// scanner names, the walls and the clock. Tests inject fakes.
type machineEnv struct {
	Collect  func(full bool) machine.Input
	Limits   map[string]settings.MachineLimit
	Scanners []string
	Walls    []rules.Wall
	// WallsError is set when the walls could not be read.
	WallsError string
	Now        func() time.Time
}

// machineDoc is the document of znd machine --json: the report, and the text of every fix snippet a check
// points at. Both snippets and the stop snippet of a lane are text for a hand step; znd never runs them.
type machineDoc struct {
	machine.Report
	Snippets map[string]string `json:"snippets"`
}

// runMachine is the read command machine: the checks of this machine and the lanes that hold it. It takes
// neither --dry-run nor --yes (exit 2), changes nothing and writes no audit line. --full adds the slow
// checks. The command line of a process never leaves the command.
func runMachine(args []string, stdout, stderr io.Writer, d deps) int {
	full := false
	for _, a := range args {
		switch a {
		case "--dry-run", "--yes":
			fmt.Fprintln(stderr, "znd machine is a read command: it takes no --dry-run and no --yes")
			return exitUsage
		case "--json", "-json":
		case "--full":
			full = true
		default:
			fmt.Fprintf(stderr, "unknown argument %s\n%s\n", a, machineUsage)
			return exitUsage
		}
	}
	if d.machine == nil {
		fmt.Fprintln(stderr, "znd machine has no machine to read here")
		return exitFailed
	}
	env := d.machine()
	rep := machine.Evaluate(env.Collect(full), machine.Config{Limits: env.Limits, Scanners: env.Scanners, Walls: env.Walls, WallsError: env.WallsError, Now: env.Now()})
	doc := machineDoc{Report: rep, Snippets: map[string]string{}}
	for _, c := range rep.Checks {
		if c.FixSnippetID != "" {
			doc.Snippets[c.FixSnippetID] = fixSnippet(c.FixSnippetID, c.Subject)
		}
	}
	for i := range doc.Lanes {
		doc.Lanes[i].StopSnippet = stopSnippet(doc.Lanes[i])
	}
	b, err := json.Marshal(doc)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitFailed
	}
	fmt.Fprintln(stdout, string(b))
	return exitOK
}

// realMachineEnv is the environment of the real laptop: the sources of internal\machine, and the lines,
// scanner names and walls from znd.json and the rule files.
func realMachineEnv(exeDir, dataDir string) machineEnv {
	walls, err := rules.WallTerms(rules.Env{ExeDir: exeDir, DataDir: dataDir})
	env := machineEnv{
		Collect:  machine.Collect,
		Limits:   settings.MachineThresholds(exeDir, dataDir),
		Scanners: settings.MachineScanners(exeDir, dataDir),
		Walls:    walls,
		Now:      time.Now,
	}
	if err != nil {
		env.WallsError = err.Error()
	}
	return env
}
