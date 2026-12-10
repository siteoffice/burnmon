package main

import (
	"encoding/json"
	"fmt"
	"io"

	"burnmon/internal/settings"
)

const gitListUsage = "usage: znd git list --json [--refresh] [--root <path>]   (read command)"

// runGitList is znd git list: it prints the Git reading cache as one JSON object. It is a read
// command: it takes no --dry-run and no --yes, runs git and gh only by the setting git_read, and
// writes only the cache file. --json is accepted and changes nothing.
func runGitList(args []string, stdout, stderr io.Writer, d deps) int {
	var env settings.GitListEnv
	switch {
	case d.gitList != nil:
		env = d.gitList()
	case d.settings != nil:
		s := d.settings()
		env = settings.GitListEnv{ExeDir: s.ExeDir, DataDir: s.DataDir}
	default:
		fmt.Fprintln(stderr, "znd git list has no folders to read here")
		return exitFailed
	}
	for i := 0; i < len(args); i++ {
		switch a := args[i]; a {
		case "--json", "-json":
		case "--refresh":
			env.Refresh = true
		case "--root":
			if i+1 >= len(args) {
				fmt.Fprintf(stderr, "--root needs a path\n%s\n", gitListUsage)
				return exitUsage
			}
			i++
			env.Root = args[i]
		case "--dry-run", "--yes":
			fmt.Fprintln(stderr, "znd git list is a read command: it takes no --dry-run and no --yes")
			return exitUsage
		default:
			fmt.Fprintf(stderr, "unknown argument %s\n%s\n", a, gitListUsage)
			return exitUsage
		}
	}
	res, err := settings.ReadGitList(env)
	if err != nil {
		fmt.Fprintln(stderr, "cannot read git: "+err.Error())
		return exitFailed
	}
	b, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitFailed
	}
	fmt.Fprintln(stdout, string(b))
	return exitOK
}
