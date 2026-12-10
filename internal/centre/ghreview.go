package centre

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// GhReadRunner returns a function that runs one gh command in a folder, bounded by timeout, and returns its
// standard output. It uses the same lookup, the same hidden window and the same fixed lines as the pull
// request list (rule 16): a missing gh is ErrGhMissing, a signed-out gh is ErrGhSignedOut. gh is looked up
// on every call, so installing it needs no restart. A call over the bound fails with "gh took over N s".
func GhReadRunner(look func(string) (string, error), timeout time.Duration) func(dir string, args ...string) ([]byte, error) {
	return func(dir string, args ...string) ([]byte, error) {
		gh, err := look("gh")
		if err != nil {
			return nil, ErrGhMissing
		}
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		cmd := exec.CommandContext(ctx, gh, args...)
		cmd.Dir = dir
		hideWindow(cmd)
		var out, errb bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &errb
		err = cmd.Run()
		if ctx.Err() == context.DeadlineExceeded {
			return nil, fmt.Errorf("gh took over %d s", int(timeout.Seconds()))
		}
		if err != nil {
			return nil, ghError(errb.String(), err)
		}
		return out.Bytes(), nil
	}
}

// ChecksOfRollup sums up the statusCheckRollup array of gh pr view --json as checksOf does: "fail",
// "pending", "pass", or "" for no checks.
func ChecksOfRollup(raw json.RawMessage) (string, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return "", nil
	}
	var cs []ghCheck
	if err := json.Unmarshal(raw, &cs); err != nil {
		return "", errors.New("gh checks did not parse: " + strings.SplitN(err.Error(), "\n", 2)[0])
	}
	return checksOf(cs), nil
}
