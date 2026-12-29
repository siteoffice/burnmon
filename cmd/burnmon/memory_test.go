package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"burnmon/internal/pricing"
	"burnmon/internal/store"
)

// A rebuild reads every row and renders the whole page. It gives that memory
// back to Windows when it ends.
func TestRebuildReleasesMemory(t *testing.T) {
	home := t.TempDir()
	for _, env := range []string{"LOCALAPPDATA", "APPDATA", "USERPROFILE", "HOME", "CLAUDE_CONFIG_DIR", "CODEX_HOME", "COPILOT_HOME", "HERMES_HOME"} {
		t.Setenv(env, home)
	}
	st, err := store.Open(filepath.Join(home, "burnmon.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	a := &app{cfg: pricing.Defaults(), seat: "Premium", htmlPath: filepath.Join(home, "page.html")}
	a.cache.Store = st
	dir := filepath.Join(home, "projects", "C--fixture-demo")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	line := `{"type":"assistant","sessionId":"made-up","requestId":"r1","uuid":"u1","cwd":"C:\\fixture\\demo","timestamp":"` +
		time.Now().UTC().Format(time.RFC3339) + `","message":{"id":"m1","role":"assistant","model":"claude-sonnet-5","usage":{"input_tokens":1,"output_tokens":1}}}` + "\n"
	if err := os.WriteFile(filepath.Join(dir, "made-up.jsonl"), []byte(line), 0o600); err != nil {
		t.Fatal(err)
	}
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	if _, err := a.rebuild(false, nil); err != nil {
		t.Fatal(err)
	}
	runtime.ReadMemStats(&after)
	if after.NumForcedGC == before.NumForcedGC {
		t.Error("the memory was not released after the rebuild")
	}
}
