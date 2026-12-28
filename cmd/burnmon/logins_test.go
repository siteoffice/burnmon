package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The live watcher gets the projects folder of both logins, Settings adds and
// removes one, and the first-run text names the folder.
func TestSecondClaudeLogin(t *testing.T) {
	home, second := t.TempDir(), filepath.Join(t.TempDir(), "login-two")
	for _, k := range []string{"HOME", "USERPROFILE", "APPDATA", "LOCALAPPDATA", "CODEX_HOME"} {
		t.Setenv(k, home)
	}
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	for _, d := range []string{filepath.Join(home, ".claude"), second} {
		if err := os.MkdirAll(filepath.Join(d, "projects"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	a := &app{cfgPath: filepath.Join(t.TempDir(), "burnmon.json")}
	got, err := a.claudeLogins("add", second)
	if err != nil || len(got) != 1 || !got[0].Found {
		t.Fatalf("add = %+v, %v", got, err)
	}
	claude, _ := a.nativeRoots()
	for _, d := range []string{filepath.Join(home, ".claude"), second} {
		if !slices.Contains(claude, filepath.Join(d, "projects")) {
			t.Errorf("watcher roots %q lack %s", claude, d)
		}
	}
	if line := sourceFoldersLine("windows", a.cfg.ClaudeConfigDirs...); !strings.Contains(line, second) {
		t.Errorf("first-run text does not name the second login: %s", line)
	}
	modal := a.settingsModalHTML()
	for _, want := range []string{`id="cc_logins"`, `id="cc_login_add"`, "window.bmClaudeLogin", "agent view are read for your main login only"} {
		if !strings.Contains(modal, want) {
			t.Errorf("settings lack %q", want)
		}
	}
	if got, err = a.claudeLogins("remove", second); err != nil || len(got) != 0 || len(a.cfg.ClaudeConfigDirs) != 0 {
		t.Fatalf("remove = %+v, %v, in memory %q", got, err, a.cfg.ClaudeConfigDirs)
	}
}

// In the browser, Add saves the typed folder and lists it, and Remove takes it
// away again.
func TestPageClaudeLoginsAddAndRemove(t *testing.T) {
	var got struct {
		Calls                  []string
		Added, Removed, Typed string
	}
	runAppPage(t, `window.__calls = []; window.__list = [];
window.bmClaudeLogin = function(op, dir){
  window.__calls.push(op + ':' + dir);
  if(op === 'add') window.__list = [{path: dir, found: false, note: 'not found now; its history stays'}];
  if(op === 'remove') window.__list = [];
  return Promise.resolve(window.__list);
};
setTimeout(function(){
  var r = {};
  byId('cc_settings_btn').click();
  byId('cc_login_dir').value = 'D:\\two';
  byId('cc_login_add').click();
  setTimeout(function(){
    r.added = byId('cc_logins').textContent; r.typed = byId('cc_login_dir').value;
    byId('cc_logins').querySelector('button').click();
    setTimeout(function(){ r.removed = byId('cc_logins').textContent; r.calls = window.__calls; put(r); }, 200);
  }, 200);
}, 500);`, &got)
	if want := []string{"list:", `add:D:\two`, `remove:D:\two`}; !slices.Equal(got.Calls, want) {
		t.Errorf("calls = %q, want %q", got.Calls, want)
	}
	if !strings.Contains(got.Added, `D:\two (not found now; its history stays)`) || got.Removed != "" || got.Typed != "" {
		t.Errorf("added %q, removed %q, box %q", got.Added, got.Removed, got.Typed)
	}
}
