package snapshotwriter_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"burnmon/internal/snapshot"
	"burnmon/internal/snapshotwriter"
	"burnmon/internal/waits"
)

// Fake runners only: these tests never start the real claude binary.

const twoEntries = `[{"cwd":"C:\\example\\a","kind":"background","startedAt":1761213600000,"id":"ab12","state":"blocked","pid":42,"status":"waiting","waitingFor":"permission prompt","sessionId":"s1","name":"ignored"},{"cwd":"C:\\example\\b","kind":"interactive","startedAt":1761213600000,"pid":7,"status":"busy"}]`

func runnerOf(out string, err error) func(ctx context.Context) ([]byte, error) {
	return func(ctx context.Context) ([]byte, error) { return []byte(out), err }
}

func onceRead(t *testing.T, w *snapshotwriter.Writer) snapshot.Snapshot {
	t.Helper()
	if err := w.Once(); err != nil {
		t.Fatal(err)
	}
	got, err := snapshot.Read(w.Path)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func findItem(items []waits.Item, kind string) *waits.Item {
	for i := range items {
		if items[i].Kind == kind {
			return &items[i]
		}
	}
	return nil
}

// writeForemanGate writes an open-gate flow under a Foreman root.
func writeForemanGate(t *testing.T, root string) {
	t.Helper()
	p := filepath.Join(root, "flows", "p", "example-flow", "flow.json")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	body := `{"flow_id":"p__f__1","slug":"example-flow","project":"example","status":"active","updated_at":"2026-10-25T10:00:00Z",` +
		`"spec_path":"C:\\example\\specs\\a.md","gate":{"id":"G4","status":"awaiting-owner","opened_at":"2026-10-25T11:00:00Z"}}`
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestAgentViewItemsInSnapshot(t *testing.T) {
	st := snapshotTestStore(t)
	gr, _ := fakeReaders(t, `{"pid":4100,"sessionId":"s2","procStart":"777"}`)
	alsoRuns(t, gr, "s1")
	gr.AgentView = runnerOf(twoEntries, nil)
	gr.PollAgentViewNow(context.Background())
	w := newWriter(st, filepath.Join(t.TempDir(), "snapshot.json"), noProcesses, gr)
	got := onceRead(t, w)
	p := findItem(got.WaitItems, waits.KindPrompt)
	if p == nil || p.Source != "agent_view" || p.Detail != "permission prompt" {
		t.Fatalf("prompt item missing: %+v", got.WaitItems)
	}
	if s := sourceNamed(got, "agent_view"); s == nil || !s.OK {
		t.Fatalf("agent_view source: %+v", s)
	}
}

func TestAgentViewErrorKeepsForemanItems(t *testing.T) {
	st := snapshotTestStore(t)
	gr, _ := fakeReaders(t, `{"pid":4100,"sessionId":"s2","procStart":"777"}`)
	writeForemanGate(t, gr.ForemanRoot)
	gr.AgentView = runnerOf("boom", nil)
	gr.PollAgentViewNow(context.Background())
	got := onceRead(t, newWriter(st, filepath.Join(t.TempDir(), "snapshot.json"), noProcesses, gr))
	s := sourceNamed(got, "agent_view")
	if s == nil || s.OK || s.Error == "" {
		t.Fatalf("agent_view should be not ok with an error: %+v", s)
	}
	if findItem(got.WaitItems, waits.KindGate) == nil {
		t.Fatalf("foreman gate lost: %+v", got.WaitItems)
	}
}

func TestAgentViewRunErrorIsReported(t *testing.T) {
	st := snapshotTestStore(t)
	gr, _ := fakeReaders(t, `{"pid":4100,"sessionId":"s2","procStart":"777"}`)
	gr.AgentView = runnerOf("", errors.New("exit status 1: nope"))
	gr.PollAgentViewNow(context.Background())
	got := onceRead(t, newWriter(st, filepath.Join(t.TempDir(), "snapshot.json"), noProcesses, gr))
	if s := sourceNamed(got, "agent_view"); s == nil || s.OK || s.Error != "exit status 1: nope" {
		t.Fatalf("agent_view: %+v", s)
	}
}

func TestAgentViewHangDoesNotBlockTick(t *testing.T) {
	st := snapshotTestStore(t)
	gr, _ := fakeReaders(t, `{"pid":4100,"sessionId":"s2","procStart":"777"}`)
	starts := make(chan struct{}, 10)
	// The runner ignores its context and never returns until the test ends, so a tick that
	// waits on it blocks for good. A bound that waited for the 10 s run timeout would pass
	// about half the time (RP.5 F10).
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	gr.AgentView = func(ctx context.Context) ([]byte, error) {
		starts <- struct{}{}
		<-release
		return nil, nil
	}
	w := newWriter(st, filepath.Join(t.TempDir(), "snapshot.json"), noProcesses, gr)
	for i := 0; i < 2; i++ {
		done := make(chan error, 1)
		go func() { done <- w.Once() }()
		select {
		case err := <-done:
			if err != nil {
				t.Fatal(err)
			}
		case <-time.After(10 * time.Second): // a bound that holds under full-suite load (Q24)
			t.Fatalf("tick %d blocked on the agent view runner", i)
		}
	}
	time.Sleep(50 * time.Millisecond)
	if n := len(starts); n != 1 {
		t.Fatalf("runner started %d times, want 1 in flight", n)
	}
}

func TestAgentViewSinceIsFirstSeen(t *testing.T) {
	st := snapshotTestStore(t)
	gr, _ := fakeReaders(t, `{"pid":4100,"sessionId":"s2","procStart":"777"}`)
	alsoRuns(t, gr, "s1")
	t0 := time.Date(2026, 10, 25, 12, 0, 0, 0, time.UTC)
	clock := t0
	gr.Now = func() time.Time { return clock }
	out := twoEntries
	gr.AgentView = func(ctx context.Context) ([]byte, error) { return []byte(out), nil }
	w := newWriter(st, filepath.Join(t.TempDir(), "snapshot.json"), noProcesses, gr)
	w.Now = func() time.Time { return clock }
	since := func() string {
		gr.PollAgentViewNow(context.Background())
		it := findItem(onceRead(t, w).WaitItems, waits.KindPrompt)
		if it == nil {
			t.Fatal("no prompt item")
		}
		return it.Since
	}
	if got := since(); got != t0.Format(time.RFC3339) {
		t.Fatalf("first since %s", got)
	}
	clock = t0.Add(30 * time.Second)
	if got := since(); got != t0.Format(time.RFC3339) {
		t.Fatalf("second since %s, want first seen", got)
	}
	clock = t0.Add(60 * time.Second)
	out = `[{"cwd":"C:\\example\\a","kind":"background","id":"ab12","state":"working","pid":42,"status":"busy","sessionId":"s1"}]`
	gr.PollAgentViewNow(context.Background())
	if findItem(onceRead(t, w).WaitItems, waits.KindPrompt) != nil {
		t.Fatal("busy entry should not wait")
	}
	clock = t0.Add(90 * time.Second)
	out = twoEntries
	if got := since(); got != clock.Format(time.RFC3339) {
		t.Fatalf("since after a gap %s, want %s", got, clock.Format(time.RFC3339))
	}
}

func TestAgentViewOffWithoutRunner(t *testing.T) {
	st := snapshotTestStore(t)
	gr, _ := fakeReaders(t, `{"pid":4100,"sessionId":"s2","procStart":"777"}`)
	got := onceRead(t, newWriter(st, filepath.Join(t.TempDir(), "snapshot.json"), noProcesses, gr))
	if sourceNamed(got, "agent_view") != nil {
		t.Fatalf("agent_view listed without a runner: %+v", got.Sources)
	}
}

func TestAgentSessionsInSnapshot(t *testing.T) {
	st := snapshotTestStore(t)
	gr, _ := fakeReaders(t, `{"pid":4100,"sessionId":"s2","procStart":"777"}`)
	gr.AgentView = runnerOf(twoEntries, nil)
	gr.PollAgentViewNow(context.Background())
	w := newWriter(st, filepath.Join(t.TempDir(), "snapshot.json"), noProcesses, gr)
	got := onceRead(t, w)
	if len(got.AgentSessions) != 2 {
		t.Fatalf("agent sessions = %+v", got.AgentSessions)
	}
	want := snapshot.AgentSession{Kind: "background", ID: "ab12", State: "blocked", Status: "waiting", WaitingFor: "permission prompt", SessionID: "s1", PID: 42, StartedAt: 1761213600000, Project: "a"}
	if got.AgentSessions[0] != want {
		t.Fatalf("first = %+v, want %+v", got.AgentSessions[0], want)
	}
	if got.AgentSessions[1].Kind != "interactive" || got.AgentSessions[1].ID != "" || got.AgentSessions[1].Project != "b" {
		t.Fatalf("second = %+v", got.AgentSessions[1])
	}

	gr2, _ := fakeReaders(t, `{"pid":4100,"sessionId":"s2","procStart":"777"}`)
	gr2.AgentView = runnerOf("boom", nil)
	gr2.PollAgentViewNow(context.Background())
	w2 := newWriter(st, filepath.Join(t.TempDir(), "snapshot.json"), noProcesses, gr2)
	got2 := onceRead(t, w2)
	if got2.AgentSessions == nil || len(got2.AgentSessions) != 0 {
		t.Fatalf("a failed poll should give an empty array: %+v", got2.AgentSessions)
	}
}

// B8: the writer records its own agent view state, so a reader can say why
// the agent view is empty: off, refused with the reason, or on. A writer
// without graph sources records nothing.
func TestOnceRecordsAgentViewStatus(t *testing.T) {
	st := snapshotTestStore(t)
	pid := `{"pid":4100,"sessionId":"s2","procStart":"777"}`
	status := func(gr *snapshotwriter.GraphReaders) *snapshot.AgentViewStatus {
		return onceRead(t, newWriter(st, filepath.Join(t.TempDir(), "snapshot.json"), noProcesses, gr)).AgentView
	}

	off, _ := fakeReaders(t, pid)
	if got := status(off); got == nil || *got != (snapshot.AgentViewStatus{State: "off"}) {
		t.Errorf("off: %+v", got)
	}

	refused, _ := fakeReaders(t, pid)
	refused.EnableAgentViewFor(lookOf(`C:\n\claude.ps1`, nil), "windows")
	want := snapshot.AgentViewStatus{State: "refused", Reason: "claude is a .ps1 shim; agent_view needs claude.exe"}
	if got := status(refused); got == nil || *got != want {
		t.Errorf("refused: %+v, want %+v", got, want)
	}

	on, _ := fakeReaders(t, pid)
	on.AgentView = runnerOf(twoEntries, nil)
	if got := status(on); got == nil || *got != (snapshot.AgentViewStatus{State: "on"}) {
		t.Errorf("on: %+v", got)
	}

	if got := status(nil); got != nil {
		t.Errorf("no graph sources: %+v, want no agent_view", got)
	}
}

// The writer's loaded config path rides on the off and refused statuses, so a
// reader can name the file that fixes them; on needs none.
func TestOnceAgentViewStatusCarriesConfigPath(t *testing.T) {
	st := snapshotTestStore(t)
	pid := `{"pid":4100,"sessionId":"s2","procStart":"777"}`
	const cfgPath = `C:\cfg\burnmon.json`
	status := func(gr *snapshotwriter.GraphReaders) *snapshot.AgentViewStatus {
		gr.ConfigPath = cfgPath
		return onceRead(t, newWriter(st, filepath.Join(t.TempDir(), "snapshot.json"), noProcesses, gr)).AgentView
	}
	off, _ := fakeReaders(t, pid)
	if got := status(off); got == nil || got.State != "off" || got.ConfigPath != cfgPath {
		t.Errorf("off: %+v", got)
	}
	refused, _ := fakeReaders(t, pid)
	refused.EnableAgentViewFor(lookOf(`C:\n\claude.ps1`, nil), "windows")
	if got := status(refused); got == nil || got.State != "refused" || got.ConfigPath != cfgPath {
		t.Errorf("refused: %+v", got)
	}
}

// D-P5, F11: an idle entry keeps the time of the first poll that saw it idle,
// not the time of the snapshot, so its age grows. A gap (busy) starts it again.
func TestIdleSinceKept(t *testing.T) {
	st := snapshotTestStore(t)
	gr, _ := fakeReaders(t, `{"pid":4100,"sessionId":"s2","procStart":"777"}`)
	t0 := time.Date(2026, 10, 25, 12, 0, 0, 0, time.UTC)
	clock := t0
	gr.Now = func() time.Time { return clock }
	const idle = `[{"cwd":"C:/example/c","kind":"interactive","pid":9,"status":"idle"}]`
	out := idle
	gr.AgentView = func(ctx context.Context) ([]byte, error) { return []byte(out), nil }
	w := newWriter(st, filepath.Join(t.TempDir(), "snapshot.json"), noProcesses, gr)
	w.Now = func() time.Time { return clock }
	poll := func() *waits.Item {
		gr.PollAgentViewNow(context.Background())
		return findItem(onceRead(t, w).WaitItems, waits.KindYourTurn)
	}
	if poll() != nil {
		t.Fatal("one idle poll is not yet your turn")
	}
	clock = t0.Add(30 * time.Second)
	it := poll()
	if it == nil || it.Since != t0.Format(time.RFC3339) {
		t.Fatalf("second poll: %+v, want since %s", it, t0.Format(time.RFC3339))
	}
	clock = t0.Add(5 * time.Minute)
	it = poll()
	if it == nil || it.Since != t0.Format(time.RFC3339) || it.AgeSeconds != 300 {
		t.Fatalf("later poll: %+v, want since the first idle poll and age 300", it)
	}
	clock = t0.Add(6 * time.Minute)
	out = `[{"cwd":"C:/example/c","kind":"interactive","pid":9,"status":"busy"}]`
	if poll() != nil {
		t.Fatal("busy entry is not your turn")
	}
	clock = t0.Add(7 * time.Minute)
	out = idle
	poll()
	clock = t0.Add(8 * time.Minute)
	it = poll()
	if it == nil || it.Since != t0.Add(7*time.Minute).Format(time.RFC3339) {
		t.Fatalf("after a gap: %+v, want since %s", it, t0.Add(7*time.Minute).Format(time.RFC3339))
	}
}
