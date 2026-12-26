package uistyle

import (
	"burnmon/internal/fsutil/settingstest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// skinHome builds a data folder and a Herdr app home with the three ZND skins and a catalog.
// znd is the content of znd.json ("" writes none); catalog says whether skin-packs is listed.
func skinHome(t *testing.T, znd string, catalog bool) (data, appHome string) {
	t.Helper()
	root := t.TempDir()
	data = filepath.Join(root, "data")
	appHome = filepath.Join(root, "herdr-app")
	for _, d := range []string{data, filepath.Join(appHome, "themes")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, n := range []string{"znd-dark", "znd-light", "afterhours"} {
		b, err := os.ReadFile(filepath.Join(themesDir, n+".json"))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(appHome, "themes", n+".json"), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cat := `[{"id":"burnmon-dev"}]`
	if catalog {
		cat = `[{"id":"burnmon-dev"},{"id":"skin-packs"}]`
	}
	if err := os.WriteFile(filepath.Join(appHome, "catalog.json"), []byte(cat), 0o644); err != nil {
		t.Fatal(err)
	}
	if znd != "" {
		if err := os.WriteFile(filepath.Join(data, "znd.json"), []byte(znd), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return data, appHome
}

func TestSkinStateFollow(t *testing.T) {
	for _, m := range []AppMap{Dev, Centre} {
		t.Run(m.App, func(t *testing.T) {
			data, home := skinHome(t, `{"skin": "znd-light"}`, true)
			st := m.Real("", data, home)
			if !st.Follow || !st.Applied || st.Name != "znd-light" || !st.Light || st.CSS == "" {
				t.Fatalf("follow state wrong: %+v", st)
			}
			if st.Line != "Follows the ZND skin znd-light." {
				t.Errorf("gear line: %q", st.Line)
			}
		})
	}
}

func TestSkinStateOptOutIsPerApp(t *testing.T) {
	data, home := skinHome(t, `{"skin": "znd-light", "theme_follow_burnmon_dev": "opt_out"}`, true)
	dev := Dev.Real("", data, home)
	if dev.Follow || dev.Applied || dev.CSS != "" || !strings.Contains(dev.Line, "keeps its own look") {
		t.Errorf("Dev opted out but %+v", dev)
	}
	if cc := Centre.Real("", data, home); !cc.Follow || !cc.Applied {
		t.Errorf("the Control Centre lost its skin through the Dev key: %+v", cc)
	}
}

func TestSkinStateMissingFilesSayWhy(t *testing.T) {
	// No znd.json: the app keeps its own look and names the file it looked for.
	data, home := skinHome(t, "", true)
	st := Dev.Real("", data, home)
	if st.Applied || st.CSS != "" || !strings.Contains(st.Line, filepath.Join(data, "znd.json")) {
		t.Errorf("no znd.json: %+v", st)
	}
	// A skin with no theme file.
	data, home = skinHome(t, `{"skin": "ghost"}`, true)
	st = Centre.Real("", data, home)
	if st.Applied || !strings.Contains(st.Line, filepath.Join(home, "themes", "ghost.json")) {
		t.Errorf("missing theme file: %+v", st)
	}
	// A catalog without skin-packs leaves the follow settings inactive.
	data, home = skinHome(t, `{"skin": "znd-dark"}`, false)
	st = Dev.Real("", data, home)
	if st.Applied || !strings.Contains(st.Line, "skin-packs") {
		t.Errorf("no skin-packs: %+v", st)
	}
	// znd.json that is not JSON.
	data, home = skinHome(t, `{not json`, true)
	st = Dev.Real("", data, home)
	if st.Applied || !strings.Contains(st.Line, "znd.json") {
		t.Errorf("broken znd.json: %+v", st)
	}
}

func TestSetFollowWritesTheAppsOwnKey(t *testing.T) {
	data, home := skinHome(t, `{"skin": "znd-dark", "gate_without_snapshot": "refuse"}`, true)
	if err := Dev.SetFollow("", data, false); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(data, "znd.json"))
	if !strings.Contains(string(b), `"theme_follow_burnmon_dev": "opt_out"`) || strings.Contains(string(b), "control_centre") {
		t.Errorf("znd.json after opt out: %s", b)
	}
	if !strings.Contains(string(b), `"gate_without_snapshot": "refuse"`) {
		t.Errorf("another key was lost: %s", b)
	}
	if st := Dev.Real("", data, home); st.Follow {
		t.Errorf("opt out did not stick: %+v", st)
	}
	if err := Dev.SetFollow("", data, true); err != nil {
		t.Fatal(err)
	}
	if st := Dev.Real("", data, home); !st.Follow || !st.Applied {
		t.Errorf("follow again did not follow: %+v", st)
	}
}

func TestSetFollowRefusesWithoutZndJSON(t *testing.T) {
	data, _ := skinHome(t, "", true)
	err := Centre.SetFollow("", data, false)
	if err == nil || !strings.Contains(err.Error(), "znd.json") {
		t.Fatalf("want a plain refusal naming znd.json, got %v", err)
	}
	if _, serr := os.Stat(filepath.Join(data, "znd.json")); serr == nil {
		t.Error("SetFollow created znd.json")
	}
}

func TestDirsHonoursTheScratchOverride(t *testing.T) {
	t.Setenv("BURNMON_SKIN_SETTINGS_DIR", "")
	if e, d := Dirs("exe", "data"); e != "exe" || d != "data" {
		t.Errorf("no override must keep the folders, got %q %q", e, d)
	}
	t.Setenv("BURNMON_SKIN_SETTINGS_DIR", "scratch")
	if e, d := Dirs("exe", "data"); e != "" || d != "scratch" {
		t.Errorf("override must read only the scratch folder, got %q %q", e, d)
	}
}

func TestSetFollowRefusesBadFiles(t *testing.T) {
	const valid = `{"skin": "znd-dark"}`
	data, _ := skinHome(t, valid, true)
	if err := Dev.SetFollow("", data, false); err != nil {
		t.Fatalf("save on a good file: %v", err)
	}
	data, _ = skinHome(t, "", true)
	settingstest.RefusesBadFiles(t, filepath.Join(data, "znd.json"), valid, func() error {
		return Dev.SetFollow("", data, false)
	})
}

func TestSetFollowStillRefusesAMissingFile(t *testing.T) {
	data := filepath.Join(t.TempDir(), "data")
	err := Dev.SetFollow("", data, false)
	if err == nil || !strings.Contains(err.Error(), "there is no znd.json") {
		t.Fatalf("err = %v", err)
	}
	if _, serr := os.Stat(data); serr == nil {
		t.Error("SetFollow made the file or its folder")
	}
}
