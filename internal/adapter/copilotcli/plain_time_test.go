package copilotcli_test

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"burnmon/internal/adapter/copilotcli"
)

// The table's default created_at is SQLite's datetime('now'), a UTC time
// without a zone. It is the time of the call, not of the read.
func TestPlainSQLiteTimeIsTheCallTime(t *testing.T) {
	path := filepath.Join(t.TempDir(), "session-store.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`
CREATE TABLE sessions (id TEXT PRIMARY KEY, cwd TEXT);
CREATE TABLE assistant_usage_events (id INTEGER PRIMARY KEY, session_id TEXT, model TEXT, input_tokens INTEGER,
	output_tokens INTEGER, cache_read_tokens INTEGER, cache_write_tokens INTEGER, reasoning_tokens INTEGER,
	created_at TEXT DEFAULT (datetime('now')));
INSERT INTO sessions VALUES ('s', 'p');
INSERT INTO assistant_usage_events (session_id, input_tokens, created_at) VALUES ('s', 1, '2026-12-01 10:00:00');`)
	if err != nil {
		t.Fatal(err)
	}
	db.Close()
	events, err := copilotcli.PollOnce(path)
	if err != nil {
		t.Fatal(err)
	}
	want := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	if len(events) != 1 || !events[0].At.Equal(want) {
		t.Fatalf("events %+v, want one at %v", events, want)
	}
}
