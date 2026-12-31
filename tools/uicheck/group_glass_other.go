//go:build !windows

package main

func glassOrigin(uintptr) (x, y, scale float64, err error) { return 0, 0, 0, errNotOnThisOS }

func caseGlassMemory(uintptr, []string) error { return errNotOnThisOS }

func caseClassicMemory(uintptr, []string) error { return errNotOnThisOS }
