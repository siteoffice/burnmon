package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Finding F1 of the B24.3 blind check: Claude Code runs the status line command through a shell, so the
// chained command must run through one too. These tests pin the choice of shell with fake lookups.

func fakeExists(paths ...string) func(string) bool {
	return func(p string) bool {
		for _, x := range paths {
			if x == p {
				return true
			}
		}
		return false
	}
}

func noLook(string) (string, error) { return "", exec.ErrNotFound }

func TestChainArgvUnixUsesSh(t *testing.T) {
	got := chainArgv("linux", func(string) string { return "" }, fakeExists(), noLook, `~/.claude/statusline.sh | cat`)
	want := []string{"sh", "-c", `~/.claude/statusline.sh | cat`}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("argv = %q, want %q", got, want)
	}
}

func TestChainArgvWindowsPrefersGitBash(t *testing.T) {
	env := map[string]string{"ProgramFiles": `C:\Program Files`, "LOCALAPPDATA": `C:\Users\u\AppData\Local`}
	bash := `C:\Program Files\Git\bin\bash.exe`
	look := func(n string) (string, error) { return `C:\bin\` + n + ".exe", nil }
	got := chainArgv("windows", func(k string) string { return env[k] }, fakeExists(bash), look, `~/s.sh`)
	if want := []string{bash, "-c", `~/s.sh`}; !reflect.DeepEqual(got, want) {
		t.Fatalf("argv = %q, want %q", got, want)
	}
	// The variable Claude Code itself reads wins over the standard folders.
	env["CLAUDE_CODE_GIT_BASH_PATH"] = `D:\git\bash.exe`
	got = chainArgv("windows", func(k string) string { return env[k] }, fakeExists(bash, `D:\git\bash.exe`), look, "x")
	if got[0] != `D:\git\bash.exe` {
		t.Fatalf("argv = %q, want the CLAUDE_CODE_GIT_BASH_PATH shell", got)
	}
}

func TestChainArgvWindowsFallsBackToPowerShell(t *testing.T) {
	look := func(n string) (string, error) {
		if n == "pwsh" {
			return `C:\pwsh.exe`, nil
		}
		return "", exec.ErrNotFound
	}
	got := chainArgv("windows", func(string) string { return "" }, fakeExists(), look, "echo hi")
	want := []string{`C:\pwsh.exe`, "-NoProfile", "-NonInteractive", "-Command", "echo hi"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("argv = %q, want %q", got, want)
	}
	if got := chainArgv("windows", func(string) string { return "" }, fakeExists(), noLook, "x"); got != nil {
		t.Fatalf("no shell at all gave %q, want nil", got)
	}
}

// The chained command is handed to the shell whole: the last word of the argv is the command line as stored.
func TestMeterChainGetsTheWholeCommandLine(t *testing.T) {
	r := newMeterRig(t)
	cmd := `~/.claude/statusline.sh --flag "a b" | cat`
	r.write(filepath.Join(r.exe, "znd.json"), `{"meter_chain":"~/.claude/statusline.sh --flag \"a b\" | cat"}`)
	r.stdin = meterMock
	r.chain = func(chainCall) ([]byte, error) { return []byte("ok\n"), nil }
	if code, out, _ := r.run("meter", "write"); code != exitOK || out != "ok\n" {
		t.Fatalf("code %d, out %q", code, out)
	}
	c := r.calls[0]
	if len(c.argv) < 2 || c.argv[len(c.argv)-1] != cmd {
		t.Fatalf("argv = %q, want the command line as its last word", c.argv)
	}
}

// The real execChain with a real shell: the chained text comes back, the input reaches the command, and a
// pipe and a ~ path work as they do in Claude Code (bash only; PowerShell has no ~ and a different pipe).
func TestExecChainRunsThroughAShell(t *testing.T) {
	argv := chainArgv(runtime.GOOS, os.Getenv, func(p string) bool { _, err := os.Stat(p); return err == nil }, exec.LookPath, "echo chained")
	if argv == nil {
		t.Skip("no shell on this machine")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, err := execChain(ctx, argv, []byte("input"))
	if err != nil || strings.TrimSpace(string(out)) != "chained" {
		t.Fatalf("out %q, err %v", out, err)
	}
	if !strings.Contains(strings.ToLower(filepath.Base(argv[0])), "bash") && argv[0] != "sh" {
		t.Skip("not a bash-like shell, the pipe and ~ cases do not apply")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	if err := os.WriteFile(filepath.Join(home, "bar.sh"), []byte("cat | tr a-z A-Z\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	argv = chainArgv(runtime.GOOS, os.Getenv, func(p string) bool { _, err := os.Stat(p); return err == nil }, exec.LookPath, "sh ~/bar.sh | cat")
	out, err = execChain(ctx, argv, []byte("input"))
	if err != nil || strings.TrimSpace(string(out)) != "INPUT" {
		t.Fatalf("pipe and ~ chain: out %q, err %v", out, err)
	}
}
