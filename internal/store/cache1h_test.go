package store

import (
	"path/filepath"
	"testing"
	"time"

	"burnmon/internal/pricing"
	"burnmon/internal/schema"
)

func cache1hStore(t *testing.T, evs []schema.Event) *Store {
	t.Helper()
	st, err := Open(filepath.Join(t.TempDir(), "burnmon.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	if err := st.UpsertEvents(evs); err != nil {
		t.Fatal(err)
	}
	return st
}

func i64(v int64) *int64 { return &v }

func cacheEvent(req string, at time.Time, in int64, cw, cw1h *int64) schema.Event {
	return schema.Event{Vendor: "anthropic", Agent: "claude-code", Surface: "cli", SessionID: "s1",
		RequestID: req, Model: "claude-haiku-5-5", Entrypoint: "sdk-cli", Project: "p", At: at,
		Input: in, Output: 10, CacheWrite: cw, CacheWrite1h: cw1h}
}

// E11-2: a request whose prompt is exactly 100,000 tokens is not a long prompt.
func TestSessionTotalsBoundaryExactly100000(t *testing.T) {
	at := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	st := cache1hStore(t, []schema.Event{
		cacheEvent("exact", at, pricing.LongPromptTokens, nil, nil),
		cacheEvent("over", at.Add(time.Minute), pricing.LongPromptTokens+1, nil, nil),
	})
	rows, err := st.SessionTotals([]SessionKey{{Vendor: "anthropic", SessionID: "s1"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("want two groups (short and long), got %+v", rows)
	}
	for _, r := range rows {
		switch r.Input {
		case pricing.LongPromptTokens:
			if r.LongPrompt {
				t.Error("a request of exactly 100,000 tokens must not be a long prompt")
			}
		case pricing.LongPromptTokens + 1:
			if !r.LongPrompt {
				t.Error("a request of 100,001 tokens must be a long prompt")
			}
		default:
			t.Errorf("unexpected group %+v", r)
		}
	}
}

// E11-4: the one-hour share survives the store and is summed per group.
func TestCacheWrite1hStoredAndSummed(t *testing.T) {
	at := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	st := cache1hStore(t, []schema.Event{
		cacheEvent("a", at, 5, i64(300), i64(200)),
		cacheEvent("b", at.Add(time.Minute), 5, i64(100), nil),
	})
	all, err := st.AllEvents()
	if err != nil {
		t.Fatal(err)
	}
	var have1h, none int
	for _, e := range all {
		if e.CacheWrite1h != nil && *e.CacheWrite1h == 200 {
			have1h++
		} else if e.CacheWrite1h == nil {
			none++
		}
	}
	if have1h != 1 || none != 1 {
		t.Fatalf("round trip lost the field: %+v", all)
	}
	tot, err := st.SessionTotals([]SessionKey{{Vendor: "anthropic", SessionID: "s1"}})
	if err != nil || len(tot) != 1 {
		t.Fatalf("totals %v err %v", tot, err)
	}
	if tot[0].CacheWrite != 400 || tot[0].CacheWrite1h != 200 {
		t.Fatalf("CacheWrite %d, CacheWrite1h %d, want 400 and 200", tot[0].CacheWrite, tot[0].CacheWrite1h)
	}
	un, err := st.UnattendedSessions(at.Add(-time.Hour), at.Add(time.Hour))
	if err != nil || len(un) != 1 {
		t.Fatalf("unattended %v err %v", un, err)
	}
	if un[0].CacheWrite1h != 200 {
		t.Fatalf("unattended CacheWrite1h = %d, want 200", un[0].CacheWrite1h)
	}
}
