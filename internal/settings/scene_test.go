package settings

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Chain A3, turn SC.2: the key scene names the room the Station draws. Its value is a scene
// folder name, so it has a pattern and no fixed list.
func TestSceneKey(t *testing.T) {
	s, ok := Find("scene")
	if !ok {
		t.Fatal("the table has no key scene")
	}
	if s.Group != "Theme" || s.Default != "site-place" || s.Title == "" || s.Help == "" {
		t.Errorf("scene = %+v", s)
	}
	if len(s.Help) > 80 {
		t.Errorf("scene help is %d characters, want at most 80", len(s.Help))
	}
	for _, v := range []string{"station", "site", "war-room", "a", "office-2", strings.Repeat("a", 40)} {
		if !s.Allowed(v) {
			t.Errorf("scene %q is refused, want allowed", v)
		}
	}
	for _, v := range []string{"", "Site", "a b", "a/b", "..", "a_b", strings.Repeat("a", 41), "caf" + string(rune(233))} {
		if s.Allowed(v) {
			t.Errorf("scene %q is allowed, want refused", v)
		}
	}
	if !strings.Contains(s.AllowedList(), "a-z") {
		t.Errorf("AllowedList = %q, want the pattern named", s.AllowedList())
	}
}

// The settings page reads values as a list: it is an empty list, never null.
func TestSceneValuesMarshalAsList(t *testing.T) {
	s, _ := Find("scene")
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"values":[]`) {
		t.Errorf("scene marshals as %s, want values as an empty list", b)
	}
}

func TestSceneShowReadsFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte(`{"scene": "site"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	r, err := Show("", dir, "")
	if err != nil {
		t.Fatal(err)
	}
	if e := r.Entry("scene"); e.Current != "site" || !e.Valid {
		t.Errorf("scene entry = %+v, want current site, valid", e)
	}
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte(`{"scene": "No Good"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	r, err = Show("", dir, "")
	if err != nil {
		t.Fatal(err)
	}
	if e := r.Entry("scene"); e.Current != "site-place" || e.Valid || e.Raw != "No Good" {
		t.Errorf("bad scene entry = %+v, want default site-place, not valid, raw kept", e)
	}
}
