//go:build !windows

package main

func pressHold(uintptr, float64, float64) error { return errNotOnThisOS }
func pressRelease() error                       { return errNotOnThisOS }
