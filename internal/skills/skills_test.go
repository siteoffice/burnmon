package skills

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Run B7, turn B7.2: the read side of the Skills panel. Every test builds a fake .claude folder and a
// fake call list, so nothing of this laptop is read.

var now = time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)

type ev struct {
	tool    string
	at      time.Time
	session string
}

// fakeCalls answers the way ToolCallTotals does: one row per tool, counting the events at or after since.
func fakeCalls(evs []ev) func(time.Time) ([]CallTotal, error) {
	return func(since time.Time) ([]CallTotal, error) {
		calls, sess := map[string]int64{}, map[string]map[string]bool{}
		for _, e := range evs {
			if e.at.Before(since) {
				continue
			}
			calls[e.tool]++
			if sess[e.tool] == nil {
				sess[e.tool] = map[string]bool{}
			}
			sess[e.tool][e.session] = true
		}
		var out []CallTotal
		for tool, n := range calls {
			out = append(out, CallTotal{Tool: tool, Calls: n, Sessions: int64(len(sess[tool]))})
		}
		return out, nil
	}
}

func daysAgo(n int) time.Time { return now.AddDate(0, 0, -n) }

func put(t *testing.T, path, body string, age time.Time) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, age, age); err != nil {
		t.Fatal(err)
	}
}

func skillBody(name, desc string) string {
	return "---\nname: " + name + "\ndescription: " + desc + "\n---\n\n# " + name + "\n"
}

// userSkill writes .claude\skills\<name>\SKILL.md, old enough to be past any window.
func userSkill(t *testing.T, claude, name, desc string) string {
	t.Helper()
	p := filepath.Join(claude, "skills", name, "SKILL.md")
	put(t, p, skillBody(name, desc), daysAgo(200))
	return p
}

func env(claude string, evs []ev) Env {
	return Env{ClaudeDir: claude, DataDir: filepath.Join(claude, "zdata"), WindowDays: 30,
		Calls: fakeCalls(evs), Now: func() time.Time { return now }}
}

func byID(t *testing.T, r Report, id string) Skill {
	t.Helper()
	for _, s := range r.Skills {
		if s.ID == id {
			return s
		}
	}
	t.Fatalf("no skill %q in %d rows", id, len(r.Skills))
	return Skill{}
}

func TestFindsTheThreePlacesAndSkipsTrash(t *testing.T) {
	claude := t.TempDir()
	userSkill(t, claude, "graphify", "A graph.")
	put(t, filepath.Join(claude, "skills", "synced", "abc123", "synced-one", "SKILL.md"), skillBody("synced-one", "Synced."), daysAgo(200))
	put(t, filepath.Join(claude, "skills", ".trash", "20261201", "trashed", "SKILL.md"), skillBody("trashed", "Gone."), daysAgo(200))
	os.MkdirAll(filepath.Join(claude, "skills", "no-file-here"), 0o755)
	put(t, filepath.Join(claude, "settings.json"), `{"enabledPlugins":{"groundwork@mkt":true}}`, daysAgo(1))
	put(t, filepath.Join(claude, "plugins", "cache", "mkt", "groundwork", "0.5.2", "skills", "siteoffice-git", "SKILL.md"),
		skillBody("siteoffice-git", "Git steps."), daysAgo(200))

	r := Evaluate(env(claude, nil))
	if len(r.Skills) != 3 {
		t.Fatalf("want 3 skills (user, synced, plugin), got %d: %+v", len(r.Skills), r.Skills)
	}
	if s := byID(t, r, "graphify"); s.Source != "user" {
		t.Errorf("graphify source %q", s.Source)
	}
	if s := byID(t, r, "synced-one"); s.Source != "synced" {
		t.Errorf("synced source %q", s.Source)
	}
	if s := byID(t, r, "siteoffice-git"); s.Source != "plugin:groundwork@mkt" {
		t.Errorf("plugin source %q", s.Source)
	}
	for _, s := range r.Skills {
		if s.ID == "trashed" || s.ID == "no-file-here" || strings.Contains(s.Path, ".trash") {
			t.Errorf("a skill that is not installed shows: %+v", s)
		}
	}
}

func TestCostIsTheNameAndDescriptionLines(t *testing.T) {
	claude := t.TempDir()
	// "name: ab" is 8 bytes and "description: " plus 29 characters is 42, so 50 bytes: 13 tokens.
	userSkill(t, claude, "ab", strings.Repeat("d", 29))
	s := byID(t, Evaluate(env(claude, nil)), "ab")
	if s.DescBytes != 50 || s.EstTokens != 13 {
		t.Errorf("desc_bytes %d est_tokens %d, want 50 and 13", s.DescBytes, s.EstTokens)
	}
	if s.Capped {
		t.Error("a short listing is not capped")
	}
}

