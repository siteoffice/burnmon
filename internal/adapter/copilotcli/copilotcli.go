// Package copilotcli reads the GitHub Copilot CLI's own SQLite state
// database (WAL mode) and turns its sessions into schema.Events.
//
// A2 confirmed the plan's assumption ("token totals in data.db, written at
// session end") false on two counts (SESSION_LOG.md, v0.2 43B), on a live
// install (COPILOT_HOME `~/.copilot`, Copilot CLI running, PID observed)
// plus three real fixture sessions recorded there the same day:
//
//  1. Wrong file. There is no `data.db`. The store is `session-store.db`
//     (+ `-wal`/`-shm`), under COPILOT_HOME (default `~/.copilot`).
//  2. Wrong timing. Usage is not written once at session close. Table
//     `assistant_usage_events` gets one row per API call, seconds apart,
//     while the turn is in progress (57 rows over ~30 minutes of one
//     conversation, observed live). Neither `sessions` nor `turns` nor
//     `session-state/<uuid>/workspace.yaml` carries an `ended_at`, `status`
//     or `closed` column: "session closed" is not a fact this store
//     records at all.
//
// Design: one Event per usage row, that is per API call, keyed by session id
// and row id. A row's input_tokens counts the whole prompt of that call, so
// input is what remains after the cache read and the cache write. At is the
// row's own created_at (a real, recent timestamp while the CLI is active), so
// internal/live's generic last-event-recency window decides running vs
// finished as it does for every other adapter, with no adapter-side "wait for
// close" logic.
package copilotcli

import (
	"database/sql"
	"os"
	"path/filepath"
	"strconv"
	"time"

	_ "modernc.org/sqlite"

	"burnmon/internal/schema"
)

// DefaultDBPath is COPILOT_HOME's `session-store.db` (COPILOT_HOME default
// `~/.copilot`), where Wilco's own install has been found. Empty (not an
// error) when the home directory can't be resolved or the file does not
// exist, so a caller can treat "no Copilot CLI installed" the same as "no
// roots" elsewhere in burnmon.
func DefaultDBPath() string {
	home := os.Getenv("COPILOT_HOME")
	if home == "" {
		h, err := os.UserHomeDir()
		if err != nil || h == "" {
			return ""
		}
		home = filepath.Join(h, ".copilot")
	}
	p := filepath.Join(home, "session-store.db")
	if _, err := os.Stat(p); err != nil {
		return ""
	}
	return p
}

// PollOnce opens dbPath read-only (WAL mode: a concurrent Copilot CLI write
// never blocks or corrupts this read) and returns one Event per recorded usage
// event, current as of this call. No offset
// or cursor: call this every 5 seconds (A1's poll interval, reused here) and
// pass every row straight to store.UpsertEvents.
func PollOnce(dbPath string) ([]schema.Event, error) {
	db, err := sql.Open("sqlite", "file:"+dbPath+"?mode=ro&_pragma=busy_timeout(2000)")
	if err != nil {
		return nil, err
	}
	defer db.Close()

	rows, err := db.Query(`
SELECT s.id, e.id, s.cwd, COALESCE(e.model, ''), COALESCE(e.input_tokens, 0), COALESCE(e.output_tokens, 0),
	COALESCE(e.cache_read_tokens, 0), COALESCE(e.cache_write_tokens, 0), COALESCE(e.reasoning_tokens, 0), e.created_at
FROM sessions s
JOIN assistant_usage_events e ON e.session_id = s.id
ORDER BY e.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []schema.Event
	for rows.Next() {
		var id, model, createdAt string
		var row int64
		var cwd sql.NullString
		var input, output, cacheRead, cacheWrite, reasoning int64
		if err := rows.Scan(&id, &row, &cwd, &model, &input, &output,
			&cacheRead, &cacheWrite, &reasoning, &createdAt); err != nil {
			return nil, err
		}

		at, err := time.Parse(time.RFC3339Nano, createdAt)
		if err != nil {
			// The column's default, datetime('now'), is UTC without a zone.
			at, err = time.Parse(time.DateTime, createdAt)
		}
		if err != nil {
			at = time.Now().UTC()
		}

		events = append(events, schema.Event{
			Vendor:     "github",
			Agent:      "copilot-cli",
			Surface:    "cli",
			SessionID:  id,
			RequestID:  id + ":" + strconv.FormatInt(row, 10),
			At:         at.UTC(),
			Model:      model,
			Project:    cwd.String,
			Input:      max(input-cacheRead-cacheWrite, 0),
			CacheWrite: &cacheWrite,
			CacheRead:  &cacheRead,
			Output:     output,
			Reasoning:  &reasoning,
		})
	}
	return events, rows.Err()
}
