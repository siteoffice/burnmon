package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"burnmon/internal/controls"
	"burnmon/internal/controlsenv"
	"burnmon/internal/fsutil/settingstest"
	"burnmon/internal/settings"
)

type settingsRig struct {
	t                     *testing.T
	exe, data, audit, cat string
	d                     deps
}

func newSettingsRig(t *testing.T) *settingsRig {
	t.Helper()
	r := &settingsRig{t: t, exe: t.TempDir(), data: t.TempDir()}
	r.audit = filepath.Join(t.TempDir(), "controls-audit.ndjson")
	r.cat = filepath.Join(t.TempDir(), "catalog.json")
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	r.d = deps{
		now:   func() time.Time { return now },
		audit: func() auditEnv { return auditEnv{Path: r.audit, Now: func() time.Time { return now }} },
		settings: func() settingsEnv {
			return settingsEnv{ExeDir: r.exe, DataDir: r.data, CatalogPath: r.cat}
		},
	}
	return r
}

func (r *settingsRig) run(args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := run(args, &out, &errb, r.d)
	return code, out.String(), errb.String()
}

func (r *settingsRig) put(dir, text string) string {
	r.t.Helper()
	p := filepath.Join(dir, "znd.json")
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		r.t.Fatal(err)
	}
	return p
}

func slurp(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		return "<" + err.Error() + ">"
	}
	return string(b)
}

func (r *settingsRig) auditLines() []controls.AuditLine {
	r.t.Helper()
	var out []controls.AuditLine
	for _, l := range strings.Split(strings.TrimSpace(slurp(r.t, r.audit)), "\n") {
		if l == "" || strings.HasPrefix(l, "<") {
			continue
		}
		var a controls.AuditLine
		if err := json.Unmarshal([]byte(l), &a); err != nil {
			r.t.Fatalf("audit line %q: %v", l, err)
		}
		out = append(out, a)
	}
	return out
}

const gateName = "gate_without_snapshot"

// set_requires_flag: no --dry-run and no --yes gives exit 2 and writes nothing.
func TestSettingsSetRequiresFlag(t *testing.T) {
	r := newSettingsRig(t)
	p := r.put(r.data, `{"gate_without_snapshot": "refuse"}`)
	for _, args := range [][]string{
		{"settings", "set", gateName, "foreman_read"},
		{"settings", "set", gateName, "foreman_read", "--dry-run", "--yes"},
		{"settings", "set", gateName},
		{"settings", "set", "nokey", "x", "--yes"},
		{"settings", "set", gateName, "foreman_read", "--force"},
		{"settings", "bogus"},
		{"settings"},
	} {
		code, _, errs := r.run(args...)
		if code != 2 || errs == "" {
			t.Errorf("%v: code %d err %q, want 2 with a message", args, code, errs)
		}
	}
	if slurp(t, p) != `{"gate_without_snapshot": "refuse"}` || slurp(t, r.audit)[0] != '<' {
		t.Error("a refused call changed a file")
	}
}

// set_dry_run_writes_nothing: the four snippet lines, and both files unchanged.
func TestSettingsSetDryRunWritesNothing(t *testing.T) {
	r := newSettingsRig(t)
	p := r.put(r.data, `{"gate_without_snapshot": "refuse"}`)
	code, out, errs := r.run("settings", "set", gateName, "foreman_read", "--dry-run")
	if code != 0 {
		t.Fatalf("code %d err %q", code, errs)
	}
	want := []string{"# runs in: znd", "# file: " + p, "# change: gate_without_snapshot: refuse -> foreman_read",
		"# expect: znd settings show prints foreman_read"}
	if got := strings.Split(strings.TrimRight(out, "\n"), "\n"); strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("snippet = %q, want %q", got, want)
	}
	if slurp(t, p) != `{"gate_without_snapshot": "refuse"}` || slurp(t, r.audit)[0] != '<' {
		t.Error("the dry run changed a file")
	}
	if _, err := os.Stat(p + ".prev"); err == nil {
		t.Error("the dry run made a .prev file")
	}
}

