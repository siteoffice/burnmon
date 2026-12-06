package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Chain A3, turn SK.2: znd skin --json prints the current skin and its colours (skins spec,
// scope 5). It is a read command: no --dry-run, no --yes, no audit line.

type skinOut struct {
	Name   string            `json:"name"`
	Source string            `json:"source"`
	Light  bool              `json:"light"`
	Colors map[string]string `json:"colors"`
	Note   string            `json:"note"`
}

func (r *settingsRig) home() string { return filepath.Dir(r.cat) }

func (r *settingsRig) putTheme(name string) {
	r.t.Helper()
	src, err := os.ReadFile(filepath.Join("..", "..", "herdr-app", "themes", name+".json"))
	if err != nil {
		r.t.Fatal(err)
	}
	dir := filepath.Join(r.home(), "themes")
	os.MkdirAll(dir, 0o755)
	if err := os.WriteFile(filepath.Join(dir, name+".json"), src, 0o644); err != nil {
		r.t.Fatal(err)
	}
}

func decodeSkin(t *testing.T, out string) skinOut {
	t.Helper()
	var s skinOut
	if err := json.Unmarshal([]byte(out), &s); err != nil {
		t.Fatalf("output is not JSON: %v\n%s", err, out)
	}
	return s
}

func TestSkinDefaultWhenNoSkinInFile(t *testing.T) {
	r := newSettingsRig(t)
	r.putTheme("znd-dark")
	code, out, errs := r.run("skin", "--json")
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, errs)
	}
	s := decodeSkin(t, out)
	if s.Name != "znd-dark" || s.Source != "theme-file" || s.Light || s.Colors["accent"] != "#3EDCB0" {
		t.Errorf("skin = %+v", s)
	}
}

func TestSkinReadsTheKeyOfTheFile(t *testing.T) {
	r := newSettingsRig(t)
	r.putTheme("znd-light")
	r.put(r.data, `{"skin": "znd-light"}`)
	code, out, _ := r.run("skin", "--json")
	s := decodeSkin(t, out)
	if code != 0 || s.Name != "znd-light" || !s.Light {
		t.Errorf("exit %d, skin = %+v", code, s)
	}
}

func TestSkinMissingThemeFileIsNamedInPlainWords(t *testing.T) {
	r := newSettingsRig(t)
	r.put(r.data, `{"skin": "ink"}`)
	code, out, _ := r.run("skin", "--json")
	s := decodeSkin(t, out)
	if code != 0 {
		t.Errorf("exit %d, a missing theme file is a note, not a failure", code)
	}
	if s.Source != "missing" || !strings.Contains(s.Note, "ink") || !strings.Contains(s.Note, filepath.Join(r.home(), "themes", "ink.json")) {
		t.Errorf("skin = %+v", s)
	}
	if len(s.Colors) != 0 {
		t.Errorf("colours = %v, want none", s.Colors)
	}
}

func TestSkinIsAReadCommand(t *testing.T) {
	r := newSettingsRig(t)
	for _, a := range []string{"--dry-run", "--yes"} {
		if code, _, _ := r.run("skin", "--json", a); code != exitUsage {
			t.Errorf("znd skin %s exit = %d, want %d", a, code, exitUsage)
		}
	}
	if code, _, _ := r.run("skin", "--bogus"); code != exitUsage {
		t.Errorf("an unknown flag gave exit %d, want %d", code, exitUsage)
	}
	r.putTheme("znd-dark")
	r.run("skin", "--json")
	if got := slurp(t, r.audit); !strings.HasPrefix(got, "<") {
		t.Errorf("znd skin wrote an audit line: %q", got)
	}
	if _, err := os.Stat(filepath.Join(r.data, "znd.json")); err == nil {
		t.Error("znd skin created znd.json")
	}
}

func TestSkinNamesAFileThatIsNotJSON(t *testing.T) {
	r := newSettingsRig(t)
	r.put(r.data, `{nope`)
	code, _, errs := r.run("skin", "--json")
	if code != exitRefused || !strings.Contains(errs, "znd.json is not valid JSON") {
		t.Errorf("exit %d, stderr %q", code, errs)
	}
}

// Chain A3, SK.2: the key skin is set like any other key.
func TestSettingsSetSkin(t *testing.T) {
	r := newSettingsRig(t)
	p := r.put(r.data, `{}`)
	if code, _, errs := r.run("settings", "set", "skin", "afterhours", "--dry-run"); code != 0 {
		t.Fatalf("dry run exit %d: %s", code, errs)
	}
	if got := slurp(t, p); strings.Contains(got, "afterhours") {
		t.Errorf("a dry run wrote %q", got)
	}
	if code, _, errs := r.run("settings", "set", "skin", "afterhours", "--yes"); code != 0 {
		t.Fatalf("exit %d: %s", code, errs)
	}
	if got := slurp(t, p); !strings.Contains(got, `"skin": "afterhours"`) {
		t.Errorf("file = %q", got)
	}
	if lines := r.auditLines(); len(lines) != 2 { // a start line and a result line
		t.Errorf("audit lines = %d, want 2", len(lines))
	}
	if code, _, errs := r.run("settings", "set", "skin", "Bad Name", "--yes"); code != exitVerdict {
		t.Errorf("a bad name gave exit %d (%s), want %d", code, errs, exitVerdict)
	}
	if len(r.auditLines()) != 2 {
		t.Error("a refused value wrote an audit line")
	}
}
