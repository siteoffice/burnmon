package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// planOf is the hash of the last line "# plan <hash>" of a dry run, "" without one.
func planOf(out string) string {
	lines := strings.Split(strings.TrimSpace(out), "\n")
	h, ok := strings.CutPrefix(lines[len(lines)-1], "# plan ")
	if !ok || len(h) != 64 {
		return ""
	}
	return h
}

// onlyPlanLine says whether stderr of a dry run holds the hash and nothing else.
func onlyPlanLine(errs string) bool {
	return planOf(errs) != "" && strings.Count(errs, "\n") == 1
}

// seen is the hash of the dry run of answer for one verdict.
func (r *answerRig) seen(id, verdict string) string {
	r.t.Helper()
	code, out, errs := r.run("answer", id, verdict, "--dry-run")
	h := planOf(out)
	if code != exitOK || h == "" {
		r.t.Fatalf("dry run: code %d out %q err %q", code, out, errs)
	}
	return h
}

const commitNow = "2222222222222222222222222222222222222222"

// fakeRepo makes r.cwd look like a repo that stands on commit.
func (r *gitRig) fakeRepo(commit string) {
	r.t.Helper()
	heads := filepath.Join(r.cwd, ".git", "refs", "heads")
	if err := os.MkdirAll(heads, 0o755); err != nil {
		r.t.Fatal(err)
	}
	for path, text := range map[string]string{filepath.Join(r.cwd, ".git", "HEAD"): "ref: refs/heads/topic\n", filepath.Join(heads, "topic"): commit + "\n"} {
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			r.t.Fatal(err)
		}
	}
}

// seen is the hash of the dry run of one git recipe.
func (r *gitRig) seen(args ...string) string {
	r.t.Helper()
	code, out, errs := r.run(append(args, "--dry-run")...)
	h := planOf(out)
	if code != exitOK || h == "" {
		r.t.Fatalf("dry run: code %d out %q err %q", code, out, errs)
	}
	return h
}

func TestAnswerRefusesAgent(t *testing.T) {
	r := newAnswerRig(t)
	seen := r.seen(gateID, "approve")
	gate := filepath.Join(r.root, "flows", "_lib", "flow_transition.py")
	before, _ := os.ReadFile(gate)
	r.d.caller = func() string { return "agent claude" }
	for _, args := range [][]string{{"answer", gateID, "approve", "--yes", "--seen", seen}, {"answer", gateID, "send-back", "--yes"}} {
		code, _, errs := r.run(args...)
		if code != exitRefused || !strings.Contains(errs, "agent does not approve") {
			t.Errorf("%v: code %d err %q", args, code, errs)
		}
	}
	after, _ := os.ReadFile(gate)
	if len(r.runner.runs) != 0 || !bytes.Equal(before, after) {
		t.Errorf("runs %v, or the gate changed", r.runner.runs)
	}
	b, _ := os.ReadFile(r.audit)
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(lines) != 2 || !strings.Contains(lines[0], `"caller":"agent claude"`) || !strings.Contains(lines[0], "agent does not approve") {
		t.Errorf("audit = %s", b)
	}
}

func TestAnswerUnknownCallerWorks(t *testing.T) {
	r := newAnswerRig(t)
	code, _, errs := r.run("answer", gateID, "approve", "--yes", "--seen", r.seen(gateID, "approve"))
	b, _ := os.ReadFile(r.audit)
	if code != exitOK || len(r.runner.runs) != 1 || !strings.Contains(string(b), `"caller":"not known"`) {
		t.Errorf("code %d err %q audit %s", code, errs, b)
	}
}

func TestSeenMissingWrongRight(t *testing.T) {
	wrong := strings.Repeat("0", 64)
	check := func(t *testing.T, run func(extra ...string) (int, string, string), ran func() int, audit, hash string) {
		t.Helper()
		code, _, errs := run("--yes")
		if code != exitUsage || !strings.Contains(errs, "update the mods") || strings.Count(strings.TrimSpace(errs), "\n") != 0 {
			t.Errorf("missing: code %d err %q", code, errs)
		}
		code, _, errs = run("--yes", "--seen", wrong)
		b, _ := os.ReadFile(audit)
		if code != exitChanged || !strings.Contains(string(b), "the plan changed") || ran() != 0 {
			t.Errorf("wrong: code %d err %q ran %d audit %s", code, errs, ran(), b)
		}
		code, _, errs = run("--yes", "--seen", hash)
		if code != exitOK || ran() == 0 {
			t.Errorf("right: code %d err %q ran %d", code, errs, ran())
		}
	}
	t.Run("answer", func(t *testing.T) {
		r := newAnswerRig(t)
		check(t, func(extra ...string) (int, string, string) {
			return r.run(append([]string{"answer", gateID, "approve"}, extra...)...)
		}, func() int { return len(r.runner.runs) }, r.audit, r.seen(gateID, "approve"))
	})
	for name, args := range map[string][]string{"land": {"land"}, "tag": {"tag", "--tag", "v1.0.0", "--message", "one"}} {
		t.Run(name, func(t *testing.T) {
			r := newGitRig(t)
			r.fakeRepo(commitNow)
			r.d.caller = func() string { return "terminal" }
			args := append(args, "--cwd", r.cwd)
			check(t, func(extra ...string) (int, string, string) {
				return r.run(append(append([]string(nil), args...), extra...)...)
			}, func() int { return len(r.runner.runs) }, r.audit, r.seen(args...))
		})
	}
}

