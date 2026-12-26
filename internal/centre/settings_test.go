package centre

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"burnmon/internal/fsutil/settingstest"
)

func TestDefaultSettings(t *testing.T) {
	want := Settings{Root: "", Width: 80, Menu: "text", Weeks: 2, Theme: "system", Panel: "normal"}
	if got := DefaultSettings(); got != want {
		t.Errorf("DefaultSettings = %+v", got)
	}
}

// The right panel: a preset (narrow, normal, wide) and a dragged width in px
// that wins while set; 0 means the preset. Out of range values fall back.
func TestSettingsPanelNormalized(t *testing.T) {
	cases := []struct {
		in        Settings
		panel     string
		px        int
	}{
		{Settings{Panel: "wide", PanelPx: 0}, "wide", 0},
		{Settings{Panel: "narrow", PanelPx: 300}, "narrow", 300},
		{Settings{Panel: "huge", PanelPx: PanelMinPx - 1}, "normal", 0},
		{Settings{Panel: "", PanelPx: PanelMaxPx + 1}, "normal", 0},
		{Settings{Panel: "normal", PanelPx: PanelMaxPx}, "normal", PanelMaxPx},
		{Settings{Panel: "normal", PanelPx: -5}, "normal", 0},
	}
	for _, c := range cases {
		got := c.in.Normalized()
		if got.Panel != c.panel || got.PanelPx != c.px {
			t.Errorf("Normalized(%+v) = panel %q px %d, want %q %d", c.in, got.Panel, got.PanelPx, c.panel, c.px)
		}
	}
	// A dragged width survives a save and a load.
	dir := t.TempDir()
	p := filepath.Join(dir, SettingsFile)
	s := DefaultSettings()
	s.PanelPx = 345
	if err := SaveSettings(p, s); err != nil {
		t.Fatal(err)
	}
	if got, _ := LoadSettings("", dir); got.PanelPx != 345 || got.Panel != "normal" {
		t.Errorf("loaded %+v, want panel normal and panel_px 345", got)
	}
}

func TestSettingsLoadOrder(t *testing.T) {
	exeDir, dataDir := t.TempDir(), t.TempDir()
	writeFile(t, exeDir, SettingsFile, `{"width":60}`)
	writeFile(t, dataDir, SettingsFile, `{"width":100}`)
	s, p := LoadSettings(exeDir, dataDir)
	if s.Width != 60 || p != filepath.Join(exeDir, SettingsFile) {
		t.Errorf("exe dir: %+v from %q", s, p)
	}

	s, p = LoadSettings(t.TempDir(), dataDir)
	if s.Width != 100 || p != filepath.Join(dataDir, SettingsFile) {
		t.Errorf("data dir: %+v from %q", s, p)
	}
	s, p = LoadSettings("", dataDir)
	if s.Width != 100 || p != filepath.Join(dataDir, SettingsFile) {
		t.Errorf("no exe dir: %+v from %q", s, p)
	}

	empty := t.TempDir()
	s, p = LoadSettings(t.TempDir(), empty)
	if s != DefaultSettings() || p != filepath.Join(empty, SettingsFile) {
		t.Errorf("none: %+v at %q", s, p)
	}
}

func TestSettingsBadValueReplaced(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, SettingsFile, `{"width":70,"menu":"x","weeks":3,"theme":"pink","root":"C:/r"}`)
	s, _ := LoadSettings("", dir)
	want := Settings{Root: "C:/r", Width: 80, Menu: "text", Weeks: 2, Theme: "system", Panel: "normal"}
	if s != want {
		t.Errorf("got %+v, want %+v", s, want)
	}

	writeFile(t, dir, SettingsFile, `{"width":`)
	if s, _ := LoadSettings("", dir); s != DefaultSettings() {
		t.Errorf("unparsable: %+v", s)
	}
	writeFile(t, dir, SettingsFile, `{"width":"wide","weeks":4}`)
	if s, _ := LoadSettings("", dir); s != DefaultSettings() {
		t.Errorf("wrong type: %+v", s)
	}
	writeFile(t, dir, SettingsFile, "\xef\xbb\xbf"+`{"weeks":4,"theme":"dark","menu":"icons"}`)
	want = Settings{Width: 80, Menu: "icons", Weeks: 4, Theme: "dark", Panel: "normal"}
	if s, _ := LoadSettings("", dir); s != want {
		t.Errorf("BOM file: %+v, want %+v", s, want)
	}
}

