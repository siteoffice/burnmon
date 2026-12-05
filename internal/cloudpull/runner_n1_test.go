package cloudpull

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// T1: the pull runs the CLI with no MCP servers: --strict-mcp-config and an
// --mcp-config file that holds an empty server set. The auth call is left alone.
func TestPullOnePassesNoMCPFlags(t *testing.T) {
	r, f := newTestRunner(t)
	r.MCPConfig = filepath.Join(t.TempDir(), "sub", "cloud-pull-mcp.json")
	var got []string
	inner := r.Run
	r.Run = func(ctx context.Context, exe, dir string, args ...string) ([]byte, error) {
		got = append([]string(nil), args...)
		return inner(ctx, exe, dir, args...)
	}
	if err := r.PullOne(context.Background(), "session_A"); err != nil || f.n != 1 {
		t.Fatalf("pull: %v, n %d", err, f.n)
	}
	joined := " " + strings.Join(got, " ") + " "
	if !strings.Contains(joined, " --strict-mcp-config ") ||
		!strings.Contains(joined, " --mcp-config "+r.MCPConfig+" ") {
		t.Fatalf("args = %v, want --strict-mcp-config and --mcp-config %s", got, r.MCPConfig)
	}
	raw, err := os.ReadFile(r.MCPConfig)
	if err != nil || strings.TrimSpace(string(raw)) != `{"mcpServers":{}}` {
		t.Fatalf("mcp file = %q, %v", raw, err)
	}
}

func TestAuthStatusRunsWithoutFlags(t *testing.T) {
	r, _ := newTestRunner(t)
	r.MCPConfig = filepath.Join(t.TempDir(), "mcp.json")
	r.Roots = func() []string { return nil }
	var auth []string
	inner := r.Run
	r.Run = func(ctx context.Context, exe, dir string, args ...string) ([]byte, error) {
		if len(args) > 0 && args[0] == "auth" {
			auth = append([]string(nil), args...)
		}
		return inner(ctx, exe, dir, args...)
	}
	r.Step(context.Background())
	if len(auth) != 2 {
		t.Fatalf("auth args = %v, want exactly: auth status", auth)
	}
}

// T2: no second CLI starts while one runs, in this process, across runners.
func TestNoSecondCLIWhileOneRuns(t *testing.T) {
	var running, peak int32
	run := func(context.Context, string, string, ...string) ([]byte, error) {
		n := atomic.AddInt32(&running, 1)
		for {
			p := atomic.LoadInt32(&peak)
			if n <= p || atomic.CompareAndSwapInt32(&peak, p, n) {
				break
			}
		}
		time.Sleep(40 * time.Millisecond)
		atomic.AddInt32(&running, -1)
		return nil, errors.New("exit status 1")
	}
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		r, _ := newTestRunner(t)
		r.Run = run
		wg.Add(2)
		go func() { defer wg.Done(); r.PullOne(context.Background(), "session_A") }()
		go func() { defer wg.Done(); r.Step(context.Background()) }()
	}
	wg.Wait()
	if p := atomic.LoadInt32(&peak); p != 1 {
		t.Fatalf("peak concurrent CLI runs = %d, want 1", p)
	}
}

