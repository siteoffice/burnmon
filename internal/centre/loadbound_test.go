package centre

import (
	"os"
	"strings"
	"testing"
	"time"
)

// The tests shell out to the real git. Under the load of a full go test run a
// git status can pass 5 s, which read as a failed scan. The production bound
// stays GitStatusTimeout; its own test reads that constant (Q24, run RP).
func init() { gitStatusTimeout = time.Minute }

// The production bound is GitStatusTimeout (5 s). init above raises the var for the whole
// package, so this test reads the source: the var is declared from the constant and the
// runner passes the var to the context (RP.5 F11).
func TestGitStatusRunnerUsesProductionBound(t *testing.T) {
	if GitStatusTimeout != 5*time.Second {
		t.Fatalf("GitStatusTimeout = %v, want 5s", GitStatusTimeout)
	}
	b, err := os.ReadFile("gitexec.go")
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	for _, need := range []string{"var gitStatusTimeout = GitStatusTimeout", "context.WithTimeout(context.Background(), gitStatusTimeout)"} {
		if !strings.Contains(src, need) {
			t.Errorf("gitexec.go lacks %q", need)
		}
	}
}
