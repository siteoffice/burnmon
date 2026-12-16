package snapshotwriter_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"burnmon/internal/graph"
	"burnmon/internal/live"
	"burnmon/internal/pricing"
	"burnmon/internal/schema"
	"burnmon/internal/snapshot"
	"burnmon/internal/snapshotwriter"
	"burnmon/internal/snapshotwriter/writertest"
	"burnmon/internal/store"
	"burnmon/internal/sysmon"
)

func snapshotTestStore(t *testing.T) *store.Store {
	t.Helper()
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "burnmon.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	now := time.Now().UTC()
	if err := st.UpsertEvents([]schema.Event{{
		Vendor: "anthropic", Agent: "claude-code", Surface: "cli",
		SessionID: "s1", RequestID: "r1", At: now.Add(-time.Minute),
		Model: "claude-sonnet-5", Input: 1000, Output: 200,
	}}); err != nil {
		t.Fatal(err)
	}
	return st
}

func newWriter(st *store.Store, path string, procs func() ([]sysmon.ProcessGroupSample, error), gr *snapshotwriter.GraphReaders) *snapshotwriter.Writer {
	cfg, err := pricing.Load("")
	if err != nil {
		panic(err)
	}
	return &snapshotwriter.Writer{Store: st, Path: path, Tick: 5 * time.Second, Config: func() pricing.Config { return cfg }, Procs: procs, Graph: gr}
}

func noProcesses() ([]sysmon.ProcessGroupSample, error) { return nil, nil }

func TestSnapshotOnceWritesSessionFromStore(t *testing.T) {
	st := snapshotTestStore(t)
	path := filepath.Join(t.TempDir(), "snapshot.json")
	procs := func() ([]sysmon.ProcessGroupSample, error) {
		return []sysmon.ProcessGroupSample{{Ts: time.Now(), Harness: sysmon.HarnessClaude, CPUPct: 3}}, nil
	}
	if err := newWriter(st, path, procs, nil).Once(); err != nil {
		t.Fatal(err)
	}
	got, err := snapshot.Read(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Sessions) != 1 || got.Sessions[0].ID != "s1" || got.Sessions[0].Tokens == 0 {
		t.Fatalf("session missing: %+v", got.Sessions)
	}
	if got.Sessions[0].State == "" {
		t.Fatalf("state should be filled from the stage rules: %+v", got.Sessions[0])
	}
	if got.TickSeconds != 5 || got.IsStale(time.Now()) {
		t.Fatalf("header wrong or already stale: %+v", got)
	}
	if len(got.Processes) != 1 || len(got.Sources) != 2 || !got.Sources[0].OK || !got.Sources[1].OK {
		t.Fatalf("processes or sources wrong: %+v %+v", got.Processes, got.Sources)
	}
}

func TestSnapshotOnceReportsProcessErrorAndStillWrites(t *testing.T) {
	st := snapshotTestStore(t)
	path := filepath.Join(t.TempDir(), "snapshot.json")
	failing := func() ([]sysmon.ProcessGroupSample, error) { return nil, errors.New("no process list") }
	if err := newWriter(st, path, failing, nil).Once(); err != nil {
		t.Fatal(err)
	}
	got, err := snapshot.Read(path)
	if err != nil {
		t.Fatal(err)
	}
	var sys *snapshot.Source
	for i := range got.Sources {
		if got.Sources[i].Name == "sysmon" {
			sys = &got.Sources[i]
		}
	}
	if sys == nil || sys.OK || sys.Error != "no process list" {
		t.Fatalf("sysmon source should carry the error: %+v", got.Sources)
	}
	if len(got.Sessions) != 1 {
		t.Fatalf("sessions should still be written: %+v", got.Sessions)
	}
}

