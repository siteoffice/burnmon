package settings

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Chain A3, turn SK.2: the key skin names the current ZND skin, a Herdr theme file name.
func TestSkinKey(t *testing.T) {
	s, ok := Find("skin")
	if !ok {
		t.Fatal("the table has no key skin")
	}
	if s.Group != "Theme" || s.Default != "znd-dark" || s.Title == "" || s.Help == "" || len(s.Help) > 80 {
		t.Errorf("skin = %+v", s)
	}
	for _, v := range []string{"znd-dark", "znd-light", "afterhours", "atom-one-dark", "ink", strings.Repeat("a", 40)} {
		if !s.Allowed(v) {
			t.Errorf("skin %q is refused, want allowed", v)
		}
	}
	for _, v := range []string{"", "Znd", "a b", "a/b", "..", "a_b", strings.Repeat("a", 41)} {
		if s.Allowed(v) {
			t.Errorf("skin %q is allowed, want refused", v)
		}
	}
	// scene comes first, then skin, in the group Theme.
	var order []string
	for _, e := range Table() {
		order = append(order, e.Key)
	}
	if got := strings.Join(order, " "); !strings.Contains(got, "scene skin") {
		t.Errorf("table order = %s, want scene then skin", got)
	}
}

func TestSkinShowReadsFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte(`{"skin": "afterhours"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	r, err := Show("", dir, "")
	if err != nil {
		t.Fatal(err)
	}
	if e := r.Entry("skin"); e.Current != "afterhours" || !e.Valid {
		t.Errorf("skin entry = %+v", e)
	}
	os.WriteFile(filepath.Join(dir, FileName), []byte(`{}`), 0o644)
	r, _ = Show("", dir, "")
	if e := r.Entry("skin"); e.Current != "znd-dark" || !e.Valid {
		t.Errorf("default skin entry = %+v, want znd-dark", e)
	}
}

// The three follow settings wait on the catalog entry skin-packs.
func TestFollowSettingsActiveWithSkinPacks(t *testing.T) {
	dir := t.TempDir()
	cat := filepath.Join(dir, "catalog.json")
	os.WriteFile(cat, []byte(`[{"id":"skin-packs","kind":"pack","title":"t","does":"d","needs":[],"recommends":[],"source":{"repo":"burnmon","folder":"herdr-app/themes"},"platforms":["windows"]}]`), 0o644)
	r, err := Show("", dir, cat)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"theme_follow_herdr", "theme_follow_burnmon_dev", "theme_follow_control_centre"} {
		if !r.Entry(k).Active {
			t.Errorf("%s is not active with skin-packs in the catalog", k)
		}
	}
	if !r.Entry("skin").Active {
		t.Error("skin is inactive")
	}
}

// Entry.Set tells a pick in the file from a default: the Station mod re-applies the skin at
// a start only when the file holds one.
func TestEntrySetMarksAPickInTheFile(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, FileName), []byte(`{"skin": "znd-dark", "scene": ""}`), 0o644)
	r, err := Show("", dir, "")
	if err != nil {
		t.Fatal(err)
	}
	if !r.Entry("skin").Set {
		t.Error("skin is in the file, Set = false")
	}
	if r.Entry("scene").Set {
		t.Error("an empty scene value is not a pick")
	}
	if r.Entry("theme_follow_herdr").Set {
		t.Error("theme_follow_herdr is not in the file, Set = true")
	}
}
