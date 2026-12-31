package dataset

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"burnmon/internal/pricing"
)

func codexTurn(minute string, ordinal string) string {
	return `{"timestamp":"2026-09-16T20:` + minute + `:00.000Z","ordinal":` + ordinal + `,"type":"event_msg","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":1000,"cached_input_tokens":0,"cache_write_input_tokens":0,"output_tokens":50,"reasoning_output_tokens":0,"total_tokens":1050},"model_context_window":272000}}}` + "\n"
}

// offEnv is a store with a Claude Code folder, a Cowork folder and a folder
// with one Codex rollout. All rows are made up.
func offEnv(t *testing.T) (*keepHistoryEnv, pricing.Config, string) {
	t.Helper()
	env := newKeepHistoryEnv(t)
	cowork := filepath.Join(env.srcDir, "local-agent-mode-sessions")
	other := filepath.Join(t.TempDir(), "codex")
	for _, d := range []string{cowork, other} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// The later day of the fixture, so it is not a duplicate of another file.
	body := strings.ReplaceAll(string(env.fix), "2026-09-10", "2026-09-12")
	body = strings.ReplaceAll(body, "req-", "cowork-req-")
	if err := os.WriteFile(filepath.Join(cowork, "sess-w.jsonl"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	rollout := filepath.Join(other, "rollout-2026-09-16T22-00-00-made-up.jsonl")
	meta := `{"timestamp":"2026-09-16T20:00:00.000Z","ordinal":0,"type":"session_meta","payload":{"session_id":"made-up","id":"made-up","cwd":"C:\\proj\\demo","originator":"codex-tui","cli_version":"0.154.0","source":"cli","model_provider":"openai"}}` + "\n" +
		`{"timestamp":"2026-09-16T20:00:01.000Z","type":"turn_context","payload":{"turn_id":"t1","cwd":"C:\\proj\\demo","model":"gpt-5-codex"}}` + "\n"
	if err := os.WriteFile(rollout, []byte(meta+codexTurn("10", "2")), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := pricing.Defaults()
	cfg.ExtraSources = []string{other}
	return env, cfg, rollout
}

func agentTokens(t *testing.T, env *keepHistoryEnv) map[string]int64 {
	t.Helper()
	evs, err := env.st.AllEvents()
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]int64{}
	for _, e := range evs {
		out[e.Agent] += e.Input + e.Output
	}
	return out
}

func TestToolOffKeepsHistory(t *testing.T) {
	for _, keep := range []bool{true, false} {
		env, cfg, rollout := offEnv(t)
		cfg.KeepHistory = keep
		if _, err := env.collect(t, &cfg); err != nil {
			t.Fatal(err)
		}
		before := agentTokens(t, env)
		if before["codex"] == 0 || before["cowork"] == 0 || before["claude-code"] == 0 {
			t.Fatalf("setup: %v", before)
		}
		env.st.SetHidden([]string{"codex", "cowork"})
		if _, err := env.collect(t, &cfg); err != nil {
			t.Fatal(err)
		}
		off := agentTokens(t, env)
		if off["codex"] != 0 || off["cowork"] != 0 || off["claude-code"] != before["claude-code"] {
			t.Fatalf("keep %v, off: %v", keep, off)
		}
		// The file of a tool that is off goes: its history stays.
		if err := os.Remove(rollout); err != nil {
			t.Fatal(err)
		}
		if _, err := env.collect(t, &cfg); err != nil {
			t.Fatal(err)
		}
		env.st.SetHidden(nil)
		after := agentTokens(t, env)
		for agent, n := range before {
			if after[agent] != n {
				t.Fatalf("keep %v: %s after on = %d, want %d", keep, agent, after[agent], n)
			}
		}
	}
}

func TestToolOffIsNotRead(t *testing.T) {
	env, cfg, rollout := offEnv(t)
	env.st.SetHidden([]string{"codex"})
	if _, err := env.collect(t, &cfg); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(rollout, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(codexTurn("12", "3")); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if err := env.c.IngestFile(&cfg, rollout); err != nil {
		t.Fatal(err)
	}
	if _, _, _, seen, err := env.st.Cursor(rollout); err != nil || seen {
		t.Fatalf("the file of a tool that is off was read (cursor %v, %v)", seen, err)
	}
	env.st.SetHidden(nil)
	if got := agentTokens(t, env)["codex"]; got != 0 {
		t.Fatalf("stored while off: %d tokens", got)
	}
	for range 2 {
		if _, err := env.collect(t, &cfg); err != nil {
			t.Fatal(err)
		}
	}
	if got := agentTokens(t, env)["codex"]; got != 2100 {
		t.Fatalf("after on: %d codex tokens, want both turns once (2100)", got)
	}
}

// With every tool that has files off, the page still gets an empty report and
// not an error that would leave the old totals on screen.
func TestEveryToolOffIsAnEmptyReport(t *testing.T) {
	env, cfg, _ := offEnv(t)
	env.st.SetHidden([]string{"claude-code", "cowork", "codex"})
	p, err := env.collect(t, &cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Sessions) != 0 {
		t.Fatalf("%d sessions", len(p.Sessions))
	}
}
