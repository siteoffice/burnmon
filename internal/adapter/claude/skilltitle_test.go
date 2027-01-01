package claude

import (
	"os"
	"path/filepath"
	"testing"
)

// A text a skill puts in the chat is not a title: the next message of the
// person is.
func TestSkillTextTitle(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.jsonl")
	trail := `{"type":"user","message":{"content":[{"type":"text","text":"Base directory for this skill: C:\\made-up\\skills\\one\n\n# One"}]}}
{"type":"user","message":{"content":"fix the parser"}}
{"type":"assistant","requestId":"r1","sessionId":"s","timestamp":"2026-12-29T10:00:00.000Z","message":{"model":"claude-sonnet-4-5","usage":{"input_tokens":1,"output_tokens":1}}}
`
	if err := os.WriteFile(p, []byte(trail), 0o600); err != nil {
		t.Fatal(err)
	}
	events, _, _, err := Adapter{}.Parse(p, 0)
	if err != nil || len(events) != 1 || events[0].Title != "fix the parser" {
		t.Fatalf("%v %+v", err, events)
	}
}
