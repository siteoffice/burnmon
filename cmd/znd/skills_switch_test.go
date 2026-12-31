package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"burnmon/internal/fsutil/settingstest"
	"burnmon/internal/skills"
)

// Run B27, turn B27.2: znd skills disable|enable switches one skill in a copy of the Claude Code
// settings file. Every test uses a temp folder; no test touches a real settings file.

type switchRig struct {
	claude, audit string
	d             deps
}

func newSwitchRig(t *testing.T, settingsJSON string) switchRig {
	t.Helper()
	claude := t.TempDir()
	write := func(p, body string) {
		p = filepath.Join(claude, p)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	body := func(n string) string { return "---\nname: " + n + "\ndescription: A skill.\n---\n" }
	write("skills/graphify/SKILL.md", body("graphify"))
	write("plugins/cache/mkt/groundwork/0.5.2/skills/siteoffice-git/SKILL.md", body("siteoffice-git"))
	write("plugins/cache/mkt/groundwork/0.5.2/skills/one-loop/SKILL.md", body("one-loop"))
	write("settings.json", settingsJSON)
	audit := filepath.Join(t.TempDir(), "audit.ndjson")
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	d := deps{
		skills: func() skills.Env {
			return skills.Env{ClaudeDir: claude, DataDir: t.TempDir(), WindowDays: 30, Now: func() time.Time { return now }}
		},
		audit: func() auditEnv { return auditEnv{Path: audit, Now: func() time.Time { return now }} },
	}
	return switchRig{claude: claude, audit: audit, d: d}
}

func (r switchRig) settingsText(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(r.claude, "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

const switchSettings = `{"model":"opus","enabledPlugins":{"groundwork@mkt":true},"skillOverrides":{"other":"off"}}`

func TestSkillsSwitchDryRunChangesNothing(t *testing.T) {
	r := newSwitchRig(t, switchSettings)
	code, out, errs := runSkillsCmd(r.d, "disable", "graphify", "--dry-run")
	if code != exitOK || !onlyPlanLine(errs) {
		t.Fatalf("exit %d, stderr %q", code, errs)
	}
	for _, want := range []string{"settings.json", "skillOverrides", "graphify", "off"} {
		if !strings.Contains(out, want) {
			t.Errorf("the snippet lacks %q:\n%s", want, out)
		}
	}
	if r.settingsText(t) != switchSettings {
		t.Error("a dry run changed the settings file")
	}
	if _, err := os.Stat(filepath.Join(r.claude, "settings.json.prev")); err == nil {
		t.Error("a dry run wrote a .prev file")
	}
	if _, err := os.Stat(r.audit); err == nil {
		t.Error("a dry run wrote an audit line")
	}
}

func TestSkillsSwitchNeedsOneOfDryRunOrYes(t *testing.T) {
	r := newSwitchRig(t, switchSettings)
	for _, args := range [][]string{{"disable", "graphify"}, {"disable", "graphify", "--yes", "--dry-run"}, {"disable"}, {"toggle", "graphify", "--yes"}} {
		if code, _, _ := runSkillsCmd(r.d, args...); code != exitUsage {
			t.Errorf("%v: exit %d, want 2", args, code)
		}
	}
	if r.settingsText(t) != switchSettings {
		t.Error("a refused call changed the file")
	}
}

func TestSkillsDisableUserSkillWritesOverridePrevAndAudit(t *testing.T) {
	r := newSwitchRig(t, switchSettings)
	code, _, errs := runSkillsCmd(r.d, "disable", "graphify", "--yes")
	if code != exitOK {
		t.Fatalf("exit %d, stderr %q", code, errs)
	}
	got := r.settingsText(t)
	if !strings.Contains(got, `"graphify": "off"`) || !strings.Contains(got, `"other": "off"`) || !strings.Contains(got, `"model": "opus"`) {
		t.Errorf("the new file lost or lacks a key:\n%s", got)
	}
	prev, err := os.ReadFile(filepath.Join(r.claude, "settings.json.prev"))
	if err != nil || string(prev) != switchSettings {
		t.Errorf(".prev must hold the file before the change: %v %q", err, prev)
	}
	b, _ := os.ReadFile(r.audit)
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(lines) != 2 || !strings.Contains(lines[0], `"phase":"start"`) || !strings.Contains(lines[0], "skills_disable") || !strings.Contains(lines[1], "skills_disable") {
		t.Errorf("want a start and a result audit line:\n%s", b)
	}
}

func TestSkillsEnableUserSkillRemovesItsKey(t *testing.T) {
	r := newSwitchRig(t, `{"skillOverrides":{"graphify":"off","other":"off"}}`)
	if code, _, errs := runSkillsCmd(r.d, "enable", "graphify", "--yes"); code != exitOK {
		t.Fatalf("exit %d, stderr %q", code, errs)
	}
	got := r.settingsText(t)
	if strings.Contains(got, "graphify") || !strings.Contains(got, `"other": "off"`) {
		t.Errorf("enable must remove only its own key:\n%s", got)
	}
}

func TestSkillsDisablePluginSkillSwitchesThePluginAndNamesTheOthers(t *testing.T) {
	r := newSwitchRig(t, switchSettings)
	code, out, _ := runSkillsCmd(r.d, "disable", "siteoffice-git", "--dry-run")
	if code != exitOK || !strings.Contains(out, "enabledPlugins") || !strings.Contains(out, "groundwork@mkt") || !strings.Contains(out, "one-loop") {
		t.Fatalf("exit %d, the snippet must name the plugin and the skill that goes with it:\n%s", code, out)
	}
	if strings.Contains(out, "skillOverrides") {
		t.Errorf("a plugin skill is not switched through skillOverrides:\n%s", out)
	}
	if code, _, errs := runSkillsCmd(r.d, "disable", "siteoffice-git", "--yes"); code != exitOK {
		t.Fatalf("exit %d, stderr %q", code, errs)
	}
	if got := r.settingsText(t); !strings.Contains(got, `"groundwork@mkt": false`) {
		t.Errorf("the plugin entry must read false:\n%s", got)
	}
}

func TestSkillsEnablePluginSkillSetsTheEntryTrue(t *testing.T) {
	r := newSwitchRig(t, `{"enabledPlugins":{"groundwork@mkt":false}}`)
	// A disabled plugin is no longer listed by znd skills, so the switch finds it by its cache folder.
	if code, _, errs := runSkillsCmd(r.d, "enable", "siteoffice-git", "--yes"); code != exitOK {
		t.Fatalf("exit %d, stderr %q", code, errs)
	}
	if got := r.settingsText(t); !strings.Contains(got, `"groundwork@mkt": true`) {
		t.Errorf("the plugin entry must read true:\n%s", got)
	}
}

func TestSkillsSwitchUnknownSkillAndBrokenFileChangeNothing(t *testing.T) {
	r := newSwitchRig(t, switchSettings)
	if code, _, errs := runSkillsCmd(r.d, "disable", "nope", "--yes"); code != exitFailed || !strings.Contains(errs, "no skill named nope") {
		t.Errorf("exit %d, stderr %q", code, errs)
	}
	bad := newSwitchRig(t, `{not json`)
	if code, _, errs := runSkillsCmd(bad.d, "disable", "graphify", "--yes"); code != exitRefused || !strings.Contains(errs, "not valid JSON") {
		t.Errorf("exit %d, stderr %q", code, errs)
	}
	if bad.settingsText(t) != `{not json` {
		t.Error("a broken file was rewritten")
	}
}

func TestSkillsSwitchRefusesBadFiles(t *testing.T) {
	r := newSwitchRig(t, switchSettings)
	settingstest.RefusesBadFiles(t, filepath.Join(r.claude, "settings.json"), switchSettings, func() error {
		code, _, errs := runSkillsCmd(r.d, "disable", "graphify", "--yes")
		return commandErr(t, code, errs)
	})
}

func TestUnreadableClaudeSettingsIsNotMissing(t *testing.T) {
	r := newSwitchRig(t, switchSettings)
	p := filepath.Join(r.claude, "settings.json")
	restore := settingstest.MakeUnreadable(t, p)
	code, _, errs := runSkillsCmd(r.d, "disable", "graphify", "--yes")
	restore()
	if code != exitRefused || !strings.Contains(errs, "cannot be read") {
		t.Errorf("exit %d, stderr %q", code, errs)
	}
	if r.settingsText(t) != switchSettings {
		t.Error("the file changed")
	}
	for _, f := range []string{r.audit, p + ".prev"} {
		if _, err := os.Stat(f); err == nil {
			t.Errorf("%s was written", f)
		}
	}
}
