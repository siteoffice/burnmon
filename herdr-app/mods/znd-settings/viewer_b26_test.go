package zndsettings

// Run B26, step 8: the file link opens the viewer beside a terminal. A centre view that covers the
// terminals is kept in znd.view.before and Terminals show first, so Back returns to the Settings view.

import (
	"regexp"
	"strings"
	"testing"
)

func TestFileLinkShowsTerminalsBeforeTheViewer(t *testing.T) {
	src := readFile(t, "main.js")
	open := src[strings.Index(src, "  openFile()"):strings.Index(src, "  openInViewer(")]
	if !strings.Contains(open, "this.openInViewer(") || strings.Contains(open, `run("pane.split"`) {
		t.Error("the file link must go through openInViewer, not call pane.split itself")
	}
	if !regexp.MustCompile(`openInViewer\([\s\S]{0,400}"znd.view.before"[\s\S]{0,400}"terminals"[\s\S]{0,400}pane\.split`).MatchString(src) {
		t.Error("openInViewer must keep the view in znd.view.before and show Terminals before pane.split")
	}
	if !strings.Contains(src, "function viewerSteps(") {
		t.Error("viewerSteps is missing")
	}
}
