package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"burnmon/internal/controls"
	"burnmon/internal/fsutil/settingstest"
	"burnmon/internal/meter"
)

const meterMock = `{"session_id":"sess-1","cwd":"C:\\ZND\\p","workspace":{"project_dir":"C:\\ZND\\p"},"model":{"id":"m"},` +
	`"context_window":{"used_percentage":42,"context_window_size":200000},` +
	`"rate_limits":{"five_hour":{"used_percentage":49,"resets_at":1796900000},"seven_day":{"used_percentage":24,"resets_at":1797400000}}}`

type chainCall struct {
	argv  []string
	stdin string
	limit time.Duration
}

type meterRig struct {
	t                           *testing.T
	exe, data, meterDir, claude string
	audit                       string
	stdin                       string
	chain                       func(c chainCall) ([]byte, error)
	calls                       []chainCall
	d                           deps
}

func newMeterRig(t *testing.T) *meterRig {
	t.Helper()
	r := &meterRig{t: t, exe: t.TempDir(), data: t.TempDir(), meterDir: filepath.Join(t.TempDir(), "meter")}
	r.claude = filepath.Join(t.TempDir(), "settings.json")
	r.audit = filepath.Join(t.TempDir(), "controls-audit.ndjson")
	now := time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)
	r.d = deps{
		audit: func() auditEnv { return auditEnv{Path: r.audit, Now: func() time.Time { return now }} },
		meter: func() meterEnv {
			return meterEnv{Dir: r.meterDir, Now: func() time.Time { return now }, ExeDir: r.exe, DataDir: r.data, ClaudeSettings: r.claude,
				RunChain: func(ctx context.Context, argv []string, in []byte) ([]byte, error) {
					c := chainCall{argv: argv, stdin: string(in)}
					if dl, ok := ctx.Deadline(); ok {
						c.limit = time.Until(dl)
					}
					r.calls = append(r.calls, c)
					if r.chain == nil {
						return nil, errors.New("no chain expected")
					}
					return r.chain(c)
				}}
		},
	}
	return r
}

func (r *meterRig) run(args ...string) (int, string, string) {
	r.d.stdin = strings.NewReader(r.stdin)
	var out, errb bytes.Buffer
	code := run(args, &out, &errb, r.d)
	return code, out.String(), errb.String()
}

func (r *meterRig) write(path, text string) {
	r.t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		r.t.Fatal(err)
	}
}

func (r *meterRig) auditLines() []controls.AuditLine {
	r.t.Helper()
	var out []controls.AuditLine
	for _, l := range strings.Split(strings.TrimSpace(slurp(r.t, r.audit)), "\n") {
		if l == "" || strings.HasPrefix(l, "<") {
			continue
		}
		var a controls.AuditLine
		if err := json.Unmarshal([]byte(l), &a); err != nil {
			r.t.Fatal(err)
		}
		out = append(out, a)
	}
	return out
}

func (r *meterRig) json(path string) map[string]any {
	r.t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(slurp(r.t, path)), &m); err != nil {
		r.t.Fatalf("%s: %v\n%s", path, err, slurp(r.t, path))
	}
	return m
}

// M2 through the command: the line is printed, the file is written, exit 0,
// within 200 ms in process.
func TestMeterWriteM2(t *testing.T) {
	r := newMeterRig(t)
	r.stdin = meterMock
	start := time.Now()
	code, out, errs := r.run("meter", "write")
	if took := time.Since(start); took > 200*time.Millisecond {
		t.Fatalf("meter write took %v", took)
	}
	if code != exitOK || out != "ctx 42% | 5h 49% | week 24%\n" || errs != "" {
		t.Fatalf("code %d, out %q, err %q", code, out, errs)
	}
	m := r.json(filepath.Join(r.meterDir, "sess-1.json"))
	if len(m) != 11 {
		t.Fatalf("file has %d fields: %v", len(m), m)
	}
	if len(r.calls) != 0 {
		t.Fatal("a chain ran with no meter_chain set")
	}
}

// An empty or bad input still exits 0, prints nothing and writes no file.
func TestMeterWriteBadInputExitsZero(t *testing.T) {
	for _, in := range []string{"", "garbage", "{"} {
		r := newMeterRig(t)
		r.stdin = in
		code, out, _ := r.run("meter", "write")
		if code != exitOK || out != "" {
			t.Fatalf("%q: code %d, out %q", in, code, out)
		}
		if _, err := os.Stat(r.meterDir); err == nil {
			t.Fatalf("%q: the meter folder was made", in)
		}
	}
}