// set_keeps_other_keys: other keys keep value and place, comment keys included.
func TestSettingsSetKeepsOtherKeys(t *testing.T) {
	r := newSettingsRig(t)
	in := "{\n  \"_comment\": \"keep, me\",\n  \"gate_without_snapshot\": \"refuse\",\n  \"extra\": {\"n\": [1, 2]}\n}\n"
	p := r.put(r.data, in)
	if code, _, errs := r.run("settings", "set", gateName, "foreman_read", "--yes"); code != 0 {
		t.Fatalf("code %d err %q", code, errs)
	}
	want := strings.Replace(in, `"refuse"`, `"foreman_read"`, 1)
	if got := slurp(t, p); got != want {
		t.Errorf("file = %q, want %q", got, want)
	}
}

// set_appends_new_key: a key not in the file goes at the end.
func TestSettingsSetAppendsNewKey(t *testing.T) {
	r := newSettingsRig(t)
	p := r.put(r.data, "{\n  \"_comment\": \"c\",\n  \"gate_without_snapshot\": \"refuse\"\n}\n")
	if code, _, errs := r.run("settings", "set", "theme_follow_herdr", "opt_out", "--yes"); code != 0 {
		t.Fatalf("code %d err %q", code, errs)
	}
	want := "{\n  \"_comment\": \"c\",\n  \"gate_without_snapshot\": \"refuse\",\n  \"theme_follow_herdr\": \"opt_out\"\n}\n"
	if got := slurp(t, p); got != want {
		t.Errorf("file = %q, want %q", got, want)
	}
}

// With no file the first change creates it in the data folder.
func TestSettingsSetCreatesFile(t *testing.T) {
	r := newSettingsRig(t)
	if code, _, errs := r.run("settings", "set", gateName, "foreman_read", "--yes"); code != 0 {
		t.Fatalf("code %d err %q", code, errs)
	}
	p := filepath.Join(r.data, "znd.json")
	if got := slurp(t, p); got != "{\n  \"gate_without_snapshot\": \"foreman_read\"\n}\n" {
		t.Errorf("file = %q", got)
	}
	if _, err := os.Stat(p + ".prev"); err == nil {
		t.Error("a new file has no previous copy")
	}
}

