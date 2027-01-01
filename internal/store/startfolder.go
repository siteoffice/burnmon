package store

import (
	"strings"

	"burnmon/internal/schema"
)

// keyClauses is the WHERE part that matches any of keys, with its arguments.
func keyClauses(keys []SessionKey) (string, []any) {
	clauses := make([]string, len(keys))
	args := make([]any, 0, len(keys)*2)
	for i, k := range keys {
		clauses[i] = "(vendor = ? AND session_id = ?)"
		args = append(args, k.Vendor, k.SessionID)
	}
	return "(" + strings.Join(clauses, " OR ") + ")", args
}

// StartFolders returns the folder of each session's first stored event that names
// one, in one read. A session with no folder is left out. SQLite takes the bare
// column from the row that holds the MIN. The times compare as times, not as text, the
// same as in LatestToolCalls.
func (s *Store) StartFolders(keys []SessionKey) (map[SessionKey]string, error) {
	out := map[SessionKey]string{}
	if len(keys) == 0 {
		return out, nil
	}
	where, args := keyClauses(keys)
	off, offArgs := s.shown("agent")
	rows, err := s.readDB.Query(`SELECT vendor, session_id, project, MIN(julianday(at)) FROM events WHERE `+where+off+` AND project <> '' GROUP BY vendor, session_id`, append(args, offArgs...)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var k SessionKey
		var project string
		var at any
		if err := rows.Scan(&k.Vendor, &k.SessionID, &project, &at); err != nil {
			return nil, err
		}
		out[k] = project
	}
	return out, rows.Err()
}

// LastTurns returns the newest real turn of each session, however old, in one read.
// A tool-only row is no turn, the same test as SessionTotals.
func (s *Store) LastTurns(keys []SessionKey) ([]schema.Event, error) {
	if len(keys) == 0 {
		return nil, nil
	}
	where, args := keyClauses(keys)
	off, offArgs := s.shown("agent")
	rows, err := s.readDB.Query(`SELECT `+eventColumns+` FROM (SELECT *, MAX(julianday(at)) FROM events WHERE `+where+off+`
	AND NOT (model = '' AND input = 0 AND output = 0) GROUP BY vendor, session_id) ORDER BY at ASC`, append(args, offArgs...)...)
	if err != nil {
		return nil, err
	}
	return scanEvents(rows)
}