func TestCostOfAFileOverFourKiBReadsOnlyTheFrontmatter(t *testing.T) {
	claude := t.TempDir()
	p := filepath.Join(claude, "skills", "big", "SKILL.md")
	put(t, p, skillBody("big", "Short.")+strings.Repeat("body line\n", 2000), daysAgo(200))
	s := byID(t, Evaluate(env(claude, nil)), "big")
	if s.DescBytes != len("name: big")+len("description: Short.") || s.Capped {
		t.Errorf("desc_bytes %d capped %v", s.DescBytes, s.Capped)
	}
}

func TestCostOfAVeryLongDescriptionIsCappedAtFourKiB(t *testing.T) {
	claude := t.TempDir()
	userSkill(t, claude, "long", strings.Repeat("x", 6000))
	s := byID(t, Evaluate(env(claude, nil)), "long")
	if !s.Capped || s.DescBytes > 4096 || s.DescBytes < 4000 {
		t.Errorf("desc_bytes %d capped %v", s.DescBytes, s.Capped)
	}
}

func TestTheFourVerdicts(t *testing.T) {
	claude := t.TempDir()
	userSkill(t, claude, "used", "In use.")
	userSkill(t, claude, "old-call", "Idle.")
	userSkill(t, claude, "never", "Unused.")
	p := filepath.Join(claude, "skills", "fresh", "SKILL.md")
	put(t, p, skillBody("fresh", "Made this week."), daysAgo(3))
	evs := []ev{
		{"skill:used", daysAgo(2), "s1"},
		{"skill:old-call", daysAgo(90), "s2"},
	}
	r := Evaluate(env(claude, evs))
	want := map[string]string{"used": "in use", "old-call": "idle", "never": "unused", "fresh": "idle"}
	for id, v := range want {
		if got := byID(t, r, id).Verdict; got != v {
			t.Errorf("%s: verdict %q, want %q", id, got, v)
		}
	}
	if r.Store != "read" {
		t.Errorf("store %q", r.Store)
	}
	if r.ByVerdict["in use"] != 1 || r.ByVerdict["idle"] != 2 || r.ByVerdict["unused"] != 1 || r.ByVerdict["no data"] != 0 {
		t.Errorf("by_verdict %+v", r.ByVerdict)
	}
}

func TestMissingStoreGivesNoDataNeverUnused(t *testing.T) {
	claude := t.TempDir()
	userSkill(t, claude, "a", "One.")
	userSkill(t, claude, "b", "Two.")
	e := env(claude, nil)
	e.Calls, e.StoreReason = nil, "BurnMon's store was not found"
	r := Evaluate(e)
	for _, s := range r.Skills {
		if s.Verdict != "no data" {
			t.Errorf("%s reads %q, want no data", s.ID, s.Verdict)
		}
	}
	if r.Store != "BurnMon's store was not found" || r.ByVerdict["unused"] != 0 || r.ByVerdict["no data"] != 2 {
		t.Errorf("store %q by_verdict %+v", r.Store, r.ByVerdict)
	}
}

func TestAStoreThatFailsToAnswerGivesNoData(t *testing.T) {
	claude := t.TempDir()
	userSkill(t, claude, "a", "One.")
	e := env(claude, nil)
	e.Calls = func(time.Time) ([]CallTotal, error) { return nil, fmt.Errorf("database is locked") }
	r := Evaluate(e)
	if byID(t, r, "a").Verdict != "no data" || !strings.Contains(r.Store, "database is locked") {
		t.Errorf("verdict %q store %q", byID(t, r, "a").Verdict, r.Store)
	}
}

func TestTheWindowSettingChangesTheVerdicts(t *testing.T) {
	claude := t.TempDir()
	userSkill(t, claude, "mid", "Called 20 days ago.")
	evs := []ev{{"skill:mid", daysAgo(20), "s1"}}
	e := env(claude, evs)
	if v := byID(t, Evaluate(e), "mid").Verdict; v != "in use" {
		t.Errorf("30 day window: %q", v)
	}
	e.WindowDays = 10
	r := Evaluate(e)
	s := byID(t, r, "mid")
	if s.Verdict != "idle" || s.CallsWindow != 0 || s.CallsTotal != 1 || r.WindowDays != 10 {
		t.Errorf("10 day window: %+v window_days %d", s, r.WindowDays)
	}
}

