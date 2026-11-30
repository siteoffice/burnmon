package claude

import (
	"os"
	"path/filepath"
	"testing"
)

// The adapter carries the transcript's entrypoint onto each event, so the
// store can tell a `claude -p` run (sdk-cli) from an interactive one.
func TestParseCarriesEntrypoint(t *testing.T) {
	cases := []struct{ name, field, want string }{
		{"headless", `"entrypoint":"sdk-cli",`, "sdk-cli"},
		{"interactive", `"entrypoint":"cli",`, "cli"},
		{"absent", ``, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "s1.jsonl")
			lines := `{"type":"user",` + c.field + `"cwd":"/p","message":{"content":"hi"},"timestamp":"2026-11-30T10:00:00Z"}` + "\n" +
				`{"type":"assistant",` + c.field + `"cwd":"/p","requestId":"r1","timestamp":"2026-11-30T10:00:05Z","message":{"model":"claude-sonnet-5","usage":{"input_tokens":5,"output_tokens":7}}}` + "\n"
			if err := os.WriteFile(p, []byte(lines), 0o644); err != nil {
				t.Fatal(err)
			}
			events, _, _, err := Adapter{}.Parse(p, 0)
			if err != nil {
				t.Fatal(err)
			}
			if len(events) != 1 || events[0].Entrypoint != c.want {
				t.Fatalf("want one event with Entrypoint %q, got %+v", c.want, events)
			}
		})
	}
}
