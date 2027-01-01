// Package act is the one way a command changes something: show the plan,
// confirm that plan, write a start line, do it, write a result line with who
// asked. No start line, no run.
package act

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"

	"burnmon/internal/controls"
)

// Plan is what a command is about to do.
type Plan struct {
	Control, Target string // as they stand in the log
	Command         string // the command text of the log
	Argv            [][]string
	// Facts are what the plan rests on and the argument list does not show,
	// for example the branch and the commit of a land.
	Facts           []string
}

// Hash is the SHA-256 over control, target, argument lists and facts.
func (p Plan) Hash() string {
	b, _ := json.Marshal([]any{p.Control, p.Target, p.Argv, p.Facts})
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// Result is how an act ended.
type Result struct {
	ExitCode int
	Refused  string // the reason of a failure or a refusal
	Target   string // replaces the target of the result line when the run learns it
}

// Action is one press of one command.
type Action struct {
	Name    string // a name in Commands
	Plan    Plan
	Yes     bool
	// Seen is the hash of the plan the caller looked at, "" when not given.
	Seen    string
	// Commit is what a land or a tag works on. Its verdict is for Plan.Target.
	Commit  string
	Undo    func() error  // a light command needs one
	Timeout time.Duration // 0 sets no limit
	Run     func(ctx context.Context) Result
}

// Log is the audit file and who is asking.
type Log struct {
	Path     string
	Caller   string
	Now      func() time.Time // nil means time.Now
	Console  bool             // standard input is a console, so a person may be typing
	Verdicts Verdicts         // nil holds no verdict
}

var (
	ErrUnknownCommand = errors.New("not an acting command")
	ErrNotConfirmed   = errors.New("not confirmed")
	ErrChanged        = errors.New("the plan changed since you looked at it")
	ErrNoLog          = errors.New("the audit line cannot be written")
	ErrResultLine     = errors.New("the result line could not be written")
	ErrAgent          = errors.New("an agent does not approve, nor does a script: this gate is the owner's to answer, use a window or a terminal")
)

// ErrNotSeen is a hard command confirmed without the hash of its plan. It is
// what an old Herdr mod gets, so its first words say what to do.
var ErrNotSeen error = notSeen{}

type notSeen struct{}

func (notSeen) Error() string {
	return "update the mods: --yes needs --seen <hash> of the plan you looked at"
}
func (notSeen) Is(target error) bool { return target == ErrNotConfirmed }

func confirm(w Weight, a Action) error {
	switch {
	case w == Light && a.Undo == nil:
		return ErrNotConfirmed
	case w != Light && !a.Yes:
		return ErrNotConfirmed
	case w == Hard && a.Seen == "":
		return ErrNotSeen
	case a.Seen != "" && a.Seen != a.Plan.Hash():
		return ErrChanged
	}
	return nil
}

func (l Log) line(control, target, command string) controls.AuditLine {
	now := time.Now
	if l.Now != nil {
		now = l.Now
	}
	return controls.AuditLine{Time: now().UTC().Format(time.RFC3339), Control: control, Target: target,
		Command: command, Caller: l.Caller}
}

func (l Log) open() (io.WriteCloser, error) {
	f, err := controls.OpenAudit(l.Path)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrNoLog, err)
	}
	return f, nil
}

// refuse writes the line of a refusal. It is best effort: nothing runs either way.
func (l Log) refuse(control, target, command, reason string) {
	f, err := l.open()
	if err != nil {
		return
	}
	defer f.Close()
	line := l.line(control, target, command)
	line.ExitCode, line.Refused = -1, reason
	_ = controls.WriteAudit(f, line)
}

// Do confirms the plan, writes the start line, runs and writes the result line.
// A run that fails is not an error here: the Result says so.
func Do(log Log, a Action) (Result, error) {
	w, ok := weightOf(a.Name)
	if !ok {
		return Result{}, fmt.Errorf("%w: %s", ErrUnknownCommand, a.Name)
	}
	p := a.Plan
	if err := confirm(w, a); err != nil {
		if errors.Is(err, ErrChanged) {
			log.refuse(p.Control, p.Target, p.Command, err.Error())
		}
		return Result{}, err
	}
	if shipOnly(a.Name) && log.needsVerdict() && !log.shipped(p.Target, a.Commit) {
		log.refuse(p.Control, p.Target, p.Command, ErrNoVerdict.Error())
		return Result{}, ErrNoVerdict
	}
	f, err := log.open()
	if err != nil {
		return Result{}, err
	}
	defer f.Close()
	start := log.line(p.Control, p.Target, p.Command)
	start.ExitCode, start.Phase = -1, "start"
	if err := controls.WriteAudit(f, start); err != nil {
		return Result{}, fmt.Errorf("%w: %w", ErrNoLog, err)
	}

	ctx, cancel := context.Background(), context.CancelFunc(func() {})
	if a.Timeout > 0 {
		ctx, cancel = context.WithTimeout(ctx, a.Timeout)
	}
	defer cancel()
	res := a.Run(ctx)
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		res.ExitCode, res.Refused = -1, "timed out after "+a.Timeout.String()
	}

	target := p.Target
	if res.Target != "" {
		target = res.Target
	}
	line := log.line(p.Control, target, p.Command)
	line.ExitCode, line.Refused = res.ExitCode, res.Refused
	if err := controls.WriteAudit(f, line); err != nil {
		return res, fmt.Errorf("%w: %w", ErrResultLine, err)
	}
	return res, nil
}

// Service is the part of controls.Service that decides a gate or stops an agent.
type Service interface {
	Preview(controls.PreviewRequest) (controls.PreviewResult, error)
	Run(token string) (controls.RunResult, error)
}

// GateRequest is one decision through the controls service.
type GateRequest struct {
	Control, Target string
	Yes             bool
	Seen            string
	Wait            func(time.Duration)
	Show            io.Writer // gets the plan
}

// Gate runs a control through internal\controls, whose own checks and lines
// stay as they are. It adds the confirm of the plan that was shown: without
// Yes the last line it shows is "# plan <hash>". An agent does not decide a
// gate, and neither does a script (caller not known and no console).
func Gate(log Log, svc Service, r GateRequest) (controls.RunResult, error) {
	none := controls.RunResult{ExitCode: -1}
	decides := r.Control == controls.Approve || r.Control == controls.SendBack
	if r.Yes && decides && log.needsVerdict() {
		log.refuse(r.Control, r.Target, "answer "+r.Control, ErrAgent.Error())
		return none, ErrAgent
	}
	pv, err := svc.Preview(controls.PreviewRequest{Control: r.Control, Target: r.Target})
	if err != nil {
		return none, err
	}
	fmt.Fprintln(r.Show, pv.Label)
	fmt.Fprintln(r.Show, pv.Display)
	// The full command holds the gate token, so a gate that moved on has another hash.
	p := Plan{Control: r.Control, Target: r.Target, Argv: [][]string{{pv.Command}}}
	if !r.Yes {
		fmt.Fprintln(r.Show, "# plan "+p.Hash())
		return none, ErrNotConfirmed
	}
	if r.Seen == "" {
		return none, ErrNotSeen
	}
	if r.Seen != p.Hash() {
		log.refuse(r.Control, r.Target, pv.Display, ErrChanged.Error())
		return none, ErrChanged
	}
	// Run refuses a press inside MinConfirmGap of the preview, so a double
	// click never runs. One process waits it out; a person is not in the loop.
	r.Wait(controls.MinConfirmGap + 50*time.Millisecond)
	return svc.Run(pv.Token)
}
