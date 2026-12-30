//go:build !windows

package main

import "os"

// stdinIsConsole says whether standard input is a terminal. /dev/null is a
// character device too, so it is ruled out by name.
func stdinIsConsole() bool {
	in, err := os.Stdin.Stat()
	if err != nil || in.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	null, err := os.Stat(os.DevNull)
	return err != nil || !os.SameFile(in, null)
}
