package main

import (
	"testing"

	"burnmon/internal/jscheck"
)

// Each page script must parse (run B20, finding F1): the word-search page
// tests stay green on a script with a syntax error.
func TestPageScriptsParse(t *testing.T) {
	for name, html := range map[string]string{"page": pageHTML, "lamp": lampHTML, "lamp_card": lampCardHTML} {
		t.Run(name, func(t *testing.T) { jscheck.Parse(t, html) })
	}
}
