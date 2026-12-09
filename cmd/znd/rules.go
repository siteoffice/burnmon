package main

import (
	"encoding/json"
	"fmt"
	"io"

	"burnmon/internal/rules"
)

const rulesUsage = "usage: znd rules --json   (read command)"

// runRules is the read command rules: every rule ZND keeps, who guards it and what it caught. It
// takes neither --dry-run nor --yes (exit 2), changes nothing and writes no audit line. A rules.json
// that is not valid JSON is named in the report, with exit 0: the default rules still show.
func runRules(args []string, stdout, stderr io.Writer, d deps) int {
	for _, a := range args {
		switch a {
		case "--dry-run", "--yes":
			fmt.Fprintln(stderr, "znd rules is a read command: it takes no --dry-run and no --yes")
			return exitUsage
		case "--json", "-json":
		default:
			fmt.Fprintf(stderr, "unknown argument %s\n%s\n", a, rulesUsage)
			return exitUsage
		}
	}
	if d.rules == nil {
		fmt.Fprintln(stderr, "znd rules has no folders to read here")
		return exitFailed
	}
	b, err := json.MarshalIndent(rules.Evaluate(d.rules()), "", "  ")
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitFailed
	}
	fmt.Fprintln(stdout, string(b))
	return exitOK
}