// set_keeps_prev: the old file is in znd.json.prev, and nothing else is deleted.
func TestSettingsSetKeepsPrev(t *testing.T) {
	r := newSettingsRig(t)
	old := `{"gate_without_snapshot": "refuse", "keep": 1}`
	p := r.put(r.data, old)
	side := filepath.Join(r.data, "other.txt")
	if err := os.WriteFile(side, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, errs := r.run("settings", "set", gateName, "foreman_read", "--yes"); code != 0 {
		t.Fatalf("code %d err %q", code, errs)
	}
	if slurp(t, p+".prev") != old {
		t.Errorf("znd.json.prev = %q, want the old file", slurp(t, p+".prev"))
	}
	if slurp(t, side) != "x" {
		t.Error("another file in the folder changed")
	}
	ents, _ := os.ReadDir(r.data)
	for _, e := range ents {
		if e.Name() != "znd.json" && e.Name() != "znd.json.prev" && e.Name() != "other.txt" && e.Name() != "znd.json.tmp" {
			t.Errorf("unexpected file %s", e.Name())
		}
	}
}

// set_refuses_bad_json: a broken file gives exit 5, byte for byte unchanged, and no audit line.
func TestSettingsSetRefusesBadJSON(t *testing.T) {
	r := newSettingsRig(t)
	bad := `{"gate_without_snapshot": "refuse",` + "\r\n"
	p := r.put(r.data, bad)
	code, _, errs := r.run("settings", "set", gateName, "foreman_read", "--yes")
	if code != 5 || !strings.Contains(errs, p) {
		t.Errorf("code %d err %q", code, errs)
	}
	if slurp(t, p) != bad {
		t.Error("a broken file was changed")
	}
	if code, _, _ := r.run("settings", "set", gateName, "foreman_read", "--dry-run"); code != 5 {
		t.Errorf("dry run on a broken file: code %d, want 5", code)
	}
	if slurp(t, r.audit)[0] != '<' {
		t.Error("a refusal before any change wrote an audit line")
	}
}

// set_bad_value: a value outside the table gives exit 4 and writes nothing.
func TestSettingsSetBadValue(t *testing.T) {
	r := newSettingsRig(t)
	p := r.put(r.data, `{"gate_without_snapshot": "refuse"}`)
	for _, mode := range []string{"--yes", "--dry-run"} {
		code, _, errs := r.run("settings", "set", gateName, "refused", mode)
		if code != 4 || !strings.Contains(errs, "refused") {
			t.Errorf("%s: code %d err %q", mode, code, errs)
		}
	}
	if slurp(t, p) != `{"gate_without_snapshot": "refuse"}` || slurp(t, r.audit)[0] != '<' {
		t.Error("a bad value changed a file")
	}
}

// set_audits: a set writes a start and a result line with control settings_set.
func TestSettingsSetAudits(t *testing.T) {
	r := newSettingsRig(t)
	r.put(r.data, `{"gate_without_snapshot": "refuse"}`)
	if code, _, errs := r.run("settings", "set", gateName, "foreman_read", "--yes"); code != 0 {
		t.Fatalf("code %d err %q", code, errs)
	}
	lines := r.auditLines()
	if len(lines) != 2 {
		t.Fatalf("%d audit lines, want 2: %+v", len(lines), lines)
	}
	for i, l := range lines {
		if l.Control != "settings_set" || l.Target != "gate_without_snapshot=foreman_read" {
			t.Errorf("line %d = %+v", i, l)
		}
	}
	if lines[0].Phase != "start" || lines[1].Phase == "start" || lines[1].ExitCode != 0 {
		t.Errorf("phases: %+v", lines)
	}
}

// Already set: exit 0, no write and no audit line.
func TestSettingsSetAlreadySet(t *testing.T) {
	r := newSettingsRig(t)
	p := r.put(r.data, `{"gate_without_snapshot": "foreman_read"}`)
	if code, out, errs := r.run("settings", "set", gateName, "foreman_read", "--yes"); code != 0 || !strings.Contains(out, "already") {
		t.Errorf("code %d out %q err %q", code, out, errs)
	}
	if slurp(t, p) != `{"gate_without_snapshot": "foreman_read"}` || slurp(t, r.audit)[0] != '<' {
		t.Error("an unchanged value wrote a file")
	}
}

// set_no_audit_no_write: when the audit start line cannot be written, znd.json stays.
func TestSettingsSetNoAuditNoWrite(t *testing.T) {
	r := newSettingsRig(t)
	p := r.put(r.data, `{"gate_without_snapshot": "refuse"}`)
	r.audit = r.data // a folder: OpenAudit fails on every platform
	code, _, errs := r.run("settings", "set", gateName, "foreman_read", "--yes")
	if code != 5 || errs == "" {
		t.Errorf("code %d err %q", code, errs)
	}
	if slurp(t, p) != `{"gate_without_snapshot": "refuse"}` {
		t.Error("znd.json changed without an audit line")
	}
	if _, err := os.Stat(p + ".prev"); err == nil {
		t.Error("a .prev file appeared without an audit line")
	}
}

// set_two_files: with both files, set writes the one next to the exe, and show names the other.
func TestSettingsSetTwoFiles(t *testing.T) {
	r := newSettingsRig(t)
	e := r.put(r.exe, `{"gate_without_snapshot": "refuse"}`)
	d := r.put(r.data, `{"gate_without_snapshot": "refuse"}`)
	if code, _, errs := r.run("settings", "set", gateName, "foreman_read", "--yes"); code != 0 {
		t.Fatalf("code %d err %q", code, errs)
	}
	if slurp(t, e) != `{"gate_without_snapshot": "foreman_read"}` || slurp(t, d) != `{"gate_without_snapshot": "refuse"}` {
		t.Errorf("exe file %q, data file %q", slurp(t, e), slurp(t, d))
	}
	_, out, _ := r.run("settings", "show", "--json")
	var rep settings.Report
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatal(err)
	}
	if rep.File != e || rep.SecondFile != d {
		t.Errorf("show names file %q and second %q", rep.File, rep.SecondFile)
	}
}

