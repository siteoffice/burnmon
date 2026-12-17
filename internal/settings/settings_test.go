package settings

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"burnmon/internal/controls"
)

func write(t *testing.T, dir, name, text string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// table_rows: the table holds the four keys of the spec, each with values,
// a default and a help line, and the gate values come from the one word file.
func TestTableRows(t *testing.T) {
	want := map[string]struct{ group, def, needs string }{
		"gate_without_snapshot":       {"Gates", controls.GateRefuse, ""},
		"theme_follow_herdr":          {"Theme", "follow", "skin-packs"},
		"theme_follow_burnmon_dev":    {"Theme", "follow", "skin-packs"},
		"theme_follow_control_centre": {"Theme", "follow", "skin-packs"},
		"scene":                       {"Theme", "building-site-v2", ""},
		"skin":                        {"Theme", "znd-dark", ""},
		"agents_list":                 {"Cockpit", "own", ""},
		"scene_light":                 {"Theme", "auto", ""},
		"world_in_dock":               {"Theme", "show", ""},
		"git_read":                    {"Git", "local", ""},
		"plan_weeks":                  {"Plan", "2", ""},
		"browser_fps":                 {"Browser", "15", "browser"},
	}
	rows := Table()
	if len(rows) != len(want) {
		t.Fatalf("table has %d rows, want %d", len(rows), len(want))
	}
	for _, s := range rows {
		w, ok := want[s.Key]
		if !ok {
			t.Errorf("unexpected key %q", s.Key)
			continue
		}
		if s.Group != w.group || s.Default != w.def || s.Needs != w.needs || s.Title == "" || s.Help == "" || (s.Key != "scene" && s.Key != "skin" && s.Key != "scene_light" && s.Key != "git_read" && s.Key != "browser_fps" && len(s.Values) != 2) {
			t.Errorf("%s = %+v", s.Key, s)
		}
		if !s.Allowed(s.Default) {
			t.Errorf("%s: the default %q is not an allowed value", s.Key, s.Default)
		}
	}
	g, _ := Find("gate_without_snapshot")
	if g.Values[0] != (Value{controls.GateRefuse, "Refuse"}) || g.Values[1] != (Value{controls.GateForemanRead, "Read Foreman"}) {
		t.Errorf("gate values = %+v", g.Values)
	}
	if g.Help != "Without a current snapshot: refuse, or ask Foreman first." {
		t.Errorf("gate help = %q", g.Help)
	}
}

// agents_list (run DA2, DA.18): the list under the units rail is our own or Herdr's own block.
func TestAgentsListKey(t *testing.T) {
	s, ok := Find("agents_list")
	if !ok {
		t.Fatal("no agents_list key")
	}
	if len(s.Values) != 2 || s.Values[0] != (Value{"own", "Own list"}) || s.Values[1] != (Value{"herdr", "Herdr's list"}) {
		t.Errorf("values = %+v", s.Values)
	}
	if s.Default != "own" || !s.Allowed("herdr") || s.Allowed("stock") {
		t.Errorf("default %q, herdr allowed %v, stock allowed %v", s.Default, s.Allowed("herdr"), s.Allowed("stock"))
	}
}

// help_length: every help line is at most 80 characters and pure ASCII.
func TestHelpLength(t *testing.T) {
	for _, s := range Table() {
		if len(s.Help) > 80 {
			t.Errorf("%s help is %d characters", s.Key, len(s.Help))
		}
		for _, r := range s.Title + s.Help {
			if r > 127 {
				t.Errorf("%s has a non-ASCII character %q", s.Key, r)
			}
		}
	}
}

// unknown_value_is_default: a value outside the table shows as the default,
// flagged valid false.
func TestUnknownValueIsDefault(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "znd.json", `{"gate_without_snapshot": "foreman_reed"}`)
	r, err := Show("", dir, "")
	if err != nil {
		t.Fatal(err)
	}
	e := r.Entry("gate_without_snapshot")
	if e.Current != controls.GateRefuse || e.Valid || e.Raw != "foreman_reed" {
		t.Errorf("entry = %+v", e)
	}
	// A value that is not a string is also not valid.
	write(t, dir, "znd.json", `{"gate_without_snapshot": 7}`)
	r, err = Show("", dir, "")
	if err != nil {
		t.Fatal(err)
	}
	if e := r.Entry("gate_without_snapshot"); e.Valid || e.Current != controls.GateRefuse || e.Raw != "7" {
		t.Errorf("non-string entry = %+v", e)
	}
}