func TestSnapshotOnceReportsStoreErrorAndStillWrites(t *testing.T) {
	st := snapshotTestStore(t)
	path := filepath.Join(t.TempDir(), "snapshot.json")
	st.Close()
	if err := newWriter(st, path, noProcesses, nil).Once(); err != nil {
		t.Fatal(err)
	}
	got, err := snapshot.Read(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.Sources[0].Name != "store" || got.Sources[0].OK || got.Sources[0].Error == "" {
		t.Fatalf("store source should carry the error: %+v", got.Sources)
	}
}

// fakeReaders is a graph source set in temp folders: one running Claude Code
// session (pid 4100) in a sprint worktree, the process walk that shows it,
// and a Foreman root with that sprint.
func fakeReaders(t *testing.T, pidFile string) (*snapshotwriter.GraphReaders, string) {
	t.Helper()
	root := t.TempDir()
	wt := filepath.Join(root, "repo", ".worktrees", "sprint-x")
	if err := os.MkdirAll(wt, 0o755); err != nil {
		t.Fatal(err)
	}
	pidDir := filepath.Join(root, "sessions")
	foreman := filepath.Join(root, "foreman")
	for path, body := range map[string]string{
		filepath.Join(pidDir, "4100.json"): pidFile,
		filepath.Join(foreman, "sprints", "p", "x", "sprint.json"): `{"sprint_id":"p__x__1","slug":"x","status":"running","worktree_path":` +
			strconv.Quote(wt) + `,"updated_at":"2026-10-23T10:00:00Z"}`,
	} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gr := snapshotwriter.NewGraphReaders(root, foreman)
	gr.PidDir = pidDir
	gr.Rows = func() ([]sysmon.ProcRow, time.Time) {
		return []sysmon.ProcRow{
			{PID: 4100, PPID: 1, Name: "claude.exe", CreateTime: 777, Harness: sysmon.HarnessClaude},
			{PID: 4200, PPID: 4100, Name: "bash.exe", CreateTime: 778, Harness: sysmon.HarnessClaude},
		}, time.Now()
	}
	gr.Listen = func() ([]graph.Listen, error) { return nil, nil }
	return gr, wt
}

// alsoRuns adds a running Claude Code process for each session id: its process file
// and its row in the process walk.
func alsoRuns(t *testing.T, gr *snapshotwriter.GraphReaders, ids ...string) {
	t.Helper()
	rows := gr.Rows
	var more []sysmon.ProcRow
	for i, id := range ids {
		pid := 5000 + i
		body := `{"pid":` + strconv.Itoa(pid) + `,"sessionId":` + strconv.Quote(id) + `,"procStart":"` + strconv.Itoa(pid) + `"}`
		if err := os.WriteFile(filepath.Join(gr.PidDir, strconv.Itoa(pid)+".json"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		more = append(more, sysmon.ProcRow{PID: int32(pid), PPID: 1, Name: "claude.exe", CreateTime: int64(pid), Harness: sysmon.HarnessClaude})
	}
	gr.Rows = func() ([]sysmon.ProcRow, time.Time) {
		r, at := rows()
		return append(r, more...), at
	}
}

func findEdge(s snapshot.Snapshot, from, to, kind string) bool {
	for _, e := range s.Edges {
		if e.From == from && e.To == to && e.Kind == kind {
			return true
		}
	}
	return false
}

func sourceNamed(s snapshot.Snapshot, name string) *snapshot.Source {
	for i := range s.Sources {
		if s.Sources[i].Name == name {
			return &s.Sources[i]
		}
	}
	return nil
}

func TestSnapshotOnceWritesGraphAndRecordsLiveEdges(t *testing.T) {
	st := snapshotTestStore(t)
	gr, wt := fakeReaders(t, `{"pid":4100,"sessionId":"s2","cwd":"x","procStart":"777","status":"busy"}`)
	if err := st.UpsertEvents([]schema.Event{{
		Vendor: "anthropic", Agent: "claude-code", Surface: "cli", SessionID: "s2", RequestID: "r1",
		At: time.Now().UTC().Add(-time.Minute), Model: "claude-sonnet-5", Project: wt, Input: 10, Output: 2,
	}}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "snapshot.json")
	if err := newWriter(st, path, noProcesses, gr).Once(); err != nil {
		t.Fatal(err)
	}
	got, err := snapshot.Read(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"store", "sysmon", "claude_pids", "mcp_config", "net_tables", "git", "foreman"} {
		if s := sourceNamed(got, name); s == nil || !s.OK {
			t.Errorf("source %s missing or not ok: %+v", name, s)
		}
	}
	s2, proc := "session:anthropic:s2", "process:4100:777"
	if !findEdge(got, s2, proc, "runs_in") || !findEdge(got, proc, "process:4200:778", "started") || !findEdge(got, s2, "sprint:p__x__1", "works_for") {
		t.Fatalf("graph edges missing: %+v", got.Edges)
	}
	_, recorded, err := st.GraphBetween(time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if len(recorded) == 0 {
		t.Fatal("live-only edges were not recorded in the store")
	}
}

// Condition from the G4 review: a pid file in a format BurnMon does not know
// marks claude_pids not ok and drops its edges; the tick is still written.
func TestSnapshotOncePidFormatChangeDropsEdges(t *testing.T) {
	st := snapshotTestStore(t)
	gr, _ := fakeReaders(t, `{"pid":4100,"session":"renamed","procStart":777}`)
	path := filepath.Join(t.TempDir(), "snapshot.json")
	if err := newWriter(st, path, noProcesses, gr).Once(); err != nil {
		t.Fatal(err)
	}
	got, err := snapshot.Read(path)
	if err != nil {
		t.Fatal(err)
	}
	src := sourceNamed(got, "claude_pids")
	if src == nil || src.OK || src.Error == "" {
		t.Fatalf("claude_pids should be not ok with an error: %+v", src)
	}
	for _, e := range got.Edges {
		if e.Source == "claude_pids" {
			t.Fatalf("edge from a pid file in an unknown format: %+v", e)
		}
	}
	if len(got.Sessions) != 1 {
		t.Fatalf("sessions should still be written: %+v", got.Sessions)
	}
}

// No Foreman root configured: no foreman source, no error.
func TestSnapshotOnceWithoutForeman(t *testing.T) {
	st := snapshotTestStore(t)
	gr, _ := fakeReaders(t, `{"pid":4100,"sessionId":"s2","procStart":"777"}`)
	gr.ForemanRoot = ""
	path := filepath.Join(t.TempDir(), "snapshot.json")
	if err := newWriter(st, path, noProcesses, gr).Once(); err != nil {
		t.Fatal(err)
	}
	got, _ := snapshot.Read(path)
	if sourceNamed(got, "foreman") != nil {
		t.Fatalf("foreman source listed without a configured root: %+v", got.Sources)
	}
}

// The same inputs and the same clock give the same snapshot bytes, so a
// byte comparison between two writers is a fair test.
func TestOnceIsDeterministicForFixedInputs(t *testing.T) {
	a, b := writertest.Golden(t), writertest.Golden(t)
	if len(a) == 0 || !bytes.Equal(a, b) {
		t.Fatalf("snapshot bytes differ between two runs:\n%s\n%s", a, b)
	}
}

func TestSnapshotOnceWritesForemanItems(t *testing.T) {
	st := snapshotTestStore(t)
	gr, _ := fakeReaders(t, `{"pid":4100,"sessionId":"s2","procStart":"777"}`)
	root := gr.ForemanRoot
	writeForemanGate(t, root)
	files := map[string]string{
		filepath.Join(root, "sprints", "p", "waiting", "sprint.json"): `{"sprint_id":"p__waiting__1","slug":"waiting","project":"example","status":"waiting-on-you",` +
			`"updated_at":"2026-10-25T09:00:00Z","tasks":[{"n":2,"title":"two","state":"parked"}]}`,
		filepath.Join(root, "sprints", "p", "waiting", "action-log.ndjson"): `{"ts":"2026-10-25T11:30:00Z","action":"task_parked","task":2,"detail":"needs a key"}` + "\n",
		filepath.Join(root, "sprints", "p", "done", "sprint.json"): `{"sprint_id":"p__done__1","slug":"done","project":"example","phase":"done","status":"passing",` +
			`"updated_at":"2026-10-25T11:00:00Z"}`,
	}
	for p, body := range files {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	w := newWriter(st, filepath.Join(t.TempDir(), "snapshot.json"), noProcesses, gr)
	w.Now = func() time.Time { return time.Date(2026, 10, 25, 12, 0, 0, 0, time.UTC) }
	if err := w.Once(); err != nil {
		t.Fatal(err)
	}
	got, err := snapshot.Read(w.Path)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.WaitItems) != 2 || got.WaitItems[0].ID != "gate:p__f__1:G4" || got.WaitItems[1].ID != "sprint:p__waiting__1" {
		t.Fatalf("wait items: %+v", got.WaitItems)
	}
	if p := got.WaitItems[1].Parked; len(p) != 1 || p[0].Reason != "needs a key" {
		t.Fatalf("parked: %+v", got.WaitItems[1])
	}
	if len(got.OutcomeItems) != 1 || got.OutcomeItems[0].ID != "sprint:p__done__1" {
		t.Fatalf("outcome items: %+v", got.OutcomeItems)
	}
	if sourceNamed(got, "agent_view") != nil {
		t.Fatalf("agent_view source without a runner")
	}
}

func TestSnapshotOnceForemanErrorKeepsOtherItems(t *testing.T) {
	st := snapshotTestStore(t)
	gr, _ := fakeReaders(t, `{"pid":4100,"sessionId":"s2","procStart":"777"}`)
	gr.ForemanRoot = filepath.Join(t.TempDir(), "missing")
	path := filepath.Join(t.TempDir(), "snapshot.json")
	if err := newWriter(st, path, noProcesses, gr).Once(); err != nil {
		t.Fatal(err)
	}
	got, err := snapshot.Read(path)
	if err != nil {
		t.Fatal(err)
	}
	if s := sourceNamed(got, "foreman"); s == nil || s.OK {
		t.Fatalf("foreman source should be not ok: %+v", s)
	}
	if got.WaitItems == nil || got.OutcomeItems == nil || len(got.OutcomeItems) != 0 {
		t.Fatalf("items should be arrays, outcomes empty: %+v %+v", got.WaitItems, got.OutcomeItems)
	}
	for _, it := range got.WaitItems {
		if it.Source == "foreman" {
			t.Fatalf("foreman item from a failed foreman source: %+v", it)
		}
	}
}

// A cached Foreman read keeps the time of the real read in its source entry.
func TestForemanReadAtIsTheTimeOfTheRead(t *testing.T) {
	st := snapshotTestStore(t)
	gr, _ := fakeReaders(t, `{"pid":4100,"sessionId":"s2","procStart":"777"}`)
	w := newWriter(st, filepath.Join(t.TempDir(), "snapshot.json"), noProcesses, gr)
	t0 := time.Date(2026, 10, 25, 12, 0, 0, 0, time.UTC)
	clock := t0
	w.Now = func() time.Time { return clock }
	for i, c := range []struct{ at time.Time; want string }{
		{t0, "2026-10-25T12:00:00Z"},
		{t0.Add(snapshotwriter.Tick), "2026-10-25T12:00:00Z"}, // cached read
	} {
		clock = c.at
		if err := w.Once(); err != nil {
			t.Fatal(err)
		}
		got, err := snapshot.Read(w.Path)
		if err != nil {
			t.Fatal(err)
		}
		s := sourceNamed(got, "foreman")
		if s == nil || s.ReadAt != c.want {
			t.Fatalf("tick %d: foreman source %+v, want read_at %s", i, s, c.want)
		}
		if g := sourceNamed(got, "claude_pids"); g.ReadAt != c.at.UTC().Format(time.RFC3339) {
			t.Fatalf("tick %d: claude_pids read_at %s", i, g.ReadAt)
		}
	}
}

func TestFlatSessionsCopiesAskOpen(t *testing.T) {
	ss := []*live.Session{{Vendor: "anthropic", Agent: "claude-code", SessionID: "s1", AskOpen: true,
		Subagents: []*live.Session{{Vendor: "anthropic", Agent: "claude-code", SessionID: "agent-k"}}}}
	flat := snapshotwriter.FlatSessions(ss)
	if len(flat) != 2 || !flat[0].AskOpen || flat[1].AskOpen || flat[1].ParentID != "s1" {
		t.Fatalf("FlatSessions = %+v", flat)
	}
}

func TestFlatSessionsCopiesUnattended(t *testing.T) {
	ss := []*live.Session{{Vendor: "anthropic", Agent: "claude-code", SessionID: "s1", Unattended: true}}
	flat := snapshotwriter.FlatSessions(ss)
	if len(flat) != 1 || !flat[0].Unattended {
		t.Fatalf("FlatSessions = %+v", flat)
	}
}

// meter_dir: a writer with a MeterDir puts the meter block of the files in the
// snapshot file; with no MeterDir, or no file, the key is not there.
func TestWriterReadsMeterDir(t *testing.T) {
	dir := t.TempDir()
	body := `{"session_id":"s1","project_dir":"C:/ZND/p","context_pct":42,"five_hour_pct":49,"five_hour_resets_at":` +
		strconv.FormatInt(writertest.FixedNow.Add(time.Hour).Unix(), 10) + `,"written_at":"` + writertest.FixedNow.Add(-time.Minute).Format(time.RFC3339) + `"}`
	if err := os.WriteFile(filepath.Join(dir, "s1.json"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	for name, meterDir := range map[string]string{"with": dir, "unset": "", "empty": t.TempDir()} {
		path := filepath.Join(t.TempDir(), "snapshot.json")
		w := &snapshotwriter.Writer{Store: writertest.Store(t), Path: path, Tick: snapshotwriter.Tick, Config: pricing.Defaults, MeterDir: meterDir}
		writertest.Fake(w)
		if err := w.Once(); err != nil {
			t.Fatal(err)
		}
		b, _ := os.ReadFile(path)
		has := bytes.Contains(b, []byte(`"meter"`)) && bytes.Contains(b, []byte(`"context_pct": 42`))
		if has != (name == "with") {
			t.Fatalf("%s: meter in file = %v\n%s", name, has, b)
		}
	}
}

// Run B43, item (b): the writer reads the last 5 h of events and the file carries burn_spark for the session.
func TestSnapshotOnceWritesBurnSpark(t *testing.T) {
	st := snapshotTestStore(t)
	path := filepath.Join(t.TempDir(), "snapshot.json")
	if err := newWriter(st, path, noProcesses, nil).Once(); err != nil {
		t.Fatal(err)
	}
	s, err := snapshot.Read(path)
	if err != nil {
		t.Fatal(err)
	}
	if s.BurnSpark == nil {
		t.Fatal("the file has no burn_spark")
	}
	series := s.BurnSpark.BySession["s1"]
	if len(series) != 30 || series[29] != 1200 {
		t.Errorf("s1 series = %v, want 30 buckets with 1200 in the newest", series)
	}
}
