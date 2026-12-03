package report

import (
	"testing"

	"burnmon/internal/jscheck"
)

// The dashboard scripts must parse (run B20, finding F1).
func TestTemplateScriptsParse(t *testing.T) { jscheck.Parse(t, tpl) }
