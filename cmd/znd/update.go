package main

import (
	"fmt"
	"io"
	"strings"
	"time"

	"burnmon/internal/controls"
)

// version, commit and buildDate are set by build.ps1 through -ldflags "-X main.version=..." and the like.
// version is the release tag and stays empty in a build without a tag. All stay empty in a plain go build.
// The update route itself belongs to the update grill, not to this program.
var (
	version   string
	commit    string
	buildDate string
)

// versionLine is what --version prints: the release, or dev, with the commit and the date of the build.
func versionLine() string {
	v := version
	if v == "" {
		v = "dev"
	}
	if commit == "" {
		return "znd " + v + " (no stamp)"
	}
	return "znd " + v + " (" + commit + ", " + buildDate + ")"
}

// auditEnv is what the audit-writing commands need from the machine.
type auditEnv struct {
	Path string
	Now  func() time.Time
}

const auditUsage = "usage: znd audit --control <name> --target <text> --exit <code>"

// runAudit appends one audit line for a caller that ran something itself. It
// runs nothing, so it has no dry run.
func runAudit(args []string, stdout, stderr io.Writer, d deps) int {
	var control, target string
	var exit int
	var gotControl, gotTarget, gotExit bool
	for i := 0; i < len(args); i++ {
		a := args[i]
		if (a != "--control" && a != "--target" && a != "--exit") || i+1 >= len(args) {
			fmt.Fprintf(stderr, "unknown flag or missing value: %s\n%s\n", a, auditUsage)
			return exitUsage
		}
		i++
		switch a {
		case "--control":
			control, gotControl = args[i], true
		case "--target":
			target, gotTarget = args[i], true
		case "--exit":
			if _, err := fmt.Sscanf(args[i], "%d", &exit); err != nil || fmt.Sprint(exit) != args[i] {
				fmt.Fprintln(stderr, "--exit must be a whole number\n"+auditUsage)
				return exitUsage
			}
			gotExit = true
		}
	}
	if !gotControl || !gotTarget || !gotExit {
		fmt.Fprintln(stderr, auditUsage)
		return exitUsage
	}
	if len(control) < 1 || len(control) > 32 || strings.Trim(control, "abcdefghijklmnopqrstuvwxyz_") != "" {
		fmt.Fprintln(stderr, "the control name must match [a-z_]{1,32}")
		return exitUsage
	}
	if strings.ContainsAny(target, "\r\n") {
		fmt.Fprintln(stderr, "the target must not hold a line break")
		return exitUsage
	}
	if r := []rune(target); len(r) > 200 {
		target = string(r[:200])
	}
	env := d.audit()
	af, err := controls.OpenAudit(env.Path)
	if err != nil {
		fmt.Fprintln(stderr, "the audit line cannot be written: "+err.Error())
		return exitFailed
	}
	defer af.Close()
	line := controls.AuditLine{Time: env.Now().UTC().Format(time.RFC3339), Control: control, Target: target, ExitCode: exit, Caller: d.who()}
	if err := controls.WriteAudit(af, line); err != nil {
		fmt.Fprintln(stderr, "the audit line cannot be written: "+err.Error())
		return exitFailed
	}
	return exitOK
}
