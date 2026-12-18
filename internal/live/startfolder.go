package live

import (
	"sync"

	"burnmon/internal/schema"
	"burnmon/internal/store"
)

// StartFolders gives every session one project for its whole life: the folder of
// its first stored event. A subagent takes the folder of the session it works for.
// A starting folder never changes, so each is read once and kept. The zero value
// is ready to use and belongs to one store.
type StartFolders struct {
	mu sync.Mutex
	m  map[store.SessionKey]string
}

func (f *StartFolders) read(st *store.Store, keys []store.SessionKey) (map[store.SessionKey]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.m == nil {
		f.m = map[store.SessionKey]string{}
	}
	var missing []store.SessionKey
	out := map[store.SessionKey]string{}
	for _, k := range keys {
		if p, ok := f.m[k]; ok {
			out[k] = p
		} else {
			missing = append(missing, k)
		}
	}
	got, err := st.StartFolders(missing)
	if err != nil {
		return nil, err
	}
	for k, p := range got {
		f.m[k], out[k] = p, p
	}
	return out, nil
}

// LastFolder is the last folder name of a Windows or POSIX path.
func LastFolder(p string) string { return lastFolder(p) }

// AskOpen reports whether call, a session's newest tool call, is a question the
// session's last turn still waits on.
func AskOpen(call schema.ToolCall, last schema.Event) bool {
	return call.ResultBytes == nil && isAskTool(call.Tool) && call.Turn == last.RequestID
}

// Apply sets the project of every session in snap, of chart_projects and of rows
// to the starting folder. events are the events snap was built from; they say
// which session a subagent works for. A session with no stored folder keeps its own.
func (f *StartFolders) Apply(st *store.Store, snap *Snapshot, rows []ListRow, events []schema.Event) error {
	parent := map[store.SessionKey]string{}
	byID := map[string]store.SessionKey{} // chart_projects is keyed by the bare id
	for _, e := range events {
		k := store.SessionKey{Vendor: e.Vendor, SessionID: e.SessionID}
		byID[e.SessionID] = k
		if e.ParentID != "" && e.ParentID != e.SessionID {
			parent[k] = e.ParentID
		}
	}
	root := func(k store.SessionKey) store.SessionKey {
		for i := 0; i < 8 && parent[k] != ""; i++ {
			k.SessionID = parent[k]
		}
		return k
	}
	want := map[store.SessionKey]bool{}
	for _, k := range byID {
		want[root(k)] = true
	}
	for _, r := range rows {
		want[root(store.SessionKey{Vendor: r.Vendor, SessionID: r.SessionID})] = true
	}
	keys := make([]store.SessionKey, 0, len(want))
	for k := range want {
		keys = append(keys, k)
	}
	folders, err := f.read(st, keys)
	if err != nil {
		return err
	}
	var walk func(ss []*Session)
	walk = func(ss []*Session) {
		for _, s := range ss {
			if p := folders[root(store.SessionKey{Vendor: s.Vendor, SessionID: s.SessionID})]; p != "" {
				s.Project = p
			}
			walk(s.Subagents)
		}
	}
	walk(snap.Sessions)
	for sid := range snap.ChartAgents {
		if p := folders[root(byID[sid])]; p != "" {
			snap.ChartProjects[sid] = p
		}
	}
	for i := range rows {
		if p := folders[root(store.SessionKey{Vendor: rows[i].Vendor, SessionID: rows[i].SessionID})]; p != "" {
			rows[i].Project = lastFolder(p)
		}
	}
	return nil
}
