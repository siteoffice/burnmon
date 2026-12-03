//go:build !windows

package fatalbox

import (
	"fmt"
	"os"
)

// Show writes the text to stderr: a terminal start has a place to read it.
func Show(caption, text string) {
	fmt.Fprintf(os.Stderr, "%s: %s\n", caption, text)
}
