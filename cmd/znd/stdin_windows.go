package main

import (
	"os"
	"syscall"
)

// stdinIsConsole says whether standard input is a console. NUL and a pipe are
// not: only a console has a console mode.
func stdinIsConsole() bool {
	var mode uint32
	return syscall.GetConsoleMode(syscall.Handle(os.Stdin.Fd()), &mode) == nil
}
