package rules

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// home builds a fake Claude home: user settings, installed_plugins.json and the real cache layout
// cache\<marketplace>\<name>\<version>\hooks\hooks.json.
type home struct {
	t      *testing.T
	claude string
	data   string
}

func newHome(t *testing.T) *home {
	t.Helper()
	root := t.TempDir()
	h := &home{t: t, claude: filepath.Join(root, ".claude"), data: filepath.Join(root, "data")}
	for _, d := range []string{h.claude, h.data, filepath.Join(h.claude, "plugins")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return h
}

func (h *home) write(path, body string) {
	h.t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		h.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		h.t.Fatal(err)
	}
}

func (h *home) env() Env {
	return Env{DataDir: h.data, ClaudeDir: h.claude, Now: func() time.Time { return time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC) }}
}

func (h *home) userSettings(body string) { h.write(filepath.Join(h.claude, "settings.json"), body) }

// plugin writes a plugin into the cache layout and, when installed is true, into installed_plugins.json.
func (h *home) plugin(market, name, version, hooks string) string {
	dir := filepath.Join(h.claude, "plugins", "cache", market, name, version)
	h.write(filepath.Join(dir, "hooks", "hooks.json"), hooks)
	return dir
}

func (h *home) installed(id, installPath string) {
	body := fmt.Sprintf(`{"version":2,"plugins":{%q:[{"scope":"user","installPath":%q,"version":"x"}]}}`, id, installPath)
	h.write(filepath.Join(h.claude, "plugins", "installed_plugins.json"), body)
}

const guardHooks = `{"hooks":{"PreToolUse":[{"matcher":"Bash|PowerShell","hooks":[{"type":"command","command":"exec powershell -File \"${CLAUDE_PLUGIN_ROOT}/skills/siteoffice-git/hooks/git_guard.ps1\""}]}]}}`

func find(t *testing.T, r Report, id string) Rule {
	t.Helper()
	for _, x := range r.Rules {
		if x.ID == id {
			return x
		}
	}
	t.Fatalf("rule %q not in report", id)
	return Rule{}
}

func TestDefaultListHoldsTheTwoGroundworkRules(t *testing.T) {
	h := newHome(t)
	r := Evaluate(h.env())
	if len(r.Rules) != 2 {
		t.Fatalf("default list has %d rules, want 2", len(r.Rules))
	}
	ids := r.Rules[0].ID + "," + r.Rules[1].ID
	if ids != "raw-git,delete-and-send" {
		t.Errorf("ids %s", ids)
	}
	if r.Counts.Rules != 2 {
		t.Errorf("counts %+v", r.Counts)
	}
}

func TestUserFileAddsAndOverridesByID(t *testing.T) {
	h := newHome(t)
	h.write(filepath.Join(h.data, "rules.json"), `{"rules":[
	 {"id":"raw-git","sentence":"My own raw git sentence."},
	 {"id":"no-em-dash","sentence":"No em dash.","kind":"text","source":"C:\\ZND\\AGENTS.md","source_line":12}]}`)
	r := Evaluate(h.env())
	if len(r.Rules) != 3 {
		t.Fatalf("got %d rules, want 3 (2 default, one overridden, one added)", len(r.Rules))
	}
	if got := find(t, r, "raw-git").Sentence; got != "My own raw git sentence." {
		t.Errorf("override lost: %q", got)
	}
	if g := find(t, r, "raw-git").Guards; len(g) != 0 {
		t.Errorf("an override replaces the whole rule, guards %v", g)
	}
	add := find(t, r, "no-em-dash")
	if add.SourceFile != `C:\ZND\AGENTS.md` || add.SourceLine != 12 {
		t.Errorf("source %q line %d", add.SourceFile, add.SourceLine)
	}
	if r.RulesFile != filepath.Join(h.data, "rules.json") {
		t.Errorf("rules file %q", r.RulesFile)
	}
}

func TestRulesFileFoundNextToTheExeFirst(t *testing.T) {
	h := newHome(t)
	exe := t.TempDir()
	h.write(filepath.Join(exe, "rules.json"), `{"rules":[{"id":"a","sentence":"From the exe folder."}]}`)
	h.write(filepath.Join(h.data, "rules.json"), `{"rules":[{"id":"b","sentence":"From the data folder."}]}`)
	env := h.env()
	env.ExeDir = exe
	r := Evaluate(env)
	if r.RulesFile != filepath.Join(exe, "rules.json") {
		t.Fatalf("rules file %q", r.RulesFile)
	}
	find(t, r, "a")
}

func TestBadRulesFileKeepsTheDefaultsAndNamesTheFile(t *testing.T) {
	h := newHome(t)
	h.write(filepath.Join(h.data, "rules.json"), `{not json`)
	r := Evaluate(h.env())
	if len(r.Rules) != 2 {
		t.Errorf("defaults must stay, got %d", len(r.Rules))
	}
	if r.RulesFileError == nil || r.RulesFileError.File != filepath.Join(h.data, "rules.json") ||
		r.RulesFileError.Message != "rules.json is not valid JSON" {
		t.Errorf("error %+v", r.RulesFileError)
	}
}

