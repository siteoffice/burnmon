package scan

import (
	"reflect"
	"testing"
	"time"
)

// A read command must not pay the WSL probe on every run: the result is kept
// for 10 minutes, then probed again.
func TestProbeMemoKeepsResultForTenMinutes(t *testing.T) {
	m := newProbeMemo(10 * time.Minute)
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	m.now = func() time.Time { return now }
	calls := 0
	probe := func() []string { calls++; return []string{"a", "b"} }

	first := m.get("k", probe)
	now = now.Add(9*time.Minute + 59*time.Second)
	second := m.get("k", probe)
	if calls != 1 {
		t.Fatalf("probe ran %d times within 10 minutes, want 1", calls)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("memo returned %v, want %v", second, first)
	}

	now = now.Add(2 * time.Second)
	m.get("k", probe)
	if calls != 2 {
		t.Fatalf("probe ran %d times after 10 minutes, want 2", calls)
	}
}

// An empty result (WSL absent, or the probe timed out) is remembered too: that
// is the case that cost 5 s on every run.
func TestProbeMemoKeepsEmptyResult(t *testing.T) {
	m := newProbeMemo(10 * time.Minute)
	calls := 0
	probe := func() []string { calls++; return nil }
	m.get("k", probe)
	m.get("k", probe)
	if calls != 1 {
		t.Fatalf("probe ran %d times for an empty result, want 1", calls)
	}
}

// Two different probes (Claude projects, Codex sessions) do not share a result.
func TestProbeMemoKeysAreSeparate(t *testing.T) {
	m := newProbeMemo(10 * time.Minute)
	a := m.get("claude", func() []string { return []string{"x"} })
	b := m.get("codex", func() []string { return []string{"y"} })
	if reflect.DeepEqual(a, b) {
		t.Fatalf("keys shared a result: %v and %v", a, b)
	}
}

// The caller may change the slice it gets back without changing the memo.
func TestProbeMemoReturnsACopy(t *testing.T) {
	m := newProbeMemo(10 * time.Minute)
	probe := func() []string { return []string{"x"} }
	got := m.get("k", probe)
	got[0] = "changed"
	if again := m.get("k", probe); again[0] != "x" {
		t.Fatalf("memo changed through the returned slice: %v", again)
	}
}
