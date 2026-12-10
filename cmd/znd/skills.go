package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"burnmon/internal/settings"
	"burnmon/internal/skills"
	"burnmon/internal/store"
)

const skillsUsage = "usage: znd skills --json   (read command)"

// runSkills is the read command skills: every installed skill, what its listing costs in every session
// and whether the BurnMon store shows it used. It takes neither --dry-run nor --yes (exit 2), changes
// nothing and writes no audit line. A store that is missing or cannot be read is named in the report
// ("store"), with exit 0: every verdict then reads "no data".
func runSkills(args []string, stdout, stderr io.Writer, d deps) int {
	if len(args) > 0 && (args[0] == "disable" || args[0] == "enable") {
		return runSkillsSwitch(args[0], args[1:], stdout, stderr, d)
	}
	if len(args) > 0 && args[0] == "toggle" {
		fmt.Fprintln(stderr, skillsSwitchUsage)
		return exitUsage
	}
	for _, a := range args {
		switch a {
		case "--dry-run", "--yes":
			fmt.Fprintln(stderr, "znd skills is a read command: it takes no --dry-run and no --yes")
			return exitUsage
		case "--json", "-json":
		default:
			fmt.Fprintf(stderr, "unknown argument %s\n%s\n", a, skillsUsage)
			return exitUsage
		}
	}
	if d.skills == nil {
		fmt.Fprintln(stderr, "znd skills has no folders to read here")
		return exitFailed
	}
	env := d.skills()
	if env.Close != nil {
		defer env.Close()
	}
	b, err := skills.Evaluate(env).JSON()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitFailed
	}
	fmt.Fprintln(stdout, string(b))
	return exitOK
}

// realSkillsEnv is the environment of the real laptop: the Claude folder of the user, the window from
// znd.json and the BurnMon store. The store is opened the way znd live opens it and only read. A
// store that does not exist is not created: the report says so.
func realSkillsEnv(exeDir, dataDir string) skills.Env {
	home, _ := os.UserHomeDir()
	e := skills.Env{ExeDir: exeDir, DataDir: dataDir, ClaudeDir: filepath.Join(home, ".claude"),
		WindowDays: settings.SkillsWindowDays(exeDir, dataDir), Now: time.Now}
	path, err := store.DefaultPath()
	if err != nil {
		e.StoreReason = "no usage data: BurnMon's store folder is not known"
		return e
	}
	if _, err := os.Stat(path); err != nil {
		e.StoreReason = "no usage data: open BurnMon Dev once so it writes the store"
		return e
	}
	st, err := store.Open(path)
	if err != nil {
		line, _, _ := strings.Cut(err.Error(), "\n")
		e.StoreReason = "no usage data: BurnMon's store cannot be opened (" + line + ")"
		return e
	}
	e.Close = func() { st.Close() }
	e.Calls = func(since time.Time) ([]skills.CallTotal, error) {
		rows, err := st.ToolCallTotals(since)
		if err != nil {
			return nil, err
		}
		out := make([]skills.CallTotal, 0, len(rows))
		for _, r := range rows {
			out = append(out, skills.CallTotal{Tool: r.Tool, Calls: r.Calls, Sessions: r.Sessions})
		}
		return out, nil
	}
	return e
}
