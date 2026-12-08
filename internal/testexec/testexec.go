// Package testexec starts child processes for tests without a console window.
//
// On Windows a child of a console program that is started by `go test` gets a
// console window of its own, which flashes on screen for the length of the
// child. Tests start git, node, python and their own test binary many times,
// so every test child goes through this package. Elsewhere it changes nothing.
package testexec

import (
	"context"
	"os/exec"
)

// Command is exec.Command with the child's window hidden on Windows.
func Command(name string, args ...string) *exec.Cmd {
	cmd := exec.Command(name, args...)
	Hide(cmd)
	return cmd
}

// CommandContext is exec.CommandContext with the child's window hidden on Windows.
func CommandContext(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	Hide(cmd)
	return cmd
}
