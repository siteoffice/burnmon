package sections

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"burnmon/internal/fsutil/settingstest"
)

const viewBody = `{"ui_theme":"dark"}`

func TestSaveAndUpdateRefuseBadFiles(t *testing.T) {
	p := filepath.Join(t.TempDir(), "burnmon-dev-view.json")
	t.Run("Save", func(t *testing.T) {
		settingstest.RefusesBadFiles(t, p, viewBody, func() error { return Save(p, Default()) })
	})
	t.Run("Update", func(t *testing.T) {
		settingstest.RefusesBadFiles(t, p, viewBody, func() error {
			return Update(p, func(s State) (State, error) { return s.WithPlain(true), nil })
		})
	})
}

func TestSaveRefusesAValueOfTheWrongType(t *testing.T) {
	p := filepath.Join(t.TempDir(), "burnmon-dev-view.json")
	const body = `{"parts_standard":5,"ui_theme":"light"}`
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	st, err := LoadErr(p)
	if err == nil || st.Standard[Waits] != Default().Standard[Waits] {
		t.Fatalf("LoadErr = %+v, %v; want the defaults and an error", st, err)
	}
	if err := Save(p, Default()); err == nil {
		t.Fatal("Save over a value of the wrong type gave no error")
	}
	if b, _ := os.ReadFile(p); string(b) != body {
		t.Fatalf("file changed: %s", b)
	}
}

func TestLoadErrOfAMissingFile(t *testing.T) {
	st, err := LoadErr(filepath.Join(t.TempDir(), "none.json"))
	if err != nil || st.Scrollbar != Default().Scrollbar {
		t.Fatalf("LoadErr = %+v, %v; want the defaults and no error", st, err)
	}
}

func TestUpdateOfANewFileStartsFromTheDefaults(t *testing.T) {
	p := filepath.Join(t.TempDir(), "burnmon-dev-view.json")
	var got State
	if err := Update(p, func(s State) (State, error) { got = s; return s, nil }); err != nil {
		t.Fatal(err)
	}
	if got.Scrollbar != Default().Scrollbar || got.Standard[Outcomes] != Default().Standard[Outcomes] {
		t.Fatalf("change got %+v, want the defaults", got)
	}
}

func TestSaveDropsOldKeysAndKeepsTheTheme(t *testing.T) {
	p := filepath.Join(t.TempDir(), "burnmon-dev-view.json")
	body := `{"sections":{},"sections_standard":{"git":false},"heights":{"a":1},"ui_theme":"light"}`
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Save(p, Default()); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"sections", "sections_standard", "heights"} {
		if _, ok := m[k]; ok {
			t.Errorf("%s is still there", k)
		}
	}
	if m["ui_theme"] != "light" {
		t.Errorf("ui_theme = %v", m["ui_theme"])
	}
}

// Two programs that each switch one control at the same moment both keep it.
func TestUpdateKeepsTheOtherProgramsSwitch(t *testing.T) {
	for round := range 50 {
		p := filepath.Join(t.TempDir(), "burnmon-dev-view.json")
		var wg sync.WaitGroup
		for _, id := range []string{"stop", "attach"} {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if err := Update(p, func(s State) (State, error) { return s.WithControl(id, true), nil }); err != nil {
					t.Error(err)
				}
			}()
		}
		wg.Wait()
		if c := Load(p).Controls; !c["stop"] || !c["attach"] {
			t.Fatalf("round %d: controls = %v", round, c)
		}
	}
}
