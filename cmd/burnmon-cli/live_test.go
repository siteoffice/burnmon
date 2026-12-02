package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"time"

	"burnmon/internal/livecmd"
	"burnmon/internal/livecmd/livecmdtest"
	"burnmon/internal/pricing"
	"burnmon/internal/store"
)

// alias_live_same: "burnmon-cli live -json" and "burnmon-cli live --json" give
// the golden bytes that "znd live --json" gives (the test TestLiveJSONGolden in
// cmd\znd reads the same file), on a temp store and a fake collect pass.
func TestAliasLiveSame(t *testing.T) {
	old := liveEnv
	defer func() { liveEnv = old }()
	liveEnv = livecmd.Env{
		Now:       func() time.Time { return livecmdtest.FixedNow },
		StorePath: livecmdtest.Store(t),
		Collect:   func(*store.Store, *pricing.Config) error { return nil },
	}
	want, err := os.ReadFile(livecmdtest.GoldenPath)
	if err != nil {
		t.Fatalf("no golden: %v (run TestLiveJSONGolden in cmd\\znd with LIVE_GOLDEN_WRITE=1)", err)
	}
	for _, flag := range []string{"-json", "--json"} {
		var out bytes.Buffer
		if code := runLiveTo(&out, []string{flag}); code != 0 {
			t.Fatalf("%s: exit %d", flag, code)
		}
		if got := strings.ReplaceAll(out.String(), "\r\n", "\n"); got != strings.ReplaceAll(string(want), "\r\n", "\n") {
			t.Fatalf("%s: output differs from golden:\n%s", flag, got)
		}
	}
}
