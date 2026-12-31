package main

// Run 10, item 4: land and run report back. Every repo is a made-up folder in the temp folder and the engine is a
// fake that sleeps. A znd and its worker are real processes: the test binary started again (TestMain).

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"burnmon/internal/act"
	"burnmon/internal/testexec"
)

const (
	envRole   = "ZND_TEST_ROLE"
	envAudit  = "ZND_TEST_AUDIT"
	envDelay  = "ZND_TEST_DELAY_MS"
	envFail   = "ZND_TEST_FAIL"
	testSHA   = "0123456789012345678901234567890123456789"
	childWait = 120 * time.Second
)

// slowRun is an engine that takes a while and can fail.
type slowRun struct {
	d    time.Duration
	exit int
}

func (s slowRun) Run(context.Context, []string, string) (int, string, error) {
	time.Sleep(s.d)
	return s.exit, "merge said no", nil
}

func (s slowRun) Start([]string) error { return errors.New("znd never starts a console") }

// landDeps is the znd of one made-up machine. probe is what the engine says without --apply.
func landDeps(audit string, delay time.Duration, exit int, probe string) deps {
	bin := filepath.Dir(audit)
	d := deps{
		git: func() gitEnv {
			return gitEnv{Git: filepath.Join(bin, "git"), Python: filepath.Join(bin, "python3"), Engine: filepath.Join(bin, "git_flow.py"),
				AuditPath: audit, Runner: slowRun{delay, exit}, Now: time.Now,
				Probe: func(context.Context, []string, string) string { return probe }}
		},
		audit:   func() auditEnv { return auditEnv{Path: audit, Now: time.Now} },
		caller:  func() string { return act.CallerWindow },
		fromZnd: startedByZnd,
		stdin:   os.Stdin,
	}
	return d
}

// childDeps is landDeps from the environment of a child, with a worker to start.
func childDeps() deps {
	ms, _ := strconv.Atoi(os.Getenv(envDelay))
	exit, _ := strconv.Atoi(os.Getenv(envFail))
	d := landDeps(os.Getenv(envAudit), time.Duration(ms)*time.Millisecond, exit, "the checks of the repo will run")
	if os.Getenv(envEngine) != "" {
		inner := d.git
		d.git = func() gitEnv {
			env := inner()
			env.Runner = childEngine{}
			return env
		}
	}
	d.spawn = func() *exec.Cmd {
		c := testexec.Command(os.Args[0])
		c.Env = append(os.Environ(), envRole+"=worker")
		return c
	}
	return d
}

func madeUpRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range map[string]string{".git/HEAD": "ref: refs/heads/topic\n", ".git/refs/heads/topic": testSHA + "\n"} {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func newAudit(t *testing.T) string {
	t.Helper()
	// The worker can still hold a file when the test ends, so the folder is not t.TempDir.
	dir, err := os.MkdirTemp("", "znd-test-act-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	return filepath.Join(dir, "controls-audit.ndjson")
}

func znd(d deps, args ...string) (int, string, string) {
	var out, errs bytes.Buffer
	code := run(args, &out, &errs, d)
	return code, out.String(), errs.String()
}

func actDryHash(t *testing.T, d deps, args ...string) string {
	t.Helper()
	code, out, errs := znd(d, append(args, "--dry-run")...)
	i := strings.Index(out, "# plan ")
	if code != exitOK || i < 0 {
		t.Fatalf("dry run: exit %d: %s%s", code, out, errs)
	}
	return strings.TrimSpace(out[i+len("# plan "):])
}

// needWorker skips off Windows: znd starts a worker of its own on Windows only (main.go).
func needWorker(t *testing.T) {
	t.Helper()
	if runtime.GOOS != "windows" {
		t.Skip("znd has no worker off Windows")
	}
}

// startLand runs a whole znd as its own process and waits for it to end and for its pipes to close, as Herdr does.
func startLand(t *testing.T, audit, repo string, delay time.Duration, exit int) (string, time.Duration) {
	t.Helper()
	needWorker(t)
	hash := actDryHash(t, landDeps(audit, 0, 0, ""), "git", "land", "--cwd", repo)
	c := testexec.Command(os.Args[0], "git", "land", "--cwd", repo, "--yes", "--seen", hash)
	c.Env = append(os.Environ(), envRole+"=znd", envAudit+"="+audit,
		envDelay+"="+strconv.Itoa(int(delay/time.Millisecond)), envFail+"="+strconv.Itoa(exit))
	start := time.Now()
	out, err := c.CombinedOutput()
	if err != nil {
		t.Fatalf("znd: %v: %s", err, out)
	}
	return string(out), time.Since(start)
}

func actState(t *testing.T, audit string, n string) act.State {
	t.Helper()
	code, out, errs := znd(landDeps(audit, 0, 0, ""), "act", "status", n, "--json")
	if code != exitOK {
		t.Fatalf("status: exit %d: %s", code, errs)
	}
	var s act.State
	if err := json.Unmarshal([]byte(out), &s); err != nil {
		t.Fatalf("status %q: %v", out, err)
	}
	return s
}

// waitFor polls act n until ok, and returns the states it saw.
func waitFor(t *testing.T, audit, n string, ok func(act.State) bool) (act.State, []string) {
	t.Helper()
	var seen []string
	for end := time.Now().Add(childWait); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		s := actState(t, audit, n)
		if len(seen) == 0 || seen[len(seen)-1] != s.State {
			seen = append(seen, s.State)
		}
		if ok(s) {
			return s, seen
		}
	}
	t.Fatalf("act %s never got there: %v", n, seen)
	return act.State{}, nil
}

func auditText(t *testing.T, audit string) []string {
	t.Helper()
	b, err := os.ReadFile(audit)
	if err != nil {
		return nil
	}
	return strings.Split(strings.TrimRight(string(b), "\n"), "\n")
}

func TestLandReturnsWithin2s(t *testing.T) {
	audit, repo := newAudit(t), madeUpRepo(t)
	out, took := startLand(t, audit, repo, 5*time.Second, 0)
	if took > 2*time.Second {
		t.Errorf("znd git land took %v", took)
	}
	if !strings.Contains(out, "# act 1\n") || !strings.Contains(out, "znd act status 1 --json") {
		t.Fatalf("output: %s", out)
	}
	first := actState(t, audit, "1")
	if first.Ended() {
		t.Fatalf("ended at once: %+v", first)
	}
	s, seen := waitFor(t, audit, "1", act.State.Ended)
	if s.State != act.StateDone || s.Exit != 0 || s.Command != "git land" || s.Target != repo || seen[0] != act.StateChecks {
		t.Errorf("end %+v, seen %v", s, seen)
	}
	lines := auditText(t, audit)
	if len(lines) != 2 || !strings.Contains(lines[0], `"phase":"start"`) || !strings.Contains(lines[1], `"exit_code":0`) ||
		!strings.Contains(lines[1], `"caller":"window"`) {
		t.Errorf("audit: %v", lines)
	}
}

func TestWorkerOutlivesZnd(t *testing.T) {
	delay := 3 * time.Second
	if os.Getenv("ZND_TEST_LONG") != "" {
		delay = 90 * time.Second
	}
	audit, repo := newAudit(t), madeUpRepo(t)
	startLand(t, audit, repo, delay, 1) // znd has ended here
	s, _ := waitFor(t, audit, "1", act.State.Ended)
	if s.State != act.StateFailed || s.Exit != exitFailed || !strings.Contains(s.Reason, "merge said no") {
		t.Errorf("end %+v", s)
	}
}

// A refusal of the worker comes back through znd with its own exit code, and leaves no act.
func TestWorkerRefusalComesBack(t *testing.T) {
	needWorker(t)
	audit, repo := newAudit(t), madeUpRepo(t)
	c := testexec.Command(os.Args[0], "git", "land", "--cwd", repo, "--yes", "--seen", "0000")
	c.Env = append(os.Environ(), envRole+"=znd", envAudit+"="+audit)
	out, err := c.CombinedOutput()
	var ee *exec.ExitError
	if !errors.As(err, &ee) || ee.ExitCode() != exitChanged || !strings.Contains(string(out), "the plan changed") {
		t.Fatalf("%v: %s", err, out)
	}
	if code, _, _ := znd(landDeps(audit, 0, 0, ""), "act", "status", "1", "--json"); code != exitFailed {
		t.Errorf("status of no act: exit %d", code)
	}
}

func TestJobForbidsLeaving(t *testing.T) {
	audit, repo := newAudit(t), madeUpRepo(t)
	d := landDeps(audit, 0, 0, "")
	d.spawn = func() *exec.Cmd { t.Fatal("a worker was started"); return nil }
	d.jobForbids = func() bool { return true }
	hash := actDryHash(t, d, "git", "land", "--cwd", repo)
	code, out, errs := znd(d, "git", "land", "--cwd", repo, "--yes", "--seen", hash)
	if code != exitOK || !strings.Contains(out, "# no worker") || !strings.Contains(out, "step 1 of 1") {
		t.Errorf("exit %d: %s%s", code, out, errs)
	}
	if len(auditText(t, audit)) != 2 {
		t.Errorf("audit: %v", auditText(t, audit))
	}
}

func TestSecondLandSameRepoRefused(t *testing.T) {
	audit, one, two := newAudit(t), madeUpRepo(t), madeUpRepo(t)
	release, ok, err := act.LockLand(act.WorkDir(audit), one)
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	defer release()
	d := landDeps(audit, 0, 0, "")
	sub := filepath.Join(one, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{one, sub} {
		hash := actDryHash(t, d, "git", "land", "--cwd", dir)
		code, _, errs := znd(d, "git", "land", "--cwd", dir, "--yes", "--seen", hash)
		if code != exitRefused || !strings.Contains(errs, "a land is already running") {
			t.Errorf("%s: exit %d: %s", dir, code, errs)
		}
	}
	hash := actDryHash(t, d, "git", "land", "--cwd", two)
	if code, _, errs := znd(d, "git", "land", "--cwd", two, "--yes", "--seen", hash); code != exitOK {
		t.Errorf("the other repo: exit %d: %s", code, errs)
	}
}

func TestDeadWorkerIsFailed(t *testing.T) {
	audit := newAudit(t)
	w, err := act.NewWork(act.WorkDir(audit), "git land", "r")
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Write(act.StateMerging, "", -1); err != nil {
		t.Fatal(err)
	}
	if s := actState(t, audit, "1"); s.State != act.StateMerging {
		t.Errorf("a live worker reads as %+v", s)
	}
	w.Close()
	if s := actState(t, audit, "1"); s.State != act.StateFailed || !strings.HasPrefix(s.Reason, act.ErrStopped) {
		t.Errorf("a gone worker reads as %+v", s)
	}
}

// A state file is only read. A worker takes its job from the znd that started it, so neither a file nor a typed job
// runs anything.
func TestForgedStateFileRunsNothing(t *testing.T) {
	audit, repo := newAudit(t), madeUpRepo(t)
	if err := os.MkdirAll(act.WorkDir(audit), 0o755); err != nil {
		t.Fatal(err)
	}
	job, _ := json.Marshal(workerJob{Args: []string{"git", "land", "--cwd", repo, "--yes"}, Console: true})
	if err := os.WriteFile(filepath.Join(act.WorkDir(audit), "1.json"), job, 0o600); err != nil {
		t.Fatal(err)
	}
	d := landDeps(audit, 0, 0, "")
	actState(t, audit, "1")
	d.fromZnd = func() bool { return false }
	d.stdin = bytes.NewReader(job)
	code, _, errs := znd(d, "act", "worker")
	if code != exitRefused || !strings.Contains(errs, "started by znd itself") {
		t.Errorf("exit %d: %s", code, errs)
	}
	if auditText(t, audit) != nil {
		t.Errorf("something ran: %v", auditText(t, audit))
	}
}

func TestStatusIsRead(t *testing.T) {
	audit := newAudit(t)
	d := landDeps(audit, 0, 0, "")
	for _, args := range [][]string{{"act", "status", "1", "--yes"}, {"act", "status", "1"}, {"act", "status", "x", "--json"}, {"act"}} {
		if code, _, _ := znd(d, args...); code != exitUsage {
			t.Errorf("%v: exit %d", args, code)
		}
	}
	znd(d, "act", "status", "1", "--json")
	if auditText(t, audit) != nil {
		t.Errorf("a read wrote a line: %v", auditText(t, audit))
	}
}

func TestLandState(t *testing.T) {
	for said, want := range map[string]string{"would run the checks": act.StateChecks, "no checks on this repo": act.StateMerging, "": act.StateMerging} {
		env := gitEnv{Probe: func(_ context.Context, argv []string, _ string) string {
			if strings.Contains(strings.Join(argv, " "), "--apply") {
				t.Fatal("the question carries --apply")
			}
			return said
		}}
		if got := landState(env, []string{"py", "git_flow.py", "land", "--apply"}, ""); got != want {
			t.Errorf("%q: %q, want %q", said, got, want)
		}
	}
}

// A quick job in a worker ends with its state, and writes its two audit lines.
func TestRunInWorker(t *testing.T) {
	for code, want := range map[int]string{0: act.StateDone, 1: act.StateFailed} {
		r := newRunRig(t)
		r.fake.code, r.fake.stderr = code, "no such project\n"
		job, _ := json.Marshal(workerJob{Args: []string{"run", "quick", "--project", "demo", "--text", "fix the label", "--yes"}})
		d := r.deps()
		d.fromZnd, d.stdin = func() bool { return true }, bytes.NewReader(job)
		got, hello, errs := znd(d, "act", "worker")
		if got != code || !strings.Contains(hello, `"number":1`) {
			t.Fatalf("exit %d: %s%s", got, hello, errs)
		}
		s := actState(t, r.audit, "1")
		if s.State != want || s.Exit != code || s.Command != "run quick" || len(r.auditLines()) != 2 {
			t.Errorf("want %s: %+v, %v", want, s, r.auditLines())
		}
		if code != 0 && s.Reason != "no such project" {
			t.Errorf("reason %q", s.Reason)
		}
	}
}
