package main

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"burnmon/internal/act"
)

// logTo is the audit file of env and who is asking, for internal\act.
func (d deps) logTo(env auditEnv) act.Log {
	return d.withPerson(act.Log{Path: env.Path, Now: env.Now, Caller: d.who()})
}

// withPerson adds what tells whether a person asked: a console on standard
// input and the recorded ship verdicts.
func (d deps) withPerson(l act.Log) act.Log {
	l.Console = d.console != nil && d.console()
	l.Verdicts = d.verdicts
	return l
}

// takeSeen cuts "--seen <hash>" out of the arguments. It is false for --seen
// without a value.
func takeSeen(args []string) (rest []string, seen string, ok bool) {
	for i := 0; i < len(args); i++ {
		if args[i] != "--seen" {
			rest = append(rest, args[i])
			continue
		}
		if i+1 >= len(args) || args[i+1] == "" || strings.HasPrefix(args[i+1], "--") {
			return nil, "", false
		}
		i++
		seen = args[i]
	}
	return rest, seen, true
}

const seenNeedsValue = "--seen needs a value: the hash of the dry run"

// showPlan ends a dry run with the hash that --seen takes. It goes to stderr,
// so the text and the JSON that a panel reads on stdout stay as they are.
// answer and git print it on stdout.
func showPlan(stderr io.Writer, p act.Plan) {
	fmt.Fprintln(stderr, "# plan "+p.Hash())
}

// who names the caller of this command, for every log line it writes.
func (d deps) who() string {
	if d.caller == nil {
		return act.CallerUnknown
	}
	return d.caller()
}

// auditTo is the audit environment of d. Without one the path is empty, so no
// line can be written and nothing runs.
func (d deps) auditTo() auditEnv {
	if d.audit == nil {
		return auditEnv{}
	}
	return d.audit()
}

// actExit turns an error of internal\act into the line on stderr and the exit
// code. nothing says what did not happen.
func actExit(stderr io.Writer, nothing string, err error) int {
	switch {
	case errors.Is(err, act.ErrNoLog):
		why := strings.TrimPrefix(err.Error(), act.ErrNoLog.Error()+": ")
		fmt.Fprintf(stderr, "refused: the audit line cannot be written, %s: %s\n", nothing, why)
		return exitRefused
	case errors.Is(err, act.ErrResultLine):
		fmt.Fprintln(stderr, err)
		return exitFailed
	case errors.Is(err, act.ErrNotSeen):
		fmt.Fprintln(stderr, "refused: "+err.Error())
		return exitUsage
	case errors.Is(err, act.ErrChanged):
		fmt.Fprintln(stderr, "refused: "+err.Error())
		return exitChanged
	}
	fmt.Fprintln(stderr, "refused: "+err.Error())
	return exitRefused
}