// T4: after one not-found failure the breaker skips every pull for an hour, then
// lets one through. A good pull or a different error closes it.
func TestTeleportBreakerSkipsForAnHourThenRetriesOnce(t *testing.T) {
	r, f := newTestRunner(t)
	r.Roots = func() []string { return nil }
	now := t0
	r.Now = func() time.Time { return now }
	ctx := context.Background()
	// Never-pulled ids go newest first, so the last in the list is pulled first.
	list := []string{"session_E", "session_D", "session_C", "session_B", "session_A"}
	fail := true
	r.Run = func(c context.Context, exe, dir string, args ...string) ([]byte, error) {
		if fail {
			f.calls = append(f.calls, args[1])
			return nil, couldNotLoad(args[1])
		}
		return f.run(c, exe, dir, args...)
	}
	if got, _ := r.Tick(ctx, list); got != "session_A" || len(f.calls) != 1 {
		// session_A is the last in the list, so it is the first pulled.
		t.Fatalf("first tick = %q, calls %d", got, len(f.calls))
	}
	if st, _ := LoadState(r.StatePath); st.TeleportFaultAt.IsZero() {
		t.Fatal("the not-found failure did not open the breaker")
	}
	now = t0.Add(59 * time.Minute)
	if got, err := r.Tick(ctx, list); got != "" || err != nil || len(f.calls) != 1 {
		t.Fatalf("tick at +59 min = %q, %v, calls %d; want no pull", got, err, len(f.calls))
	}
	now = t0.Add(60 * time.Minute)
	if got, _ := r.Tick(ctx, list); got == "" || len(f.calls) != 2 {
		t.Fatalf("tick at +60 min = %q, calls %d; want one pull", got, len(f.calls))
	}
	// That retry failed the same way, so the hour starts again.
	now = t0.Add(60*time.Minute + 59*time.Minute)
	if got, _ := r.Tick(ctx, list); got != "" || len(f.calls) != 2 {
		t.Fatalf("tick one hour after the retry less a minute = %q, calls %d", got, len(f.calls))
	}
	// A good pull closes the breaker: the next tick pulls again at once.
	fail = false
	now = t0.Add(2 * time.Hour)
	if got, err := r.Tick(ctx, list); got == "" || err != nil {
		t.Fatalf("retry after the hour = %q, %v", got, err)
	}
	if st, _ := LoadState(r.StatePath); !st.TeleportFaultAt.IsZero() {
		t.Fatal("a good pull left the breaker open")
	}
	if got, err := r.Tick(ctx, list); got == "" || err != nil {
		t.Fatalf("tick after a good pull = %q, %v; want a normal pull", got, err)
	}
}

func TestTeleportBreakerClosesOnADifferentError(t *testing.T) {
	r, f := newTestRunner(t)
	now := t0
	r.Now = func() time.Time { return now }
	ctx := context.Background()
	list := []string{"session_D", "session_C", "session_B", "session_A"}
	mode := "notfound"
	r.Run = func(_ context.Context, _, _ string, args ...string) ([]byte, error) {
		f.calls = append(f.calls, args[1])
		if mode == "notfound" {
			return nil, couldNotLoad(args[1])
		}
		return nil, errors.New("exit status 1: Error: not logged in")
	}
	r.Tick(ctx, list)
	mode = "other"
	now = t0.Add(time.Hour)
	r.Tick(ctx, list)
	if st, _ := LoadState(r.StatePath); !st.TeleportFaultAt.IsZero() {
		t.Fatalf("a different error left the breaker open: %+v", st)
	}
	if got, _ := r.Tick(ctx, list); got == "" {
		t.Fatal("no pull after the breaker closed")
	}
}

// T5: one line per state change, no session id, no repo name.
func TestPullLogWritesOneLinePerChange(t *testing.T) {
	r, f := newTestRunner(t)
	logPath := filepath.Join(t.TempDir(), "cloud-pull.log")
	r.Log = &PullLog{Path: logPath}
	now := t0
	r.Now = func() time.Time { return now }
	ctx := context.Background()
	list := []string{"session_DEF456", "session_ABC123"} // ABC123 is pulled first
	fail := true
	r.Run = func(c context.Context, exe, dir string, args ...string) ([]byte, error) {
		if fail {
			return nil, couldNotLoad(args[1])
		}
		return f.run(c, exe, dir, args...)
	}
	r.Tick(ctx, list)
	now = t0.Add(10 * time.Minute)
	r.Tick(ctx, list) // blocked: the same state, no new line
	now = t0.Add(61 * time.Minute)
	fail = false
	r.Tick(ctx, list)

	raw, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	var words []string
	for _, ln := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		ts, rest, ok := strings.Cut(ln, " ")
		if !ok {
			t.Fatalf("line %q has no time", ln)
		}
		if _, err := time.Parse(time.RFC3339, ts); err != nil {
			t.Fatalf("line %q: time: %v", ln, err)
		}
		w, _, _ := strings.Cut(rest, ": ")
		words = append(words, w)
	}
	want := []string{"pulling", "failed", "breaker open", "breaker retry", "pulling", "pulled", "breaker closed"}
	if strings.Join(words, "|") != strings.Join(want, "|") {
		t.Fatalf("words = %v\nwant %v\nfile:\n%s", words, want, raw)
	}
	if strings.Contains(string(raw), "session_") || strings.Contains(string(raw), "ABC123") {
		t.Errorf("the log holds a session id:\n%s", raw)
	}
}