func TestThreeStates(t *testing.T) {
	h := newHome(t)
	h.userSettings(`{"enabledPlugins":{"groundwork@groundwork":true},
	 "hooks":{"PreToolUse":[{"matcher":"Bash","hooks":[{"type":"command","command":"pwsh -File C:/x/land_apply_ask.ps1"}]}]}}`)
	dir := h.plugin("groundwork", "groundwork", "0.5.2", guardHooks)
	h.installed("groundwork@groundwork", dir)
	h.write(filepath.Join(h.data, "rules.json"), `{"rules":[
	 {"id":"land","sentence":"Land asks.","guards":[{"scope":"user","event":"PreToolUse","match":"land_apply_ask.ps1"}]},
	 {"id":"emdash","sentence":"No em dash.","guards":[{"scope":"user","event":"Stop","match":"reply-guard.ps1"}]},
	 {"id":"hand","sentence":"By hand."}]}`)
	r := Evaluate(h.env())
	want := map[string]string{"raw-git": StateGuarded, "land": StateGuarded, "emdash": StateHookMissing, "hand": StateByHand,
		"delete-and-send": StateHookMissing}
	for id, st := range want {
		if got := find(t, r, id).State; got != st {
			t.Errorf("%s: state %q, want %q", id, got, st)
		}
	}
	if g := find(t, r, "land").GuardedBy; g != "land_apply_ask.ps1" {
		t.Errorf("guarded_by %q", g)
	}
	if g := find(t, r, "hand").GuardedBy; g != "" {
		t.Errorf("a by hand rule has no guard name, got %q", g)
	}
	if r.Counts.Guarded != 2 || r.Counts.ByHand != 1 || r.Counts.HookMissing != 2 || r.Counts.Rules != 5 {
		t.Errorf("counts %+v", r.Counts)
	}
	if en := find(t, r, "emdash").Guards[0]; en.Found {
		t.Errorf("em dash enforcer must read not found: %+v", en)
	}
}

func TestEveryEnforcerMustBeFound(t *testing.T) {
	h := newHome(t)
	h.userSettings(`{"hooks":{"PreToolUse":[{"hooks":[{"command":"a.ps1"}]}]}}`)
	h.write(filepath.Join(h.data, "rules.json"), `{"rules":[{"id":"two","sentence":"Two.","guards":[
	 {"scope":"user","event":"PreToolUse","match":"a.ps1"},{"scope":"user","event":"PreToolUse","match":"b.ps1"}]}]}`)
	if got := find(t, Evaluate(h.env()), "two").State; got != StateHookMissing {
		t.Errorf("state %q", got)
	}
	// F5: the guard column names the enforcer that is missing, not the one that was found.
	if got := find(t, Evaluate(h.env()), "two").GuardedBy; got != "b.ps1" {
		t.Errorf("guarded_by %q, want the missing b.ps1", got)
	}
}

// F6: a guarded_by written in rules.json never shows on a rule with no guards.
func TestUserGuardedByWithoutGuardsIsIgnored(t *testing.T) {
	h := newHome(t)
	h.write(filepath.Join(h.data, "rules.json"), `{"rules":[{"id":"x","sentence":"By hand.","guarded_by":"made-up.ps1"}]}`)
	x := find(t, Evaluate(h.env()), "x")
	if x.State != StateByHand || x.GuardedBy != "" {
		t.Errorf("state %q guarded_by %q", x.State, x.GuardedBy)
	}
}

func TestProjectSettingsFileByFullPath(t *testing.T) {
	h := newHome(t)
	proj := filepath.Join(t.TempDir(), "settings.json")
	h.write(proj, `{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"python close_out_stop.py"}]}]}}`)
	h.write(filepath.Join(h.data, "rules.json"), fmt.Sprintf(`{"rules":[{"id":"closeout","sentence":"Close out.","guards":[
	 {"scope":%q,"event":"Stop","match":"close_out_stop.py"}]}]}`, proj))
	if got := find(t, Evaluate(h.env()), "closeout").State; got != StateGuarded {
		t.Errorf("state %q", got)
	}
}

// R3: the hooks.json of an enabled plugin is found from the plugin id alone, by installed_plugins.json
// first and by the cache folder second.
func TestPluginFoundThroughInstalledPluginsJSON(t *testing.T) {
	h := newHome(t)
	h.userSettings(`{"enabledPlugins":{"groundwork@groundwork":true}}`)
	dir := h.plugin("groundwork", "groundwork", "0.5.2", guardHooks)
	h.installed("groundwork@groundwork", dir)
	if got := find(t, Evaluate(h.env()), "raw-git").State; got != StateGuarded {
		t.Errorf("state %q", got)
	}
}