// The chain gets the same input, its output is printed instead of the own line,
// and the meter file is written before it runs.
func TestMeterChainOutputPrinted(t *testing.T) {
	r := newMeterRig(t)
	r.write(filepath.Join(r.exe, "znd.json"), `{"meter_chain":"pwsh -NoProfile -File C:/a.ps1"}`)
	r.stdin = meterMock
	r.chain = func(c chainCall) ([]byte, error) {
		if _, err := os.Stat(filepath.Join(r.meterDir, "sess-1.json")); err != nil {
			t.Errorf("the file is not written before the chain runs: %v", err)
		}
		return []byte("my own bar\n"), nil
	}
	code, out, _ := r.run("meter", "write")
	if code != exitOK || out != "my own bar\n" {
		t.Fatalf("code %d, out %q", code, out)
	}
	c := r.calls[0]
	if len(c.argv) < 2 || c.argv[len(c.argv)-1] != "pwsh -NoProfile -File C:/a.ps1" || c.stdin != meterMock {
		t.Fatalf("chain call = %+v", c)
	}
	if c.limit <= 0 || c.limit > 5*time.Second {
		t.Fatalf("chain bound = %v, want up to 5 s", c.limit)
	}
}

// A failing, a timed out and an empty chain give the own line and exit 0.
func TestMeterChainFailureGivesOwnLine(t *testing.T) {
	cases := map[string]func(chainCall) ([]byte, error){
		"failure": func(chainCall) ([]byte, error) { return []byte("partial"), errors.New("exit 1") },
		"timeout": func(chainCall) ([]byte, error) { return nil, context.DeadlineExceeded },
		"empty":   func(chainCall) ([]byte, error) { return []byte(" \n"), nil },
	}
	for name, fn := range cases {
		r := newMeterRig(t)
		r.write(filepath.Join(r.data, "znd.json"), `{"meter_chain":"some chain"}`)
		r.stdin = meterMock
		r.chain = fn
		code, out, _ := r.run("meter", "write")
		if code != exitOK || out != "ctx 42% | 5h 49% | week 24%\n" {
			t.Fatalf("%s: code %d, out %q", name, code, out)
		}
	}
}

// A znd.json that is not valid JSON gives no chain and no failure.
func TestMeterBrokenZndJSONGivesNoChain(t *testing.T) {
	r := newMeterRig(t)
	r.write(filepath.Join(r.exe, "znd.json"), `{`)
	r.stdin = meterMock
	code, out, _ := r.run("meter", "write")
	if code != exitOK || out != "ctx 42% | 5h 49% | week 24%\n" || len(r.calls) != 0 {
		t.Fatalf("code %d, out %q, calls %d", code, out, len(r.calls))
	}
}

const oldClaude = `{"theme":"dark","statusLine":{"type":"command","command":"pwsh -NoProfile -File C:/a.ps1","refreshInterval":30}}`

// install --dry-run shows the change and writes nothing, no audit line.
func TestMeterInstallDryRun(t *testing.T) {
	r := newMeterRig(t)
	r.write(r.claude, oldClaude)
	code, out, _ := r.run("meter", "install", "--dry-run")
	if code != exitOK {
		t.Fatalf("code %d", code)
	}
	for _, want := range []string{r.claude, "znd meter write", "pwsh -NoProfile -File C:/a.ps1", "meter_chain"} {
		if !strings.Contains(out, want) {
			t.Fatalf("dry run output lacks %q:\n%s", want, out)
		}
	}
	if slurp(t, r.claude) != oldClaude {
		t.Fatal("dry run changed the Claude settings")
	}
	if _, err := os.Stat(filepath.Join(r.exe, "znd.json")); err == nil {
		t.Fatal("dry run wrote znd.json")
	}
	if len(r.auditLines()) != 0 {
		t.Fatal("dry run wrote an audit line")
	}
}

