package live

import (
	"path/filepath"
	"testing"
	"time"

	"burnmon/internal/schema"
	"burnmon/internal/store"
)

// Lane A run E, repair (c): a `claude -p` run (entrypoint sdk-cli) whose last
// turn ended reads "dormant", the state word the code already has for an ended
// session, and no open ask tool of it counts. An interactive session in the
// same shape stays "waiting".
func TestApplyStagesUnattendedEndedIsDormant(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	mk := func(sid, entry string) schema.Event {
		return schema.Event{Vendor: "anthropic", Agent: "claude-code", Surface: "cli", SessionID: sid, RequestID: "r-" + sid,
			Model: "claude-sonnet-5", At: now.Add(-30 * time.Second), Input: 100, Output: 10, Entrypoint: entry}
	}
	events := []schema.Event{mk("headless", "sdk-cli"), mk("human", "cli")}
	st, err := store.Open(filepath.Join(t.TempDir(), "burnmon.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := st.UpsertEvents(events); err != nil {
		t.Fatal(err)
	}
	cfg := testConfig()
	snap := BuildSnapshot(events, cfg, now)
	if err := ApplyStages(snap.Sessions, st, now); err != nil {
		t.Fatal(err)
	}
	got := map[string]*Session{}
	for _, s := range snap.Sessions {
		got[s.SessionID] = s
	}
	if h := got["headless"]; h == nil || !h.Unattended || h.Stage != "dormant" || h.AskOpen {
		t.Errorf("headless run: %+v", h)
	}
	if u := got["human"]; u == nil || u.Unattended || u.Stage != "waiting" {
		t.Errorf("interactive session: %+v", u)
	}
}
