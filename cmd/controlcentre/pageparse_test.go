//go:build windows || darwin

package main

import (
	"testing"

	"burnmon/internal/jscheck"
)

// The page script must parse (run B20, finding F1): the word-search page
// tests stay green on a script with a syntax error.
func TestPageScriptParses(t *testing.T) { jscheck.Parse(t, pageHTML) }
