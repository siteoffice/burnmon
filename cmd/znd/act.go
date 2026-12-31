package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"burnmon/internal/act"
	"burnmon/internal/controls"
)

// A land and a run can take longer than the 60 seconds a panel waits. znd then
// starts a worker of its own, znd act worker, which does the whole command and
// keeps a state file that znd act status reads.

const actUsage = "usage: znd act status <number> --json   (read command)"

const (
	// workerTimeout bounds a land or a run in a worker.
	workerTimeout = 2 * time.Hour
	// workerHelloTimeout bounds the wait for the first line of a worker.
	workerHelloTimeout = 30 * time.Second
)

// workerJob is what a worker gets on its standard input, from the znd that
// started it. No file holds it, so nobody can leave a job behind to be run.
type workerJob struct {
	Args    []string `json:"args"`
	Console bool     `json:"console"`
}

// workerHello is the one line a worker answers with: the number of the act, or
// how the command ended before it started anything.
type workerHello struct {
	Number int    `json:"number,omitempty"`
	Exit   int    `json:"exit"`
	Stdout string `json:"stdout,omitempty"`
	Stderr string `json:"stderr,omitempty"`
}

// workerRun is the hold of a worker on the act it does.
type workerRun struct {
	hello io.Writer
	work  *act.Work
}

// started takes a number and tells the waiting znd. It is called after the
// start line is written.
func (w *workerRun) started(dir, command, target, state string) error {
	work, err := act.NewWork(dir, command, target)
	if err != nil {
		return err
	}
	if err := work.Write(state, "", -1); err != nil {
		work.Close()
		return err
	}
	w.work = work
	// The znd that waits may be gone already; the act goes on either way.
	b, _ := json.Marshal(workerHello{Number: work.S.Number})
	_, _ = w.hello.Write(append(b, '\n'))
	return nil
}

func (w *workerRun) set(state string) {
	if w.work != nil {
		_ = w.work.Write(state, "", -1)
	}
}

// startWorker hands the command to a worker and prints its number. handled is
// false when there is no worker to have, so the command runs here.
func startWorker(args []string, stdout, stderr io.Writer, d deps) (code int, handled bool) {
	if d.spawn == nil {
		return 0, false
	}
	if d.jobForbids != nil && d.jobForbids() {
		fmt.Fprintln(stdout, "# no worker: this window ends the programs it starts, so the command runs here")
		return 0, false
	}
	hello, err := callWorker(workerJob{Args: args, Console: d.console != nil && d.console()}, d)
	if err != nil {
		fmt.Fprintln(stderr, "the worker did not start: "+err.Error())
		return exitFailed, true
	}
	if hello.Number == 0 {
		fmt.Fprint(stdout, hello.Stdout)
		fmt.Fprint(stderr, hello.Stderr)
		return hello.Exit, true
	}
	fmt.Fprintf(stdout, "# act %d\nstarted: znd act status %d --json\n", hello.Number, hello.Number)
	return exitOK, true
}

// callWorker starts the worker and reads its first line. It waits for that line
// so the worker can still see who started znd.
func callWorker(job workerJob, d deps) (workerHello, error) {
	var hello workerHello
	body, err := json.Marshal(job)
	if err != nil {
		return hello, err
	}
	// Leaving the job of the caller first; where Windows refuses, without it.
	cmd := d.spawn()
	act.Detach(cmd, true)
	cmd.Stdin = bytes.NewReader(body)
	out, err := cmd.StdoutPipe()
	if err != nil {
		return hello, err
	}
	if err := cmd.Start(); err != nil {
		cmd = d.spawn()
		act.Detach(cmd, false)
		cmd.Stdin = bytes.NewReader(body)
		if out, err = cmd.StdoutPipe(); err != nil {
			return hello, err
		}
		if err := cmd.Start(); err != nil {
			return hello, err
		}
	}
	type answer struct {
		line []byte
		err  error
	}
	got := make(chan answer, 1)
	go func() {
		line, err := bufio.NewReader(out).ReadBytes('\n')
		got <- answer{line, err}
	}()
	select {
	case a := <-got:
		if a.err != nil {
			_ = cmd.Wait()
			return hello, fmt.Errorf("it ended without an answer: %w", a.err)
		}
		if err := json.Unmarshal(a.line, &hello); err != nil {
			return hello, err
		}
	case <-time.After(workerHelloTimeout):
		return hello, errors.New("no answer in " + workerHelloTimeout.String())
	}
	_ = cmd.Process.Release()
	return hello, nil
}