func TestPlanChangesWithCommit(t *testing.T) {
	r := newGitRig(t)
	r.d.caller = func() string { return "terminal" }
	r.fakeRepo(commitNow)
	old := r.seen("land", "--cwd", r.cwd)
	r.fakeRepo(strings.Repeat("3", 40))
	code, _, errs := r.run("land", "--cwd", r.cwd, "--yes", "--seen", old)
	if code != exitChanged || len(r.runner.runs) != 0 {
		t.Errorf("code %d err %q runs %v", code, errs, r.runner.runs)
	}
}

type commitVerdict string

func (c commitVerdict) Ship(_, commit string) (bool, error) { return commit == string(c), nil }

func TestLandAndTagNeedVerdictFromAgent(t *testing.T) {
	for name, args := range map[string][]string{"land": {"land"}, "tag": {"tag", "--tag", "v1.0.0", "--message", "one"}} {
		for _, c := range []struct {
			what    string
			verdict string
			runs    bool
		}{{"no verdict", "", false}, {"an older commit", strings.Repeat("1", 40), false}, {"this commit", commitNow, true}} {
			t.Run(name+"/"+c.what, func(t *testing.T) {
				r := newGitRig(t)
				r.fakeRepo(commitNow)
				r.d.caller = func() string { return "agent claude" }
				if c.verdict != "" {
					r.d.verdicts = commitVerdict(c.verdict)
				}
				args := append(args, "--cwd", r.cwd)
				code, _, errs := r.run(append(args, "--yes", "--seen", r.seen(args...))...)
				if c.runs && (code != exitOK || len(r.runner.runs) == 0) {
					t.Errorf("code %d err %q", code, errs)
				}
				if !c.runs && (code != exitRefused || len(r.runner.runs) != 0 || !strings.Contains(errs, "ship verdict")) {
					t.Errorf("code %d err %q runs %v", code, errs, r.runner.runs)
				}
			})
		}
	}
	// A script has no console; a person in a terminal that is not recognised has one.
	for _, console := range []bool{false, true} {
		r := newGitRig(t)
		r.fakeRepo(commitNow)
		r.d.console = func() bool { return console }
		code, _, _ := r.run("land", "--cwd", r.cwd, "--yes", "--seen", r.seen("land", "--cwd", r.cwd))
		if (code == exitOK) != console {
			t.Errorf("not known, console %v: code %d", console, code)
		}
	}
}

func TestOtherCommandsTakeSeen(t *testing.T) {
	s := newSettingsRig(t)
	code, _, errs := s.run("settings", "set", "scene", "office", "--dry-run")
	old := planOf(errs)
	if code != exitOK || old == "" {
		t.Fatalf("settings dry run: code %d err %q", code, errs)
	}
	s.put(s.data, `{"scene":"site"}`)
	if code, _, errs = s.run("settings", "set", "scene", "office", "--yes", "--seen", old); code != exitChanged {
		t.Errorf("settings changed since the look: code %d err %q", code, errs)
	}
	_, _, errs = s.run("settings", "set", "scene", "office", "--dry-run")
	if code, _, errs = s.run("settings", "set", "scene", "office", "--yes", "--seen", planOf(errs)); code != exitOK {
		t.Errorf("settings right: code %d err %q", code, errs)
	}

	r := newGitRig(t)
	args := []string{"sync", "--cwd", r.cwd}
	hash := r.seen(args...)
	if code, _, _ := r.run(append(args, "--yes", "--seen", strings.Repeat("0", 64))...); code != exitChanged || len(r.runner.runs) != 0 {
		t.Errorf("wrong: code %d runs %d", code, len(r.runner.runs))
	}
	if code, _, errs := r.run(append(args, "--yes", "--seen", hash)...); code != exitOK {
		t.Errorf("right: code %d err %q", code, errs)
	}
}
