package fsutil_test

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"burnmon/internal/fsutil"
	"burnmon/internal/fsutil/settingstest"
	"burnmon/internal/testexec"
)

const (
	helperNameEnv = "BURNMON_UPDATE_HELPER_NAME"
	helperFileEnv = "BURNMON_UPDATE_HELPER_FILE"
)

// TestUpdateHelperProcess is one of the two writers of the test below: for every
// round number on standard input it sets its own key to it and answers "ok" or
// the error. Run on its own it returns at once.
func TestUpdateHelperProcess(t *testing.T) {
	key, path := os.Getenv(helperNameEnv), os.Getenv(helperFileEnv)
	if key == "" {
		return
	}
	in := bufio.NewScanner(os.Stdin)
	for in.Scan() {
		round := in.Text()
		err := fsutil.UpdateJSON(path, fsutil.Options{}, func(m map[string]json.RawMessage, _ bool) error {
			m[key] = json.RawMessage(round)
			return nil
		})
		if err != nil {
			fmt.Println(err)
			continue
		}
		fmt.Println("ok")
	}
}

func TestTwoProcessesKeepBothChanges(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.json")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	type writer struct {
		in  io.WriteCloser
		out *bufio.Scanner
	}
	var writers []writer
	for _, key := range []string{"p1", "p2"} {
		cmd := testexec.CommandContext(ctx, os.Args[0], "-test.run=^TestUpdateHelperProcess$")
		cmd.Env = append(os.Environ(), helperNameEnv+"="+key, helperFileEnv+"="+path)
		in, err := cmd.StdinPipe()
		if err != nil {
			t.Fatal(err)
		}
		out, err := cmd.StdoutPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { in.Close(); cmd.Wait() })
		writers = append(writers, writer{in, bufio.NewScanner(out)})
	}

	const rounds = 300
	start := time.Now()
	for round := 1; round <= rounds; round++ {
		for _, w := range writers {
			if _, err := fmt.Fprintln(w.in, round); err != nil {
				t.Fatalf("round %d: %v", round, err)
			}
		}
		for _, w := range writers {
			if !w.out.Scan() || w.out.Text() != "ok" {
				t.Fatalf("round %d: writer said %q (%v)", round, w.out.Text(), w.out.Err())
			}
		}
		raw, err := fsutil.ReadFileRetry(path)
		if err != nil {
			t.Fatalf("round %d: %v", round, err)
		}
		var got struct{ P1, P2 int }
		if err := json.Unmarshal(raw, &got); err != nil || got.P1 != round || got.P2 != round {
			t.Fatalf("round %d: file holds %q (%v)", round, raw, err)
		}
	}
	t.Logf("%d rounds of two processes in %d ms", rounds, time.Since(start).Milliseconds())
}

func TestUpdateJSONRefusesBadFiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.json")
	save := func() error {
		return fsutil.UpdateJSON(path, fsutil.Options{}, func(m map[string]json.RawMessage, _ bool) error {
			m["b"] = json.RawMessage("2")
			return nil
		})
	}
	valid := `{"a":1}`
	if err := os.WriteFile(path, []byte(valid), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := save(); err != nil {
		t.Fatalf("save on a good file: %v", err)
	}
	settingstest.RefusesBadFiles(t, path, valid, save)
}
