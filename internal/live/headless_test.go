package live

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"burnmon/internal/adapter/claude"
)

// TestHeadlessTranscriptListedWhileRunning pins the lane A run D finding:
// a `claude -p` transcript (entrypoint "sdk-cli") parses and is listed like an
// interactive one while its last turn is inside the running window, and is
// dropped once it is past the window. Nothing in the adapter reads entrypoint.
func TestHeadlessTranscriptListedWhileRunning(t *testing.T) {
	now := time.Now().UTC()
	window := time.Duration(testConfig().RunningWindowSeconds()) * time.Second

	cases := []struct {
		name    string
		age     time.Duration
		wantRun bool
	}{
		{"inside window", window - time.Minute, true},
		{"past window", window + time.Minute, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "headless-1.jsonl")
			line := `{"type":"assistant","entrypoint":"sdk-cli","cwd":"/home/dev/proj",` +
				`"message":{"model":"claude-sonnet-5","usage":{"input_tokens":900,` +
				`"cache_read_input_tokens":100,"output_tokens":50}},"timestamp":"` +
				now.Add(-c.age).Format(time.RFC3339Nano) + `","requestId":"h1"}` + "\n"
			if err := os.WriteFile(path, []byte(line), 0o644); err != nil {
				t.Fatal(err)
			}
			events, _, _, err := claude.Adapter{}.Parse(path, 0)
			if err != nil {
				t.Fatal(err)
			}
			if len(events) != 1 {
				t.Fatalf("want 1 event from the sdk-cli transcript, got %d", len(events))
			}
			snap := BuildSnapshot(events, testConfig(), now)
			if got := len(snap.Sessions) == 1; got != c.wantRun {
				t.Fatalf("running=%v, want %v (sessions: %+v)", got, c.wantRun, snap.Sessions)
			}
		})
	}
}