func TestPullLogCleansTextAndSkipsRepeats(t *testing.T) {
	p := &PullLog{Path: filepath.Join(t.TempDir(), "x.log")}
	p.Note("failed", "needs from a checkout of acme/secret-repo, see session_Zed9", t0)
	p.Note("failed", "needs from a checkout of acme/secret-repo, see session_Zed9", t0.Add(time.Second))
	raw, _ := os.ReadFile(p.Path)
	if n := strings.Count(string(raw), "\n"); n != 1 {
		t.Fatalf("lines = %d, want 1:\n%s", n, raw)
	}
	if strings.Contains(string(raw), "secret-repo") || strings.Contains(string(raw), "Zed9") {
		t.Errorf("names reached the log:\n%s", raw)
	}
	var nilLog *PullLog
	nilLog.Note("pulling", "", t0) // a nil log is a no-op
}

// The supervisor notes the wait for the first render and the off switch.
func TestSupervisorLogsWaitingAndOff(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "cloud-pull.log")
	ready := make(chan struct{})
	var on atomic.Bool
	on.Store(true)
	s := &Supervisor{
		On: on.Load, Lock: &fakeLock{}, StatePath: filepath.Join(t.TempDir(), "s.json"),
		Ready: ready, Log: &PullLog{Path: logPath},
		After: func(time.Duration) <-chan time.Time { return time.After(time.Millisecond) },
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { s.Run(ctx, nil); close(done) }()
	waitFor(t, func() bool { b, _ := os.ReadFile(logPath); return strings.Contains(string(b), "waiting") })
	close(ready)
	on.Store(false)
	waitFor(t, func() bool { b, _ := os.ReadFile(logPath); return strings.Contains(string(b), " off") })
	cancel()
	<-done
}

// F2 of the N1 blind check: the switch going on has a word, and off, on, off
// writes three lines, not one.
func TestSupervisorLogsSwitchFlips(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "cloud-pull.log")
	var on atomic.Bool
	s := &Supervisor{
		On: on.Load, Lock: &fakeLock{}, StatePath: filepath.Join(t.TempDir(), "s.json"),
		Log: &PullLog{Path: logPath},
	}
	for _, v := range []bool{false, true, true, false} {
		on.Store(v)
		s.Tick(context.Background())
	}
	b, _ := os.ReadFile(logPath)
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(lines) != 3 || !strings.HasSuffix(lines[0], " off") || !strings.HasSuffix(lines[1], " on") || !strings.HasSuffix(lines[2], " off") {
		t.Fatalf("log lines = %q, want off, on, off", lines)
	}
}

// openBreaker puts the teleport fault in the state file, as a not-found pull would.
func openBreaker(t *testing.T, r *Runner) {
	t.Helper()
	st, err := LoadState(r.StatePath)
	if err != nil {
		t.Fatal(err)
	}
	st.TeleportFaultAt = t0
	if err := st.Save(r.StatePath); err != nil {
		t.Fatal(err)
	}
}

// F5 of the N1 blind check: the cost-guard stop and a pull whose transcript is
// missing are not the teleport fault, so they close the breaker too.
func TestTeleportBreakerClosesOnCostAndMissingTranscript(t *testing.T) {
	cases := map[string]string{
		"cost":               `{"is_error":false,"num_turns":1,"total_cost_usd":0.01,"session_id":"x"}`,
		"transcript missing": `{"is_error":false,"num_turns":0,"total_cost_usd":0,"session_id":"ghost"}`,
	}
	for name, out := range cases {
		t.Run(name, func(t *testing.T) {
			r, _ := newTestRunner(t)
			openBreaker(t, r)
			r.Run = func(context.Context, string, string, ...string) ([]byte, error) { return []byte(out), nil }
			r.PullOne(context.Background(), "session_A")
			if st, _ := LoadState(r.StatePath); !st.TeleportFaultAt.IsZero() {
				t.Fatalf("breaker still open after %s", name)
			}
		})
	}
}

type fakeLock struct{}

func (*fakeLock) TryAcquire(string) (bool, error) { return false, nil }
func (*fakeLock) Release() error                  { return nil }

func waitFor(t *testing.T, ok func() bool) {
	t.Helper()
	for i := 0; i < 200; i++ {
		if ok() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("condition not met in 2 s")
}