// A locked znd.json: the write fails, the result line says so and exit is 5.
func TestSettingsSetWriteFailure(t *testing.T) {
	r := newSettingsRig(t)
	p := r.put(r.data, `{"gate_without_snapshot": "refuse"}`)
	if err := os.Mkdir(p+".prev", 0o755); err != nil { // a folder where .prev goes fails the save
		t.Fatal(err)
	}
	code, _, errs := r.run("settings", "set", gateName, "foreman_read", "--yes")
	if code != 5 || errs == "" {
		t.Errorf("code %d err %q", code, errs)
	}
	if slurp(t, p) != `{"gate_without_snapshot": "refuse"}` {
		t.Error("the old file changed after a failed write")
	}
	lines := r.auditLines()
	if len(lines) != 2 || lines[1].ExitCode != 5 || lines[1].Refused == "" {
		t.Errorf("audit lines = %+v", lines)
	}
}

// Chain A3, SC.2: the key scene is set like any other key: a dry run writes nothing, --yes
// writes the file, a name outside [a-z0-9-]{1,40} is refused.
func TestSettingsSetScene(t *testing.T) {
	r := newSettingsRig(t)
	p := r.put(r.data, `{"gate_without_snapshot": "refuse"}`)
	before := slurp(t, p)
	if code, _, errs := r.run("settings", "set", "scene", "site", "--dry-run"); code != 0 {
		t.Fatalf("dry run: code %d err %q", code, errs)
	}
	if got := slurp(t, p); got != before {
		t.Errorf("dry run changed the file: %q", got)
	}
	if code, _, errs := r.run("settings", "set", "scene", "site", "--yes"); code != 0 {
		t.Fatalf("set: code %d err %q", code, errs)
	}
	if got := slurp(t, p); !strings.Contains(got, `"scene": "site"`) {
		t.Errorf("file = %q, want scene site", got)
	}
	if code, _, _ := r.run("settings", "set", "scene", "Bad Name", "--yes"); code == 0 {
		t.Error("a scene name with a space and capitals was accepted")
	}
}