// missing_file_defaults: no file gives every default and exists false.
func TestMissingFileDefaults(t *testing.T) {
	data := t.TempDir()
	r, err := Show(t.TempDir(), data, "")
	if err != nil {
		t.Fatal(err)
	}
	if r.Exists || r.Modified != "" || r.SecondFile != "" || r.File != filepath.Join(data, "znd.json") {
		t.Errorf("report = %+v", r)
	}
	for _, s := range Table() {
		e := r.Entry(s.Key)
		if e.Current != s.Default || !e.Valid {
			t.Errorf("%s = %+v, want the default", s.Key, e)
		}
	}
}

// active_by_catalog: a catalog without the skin packs row gives active false on
// the theme rows, and a catalog with it gives true. The gate row needs nothing.
func TestActiveByCatalog(t *testing.T) {
	dir := t.TempDir()
	without := write(t, dir, "without.json", `[{"id":"znd"},{"id":"next-move"}]`)
	with := write(t, dir, "with.json", `[{"id":"znd"},{"id":"skin-packs"}]`)
	for _, c := range []struct {
		catalog string
		theme   bool
	}{{without, false}, {with, true}, {filepath.Join(dir, "absent.json"), false}, {"", false}} {
		r, err := Show("", t.TempDir(), c.catalog)
		if err != nil {
			t.Fatal(err)
		}
		if !r.Entry("gate_without_snapshot").Active {
			t.Errorf("catalog %q: the gate row must be active", c.catalog)
		}
		for _, k := range []string{"theme_follow_herdr", "theme_follow_burnmon_dev", "theme_follow_control_centre"} {
			if got := r.Entry(k).Active; got != c.theme {
				t.Errorf("catalog %q: %s active = %v, want %v", c.catalog, k, got, c.theme)
			}
		}
	}
}

// The exe-side file wins, and the data-folder file is named as the second.
func TestTwoFiles(t *testing.T) {
	exe, data := t.TempDir(), t.TempDir()
	e := write(t, exe, "znd.json", `{"gate_without_snapshot": "foreman_read"}`)
	d := write(t, data, "znd.json", `{"gate_without_snapshot": "refuse"}`)
	r, err := Show(exe, data, "")
	if err != nil {
		t.Fatal(err)
	}
	if r.File != e || r.SecondFile != d || !r.Exists || r.Modified == "" {
		t.Errorf("report = %+v", r)
	}
	if r.Entry("gate_without_snapshot").Current != controls.GateForemanRead {
		t.Errorf("the exe-side value must win")
	}
}

// A file that is not a JSON object is an error that names the file.
func TestBrokenJSON(t *testing.T) {
	for _, text := range []string{`{"a": `, `[1]`, ``} {
		dir := t.TempDir()
		p := write(t, dir, "znd.json", text)
		_, err := Show("", dir, "")
		if err == nil || !strings.Contains(err.Error(), p) {
			t.Errorf("text %q: err = %v", text, err)
		}
	}
}

func TestReportMarshalsFields(t *testing.T) {
	r, err := Show("", t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"file", "exists", "modified", "second_file", "settings"} {
		if _, ok := m[k]; !ok {
			t.Errorf("report JSON lacks %q", k)
		}
	}
}

