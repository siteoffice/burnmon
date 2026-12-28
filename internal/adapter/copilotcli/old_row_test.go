package copilotcli_test

import (
	"path/filepath"
	"testing"
	"time"

	"burnmon/internal/schema"
	"burnmon/internal/store"
)

// call is one Copilot CLI call as the adapter emits it.
func call(req string, at time.Time, input, cacheRead, output int64) schema.Event {
	var cacheWrite int64
	return schema.Event{
		Vendor: "github", Agent: "copilot-cli", Surface: "cli", SessionID: "s", RequestID: req,
		At: at, Model: "claude-sonnet-4.6", Input: input, CacheRead: &cacheRead, CacheWrite: &cacheWrite, Output: output,
	}
}

func sessionTokens(t *testing.T, st *store.Store) int64 {
	t.Helper()
	rows, err := st.EventsForSession("s")
	if err != nil {
		t.Fatal(err)
	}
	var n int64
	for _, e := range rows {
		n += tokens(e)
	}
	return n
}

func openStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "burnmon.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	return st
}

var (
	day5 = time.Date(2026, 12, 5, 9, 0, 0, 0, time.UTC)
	day9 = time.Date(2026, 12, 9, 9, 0, 0, 0, time.UTC)
)

// Copilot can hold only part of a session. A read without the call of the old
// row leaves that row, so its tokens are not lost.
func TestOldRowStaysWhenTheReadDoesNotHoldItsCall(t *testing.T) {
	st := openStore(t)
	if err := st.UpsertEvents([]schema.Event{call("s", day5, 175_000, 0, 4_000)}); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := st.ReplaceCopilotCLI([]schema.Event{call("s:9", day9, 100, 0, 10)}); err != nil {
			t.Fatal(err)
		}
		if got := sessionTokens(t, st); got != 179_110 {
			t.Fatalf("tokens %d, want 179110", got)
		}
	}
}

// An older version that is still open writes its one row again, with the whole
// prompt as input. The store already holds that call, so the row goes, also
// when Copilot no longer holds the session. The row of an older version can
// carry the time of its read instead of the time of the call.
func TestOldRowWrittenAgainCountsOnce(t *testing.T) {
	for name, at := range map[string]time.Time{"time of the call": day9, "time of the read": day9.Add(time.Hour)} {
		t.Run(name, func(t *testing.T) {
			st := openStore(t)
			calls := []schema.Event{call("s:1", day5, 1_000, 0, 50), call("s:2", day9, 100, 5_000, 300)}
			if err := st.ReplaceCopilotCLI(calls); err != nil {
				t.Fatal(err)
			}
			want := sessionTokens(t, st)
			if err := st.UpsertEvents([]schema.Event{call("s", at, 5_100, 5_000, 300)}); err != nil {
				t.Fatal(err)
			}
			other := call("o:1", day9, 1, 0, 1)
			other.SessionID = "o"
			if err := st.ReplaceCopilotCLI([]schema.Event{other}); err != nil {
				t.Fatal(err)
			}
			if got := sessionTokens(t, st); got != want {
				t.Fatalf("tokens %d, want %d", got, want)
			}
		})
	}
}