// install --yes on a copy: the command moves to meter_chain, refreshInterval
// stays, two audit lines are written.
func TestMeterInstallYesWithOldCommand(t *testing.T) {
	r := newMeterRig(t)
	r.write(r.claude, oldClaude)
	r.write(filepath.Join(r.exe, "znd.json"), `{"skin":"night"}`)
	if code, _, errs := r.run("meter", "install", "--yes"); code != exitOK {
		t.Fatalf("code %d: %s", code, errs)
	}
	sl := r.json(r.claude)["statusLine"].(map[string]any)
	if sl["command"] != "znd meter write" || sl["refreshInterval"] != float64(30) || sl["type"] != "command" {
		t.Fatalf("statusLine = %v", sl)
	}
	z := r.json(filepath.Join(r.exe, "znd.json"))
	if z["meter_chain"] != "pwsh -NoProfile -File C:/a.ps1" || z["skin"] != "night" {
		t.Fatalf("znd.json = %v", z)
	}
	if slurp(t, r.claude+".prev") != oldClaude {
		t.Fatal("the old Claude settings were not kept as .prev")
	}
	a := r.auditLines()
	if len(a) != 2 || a[0].Control != "meter_install" || a[0].Phase != "start" || a[1].ExitCode != 0 || a[1].Phase != "" {
		t.Fatalf("audit = %+v", a)
	}
	// The second install changes nothing.
	if code, out, _ := r.run("meter", "install", "--yes"); code != exitOK || !strings.Contains(out, "already") {
		t.Fatalf("second install: code %d, out %q", code, out)
	}
}

// install --yes with no settings file at all writes a plain statusLine and no chain.
func TestMeterInstallYesWithoutFile(t *testing.T) {
	r := newMeterRig(t)
	if code, _, errs := r.run("meter", "install", "--yes"); code != exitOK {
		t.Fatalf("code %d: %s", code, errs)
	}
	sl := r.json(r.claude)["statusLine"].(map[string]any)
	if sl["command"] != "znd meter write" {
		t.Fatalf("statusLine = %v", sl)
	}
	if _, err := os.Stat(filepath.Join(r.data, "znd.json")); err == nil {
		t.Fatal("znd.json was written with no old command")
	}
}

// uninstall --yes puts the old command back and removes the chain key.
func TestMeterUninstallYes(t *testing.T) {
	r := newMeterRig(t)
	r.write(r.claude, oldClaude)
	r.write(filepath.Join(r.exe, "znd.json"), `{"skin":"night"}`)
	r.run("meter", "install", "--yes")
	if code, _, errs := r.run("meter", "uninstall", "--yes"); code != exitOK {
		t.Fatalf("code %d: %s", code, errs)
	}
	sl := r.json(r.claude)["statusLine"].(map[string]any)
	if sl["command"] != "pwsh -NoProfile -File C:/a.ps1" || sl["refreshInterval"] != float64(30) {
		t.Fatalf("statusLine = %v", sl)
	}
	z := r.json(filepath.Join(r.exe, "znd.json"))
	if _, has := z["meter_chain"]; has || z["skin"] != "night" {
		t.Fatalf("znd.json = %v", z)
	}
	a := r.auditLines()
	if a[len(a)-2].Control != "meter_uninstall" {
		t.Fatalf("audit = %+v", a)
	}
}

// uninstall --dry-run changes nothing.
func TestMeterUninstallDryRun(t *testing.T) {
	r := newMeterRig(t)
	r.write(r.claude, `{"statusLine":{"type":"command","command":"znd meter write"}}`)
	code, out, _ := r.run("meter", "uninstall", "--dry-run")
	if code != exitOK || !strings.Contains(out, r.claude) {
		t.Fatalf("code %d, out %q", code, out)
	}
	if slurp(t, r.claude) != `{"statusLine":{"type":"command","command":"znd meter write"}}` {
		t.Fatal("dry run changed the file")
	}
}

// Neither or both mode flags, an unknown flag and an unknown word exit 2.
func TestMeterUsageErrors(t *testing.T) {
	for _, args := range [][]string{
		{"meter"}, {"meter", "bogus"}, {"meter", "install"}, {"meter", "install", "--dry-run", "--yes"},
		{"meter", "uninstall"}, {"meter", "uninstall", "--yes", "--dry-run"}, {"meter", "install", "--bogus", "--yes"},
	} {
		r := newMeterRig(t)
		r.write(r.claude, oldClaude)
		if code, _, _ := r.run(args...); code != exitUsage {
			t.Fatalf("%v: code %d, want %d", args, code, exitUsage)
		}
		if slurp(t, r.claude) != oldClaude {
			t.Fatalf("%v changed the file", args)
		}
	}
}

// A statusLine of another type is refused with exit 5 and nothing is written.
func TestMeterInstallRefusesOtherType(t *testing.T) {
	r := newMeterRig(t)
	const other = `{"statusLine":{"type":"static","text":"x"}}`
	r.write(r.claude, other)
	if code, _, errs := r.run("meter", "install", "--yes"); code != exitRefused || !strings.Contains(errs, "refused") {
		t.Fatalf("code %d, err %q", code, errs)
	}
	if slurp(t, r.claude) != other || len(r.auditLines()) != 0 {
		t.Fatal("something was written")
	}
}

