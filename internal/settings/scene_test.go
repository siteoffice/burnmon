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
	if s.Group != "Theme" || s.Default != "building-site-v2" || s.Title == "" || s.Help == "" {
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

// Run DN, turn DN.03 (T6): the key scene_light picks the look of a scene that has a day set and a night
// set: by the clock, or fixed. A scene with one look ignores it.
func TestSceneLightKey(t *testing.T) {
	s, ok := Find("scene_light")
	if !ok {
		t.Fatal("the table has no key scene_light")
	}
	if s.Group != "Theme" || s.Default != "auto" || s.Title == "" || s.Help == "" || s.Pattern != nil {
		t.Errorf("scene_light = %+v", s)
	}
	want := []Value{{"auto", "Follow the clock"}, {"day", "Day"}, {"night", "Night"}}
	if len(s.Values) != len(want) {
		t.Fatalf("values = %+v, want %+v", s.Values, want)
	}
	for i, w := range want {
		if s.Values[i] != w {
			t.Errorf("value %d = %+v, want %+v", i, s.Values[i], w)
		}
	}
	for _, v := range []string{"auto", "day", "night"} {
		if !s.Allowed(v) {
			t.Errorf("scene_light %q is refused, want allowed", v)
		}
	}
	for _, v := range []string{"", "dusk", "Day", "dark"} {
		if s.Allowed(v) {
			t.Errorf("scene_light %q is allowed, want refused", v)
		}
	}
	if len(s.Help) > 80 {
		t.Errorf("scene_light help is %d characters, want at most 80", len(s.Help))
	}
}

func TestSceneLightShowReadsFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte(`{"scene_light": "night"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	r, err := Show("", dir, "")
	if err != nil {
		t.Fatal(err)
	}
	if e := r.Entry("scene_light"); e.Current != "night" || !e.Valid || !e.Set {
		t.Errorf("scene_light entry = %+v, want current night, valid, set", e)
	}
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte(`{"scene_light": "dusk"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	r, err = Show("", dir, "")
	if err != nil {
		t.Fatal(err)
	}
	if e := r.Entry("scene_light"); e.Current != "auto" || e.Valid || e.Raw != "dusk" {
		t.Errorf("bad scene_light entry = %+v, want default auto, not valid, raw kept", e)
	}
	r, err = Show("", t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	if e := r.Entry("scene_light"); e.Current != "auto" || e.Set {
		t.Errorf("no file: scene_light entry = %+v, want default auto, not set", e)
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
	if e := r.Entry("scene"); e.Current != "building-site-v2" || e.Valid || e.Raw != "No Good" {
		t.Errorf("bad scene entry = %+v, want default building-site-v2, not valid, raw kept", e)
	}
}
