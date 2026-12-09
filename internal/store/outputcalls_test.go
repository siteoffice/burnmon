package store

import (
	"path/filepath"
	"testing"
	"time"

	"burnmon/internal/schema"
)

// Run B10, turn B10.2: OutputCalls feeds znd files outputs. One row per path, the last call decides the tool,
// the agent and the session, Calls counts every call on that path.
func TestOutputCallsOneRowPerPathLastCallWins(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "burnmon.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	base := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
	call := func(id, tool, agent, session, path string, at time.Time) schema.ToolCall {
		return schema.ToolCall{Vendor: "anthropic", Agent: agent, SessionID: session, CallID: id, Turn: "t", Tool: tool, At: at, InputBytes: 1, Path: path}
	}
	calls := []schema.ToolCall{
		call("c1", "Write", "claude-code", "s1", `C:\proj\a.md`, base),
		call("c2", "Edit", "claude-code", "s2", `C:\proj\a.md`, base.Add(time.Minute)),
		call("c3", "Write", "claude-code", "s1", `C:\proj\b.md`, base.Add(2*time.Minute)),
		call("c4", "Edit", "claude-code", "s1", "", base.Add(3*time.Minute)),
		call("c5", "Read", "claude-code", "s1", `C:\proj\c.md`, base.Add(4*time.Minute)),
		call("c6", "NotebookEdit", "codex", "s3", `C:\proj\n.ipynb`, base.Add(5*time.Minute)),
		call("c7", "Write", "cowork-cloud", "s4", `/sessions/x/out.md`, base.Add(6*time.Minute)),
		call("c8", "Write", "claude-code", "s1", `C:\proj\old.md`, base.Add(-48*time.Hour)),
	}
	if err := st.UpsertToolCalls(calls); err != nil {
		t.Fatal(err)
	}
	rows, err := st.OutputCalls(base.Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	by := map[string]OutputCall{}
	for _, r := range rows {
		by[r.Path] = r
	}
	if len(rows) != 3 {
		t.Fatalf("%d rows, want 3 (a, b and the notebook): %+v", len(rows), rows)
	}
	a := by[`C:\proj\a.md`]
	if a.Calls != 2 || a.Tool != "Edit" || a.SessionID != "s2" || !a.At.Equal(base.Add(time.Minute)) {
		t.Errorf("a.md = %+v, want 2 calls and the Edit of s2 as the last", a)
	}
	if b := by[`C:\proj\b.md`]; b.Calls != 1 || b.Tool != "Write" || b.Agent != "claude-code" {
		t.Errorf("b.md = %+v", b)
	}
	if n := by[`C:\proj\n.ipynb`]; n.Tool != "NotebookEdit" || n.Agent != "codex" {
		t.Errorf("notebook = %+v", n)
	}
	for _, bad := range []string{`C:\proj\c.md`, `/sessions/x/out.md`, `C:\proj\old.md`, ""} {
		if _, ok := by[bad]; ok {
			t.Errorf("row for %q must not be there (a Read, a cloud session, a call before the window, no path)", bad)
		}
	}
}