func TestSaveSettingsRoundTrip(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "new")
	p := filepath.Join(dir, SettingsFile)
	in := Settings{Root: `C:\work`, Width: 100, Menu: "icons", Weeks: 4, Theme: "light"}
	if err := SaveSettings(p, in); err != nil {
		t.Fatal(err)
	}
	got, from := LoadSettings("", dir)
	if got != in.Normalized() || from != p {
		t.Errorf("round trip %+v from %q, want %+v", got, from, in)
	}
	if err := SaveSettings(p, Settings{Width: 7}); err != nil {
		t.Fatal(err)
	}
	if got, _ := LoadSettings("", dir); got != DefaultSettings() {
		t.Errorf("bad values saved: %+v", got)
	}
	entries, _ := os.ReadDir(dir)
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	if want := SettingsFile + " " + SettingsFile + ".prev"; strings.Join(names, " ") != want {
		t.Errorf("folder holds %v, want %s", names, want)
	}
}

func TestAppDataDirRule(t *testing.T) {
	fail := func() (string, error) { return "", errors.New("no config dir") }
	if got, want := AppDataDir(`C:\L`, fail), filepath.Join(`C:\L`, "burnmon"); got != want {
		t.Errorf("local app data: %q, want %q", got, want)
	}
	cfg := func() (string, error) { return "/cfg", nil }
	if got, want := AppDataDir("", cfg), filepath.Join("/cfg", "burnmon"); got != want {
		t.Errorf("config dir: %q, want %q", got, want)
	}
	if got, want := AppDataDir("", fail), filepath.Join(os.TempDir(), "burnmon"); got != want {
		t.Errorf("temp dir: %q, want %q", got, want)
	}
}

func TestResolveRoot(t *testing.T) {
	cwd := t.TempDir()
	flag := t.TempDir()
	set := t.TempDir()
	if got := ResolveRoot(flag+"/x/../", set, cwd); got != filepath.Clean(flag) {
		t.Errorf("flag: %q", got)
	}
	if got := ResolveRoot("", set, cwd); got != set {
		t.Errorf("setting: %q", got)
	}
	// No flag and no saved root: the root is empty, whatever the current folder is. The
	// Control Centre then scans nothing and asks for a folder (a double-clicked Mac app
	// starts in "/", so a cwd fallback scanned the whole disk).
	if got := ResolveRoot("", "", cwd); got != "" {
		t.Errorf("no root: %q, want empty", got)
	}
	if got := ResolveRoot("", "", "."); got != "" {
		t.Errorf("no root, relative cwd: %q, want empty", got)
	}
	if got := ResolveRoot("", "rel/./sub", cwd); got != filepath.Join(cwd, "rel", "sub") {
		t.Errorf("relative setting: %q", got)
	}
	if got := ResolveRoot("rel", "", "."); !filepath.IsAbs(got) {
		t.Errorf("relative flag with relative cwd gave %q, want absolute", got)
	}
}

// TestBuildEmptyRootScansNothing: Build("") must not fall back to the current folder
// (filepath.Abs("") is the current folder).
func TestBuildEmptyRootScansNothing(t *testing.T) {
	cwd := t.TempDir()
	writeFile(t, cwd, "siteoffice.json", `{"name":"here"}`)
	t.Chdir(cwd)
	st := Build("", Options{Now: time.Date(2026, 11, 22, 9, 0, 0, 0, time.UTC)})
	if st.Root != "" || len(st.Units) != 0 || len(st.Problems) != 0 || st.Counts.Units != 0 {
		t.Errorf("empty root scanned: root %q, %d units, %d problems", st.Root, len(st.Units), len(st.Problems))
	}
}

