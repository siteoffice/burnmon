package act

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"burnmon/internal/filelock"
	"burnmon/internal/gitrefs"
)

// The states of a long act, as znd act status gives them.
const (
	StateChecks  = "waiting for checks"
	StateMerging = "merging"
	StateRunning = "running"
	StateDone    = "done"
	StateFailed  = "failed"
)

// ErrStopped is the reason of an act whose worker is gone without a result.
const ErrStopped = "the worker stopped"

// State is the state file of one long act. It is written for a reader only:
// nothing is ever run from it.
type State struct {
	Number  int    `json:"number"`
	Command string `json:"command"`
	Target  string `json:"target"`
	State   string `json:"state"`
	Reason  string `json:"reason,omitempty"`
	Exit    int    `json:"exit_code"`
	Updated string `json:"updated"`
}

// Ended reports whether the state is the last one.
func (s State) Ended() bool { return s.State == StateDone || s.State == StateFailed }

// WorkDir is the folder of the state files, next to the audit file.
func WorkDir(auditPath string) string { return filepath.Join(filepath.Dir(auditPath), "act") }

func statePath(dir string, n int) string { return filepath.Join(dir, fmt.Sprintf("%d.json", n)) }
func lockPath(dir string, n int) string  { return filepath.Join(dir, fmt.Sprintf("%d.lock", n)) }

// Work is the hold of a worker on its number. The system drops the lock when
// the process ends, so a reader can tell a gone worker from a slow one.
type Work struct {
	dir  string
	lock *filelock.Lock
	S    State
}

// NewWork takes the first free number in dir.
func NewWork(dir, command, target string) (*Work, error) {
	for n := 1; n < 1_000_000; n++ {
		if _, err := os.Stat(statePath(dir, n)); err == nil {
			continue
		}
		l := filelock.NewLock(lockPath(dir, n))
		ok, err := l.TryAcquire("znd")
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		if _, err := os.Stat(statePath(dir, n)); err == nil {
			l.Release()
			continue
		}
		return &Work{dir: dir, lock: l, S: State{Number: n, Command: command, Target: target, Exit: -1}}, nil
	}
	return nil, errors.New("no free number in " + dir)
}

// Write puts the state in the file, through a temp file and a rename.
func (w *Work) Write(state, reason string, exit int) error {
	w.S.State, w.S.Reason, w.S.Exit = state, reason, exit
	w.S.Updated = time.Now().UTC().Format(time.RFC3339)
	b, err := json.Marshal(w.S)
	if err != nil {
		return err
	}
	path := statePath(w.dir, w.S.Number)
	if err := os.WriteFile(path+".tmp", append(b, '\n'), 0o600); err != nil {
		return err
	}
	// A reader can hold the file for a moment, which stops the rename on Windows.
	for i := 0; ; i++ {
		err = os.Rename(path+".tmp", path)
		if err == nil || i == 50 {
			return err
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// Close drops the hold on the number.
func (w *Work) Close() { w.lock.Release() }

func readState(dir string, n int) (State, error) {
	var s State
	b, err := os.ReadFile(statePath(dir, n))
	// Windows refuses a read while the worker renames the next state over it.
	for i := 0; err != nil && !errors.Is(err, os.ErrNotExist) && i < 50; i++ {
		time.Sleep(20 * time.Millisecond)
		b, err = os.ReadFile(statePath(dir, n))
	}
	if err != nil {
		return s, err
	}
	err = json.Unmarshal(b, &s)
	return s, err
}

// ReadStatus reads act n. A state that is not ended and has no live worker is
// failed, so a panel never waits for ever.
func ReadStatus(dir string, n int) (State, error) {
	s, err := readState(dir, n)
	if errors.Is(err, os.ErrNotExist) {
		return s, fmt.Errorf("there is no act %d", n)
	}
	if err != nil || s.Ended() {
		return s, err
	}
	l := filelock.NewLock(lockPath(dir, n))
	ok, err := l.TryAcquire("znd status")
	if err != nil || !ok {
		return s, nil
	}
	defer l.Release()
	// The worker may have ended between the read and the lock.
	if s, err = readState(dir, n); err != nil || s.Ended() {
		return s, err
	}
	s.State, s.Reason = StateFailed, ErrStopped
	// The engine may have asked for the merge just before it ended.
	if s.Command == "git land" {
		s.Reason += "; look at the pull request before you land again"
	}
	return s, nil
}

// LockLand holds the one land of the repo of dir. ok is false while another
// process holds it. All worktrees of a repo share it.
func LockLand(workDir, dir string) (release func(), ok bool, err error) {
	root, err := repoRoot(dir)
	if err != nil {
		return nil, false, err
	}
	common, err := gitrefs.GitDir(root)
	if err != nil {
		return nil, false, err
	}
	if real, rerr := filepath.EvalSymlinks(common); rerr == nil {
		common = real
	}
	sum := sha256.Sum256([]byte(strings.ToLower(filepath.Clean(common))))
	l := filelock.NewLock(filepath.Join(workDir, "land-"+hex.EncodeToString(sum[:8])+".lock"))
	got, err := l.TryAcquire("znd")
	if err != nil || !got {
		return nil, false, err
	}
	return func() { l.Release() }, true, nil
}
