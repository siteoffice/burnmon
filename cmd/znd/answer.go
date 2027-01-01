package main

import (
	"errors"
	"fmt"
	"io"

	"burnmon/internal/act"
)

// runAnswer answers a spec gate through internal\act and internal\controls. It
// offers Approve and SendBack only. --yes calls Preview then Run in this one
// process, so the preview token never leaves it. Run keeps its fresh gate check
// and writes its start line before it runs anything. --yes needs --seen, the
// hash the dry run printed. An agent and a script are refused.
func runAnswer(args []string, stdout, stderr io.Writer, d deps) int {
	args, seen, ok := takeSeen(args)
	if !ok {
		fmt.Fprintln(stderr, seenNeedsValue)
		return exitUsage
	}
	pos, dry, yes, bad := splitFlags(args)
	if bad != "" {
		fmt.Fprintf(stderr, "unknown flag %s\n%s\n", bad, usage)
		return exitUsage
	}
	if len(pos) != 2 || (pos[1] != "approve" && pos[1] != "send-back") {
		fmt.Fprintln(stderr, usage)
		return exitUsage
	}
	if dry == yes {
		fmt.Fprintln(stderr, "give exactly one of --dry-run and --yes")
		return exitUsage
	}
	z, err := d.zndConfig()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitUsage
	}
	control := controlsApprove
	if pos[1] == "send-back" {
		control = controlsSendBack
	}
	svc := newService(d, z)
	log := d.withPerson(act.Log{Path: svc.Env.AuditPath, Now: svc.Env.Now, Caller: svc.Env.Caller})
	res, err := act.Gate(log, svc, act.GateRequest{Control: control, Target: pos[0], Yes: yes, Seen: seen, Wait: d.wait, Show: stdout})
	switch {
	case dry && errors.Is(err, act.ErrNotConfirmed):
		return exitOK
	case err != nil:
		return actExit(stderr, "nothing runs", err)
	}
	switch {
	case res.ExitCode == gateExitChanged:
		fmt.Fprintln(stderr, res.Refused)
		return exitChanged
	case res.ExitCode == gateExitVerdict:
		fmt.Fprintln(stderr, res.Refused)
		return exitVerdict
	case res.Failed:
		fmt.Fprintf(stderr, "failed with exit %d: %s\n", res.ExitCode, res.Line)
		return exitFailed
	}
	fmt.Fprintln(stdout, "decided")
	return exitOK
}
