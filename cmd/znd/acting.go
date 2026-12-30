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
	return act.Log{Path: env.Path, Now: env.Now, Caller: d.who()}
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
	case errors.Is(err, act.ErrChanged):
		fmt.Fprintln(stderr, "refused: "+err.Error())
		return exitChanged
	}
	fmt.Fprintln(stderr, "refused: "+err.Error())
	return exitRefused
}