func TestSettingsWritersRefuseBadFiles(t *testing.T) {
	for _, c := range []struct {
		name string
		save func(path string) error
	}{
		{"SaveSettings", func(p string) error { return SaveSettings(p, DefaultSettings()) }},
		{"SaveSettingsChange", func(p string) error {
			after := DefaultSettings()
			after.Theme = "light"
			_, err := SaveSettingsChange(p, DefaultSettings(), after)
			return err
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			const valid = `{"width": 60}`
			dir := t.TempDir()
			writeFile(t, dir, SettingsFile, valid)
			if err := c.save(filepath.Join(dir, SettingsFile)); err != nil {
				t.Fatalf("save on a good file: %v", err)
			}
			p := filepath.Join(t.TempDir(), SettingsFile)
			settingstest.RefusesBadFiles(t, p, valid, func() error { return c.save(p) })
		})
	}
}

func readKeys(t *testing.T, path string) map[string]any {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	m := map[string]any{}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestSaveSettingsKeepsUnknownKeys(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, SettingsFile)
	writeFile(t, dir, SettingsFile, `{"future":1,"width":60}`)
	if err := SaveSettings(p, DefaultSettings()); err != nil {
		t.Fatal(err)
	}
	if m := readKeys(t, p); m["future"] != 1.0 || m["width"] != 80.0 {
		t.Errorf("file holds %v", m)
	}
}

func TestSaveSettingsChangeWritesOnlyTheChange(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, SettingsFile)
	writeFile(t, dir, SettingsFile, `{"root":"R","width":100,"theme":"dark"}`)
	after := DefaultSettings()
	after.Theme = "light"
	got, err := SaveSettingsChange(p, DefaultSettings(), after)
	if err != nil {
		t.Fatal(err)
	}
	if m := readKeys(t, p); len(m) != 3 || m["root"] != "R" || m["width"] != 100.0 || m["theme"] != "light" {
		t.Errorf("file holds %v", m)
	}
	want := DefaultSettings()
	want.Root, want.Width, want.Theme = "R", 100, "light"
	if got != want {
		t.Errorf("returned %+v, want %+v", got, want)
	}
}

func TestSaveSettingsChangeMakesAWholeFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), SettingsFile)
	after := DefaultSettings()
	after.Theme = "light"
	got, err := SaveSettingsChange(p, DefaultSettings(), after)
	if err != nil || got != after {
		t.Fatalf("got %+v, %v", got, err)
	}
	if m := readKeys(t, p); len(m) != 8 {
		t.Errorf("new file holds %v, want every key", m)
	}
}

func TestSaveSettingsRefusesAWrongType(t *testing.T) {
	const body = `{"width":"wide"}`
	dir := t.TempDir()
	p := filepath.Join(dir, SettingsFile)
	writeFile(t, dir, SettingsFile, body)
	if err := SaveSettings(p, DefaultSettings()); err == nil {
		t.Error("SaveSettings gave no error")
	}
	after := DefaultSettings()
	after.Theme = "light"
	if _, err := SaveSettingsChange(p, DefaultSettings(), after); err == nil {
		t.Error("SaveSettingsChange gave no error")
	}
	if b, _ := os.ReadFile(p); string(b) != body {
		t.Errorf("file holds %s", b)
	}
}

func TestSettingsProblem(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, SettingsFile)
	if err := SettingsProblem(p); err != nil {
		t.Errorf("missing file: %v", err)
	}
	for body, has := range map[string]string{
		`{"width":60}`:     "",
		`{"width":`:        "is not valid JSON",
		`{"width":"wide"}`: "wrong type",
	} {
		writeFile(t, dir, SettingsFile, body)
		err := SettingsProblem(p)
		if has == "" && err != nil || has != "" && (err == nil || !strings.Contains(err.Error(), has) || !strings.Contains(err.Error(), p)) {
			t.Errorf("%s: err = %v, want %q", body, err, has)
		}
	}
}