// show_json_shape: show --json has the fields of the spec for each of the keys (eight with scene_light).
func TestSettingsShowJSONShape(t *testing.T) {
	r := newSettingsRig(t)
	r.put(r.data, `{"gate_without_snapshot": "foreman_read", "theme_follow_herdr": "nope"}`)
	if err := os.WriteFile(r.cat, []byte(`[{"id":"skin-packs"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errs := r.run("settings", "show", "--json")
	if code != 0 {
		t.Fatalf("code %d err %q", code, errs)
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal([]byte(out), &top); err != nil {
		t.Fatalf("stdout is not one JSON object: %v\n%s", err, out)
	}
	for _, k := range []string{"file", "exists", "modified", "second_file", "settings"} {
		if _, ok := top[k]; !ok {
			t.Errorf("top level lacks %q", k)
		}
	}
	var rows []map[string]any
	if err := json.Unmarshal(top["settings"], &rows); err != nil || len(rows) != 12 {
		t.Fatalf("settings = %v err %v", rows, err)
	}
	for _, row := range rows {
		for _, k := range []string{"key", "title", "group", "values", "current", "default", "valid", "help", "active"} {
			if _, ok := row[k]; !ok {
				t.Errorf("row %v lacks %q", row["key"], k)
			}
		}
	}
	if rows[0]["current"] != "foreman_read" || rows[1]["valid"] != false || rows[1]["current"] != "follow" || rows[1]["active"] != true {
		t.Errorf("rows = %v", rows[:2])
	}
	if code, _, errs := r.run("settings", "show"); code != 0 || errs != "" {
		t.Errorf("show without --json: code %d err %q", code, errs)
	}
}

// show on a broken file: exit 5 with the reason.
func TestSettingsShowBrokenJSON(t *testing.T) {
	r := newSettingsRig(t)
	p := r.put(r.data, `{"a": `)
	code, out, errs := r.run("settings", "show", "--json")
	if code != 5 || out != "" || !strings.Contains(errs, p) {
		t.Errorf("code %d out %q err %q", code, out, errs)
	}
}

// Run RP, Q21: exit 5 of show says by its cause whether znd.json cannot be read
// or is not valid JSON, so the Herdr settings page can show the right words.
func TestSettingsShowRefusalWords(t *testing.T) {
	r := newSettingsRig(t)
	r.put(r.data, `{"a": `)
	if _, _, errs := r.run("settings", "show", "--json"); !strings.Contains(errs, "znd.json is not valid JSON") {
		t.Errorf("broken file: stderr %q lacks 'znd.json is not valid JSON'", errs)
	}
	read := settingsShowRefusal(&fs.PathError{Op: "open", Path: `C:\x\znd.json`, Err: errors.New("Access is denied.")})
	if !strings.HasPrefix(read, "refused: cannot read znd.json: ") || !strings.Contains(read, "Access is denied.") {
		t.Errorf("read error: %q", read)
	}
	bad := settingsShowRefusal(errors.New(`C:\x\znd.json: unexpected end of JSON input`))
	if !strings.HasPrefix(bad, "refused: znd.json is not valid JSON: ") {
		t.Errorf("parse error: %q", bad)
	}
}

// show_read_only: show leaves both files and the audit file byte for byte the
// same. With --dry-run or --yes it exits 2.
func TestSettingsShowReadOnly(t *testing.T) {
	r := newSettingsRig(t)
	e := r.put(r.exe, `{"gate_without_snapshot": "foreman_read"}`)
	d := r.put(r.data, `{ "a": 1 }`)
	for _, args := range [][]string{{"settings", "show", "--json"}, {"settings", "show", "--json", "--dry-run"}, {"settings", "show", "--yes"}} {
		code, _, _ := r.run(args...)
		wantCode := 0
		if len(args) > 3 || args[2] == "--yes" {
			wantCode = 2
		}
		if code != wantCode {
			t.Errorf("%v: code %d, want %d", args, code, wantCode)
		}
	}
	if slurp(t, e) != `{"gate_without_snapshot": "foreman_read"}` || slurp(t, d) != `{ "a": 1 }` || slurp(t, r.audit)[0] != '<' {
		t.Error("show changed a file")
	}
}

// set_then_answer_reads: after set gate_without_snapshot foreman_read --yes,
// LoadZndConfig returns foreman_read.
func TestSettingsSetThenAnswerReads(t *testing.T) {
	r := newSettingsRig(t)
	if code, _, errs := r.run("settings", "set", gateName, "foreman_read", "--yes"); code != 0 {
		t.Fatalf("code %d err %q", code, errs)
	}
	z, err := controlsenv.LoadZndConfig(r.exe, r.data)
	if err != nil || z.GateWithoutSnapshot != controls.GateForemanRead {
		t.Errorf("LoadZndConfig = %+v, %v", z, err)
	}
}

// answer_reads_table: znd answer with foreman_read in the file takes the Foreman
// path: the env it builds carries foreman_read, read through internal\settings.
func TestAnswerReadsTable(t *testing.T) {
	r := newAnswerRig(t)
	exe, data := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(exe, "znd.json"), []byte(`{"gate_without_snapshot": "foreman_read"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	var seen string
	inner := r.d.env
	r.d.zndConfig = func() (controlsenv.ZndConfig, error) { return controlsenv.LoadZndConfig(exe, data) }
	r.d.env = func(z controlsenv.ZndConfig) controls.Env {
		seen = z.GateWithoutSnapshot
		return inner(z)
	}
	r.run("answer", gateID, "approve", "--dry-run")
	if seen != controls.GateForemanRead {
		t.Errorf("answer built its env with %q, want foreman_read", seen)
	}
	// A value outside the table keeps exit 2 and names the value.
	if err := os.WriteFile(filepath.Join(exe, "znd.json"), []byte(`{"gate_without_snapshot": "maybe"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, errs := r.run("answer", gateID, "approve", "--dry-run")
	if code != 2 || !strings.Contains(errs, `"maybe" is not refuse or foreman_read`) {
		t.Errorf("code %d err %q", code, errs)
	}
}

// F1 (B3.3): a value outside the table shows as the old value in the snippet,
// so the person sees what is being replaced.
func TestSettingsSetInvalidShowsRawOld(t *testing.T) {
	r := newSettingsRig(t)
	r.put(r.data, `{"gate_without_snapshot": "foreman_reed"}`)
	code, out, errs := r.run("settings", "set", gateName, "refuse", "--dry-run")
	if code != 0 {
		t.Fatalf("code %d err %q", code, errs)
	}
	if !strings.Contains(out, "# change: gate_without_snapshot: foreman_reed -> refuse") {
		t.Errorf("snippet = %q", out)
	}
}

// Run B12: plan_weeks goes through the one key table. A value that is not 2 or 4 is refused as every other key
// refuses a bad value (exit 4, nothing written); 4 is allowed; the show report holds the row with its two values,
// so the settings mod draws it with no layout change.
func TestSettingsSetPlanWeeks(t *testing.T) {
	r := newSettingsRig(t)
	p := r.put(r.data, `{"gate_without_snapshot": "refuse"}`)
	if code, _, errs := r.run("settings", "set", "plan_weeks", "3", "--dry-run"); code != 4 || !strings.Contains(errs, "2 or 4") {
		t.Errorf("plan_weeks 3: code %d err %q", code, errs)
	}
	if code, out, errs := r.run("settings", "set", "plan_weeks", "4", "--dry-run"); code != 0 {
		t.Errorf("plan_weeks 4 dry run: code %d out %q err %q", code, out, errs)
	}
	if slurp(t, p) != `{"gate_without_snapshot": "refuse"}` {
		t.Error("a dry run or a refused value changed the file")
	}
}

func TestSettingsShowHoldsThePlanWeeksRow(t *testing.T) {
	r := newSettingsRig(t)
	code, out, errs := r.run("settings", "show", "--json")
	if code != 0 {
		t.Fatalf("code %d err %q", code, errs)
	}
	var rep settings.Report
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatal(err)
	}
	e := rep.Entry("plan_weeks")
	if e.Key == "" || e.Group != "Plan" || e.Current != "2" || !e.Valid || !e.Active || len(e.Values) != 2 ||
		e.Values[0].Value != "2" || e.Values[1].Value != "4" {
		t.Errorf("plan_weeks row = %+v", e)
	}
}

// commandErr turns one acting call into the error a bad file must give: exit 5.
func commandErr(t *testing.T, code int, errs string) error {
	t.Helper()
	if code == exitOK {
		return nil
	}
	if code != exitRefused {
		t.Errorf("exit %d, want 5: %s", code, errs)
	}
	return errors.New(errs)
}

// beforeWrite runs do when the command asks for the audit file: after the plan, before the write.
func beforeWrite(d deps, do func()) deps {
	audit := d.audit
	d.audit = func() auditEnv { do(); return audit() }
	return d
}

func TestSettingsSetRefusesBadFiles(t *testing.T) {
	r := newSettingsRig(t)
	settingstest.RefusesBadFiles(t, filepath.Join(r.data, "znd.json"), `{"gate_without_snapshot": "refuse"}`, func() error {
		code, _, errs := r.run("settings", "set", gateName, "foreman_read", "--yes")
		return commandErr(t, code, errs)
	})
}

func TestSettingsSetAndSkillsKeepAStrangersKey(t *testing.T) {
	t.Run("settings set", func(t *testing.T) {
		r := newSettingsRig(t)
		p := r.put(r.data, `{"gate_without_snapshot": "refuse"}`)
		r.d = beforeWrite(r.d, func() { r.put(r.data, `{"gate_without_snapshot": "refuse", "stranger": 1}`) })
		if code, _, errs := r.run("settings", "set", gateName, "foreman_read", "--yes"); code != exitOK {
			t.Fatalf("exit %d, stderr %q", code, errs)
		}
		if got := slurp(t, p); !strings.Contains(got, `"stranger": 1`) || !strings.Contains(got, "foreman_read") {
			t.Errorf("a key is lost:\n%s", got)
		}
	})
	t.Run("skills disable", func(t *testing.T) {
		r := newSwitchRig(t, switchSettings)
		p := filepath.Join(r.claude, "settings.json")
		d := beforeWrite(r.d, func() {
			if err := os.WriteFile(p, []byte(`{"model":"opus","stranger":1}`), 0o644); err != nil {
				t.Fatal(err)
			}
		})
		if code, _, errs := runSkillsCmd(d, "disable", "graphify", "--yes"); code != exitOK {
			t.Fatalf("exit %d, stderr %q", code, errs)
		}
		if got := r.settingsText(t); !strings.Contains(got, `"stranger": 1`) || !strings.Contains(got, `"graphify": "off"`) {
			t.Errorf("a key is lost:\n%s", got)
		}
	})
}
