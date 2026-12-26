//go:build windows || darwin

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"burnmon/internal/centre"
)

func TestSettingsNotes(t *testing.T) {
	dir := t.TempDir()
	own := filepath.Join(dir, centre.SettingsFile)
	shared := filepath.Join(dir, "burnmon.json")
	e := bindEnv{dataDir: dir, settingsPath: own, settings: newSettingsBox(centre.DefaultSettings())}
	write := func(p, body string) {
		t.Helper()
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	none := func() {
		t.Helper()
		if n := settingsNotes(e); n == nil || len(n) != 0 {
			t.Fatalf("notes = %#v, want an empty list", n)
		}
	}
	none()
	write(own, `{"width":60}`)
	write(shared, `{"cloud_pull":true}`)
	none()
	for _, c := range []struct{ path, body string }{
		{own, `{"width": `},
		{own, `{"width":"wide"}`},
		{shared, `{"cloud_pull": `},
	} {
		write(own, `{}`)
		write(shared, `{}`)
		write(c.path, c.body)
		notes := settingsNotes(e)
		if len(notes) != 1 || !strings.Contains(notes[0], c.path) {
			t.Fatalf("%s %s: notes = %q", c.path, c.body, notes)
		}
		if c.path != own {
			continue
		}
		problem := centre.SettingsProblem(own)
		if problem == nil || !strings.Contains(notes[0], problem.Error()) {
			t.Fatalf("note %q lacks the problem %v", notes[0], problem)
		}
		_, err := settingsSet(e, centre.Settings{Width: 100})
		if err == nil || !strings.Contains(err.Error(), problem.Error()) {
			t.Fatalf("save refusal = %v, want it to hold %q", err, problem)
		}
	}
}

func TestPageSettingsNotes(t *testing.T) {
	if !strings.Contains(pageFunc(t, "pageSettings"), "settingsNoteRows()") {
		t.Error("pageSettings does not draw the settings notes")
	}
	body := pageFunc(t, "settingsNoteRows")
	for _, want := range []string{"api.settingsNotes()", "rootline warn", "pane.insertBefore"} {
		if !strings.Contains(body, want) {
			t.Errorf("settingsNoteRows does not contain %q", want)
		}
	}
	for i, n := range ccBindingNames {
		if n == "ccSettingsSet" && ccBindingNames[i+1] != "ccSettingsNotes" {
			t.Errorf("ccSettingsNotes does not follow ccSettingsSet: %v", ccBindingNames)
		}
	}
}

// TestPageSettingsRowsScroll: the rows scroll in their own box, so two warning
// lines cannot cut off the Root row; the Save bar and the warnings stay put.
func TestPageSettingsRowsScroll(t *testing.T) {
	css := compact(ruleFor(t, ".setbody"))
	for _, want := range []string{"flex:11auto", "min-height:0", "overflow-y:auto", "flex-direction:column"} {
		if !strings.Contains(css, want) {
			t.Errorf(".setbody lacks %s: %s", want, css)
		}
	}
	ps := pageFunc(t, "pageSettings")
	if strings.Count(ps, "pane.appendChild(") != 2 || !strings.Contains(ps, "pane.appendChild(settingsBar());") ||
		!strings.Contains(ps, "pane.appendChild(setBody);") {
		t.Error("pageSettings puts more in the pane than the Save bar and the rows box")
	}
	for _, f := range []string{"controlsRows", "rootRow"} {
		body := pageFunc(t, f)
		if strings.Contains(body, "pane.appendChild(") || !strings.Contains(body, "setBody.appendChild(") {
			t.Errorf("%s does not add its row to the rows box", f)
		}
	}
	if !strings.Contains(pageHTML, "pane.insertBefore(box, pane.querySelector('.setbody'));") {
		t.Error("the not saved box is not placed above the rows box")
	}
}
