package store

import (
	"time"
)

// OutputCall is one file that an agent wrote or edited: the last Write, Edit or NotebookEdit call on the
// path decides Tool, Agent, SessionID and At; Calls counts every such call on the path since the cutoff.
type OutputCall struct {
	Path      string
	Tool      string
	Agent     string
	SessionID string
	At        time.Time
	Calls     int64
}

// OutputCalls returns one row per path that a Write, Edit or NotebookEdit call named at or after since. Rows
// of a Cowork cloud session are left out: their paths are cloud paths, not files of this laptop (spec of the
// Files and Outputs panel, choice L5). The filter compares the stored text on the index; the order is by
// julianday so a stored time with trimmed zeros still sorts right (choice L6). The rows come oldest call
// first per path; the caller sorts the result.
func (s *Store) OutputCalls(since time.Time) ([]OutputCall, error) {
	off, offArgs := s.shown("agent")
	rows, err := s.readDB.Query(`
SELECT path, tool, agent, session_id, at FROM tool_calls
WHERE at >= ? AND tool IN ('Write', 'Edit', 'NotebookEdit') AND path != '' AND agent != 'cowork-cloud'`+off+`
ORDER BY julianday(at) ASC`, append([]any{since.UTC().Format(time.RFC3339Nano)}, offArgs...)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	index := map[string]int{}
	var out []OutputCall
	for rows.Next() {
		var c OutputCall
		var at string
		if err := rows.Scan(&c.Path, &c.Tool, &c.Agent, &c.SessionID, &at); err != nil {
			return nil, err
		}
		c.At, _ = time.Parse(time.RFC3339Nano, at)
		c.Calls = 1
		if i, ok := index[c.Path]; ok {
			c.Calls = out[i].Calls + 1
			out[i] = c
			continue
		}
		index[c.Path] = len(out)
		out = append(out, c)
	}
	return out, rows.Err()
}