// SetRaw edits the bytes: other keys, their order, their spacing and comment
// keys stay; a new key goes at the end.
func TestSetRaw(t *testing.T) {
	cases := []struct{ name, in, key, val, want string }{
		{"replace", "{\n  \"_comment\": \"x, y\",\n  \"gate_without_snapshot\": \"refuse\",\n  \"other\": {\"a\": [1, 2]}\n}\n",
			"gate_without_snapshot", "foreman_read",
			"{\n  \"_comment\": \"x, y\",\n  \"gate_without_snapshot\": \"foreman_read\",\n  \"other\": {\"a\": [1, 2]}\n}\n"},
		{"append multiline", "{\n  \"other\": 1\n}\n", "theme_follow_herdr", "opt_out",
			"{\n  \"other\": 1,\n  \"theme_follow_herdr\": \"opt_out\"\n}\n"},
		{"append one line", `{"other": 1}`, "k", "v", `{"other": 1, "k": "v"}`},
		{"empty object", "{}\n", "k", "v", "{\n  \"k\": \"v\"\n}\n"},
		{"brace in string", `{"a": "}{", "k": "x"}`, "k", "v", `{"a": "}{", "k": "v"}`},
	}
	for _, c := range cases {
		got, err := SetRaw([]byte(c.in), c.key, c.val)
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		if string(got) != c.want {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
		if !json.Valid(got) {
			t.Errorf("%s: result is not valid JSON", c.name)
		}
	}
	if _, err := SetRaw([]byte(`{"a": `), "k", "v"); err == nil {
		t.Error("broken JSON must be refused")
	}
}

func TestLocateFileFindsAnyNameWithTheSameLookup(t *testing.T) {
	exe, data := t.TempDir(), t.TempDir()
	if f, ok, _ := LocateFile("rules.json", exe, data); ok || f != filepath.Join(data, "rules.json") {
		t.Fatalf("no file: got %q, %v", f, ok)
	}
	os.WriteFile(filepath.Join(data, "rules.json"), []byte(`{}`), 0o644)
	os.WriteFile(filepath.Join(exe, "rules.json"), []byte(`{}`), 0o644)
	f, ok, second := LocateFile("rules.json", exe, data)
	if !ok || f != filepath.Join(exe, "rules.json") || second != filepath.Join(data, "rules.json") {
		t.Fatalf("got %q %v %q", f, ok, second)
	}
}

// Run B12: the planning horizon is a key of its own, two or four weeks, default two (spec scope step 3).
func TestPlanWeeksKeyAllowsTwoAndFourOnly(t *testing.T) {
	s, ok := Find("plan_weeks")
	if !ok {
		t.Fatal("plan_weeks is not in the table")
	}
	if s.Title != "Planning horizon" || s.Group != "Plan" || s.Default != "2" || s.Help == "" {
		t.Errorf("plan_weeks = %+v", s)
	}
	if len(s.Values) != 2 || s.Values[0] != (Value{"2", "2 weeks"}) || s.Values[1] != (Value{"4", "4 weeks"}) {
		t.Errorf("values = %+v", s.Values)
	}
	if !s.Allowed("2") || !s.Allowed("4") || s.Allowed("3") || s.Allowed("") || s.Allowed("04") {
		t.Error("plan_weeks must allow 2 and 4 and refuse everything else")
	}
}

// Run B49: the small world setting keeps its key world_in_dock, is called "Small world" and has two values.
func TestSmallWorldKeyHasShowAndHide(t *testing.T) {
	s, ok := Find("world_in_dock")
	if !ok {
		t.Fatal("world_in_dock is not in the table")
	}
	if s.Title != "Small world" || s.Group != "Theme" || s.Default != "show" || s.Help == "" {
		t.Errorf("world_in_dock = %+v", s)
	}
	if len(s.Values) != 2 || s.Values[0] != (Value{"show", "Show"}) || s.Values[1] != (Value{"hide", "Hide"}) {
		t.Errorf("values = %+v", s.Values)
	}
	if !s.Allowed("show") || !s.Allowed("hide") || s.Allowed("") || s.Allowed("working") || s.Allowed("world") {
		t.Error("world_in_dock must allow show and hide and refuse the rest")
	}
}

// Run B52.2: the frame limit of the Browser panel is a key of its own: 5, 15 or max, default 15.
func TestBrowserFpsKeyAllowsFiveFifteenMax(t *testing.T) {
	s, ok := Find("browser_fps")
	if !ok {
		t.Fatal("browser_fps is not in the table")
	}
	if s.Title != "Browser frame rate" || s.Group != "Browser" || s.Default != "15" || s.Help == "" || s.Needs != "browser" {
		t.Errorf("browser_fps = %+v", s)
	}
	if len(s.Values) != 3 || s.Values[0].Value != "5" || s.Values[1].Value != "15" || s.Values[2].Value != "max" {
		t.Errorf("values = %+v", s.Values)
	}
	if !s.Allowed("5") || !s.Allowed("15") || !s.Allowed("max") || s.Allowed("10") || s.Allowed("") || s.Allowed("60") {
		t.Error("browser_fps must allow 5, 15 and max and refuse everything else")
	}
}
