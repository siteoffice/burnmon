package dataset

import (
	"bytes"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"burnmon/internal/pricing"
)

// A folder of extra_sources is a root: a rollout-*.jsonl in it is read as
// Codex, any other .jsonl as Claude, each counted once. A folder that does not
// exist is named once in the log.
func TestExtraSourcesReachTheirAdapter(t *testing.T) {
	home := t.TempDir()
	for _, k := range []string{"HOME", "USERPROFILE", "APPDATA", "LOCALAPPDATA", "XDG_CONFIG_HOME", "CODEX_HOME", "CLAUDE_CONFIG_DIR"} {
		t.Setenv(k, home)
	}
	env := newKeepHistoryEnv(t)
	codexTrail := strings.Join([]string{
		`{"timestamp":"2026-09-22T10:41:36.550Z","type":"session_meta","payload":{"session_id":"cx1","id":"cx1","cwd":"C:\\proj\\demo","originator":"codex-tui","source":"cli"}}`,
		`{"timestamp":"2026-09-22T10:41:40.000Z","type":"event_msg","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":500,"cached_input_tokens":0,"output_tokens":20,"total_tokens":520}}}}`,
	}, "\n") + "\n"
	rollout := filepath.Join(env.srcDir, "rollout-2026-09-22T10-41-36-cx1.jsonl")
	if err := os.WriteFile(rollout, []byte(codexTrail), 0o644); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(t.TempDir(), "gone")

	var logged bytes.Buffer
	log.SetOutput(&logged)
	defer log.SetOutput(os.Stderr)

	cfg := pricing.Defaults()
	cfg.WSLScan = "off"
	cfg.ExtraSources = []string{env.srcDir, missing}
	opts := CollectOpts{Seat: "Standard", MonthsN: 1200, RefreshSlow: true}
	for range 2 {
		if _, err := env.c.Collect(&cfg, opts, nil); err != nil {
			t.Fatal(err)
		}
	}
	events, err := env.st.AllEvents()
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]int{}
	for _, e := range events {
		if e.Model == "" && e.Input == 0 && e.Output == 0 {
			continue
		}
		got[e.Vendor]++
	}
	// sess-a and sess-b hold the same two request ids in two sessions.
	if got["anthropic"] != 4 || got["openai"] != 1 {
		t.Errorf("turns per vendor = %v, want anthropic 4 and openai 1", got)
	}
	if n := strings.Count(logged.String(), missing); n != 1 {
		t.Errorf("missing folder named %d time(s), want 1", n)
	}
}