func TestPluginSkillCountsBothKeyForms(t *testing.T) {
	claude := t.TempDir()
	put(t, filepath.Join(claude, "settings.json"), `{"enabledPlugins":{"groundwork@mkt":true}}`, daysAgo(1))
	put(t, filepath.Join(claude, "plugins", "cache", "mkt", "groundwork", "0.5.2", "skills", "siteoffice-git", "SKILL.md"),
		skillBody("siteoffice-git", "Git steps."), daysAgo(200))
	evs := []ev{
		{"skill:siteoffice-git", daysAgo(1), "s1"},
		{"skill:siteoffice-git", daysAgo(2), "s1"},
		{"skill:groundwork:siteoffice-git", daysAgo(3), "s1"},
		{"skill:groundwork:siteoffice-git", daysAgo(4), "s2"},
		{"skill:groundwork:siteoffice-git", daysAgo(5), "s3"},
	}
	s := byID(t, Evaluate(env(claude, evs)), "siteoffice-git")
	if s.CallsWindow != 5 || s.CallsTotal != 5 || s.Verdict != "in use" {
		t.Errorf("both key forms must add up on one row: %+v", s)
	}
}

func TestTwoSourcesWithOneNameCountTheKeyOnTheFirstRow(t *testing.T) {
	claude := t.TempDir()
	userSkill(t, claude, "dup", "User copy.")
	put(t, filepath.Join(claude, "settings.json"), `{"enabledPlugins":{"tools@mkt":true}}`, daysAgo(1))
	put(t, filepath.Join(claude, "plugins", "cache", "mkt", "tools", "1.0.0", "skills", "dup", "SKILL.md"),
		skillBody("dup", "Plugin copy."), daysAgo(200))
	r := Evaluate(env(claude, []ev{{"skill:dup", daysAgo(1), "s1"}}))
	var user, plug Skill
	for _, s := range r.Skills {
		if s.ID == "dup" && s.Source == "user" {
			user = s
		}
		if s.ID == "dup" && strings.HasPrefix(s.Source, "plugin:") {
			plug = s
		}
	}
	if user.CallsWindow != 1 || plug.CallsWindow != 0 {
		t.Errorf("the call must show once, on the user row: user %d plugin %d", user.CallsWindow, plug.CallsWindow)
	}
	// Blind check F2: both rows say the name is shared, and which one carries the count.
	if !user.SharedName || !user.CountsHere || !plug.SharedName || plug.CountsHere {
		t.Errorf("shared name flags: user %+v plugin %+v", user, plug)
	}
	userSkill(t, claude, "alone", "One copy.")
	if a := byID(t, Evaluate(env(claude, nil)), "alone"); a.SharedName || a.CountsHere {
		t.Errorf("a name with one row is not shared: %+v", a)
	}
}

// Blind check F3: the wall match reads the description, and reads the path only below the .claude folder,
// so a wall term in the home folder name does not make every skill private.
func TestWallMatchReadsTheDescriptionNotTheHomeFolder(t *testing.T) {
	claude := filepath.Join(t.TempDir(), "zebracorp-home", ".claude")
	e := env(claude, nil)
	put(t, filepath.Join(e.DataDir, "rules.json"),
		`{"rules":[{"id":"w","sentence":"A wall.","kind":"wall","wall":"one","terms":["Zebracorp"]}]}`, daysAgo(1))
	userSkill(t, claude, "graphify", "A graph.")
	userSkill(t, claude, "plain-name", "Built for Zebracorp reports.")
	r := Evaluate(e)
	if byID(t, r, "graphify").Private {
		t.Error("a term in the home folder name made a plain skill private")
	}
	b, _ := json.Marshal(r)
	if strings.Contains(strings.ToLower(string(b)), "plain-name") || strings.Contains(strings.ToLower(string(b)), "built for") {
		t.Fatalf("the private row leaked its name or description: %s", b)
	}
	privates := 0
	for _, s := range r.Skills {
		if s.Private {
			privates++
			if s.Desc != "" || s.ID != "" || s.Path != "" {
				t.Errorf("a private row shows a name, path or description: %+v", s)
			}
		}
	}
	if privates != 1 {
		t.Errorf("want one private row (the description holds the term), got %d", privates)
	}
}

func TestAtMostFiveHundredSkills(t *testing.T) {
	claude := t.TempDir()
	for i := 0; i < 510; i++ {
		userSkill(t, claude, fmt.Sprintf("s%03d", i), "Many.")
	}
	r := Evaluate(env(claude, nil))
	if len(r.Skills) != 500 || !r.Truncated || r.Count != 510 {
		t.Errorf("rows %d truncated %v count %d", len(r.Skills), r.Truncated, r.Count)
	}
	if r.ByVerdict["unused"] != 510 {
		t.Errorf("the counts keep the real total: %+v", r.ByVerdict)
	}
}

