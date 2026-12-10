//go:build !windows

package main

import "os/exec"

// hideChainWindow does nothing off Windows: no console window appears there.
func hideChainWindow(cmd *exec.Cmd) {}
