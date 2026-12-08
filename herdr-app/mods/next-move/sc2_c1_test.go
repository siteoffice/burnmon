package nextmove

// Chain A3, turn SC.2, C1: one slow or failed `znd waits` run keeps the last good list and
// banner and adds "znd is slow, <age>" in the muted colour. The red error shows after two
// failures in a row. No JavaScript runs: these tests read main.js and rules.json.

import (
	"strings"
	"testing"
)

func methodBody(t *testing.T, src, head string) string {
	t.Helper()
	at := strings.Index(src, head)
	if at < 0 {
		t.Fatalf("main.js has no %s", head)
	}
	body := src[at:]
	if end := strings.Index(body, "\n  }\n"); end > 0 {
		body = body[:end]
	}
	return body
}

func TestC1SlowRunKeepsLastGood(t *testing.T) {
	raw := rawRules(t)
	text, _ := raw["slow_text"].(string)
	if !strings.Contains(text, "{age}") {
		t.Errorf("rules.json slow_text = %q, want a text with {age}", text)
	}
	src := readFile(t, "main.js")
	refresh := methodBody(t, src, "  async refresh(")
	for _, need := range []string{"keepOnFailure(", "slowNote"} {
		if !strings.Contains(refresh, need) {
			t.Errorf("refresh lacks %q (C1)", need)
		}
	}
	keep := methodBody(t, src, "  keepOnFailure(")
	for _, need := range []string{"failStreak", "slow_text", "lastRunId"} {
		if !strings.Contains(keep, need) {
			t.Errorf("keepOnFailure lacks %q (C1)", need)
		}
	}
}

func TestC1SlowNoteIsMutedAndShown(t *testing.T) {
	src := readFile(t, "main.js")
	banner := methodBody(t, src, "  renderBanner(")
	// DA.03: the banner draws the note through slowChild, which holds the muted colour.
	if !strings.Contains(banner, "slowNote") || !strings.Contains(banner, "this.slowChild()") ||
		!strings.Contains(methodBody(t, src, "  slowChild("), `tok("text_muted")`) {
		t.Error("renderBanner does not show the slow note in the muted colour (C1)")
	}
	if !strings.Contains(methodBody(t, src, "  countLine("), "slowNote") {
		t.Error("countLine does not show the slow note (C1)")
	}
}
