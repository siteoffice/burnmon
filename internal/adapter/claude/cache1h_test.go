package claude

import (
	"os"
	"path/filepath"
	"testing"
)

// E11-4: the adapter reads the one-hour share of the cache writes from
// usage.cache_creation.ephemeral_1h_input_tokens into its own event field.
func TestParseReadsEphemeral1hCacheWrite(t *testing.T) {
	cases := []struct {
		name  string
		usage string
		want  *int64
	}{
		{"with share", `"cache_creation_input_tokens":300,"cache_creation":{"ephemeral_5m_input_tokens":100,"ephemeral_1h_input_tokens":200}`, ptr(200)},
		{"absent", `"cache_creation_input_tokens":300`, nil},
		{"zero share", `"cache_creation_input_tokens":300,"cache_creation":{"ephemeral_1h_input_tokens":0}`, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "s1.jsonl")
			lines := `{"type":"user","cwd":"/p","message":{"content":"hi"},"timestamp":"2026-11-30T10:00:00Z"}` + "\n" +
				`{"type":"assistant","cwd":"/p","requestId":"r1","timestamp":"2026-11-30T10:00:05Z","message":{"model":"claude-sonnet-5-5","usage":{"input_tokens":5,"output_tokens":7,` + c.usage + `}}}` + "\n"
			if err := os.WriteFile(p, []byte(lines), 0o644); err != nil {
				t.Fatal(err)
			}
			events, _, _, err := Adapter{}.Parse(p, 0)
			if err != nil || len(events) != 1 {
				t.Fatalf("events %v err %v", events, err)
			}
			got := events[0].CacheWrite1h
			if (got == nil) != (c.want == nil) || (got != nil && *got != *c.want) {
				t.Fatalf("CacheWrite1h = %v, want %v", got, c.want)
			}
			if events[0].CacheWrite == nil || *events[0].CacheWrite != 300 {
				t.Fatalf("CacheWrite must stay the total of 300, got %v", events[0].CacheWrite)
			}
		})
	}
}

func ptr(v int64) *int64 { return &v }
