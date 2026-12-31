package main

// Repairs of the blind check of run 10. Every repo is made up in the temp folder.

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"burnmon/internal/act"
	"burnmon/internal/controls"
	"burnmon/internal/testexec"
)

// envEngine is the mark file of a made-up engine that runs as a child of the worker.
const envEngine = "ZND_TEST_ENGINE"

// childEngine starts the test binary as the engine, the way a real land starts git_flow.py.
type childEngine struct{ controls.ExecRunner }

func (childEngine) Run(ctx context.Context, _ []string, dir string) (int, string, error) {
	os.Setenv(envRole, "engine")
	return controls.ExecRunner{}.Run(ctx, []string{os.Args[0]}, dir)
}

// runEngine notes who started it, waits and then writes that it merged.
func runEngine() int {
	mark := os.Getenv(envEngine)
	ms, _ := strconv.Atoi(os.Getenv(envDelay))
	if err := os.WriteFile(mark+".started", []byte(strconv.Itoa(os.Getppid())), 0o644); err != nil {
		return 1
	}
	time.Sleep(time.Duration(ms) * time.Millisecond)
	if err := os.WriteFile(mark+".merged", nil, 0o644); err != nil {
		return 1
	}
	return 0
}

// A killed worker takes its engine with it, so "failed" is not followed by a merge.
func TestKilledWorkerStopsTheEngine(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("the job that ends the engine is a Windows one")
	}
	audit, repo := newAudit(t), madeUpRepo(t)
	mark := filepath.Join(filepath.Dir(audit), "engine")
	t.Setenv(envEngine, mark)
	const delay = 6 * time.Second
	startLand(t, audit, repo, delay, 0)
	var pid int
	for end := time.Now().Add(childWait); pid == 0; time.Sleep(50 * time.Millisecond) {
		b, _ := os.ReadFile(mark + ".started")
		pid, _ = strconv.Atoi(string(b))
		if time.Now().After(end) {
			t.Fatal("the engine never started")
		}
	}
	worker, err := os.FindProcess(pid)
	if err != nil {
		t.Fatal(err)
	}
	if err := worker.Kill(); err != nil {
		t.Fatal(err)
	}
	_, _ = worker.Wait()
	s, _ := waitFor(t, audit, "1", act.State.Ended)
	if s.State != act.StateFailed || !strings.Contains(s.Reason, act.ErrStopped) || !strings.Contains(s.Reason, "pull request") {
		t.Errorf("state %+v", s)
	}
	time.Sleep(delay + 3*time.Second)
	if _, err := os.Stat(mark + ".merged"); err == nil {
		t.Error("the engine merged after its worker was killed")
	}
}

// A folder that is gone from disk still stands for every file below it.
func TestSaveRefusesRemovedFolder(t *testing.T) {
	gitExe, err := lookGit()
	if err != nil {
		t.Skip("git not found")
	}
	dir := t.TempDir()
	none := filepath.Join(t.TempDir(), "none")
	t.Setenv("GIT_CONFIG_GLOBAL", none)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	git := func(a ...string) {
		t.Helper()
		c := testexec.Command(gitExe, append([]string{"-c", "user.name=a", "-c", "user.email=a@example.com"}, a...)...)
		c.Dir = dir
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", a, err, out)
		}
	}
	for _, name := range []string{"sub/one.txt", "sub/two.txt", "gone.txt"} {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(name), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git("init", "-q")
	git("add", "--", "sub", "gone.txt")
	git("commit", "-q", "-m", "first")
	git("rm", "-r", "-q", "--", "sub", "gone.txt")

	d := landDeps(newAudit(t), 0, 0, "")
	base := d.git()
	base.Git = gitExe
	d.git = func() gitEnv { return base }
	for _, name := range []string{"sub", "./sub"} {
		code, out, errs := znd(d, "git", "save", "--cwd", dir, "--files", name, "--message", "m", "--dry-run")
		if code != exitUsage || !strings.Contains(errs, "a folder") {
			t.Errorf("%s: exit %d: %s%s", name, code, out, errs)
		}
	}
	for _, name := range []string{"gone.txt", "sub/one.txt"} {
		if code, _, errs := znd(d, "git", "save", "--cwd", dir, "--files", name, "--message", "m", "--dry-run"); code != exitOK {
			t.Errorf("%s: exit %d: %s", name, code, errs)
		}
	}
}

func lookGit() (string, error) { return exec.LookPath("git") }