// The usage text lists the three meter commands.
func TestMeterInUsage(t *testing.T) {
	for _, want := range []string{"znd meter write", "znd meter install", "znd meter uninstall"} {
		if !strings.Contains(usage, want) {
			t.Fatalf("usage lacks %q", want)
		}
	}
}

// znd live reads the meter folder of the meter environment: a file written by
// znd meter write shows up in the "meter" block of the live document.
func TestLiveReadsMeterFolder(t *testing.T) {
	d := liveDeps(t)
	r := newMeterRig(t)
	fixed := func() time.Time { return time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC) }
	d.meter = func() meterEnv { e := r.d.meter(); e.Now = fixed; return e }
	d.stdin = strings.NewReader(`{"session_id":"s9","cwd":"C:/ZND/p","context_window":{"used_percentage":55}}`)
	var o, e bytes.Buffer
	if code := run([]string{"meter", "write"}, &o, &e, d); code != exitOK {
		t.Fatalf("meter write: %d", code)
	}
	var out, errb bytes.Buffer
	if code := run([]string{"live", "--json"}, &out, &errb, d); code != exitOK {
		t.Fatalf("live: %d %s", code, errb.String())
	}
	if !strings.Contains(out.String(), `"context_pct": 55`) || !strings.Contains(out.String(), `"project": "p"`) {
		t.Fatalf("live document has no meter session:\n%s", out.String())
	}
}

func TestMeterRefusesBadFiles(t *testing.T) {
	installed := `{"statusLine":{"type":"command","command":"` + meter.Command + `"}}`
	cases := []struct{ name, verb, file, claude, znd string }{
		{"install, settings.json", "install", "claude", oldClaude, ""},
		{"install, znd.json", "install", "znd", oldClaude, `{"a":"b"}`},
		{"uninstall, settings.json", "uninstall", "claude", installed, ""},
		{"uninstall, znd.json", "uninstall", "znd", installed, `{"meter_chain":"some chain"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newMeterRig(t)
			path, valid := r.claude, c.claude
			if c.file == "znd" {
				path, valid = filepath.Join(r.data, "znd.json"), c.znd
			}
			settingstest.RefusesBadFiles(t, path, valid, func() error {
				if c.file == "znd" {
					r.write(r.claude, c.claude) // uninstall writes this one first
				}
				code, _, errs := r.run("meter", c.verb, "--yes")
				return commandErr(t, code, errs)
			})
		})
	}
}

// A byte order mark in znd.json must not lose the chain: uninstall would then
// remove the status line and the only copy of the user's command.
func TestMeterReadsAZndJSONWithAByteOrderMark(t *testing.T) {
	const bom = "\xef\xbb\xbf"
	installed := `{"statusLine":{"type":"command","command":"` + meter.Command + `"}}`
	t.Run("uninstall gives the command back", func(t *testing.T) {
		r := newMeterRig(t)
		r.write(r.claude, installed)
		r.write(filepath.Join(r.data, "znd.json"), bom+`{"meter_chain":"my own bar"}`)
		if code, _, errs := r.run("meter", "uninstall", "--yes"); code != exitOK {
			t.Fatalf("exit %d, stderr %q", code, errs)
		}
		if got := slurp(t, r.claude); !strings.Contains(got, "my own bar") {
			t.Errorf("the command is lost:\n%s", got)
		}
	})
	t.Run("install warns about the command it replaces", func(t *testing.T) {
		r := newMeterRig(t)
		r.write(r.claude, oldClaude)
		r.write(filepath.Join(r.data, "znd.json"), bom+`{"meter_chain":"another install"}`)
		code, out, errs := r.run("meter", "install", "--dry-run")
		if code != exitOK || !strings.Contains(out, "# warning") || !strings.Contains(out, "another install") {
			t.Errorf("exit %d, stderr %q, out:\n%s", code, errs, out)
		}
	})
	t.Run("write runs the chain", func(t *testing.T) {
		r := newMeterRig(t)
		r.write(filepath.Join(r.data, "znd.json"), bom+`{"meter_chain":"some chain"}`)
		r.stdin = meterMock
		r.chain = func(chainCall) ([]byte, error) { return []byte("my own bar\n"), nil }
		if code, out, _ := r.run("meter", "write"); code != exitOK || out != "my own bar\n" {
			t.Errorf("code %d, out %q", code, out)
		}
	})
}