func TestPluginFoundThroughTheCacheFolderWithTheNewestVersion(t *testing.T) {
	h := newHome(t)
	h.userSettings(`{"enabledPlugins":{"groundwork@groundwork":true}}`)
	h.plugin("groundwork", "groundwork", "0.4.0", `{"hooks":{}}`)
	h.plugin("groundwork", "groundwork", "0.5.2", guardHooks)
	// no installed_plugins.json at all
	if got := find(t, Evaluate(h.env()), "raw-git").State; got != StateGuarded {
		t.Errorf("state %q, the newest version folder 0.5.2 holds the guard", got)
	}
}

func TestDisabledOrMissingPluginIsHookMissing(t *testing.T) {
	h := newHome(t)
	dir := h.plugin("groundwork", "groundwork", "0.5.2", guardHooks)
	h.installed("groundwork@groundwork", dir)
	h.userSettings(`{"enabledPlugins":{"groundwork@groundwork":false}}`)
	if got := find(t, Evaluate(h.env()), "raw-git").State; got != StateHookMissing {
		t.Errorf("a disabled plugin guards nothing, state %q", got)
	}
	h.userSettings(`{}`)
	if got := find(t, Evaluate(h.env()), "raw-git").State; got != StateHookMissing {
		t.Errorf("a plugin not enabled guards nothing, state %q", got)
	}
}

func TestPluginWithAModuleHooksFile(t *testing.T) {
	h := newHome(t)
	h.userSettings(`{"enabledPlugins":{"groundwork-mods@groundwork":true}}`)
	h.plugin("groundwork", "groundwork-mods", "0.5.2", `{ "modules": ["./register.tsx"] }`)
	r := Evaluate(h.env())
	if got := find(t, r, "delete-and-send").State; got != StateGuarded {
		t.Errorf("state %q, the module hooks.json names register.tsx", got)
	}
}

func TestWallRuleShowsNameAndCountNeverATerm(t *testing.T) {
	h := newHome(t)
	h.write(filepath.Join(h.data, "rules.json"), `{"rules":[{"id":"wall-a","sentence":"The first wall holds.","kind":"wall",
	 "wall":"first wall","terms":["Zebracorp","Quokka Ltd"]}]}`)
	r := Evaluate(h.env())
	w := find(t, r, "wall-a")
	if w.Wall != "first wall" || w.TermCount != 2 {
		t.Errorf("wall %q count %d", w.Wall, w.TermCount)
	}
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	for _, term := range []string{"Zebracorp", "Quokka"} {
		if strings.Contains(string(b), term) {
			t.Errorf("the output holds the term %q", term)
		}
	}
}

func TestNoLogForEveryRuleAndTheDetailNamesWhereItLooked(t *testing.T) {
	h := newHome(t)
	logDir := t.TempDir()
	logFile := filepath.Join(logDir, "agent-log.ndjson")
	h.write(logFile, "{\"ts\":\"2026-10-30T10:00:00Z\",\"tool\":\"Write\",\"decision\":\"written\"}\n{\"ts\":\"2026-11-12T08:30:00Z\",\"tool\":\"Bash\",\"decision\":\"denied\"}\n")
	env := h.env()
	env.LogPaths = []string{logFile, filepath.Join(logDir, "missing.ndjson")}
	r := Evaluate(env)
	for _, x := range r.Rules {
		if x.Catches.State != "no log" || x.Catches.Count != 0 || len(x.Catches.Recent) != 0 {
			t.Errorf("%s: catches %+v", x.ID, x.Catches)
		}
	}
	if len(r.Log.Looked) != 2 {
		t.Fatalf("looked %+v", r.Log.Looked)
	}
	if l := r.Log.Looked[0]; l.Path != logFile || !l.Exists || l.LastLine != "2026-11-12T08:30:00Z" {
		t.Errorf("first look %+v", l)
	}
	if l := r.Log.Looked[1]; l.Exists || l.LastLine != "" {
		t.Errorf("second look %+v", l)
	}
}

func TestAtMostOneHundredRules(t *testing.T) {
	h := newHome(t)
	var b strings.Builder
	b.WriteString(`{"rules":[`)
	for i := 0; i < 150; i++ {
		if i > 0 {
			b.WriteString(",")
		}
		fmt.Fprintf(&b, `{"id":"r%03d","sentence":"Rule %d."}`, i, i)
	}
	b.WriteString("]}")
	h.write(filepath.Join(h.data, "rules.json"), b.String())
	r := Evaluate(h.env())
	if len(r.Rules) != 100 || !r.Truncated {
		t.Errorf("got %d rules, truncated %v", len(r.Rules), r.Truncated)
	}
	if r.Counts.Rules != 152 {
		t.Errorf("the count line keeps the real total, got %d", r.Counts.Rules)
	}
}

func TestRuleWithoutIDOrSentenceIsSkippedWithANote(t *testing.T) {
	h := newHome(t)
	h.write(filepath.Join(h.data, "rules.json"), `{"rules":[{"sentence":"No id."},{"id":"x"}]}`)
	r := Evaluate(h.env())
	if len(r.Rules) != 2 || len(r.Notes) != 2 {
		t.Errorf("rules %d notes %v", len(r.Rules), r.Notes)
	}
}