func TestAWallSkillGivesNoNameAndNoPath(t *testing.T) {
	claude := t.TempDir()
	e := env(claude, []ev{{"skill:zebracorp-report", daysAgo(1), "s1"}})
	put(t, filepath.Join(e.DataDir, "rules.json"),
		`{"rules":[{"id":"w","sentence":"A wall.","kind":"wall","wall":"one","terms":["Zebracorp"]}]}`, daysAgo(1))
	userSkill(t, claude, "zebracorp-report", "Reports for Zebracorp.")
	userSkill(t, claude, "graphify", "A graph.")
	r := Evaluate(e)
	b, _ := json.Marshal(r)
	if strings.Contains(strings.ToLower(string(b)), "zebracorp") {
		t.Fatalf("a wall term reached the output: %s", b)
	}
	var priv Skill
	for _, s := range r.Skills {
		if s.Private {
			priv = s
		}
	}
	if !priv.Private || priv.ID != "" || priv.Path != "" || priv.Wall != "one" {
		t.Fatalf("private row: %+v", priv)
	}
	if priv.EstTokens == 0 || priv.CallsWindow != 1 || priv.Verdict != "in use" {
		t.Errorf("a private row keeps its cost and use: %+v", priv)
	}
	if byID(t, r, "graphify").Private {
		t.Error("a plain skill is not private")
	}
}

func TestTotalsAndTheViewOrder(t *testing.T) {
	claude := t.TempDir()
	userSkill(t, claude, "light-unused", "x")
	userSkill(t, claude, "heavy-unused", strings.Repeat("y", 400))
	userSkill(t, claude, "idle-one", "z")
	userSkill(t, claude, "in-use-one", "w")
	evs := []ev{{"skill:idle-one", daysAgo(60), "s1"}, {"skill:in-use-one", daysAgo(1), "s1"}}
	r := Evaluate(env(claude, evs))
	var order []string
	sum := 0
	for _, s := range r.Skills {
		order = append(order, s.ID)
		sum += s.EstTokens
	}
	want := []string{"heavy-unused", "light-unused", "idle-one", "in-use-one"}
	if strings.Join(order, ",") != strings.Join(want, ",") {
		t.Errorf("order %v, want %v", order, want)
	}
	if r.TotalTokens != sum || sum == 0 {
		t.Errorf("total_tokens %d, sum of rows %d", r.TotalTokens, sum)
	}
}

func TestEmptyFolderGivesAnEmptyListNotNull(t *testing.T) {
	r := Evaluate(env(t.TempDir(), nil))
	b, _ := json.Marshal(r)
	if !strings.Contains(string(b), `"skills":[]`) || r.Count != 0 {
		t.Errorf("%s", b)
	}
}

// Run B27, turn B27.4, blind check F1: a skill that is switched off stays in the report with off set, so
// the panel can show its state and turn Enable on. A plugin skill is off when its plugin is false in
// enabledPlugins; a user skill is off when skillOverrides says "off". An off skill costs no listing.
func TestSwitchedOffSkillsStayInTheReportWithOffSet(t *testing.T) {
	claude := t.TempDir()
	userSkill(t, claude, "graphify", "A graph.")
	userSkill(t, claude, "quiet", "Switched off by override.")
	put(t, filepath.Join(claude, "settings.json"),
		`{"skillOverrides":{"quiet":"off"},"enabledPlugins":{"groundwork@mkt":false,"tools@mkt":true}}`, daysAgo(1))
	put(t, filepath.Join(claude, "plugins", "cache", "mkt", "groundwork", "0.5.2", "skills", "siteoffice-git", "SKILL.md"),
		skillBody("siteoffice-git", "Git steps."), daysAgo(200))
	put(t, filepath.Join(claude, "plugins", "cache", "mkt", "tools", "1.0.0", "skills", "hammer", "SKILL.md"),
		skillBody("hammer", "Hits."), daysAgo(200))

	r := Evaluate(env(claude, nil))
	if len(r.Skills) != 4 {
		t.Fatalf("want 4 skills (two on, two off), got %d: %+v", len(r.Skills), r.Skills)
	}
	for id, want := range map[string]bool{"graphify": false, "hammer": false, "quiet": true, "siteoffice-git": true} {
		if got := byID(t, r, id).Off; got != want {
			t.Errorf("%s off = %v, want %v", id, got, want)
		}
	}
	if s := byID(t, r, "siteoffice-git"); s.Source != "plugin:groundwork@mkt" {
		t.Errorf("a disabled plugin skill keeps its source: %q", s.Source)
	}
	on := byID(t, r, "graphify").EstTokens + byID(t, r, "hammer").EstTokens
	if r.TotalTokens != on {
		t.Errorf("total tokens %d must hold only the skills that are on (%d)", r.TotalTokens, on)
	}
	b, _ := json.Marshal(byID(t, r, "graphify"))
	if strings.Contains(string(b), `"off"`) {
		t.Errorf("an on skill writes no off field: %s", b)
	}
}