// runWorker is znd act worker. Only a znd starts it: a job typed or piped by
// anything else is refused, so a worker never runs what a script claims.
func runWorker(stdout, stderr io.Writer, d deps) int {
	if d.fromZnd == nil || !d.fromZnd() {
		fmt.Fprintln(stderr, "refused: znd act worker is started by znd itself")
		return exitRefused
	}
	var job workerJob
	if d.stdin == nil {
		fmt.Fprintln(stderr, "refused: no job")
		return exitUsage
	}
	if err := json.NewDecoder(d.stdin).Decode(&job); err != nil || len(job.Args) == 0 || (job.Args[0] != "git" && job.Args[0] != "run") {
		fmt.Fprintln(stderr, "refused: no job")
		return exitUsage
	}
	w := &workerRun{hello: stdout}
	d.work, d.spawn = w, nil
	d.console = func() bool { return job.Console }
	var out, errs bytes.Buffer
	code := run(job.Args, &out, &errs, d)
	if w.work == nil {
		b, _ := json.Marshal(workerHello{Exit: code, Stdout: out.String(), Stderr: errs.String()})
		_, _ = stdout.Write(append(b, '\n'))
		return code
	}
	defer w.work.Close()
	state, reason := act.StateDone, ""
	if code != exitOK {
		state, reason = act.StateFailed, controls.MaskUserinfo(lastLine(errs.String()))
	}
	if err := w.work.Write(state, reason, code); err != nil {
		return exitFailed
	}
	return code
}

func lastLine(s string) string {
	s = strings.TrimSpace(s)
	return strings.TrimSpace(s[strings.LastIndex(s, "\n")+1:])
}

// runActCmd is znd act.
func runActCmd(args []string, stdout, stderr io.Writer, d deps) int {
	if len(args) == 1 && args[0] == "worker" {
		return runWorker(stdout, stderr, d)
	}
	if len(args) != 3 || args[0] != "status" || args[2] != "--json" {
		fmt.Fprintln(stderr, actUsage)
		return exitUsage
	}
	n, err := strconv.Atoi(args[1])
	if err != nil || n < 1 {
		fmt.Fprintln(stderr, actUsage)
		return exitUsage
	}
	path := d.auditTo().Path
	if path == "" {
		fmt.Fprintln(stderr, "refused: no data folder")
		return exitRefused
	}
	s, err := act.ReadStatus(act.WorkDir(path), n)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitFailed
	}
	b, err := json.Marshal(s)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitFailed
	}
	fmt.Fprintln(stdout, string(b))
	return exitOK
}

// startedByZnd says whether the parent of this process is this program.
func startedByZnd() bool {
	exe, err := os.Executable()
	parents := controls.ParentNames()
	if err != nil || len(parents) == 0 {
		return false
	}
	name := func(s string) string { return strings.TrimSuffix(strings.ToLower(filepath.Base(s)), ".exe") }
	return name(parents[0]) == name(exe)
}

// landState says what a land waits on, from the engine's answer without --apply.
func landState(env gitEnv, argv []string, dir string) string {
	if env.Probe == nil {
		return act.StateMerging
	}
	var dry []string
	for _, a := range argv {
		if a != "--apply" {
			dry = append(dry, a)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), gitStepTimeout)
	defer cancel()
	s := strings.ToLower(env.Probe(ctx, dry, dir))
	if strings.Contains(s, "check") && !strings.Contains(s, "no check") {
		return act.StateChecks
	}
	return act.StateMerging
}
