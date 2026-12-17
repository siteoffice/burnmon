package nextmove

// These tests check the DATA of the mod (rules.json, tokens, layout, recipe,
// catalog rows) and the SOURCE of main.js. No JavaScript is executed: no runner
// is started or installed (rule A-L6). herdr-app check renders the mod; the
// report says so.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"burnmon/internal/catalog"
	"burnmon/internal/snapshot"
	"burnmon/internal/waits"
)

const root = "../../.."

type rules struct {
	Schema       int               `json:"schema"`
	StaleFactor  int               `json:"stale_factor"`
	PollMS       int               `json:"poll_ms"`
	GateIDPat    string            `json:"gate_id_pattern"`
	Verdicts     []verdict         `json:"verdicts"`
	DryRunArgv   []string          `json:"dry_run_argv"`
	ConfirmArgv  []string          `json:"confirm_argv"`
	WaitsArgv    []string          `json:"waits_argv"`
	ExitText     map[string]string `json:"exit_text"`
	AgeUnits     []ageUnit         `json:"age_units"`
	EmptyBanner  string            `json:"empty_banner"`
	NoListBanner string            `json:"no_list_banner"`
	NoZndText    string            `json:"no_znd_text"`
	EmptyStrip   string            `json:"empty_strip"`
}

type verdict struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Title string `json:"title"`
}

type ageUnit struct {
	Min  int64  `json:"min"`
	Div  int64  `json:"div"`
	Unit string `json:"unit"`
}

func readFile(t *testing.T, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.FromSlash(rel))
	if err != nil {
		t.Fatalf("cannot read %s: %v", rel, err)
	}
	return string(b)
}

func loadRules(t *testing.T) rules {
	t.Helper()
	var r rules
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatalf("rules.json: %v", err)
	}
	return r
}

func fill(s string, kv map[string]string) string {
	for k, v := range kv {
		s = strings.ReplaceAll(s, "{"+k+"}", v)
	}
	return s
}

func fillAll(in []string, kv map[string]string) []string {
	out := make([]string, len(in))
	for i, s := range in {
		out[i] = fill(s, kv)
	}
	return out
}

// stale_rule: with tick_seconds 20, a written_at 61 s old is stale and 59 s is
// not. The data factor must give the same answer as BurnMon's own IsStale.
func TestStaleRule(t *testing.T) {
	r := loadRules(t)
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		age   int
		stale bool
	}{{59, false}, {60, false}, {61, true}} {
		own := c.age > r.StaleFactor*20
		snap := snapshot.Snapshot{TickSeconds: 20, WrittenAt: now.Add(-time.Duration(c.age) * time.Second).Format(time.RFC3339)}
		if own != c.stale {
			t.Errorf("age %d: data rule says stale=%v, want %v", c.age, own, c.stale)
		}
		if snap.IsStale(now) != c.stale {
			t.Errorf("age %d: snapshot.IsStale = %v, want %v (the rules.json factor %d drifted from BurnMon)", c.age, snap.IsStale(now), c.stale, r.StaleFactor)
		}
	}
}

// exit_text: exit codes 0 to 5 and 9 give the seven texts of the recipe.
func TestExitText(t *testing.T) {
	r := loadRules(t)
	text := func(code int) string {
		tpl, ok := r.ExitText[strconv.Itoa(code)]
		if !ok {
			tpl = r.ExitText["other"]
		}
		return fill(tpl, map[string]string{"stderr": "why", "code": strconv.Itoa(code)})
	}
	want := map[int]string{
		0: "Recorded",
		1: "znd failed: why",
		2: "znd refused the call (usage or znd.json): why",
		3: "The gate changed; nothing recorded: why",
		4: "Verdict not valid; nothing recorded: why",
		5: "Refused: why",
		9: "znd failed with exit 9: why",
	}
	for code, w := range want {
		if got := text(code); got != w {
			t.Errorf("exit %d: %q, want %q", code, got, w)
		}
	}
	if len(r.ExitText) != 7 {
		t.Errorf("exit_text has %d entries, want the seven of the recipe", len(r.ExitText))
	}
}

// age_format: 45, 720, 18000 and 1641600 seconds give "45 s", "12 min", "5 h", "19 d".
func TestAgeFormat(t *testing.T) {
	r := loadRules(t)
	format := func(sec int64) string {
		for _, u := range r.AgeUnits {
			if sec >= u.Min {
				return strconv.FormatInt(sec/u.Div, 10) + " " + u.Unit
			}
		}
		return strconv.FormatInt(sec, 10) + " s"
	}
	for sec, want := range map[int64]string{45: "45 s", 720: "12 min", 18000: "5 h", 1641600: "19 d", 0: "0 s", 59: "59 s", 60: "1 min"} {
		if got := format(sec); got != want {
			t.Errorf("%d s: %q, want %q", sec, got, want)
		}
	}
	for i := 1; i < len(r.AgeUnits); i++ {
		if r.AgeUnits[i-1].Min <= r.AgeUnits[i].Min {
			t.Errorf("age_units must run from the largest unit down: %+v", r.AgeUnits)
		}
	}
}

// kind_words: the words in rules.json equal the one word table of BurnMon
// (internal\waits, UI rule 15), including the fallback by group.
func TestKindWords(t *testing.T) {
	var kw struct {
		Kinds    map[string]string `json:"kind_words"`
		Fallback map[string]string `json:"group_fallback"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &kw); err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{waits.KindGate, waits.KindSprint, waits.KindFailedCheck, waits.KindQuestion, waits.KindPrompt, waits.KindSession, waits.KindYourTurn} {
		want, ok := waits.KindWord(kind)
		if !ok || kw.Kinds[kind] != want {
			t.Errorf("kind %q: rules.json %q, waits.KindWord %q (ok %v)", kind, kw.Kinds[kind], want, ok)
		}
	}
	if len(kw.Kinds) != 7 {
		t.Errorf("kind_words has %d entries, want the 7 words of internal\\waits", len(kw.Kinds))
	}
	if got, want := kw.Fallback["your_turn"], waits.WordFor(waits.Item{Kind: "x", Group: waits.GroupYourTurn}); got != want {
		t.Errorf("your_turn fallback %q, want %q", got, want)
	}
	if got, want := kw.Fallback["other"], waits.WordFor(waits.Item{Kind: "x", Group: waits.GroupBlocked}); got != want {
		t.Errorf("other fallback %q, want %q", got, want)
	}
}

// buttons_spec_only: an id gate:f1:spec gets Approve and Send back. An accept
// gate, a sprint and a session get none.
func TestButtonsSpecOnly(t *testing.T) {
	r := loadRules(t)
	re := regexp.MustCompile(r.GateIDPat)
	for id, want := range map[string]bool{
		"gate:f1:spec": true, "gate:f1:G4": false, "gate:f1:accept": false,
		"sprint:s1": false, "session:claude:x": false, "gate:f1:spec:x": false, "gate::spec": false,
	} {
		if got := re.MatchString(id); got != want {
			t.Errorf("id %q: buttons=%v, want %v", id, got, want)
		}
	}
	ids := []string{}
	for _, v := range r.Verdicts {
		ids = append(ids, v.ID)
	}
	if strings.Join(ids, ",") != "approve,send-back" {
		t.Errorf("verdicts = %v, want approve and send-back only", ids)
	}
}

// dry_run_argv: Approve builds znd answer <id> approve --dry-run. Confirm
// builds the same with --yes.
func TestDryRunArgv(t *testing.T) {
	r := loadRules(t)
	kv := map[string]string{"id": "gate:f1:spec", "verdict": "approve"}
	if got := strings.Join(fillAll(r.DryRunArgv, kv), " "); got != "answer gate:f1:spec approve --dry-run" {
		t.Errorf("dry run argv = %q", got)
	}
	if got := strings.Join(fillAll(r.ConfirmArgv, kv), " "); got != "answer gate:f1:spec approve --yes" {
		t.Errorf("confirm argv = %q", got)
	}
	if got := strings.Join(r.WaitsArgv, " "); got != "waits --json" {
		t.Errorf("waits argv = %q", got)
	}
	titles := map[string]string{}
	for _, v := range r.Verdicts {
		titles[v.ID] = fill(v.Title, map[string]string{"title": "T"})
	}
	if titles["approve"] != "Record approve on T? This is a spec gate verdict." || titles["send-back"] != "Record send back on T?" {
		t.Errorf("strip titles = %v", titles)
	}
}

type catRow struct {
	ID    string `json:"id"`
	Kind  string `json:"kind"`
	Title string `json:"title"`
	View  string `json:"view"`
}

// installedViews is the Views list rule: a catalog row with a view, whose
// mod.json reads back (null for an absent file, as readTextFile gives).
func installedViews(rows []catRow, readable func(id string) bool) []catRow {
	var out []catRow
	for _, r := range rows {
		if r.View != "" && readable(r.ID) {
			out = append(out, r)
		}
	}
	return out
}

// views_installed_only: a catalog of two views and one readable mod.json gives
// one entry; the real catalog has two view rows: next-move (waits) and, since
// run B4, burn (burn).
func TestViewsInstalledOnly(t *testing.T) {
	rows := []catRow{{ID: "a", Kind: "mod", View: "a"}, {ID: "b", Kind: "mod", View: "b"}, {ID: "znd", Kind: "program"}}
	got := installedViews(rows, func(id string) bool { return id == "b" })
	if len(got) != 1 || got[0].ID != "b" {
		t.Fatalf("got %+v, want only b", got)
	}
	var real []catRow
	if err := json.Unmarshal([]byte(readFile(t, root+"/herdr-app/catalog.json")), &real); err != nil {
		t.Fatal(err)
	}
	all := installedViews(real, func(string) bool { return true })
	if len(all) != 12 || all[0].ID != "next-move" || all[0].View != "waits" || all[1].ID != "burn" || all[1].View != "burn" || all[2].ID != "git" || all[2].View != "git" || all[3].ID != "rules" || all[3].View != "rules" || all[4].ID != "skills" || all[4].View != "skills" || all[5].ID != "machine" || all[5].View != "machine" || all[6].ID != "znd-files" || all[6].View != "files" || all[7].ID != "browser" || all[7].View != "browser" || all[8].ID != "plan" || all[8].View != "plan" || all[9].ID != "hub-pass" || all[9].View != "hub-pass" || all[10].ID != "run" || all[10].View != "run" || all[11].ID != "station" || all[11].View != "station" {
		t.Fatalf("real catalog views = %+v, want next-move (waits), burn (burn), git (git), rules (rules), skills (skills), machine (machine), znd-files (files), browser (browser), plan (plan), hub-pass (hub-pass), run (run), then station (station)", all)
	}
	src := readFile(t, "main.js")
	for _, need := range []string{"/mods/", "/mod.json", "readTextFile", "c.view"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q, so it cannot apply the installed-only rule", need)
		}
	}
}

// no_write: the mod module calls no write host call, and imports no file module.
func TestNoWrite(t *testing.T) {
	for _, f := range []string{"main.js", "../znd-viewer/main.js"} {
		src := readFile(t, f)
		for _, bad := range []string{"writeTextFile", "fs/promises", "writeFile", "appendFile", "localStorage.setItem"} {
			if strings.Contains(src, bad) {
				t.Errorf("%s uses %q", f, bad)
			}
		}
	}
}

// no_run_while_checking: the only exec call sits in zndRun, and zndRun returns
// before it while checking() is true. The viewer runs no program at all.
func TestNoRunWhileChecking(t *testing.T) {
	src := readFile(t, "main.js")
	if n := strings.Count(src, "exec("); n != 1 {
		t.Fatalf("main.js has %d exec( calls, want 1", n)
	}
	start := strings.Index(src, "function zndRun")
	at := strings.Index(src, "exec(")
	if start < 0 || at < start {
		t.Fatal("the exec call is not inside function zndRun")
	}
	if g := strings.Index(src[start:at], "if (checking()) return"); g < 0 {
		t.Fatal("zndRun does not return while checking() is true before it runs a program")
	}
	if strings.Contains(readFile(t, "../znd-viewer/main.js"), "exec(") {
		t.Fatal("the viewer must run no program")
	}
}

// no_network: no mod makes a network call (A-L7).
func TestNoNetwork(t *testing.T) {
	for _, f := range []string{"main.js", "../znd-viewer/main.js"} {
		src := readFile(t, f)
		for _, bad := range []string{"fetch(", "XMLHttpRequest", "WebSocket", "http://", "https://"} {
			if strings.Contains(src, bad) {
				t.Errorf("%s contains %q", f, bad)
			}
		}
	}
}

// source_pick: a fresh snapshot is the source; a stale or missing one runs
// znd waits --json. The source names both and reads the factor from the data.
func TestSourcePick(t *testing.T) {
	src := readFile(t, "main.js")
	for _, need := range []string{"function pickSource", "stale_factor", "waits_argv", "tick_seconds", "written_at"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	if strings.Contains(src, "* 3") || strings.Contains(src, "3 *") {
		t.Error("main.js holds a number of its own for the stale rule (UI rule 16)")
	}
}

// F1 of the B2.3 check: the data tick refreshes whatever the source is, so a
// snapshot that goes stale while the mod is open is noticed. The timer body
// must not branch on state.source.
func TestTimerRefreshesEverySource(t *testing.T) {
	src := readFile(t, "main.js")
	at := strings.Index(src, "cx.timer.every(")
	if at < 0 {
		t.Fatal("main.js has no data timer")
	}
	end := strings.Index(src[at:], "\n    });")
	if end < 0 {
		t.Fatal("cannot find the end of the timer body")
	}
	body := src[at : at+end]
	if strings.Contains(body, "state.source") {
		t.Errorf("the timer body branches on state.source, so a stale snapshot is never noticed:\n%s", body)
	}
	if !strings.Contains(body, "this.refresh()") {
		t.Error("the timer body does not call refresh")
	}
}

// F2: the answer of znd waits with no list at all gives the error banner.
func TestNoListGivesErrorBanner(t *testing.T) {
	src := readFile(t, "main.js")
	if !strings.Contains(src, "no_list") {
		t.Fatal("main.js does not read the no_list field of znd waits --json")
	}
	i := strings.Index(src, "j.no_list")
	if i < 0 || !strings.Contains(src[i:i+200], "no_list_banner") {
		t.Error("a no_list answer must set the no_list_banner error")
	}
}

// F3: the count line takes its source words from rules.json, and a stale
// snapshot read through znd waits is not called Foreman.
func TestCountLineSourceWords(t *testing.T) {
	var rr struct {
		Words map[string]string `json:"source_words"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &rr); err != nil {
		t.Fatal(err)
	}
	if rr.Words["snapshot"] != "from BurnMon" || rr.Words["foreman"] != "from Foreman, BurnMon closed" {
		t.Errorf("source_words = %v", rr.Words)
	}
	if w := rr.Words["stale_snapshot"]; w == "" || strings.Contains(w, "Foreman") {
		t.Errorf("stale_snapshot word %q must exist and must not say Foreman", w)
	}
	src := readFile(t, "main.js")
	if strings.Contains(src, `"from Foreman`) || !strings.Contains(src, "source_words") {
		t.Error("main.js holds its own source words instead of reading source_words")
	}
	if !strings.Contains(src, "stale_snapshot") {
		t.Error("main.js has no stale_snapshot source")
	}
}

// F10: a cut-off text in the banner and the rows has hover text (UI rule 12).
func TestCutTextHasHover(t *testing.T) {
	src := readFile(t, "main.js")
	for _, line := range strings.Split(src, "\n") {
		if strings.Contains(line, ".truncate()") && !strings.Contains(line, ".tooltip(") {
			t.Errorf("a truncated text has no tooltip: %s", strings.TrimSpace(line))
		}
	}
}

// recipe_parts: RECIPE.md has the five part names in the order of
// RECIPE_FORMAT.md, and the two fixed lines.
func TestRecipeParts(t *testing.T) {
	recipe := readFile(t, "RECIPE.md")
	last := -1
	for _, name := range []string{"What you see", "How it behaves", "Built from", "Watch out", "Done when"} {
		i := strings.Index(recipe, name)
		if i < 0 || i < last {
			t.Fatalf("part %q missing or out of order in RECIPE.md", name)
		}
		last = i
	}
	for _, line := range []string{"runs: znd waits --json, znd answer, znd settings show --json", "acts: yes"} {
		if !hasLine(recipe, line) {
			t.Errorf("RECIPE.md lacks the line %q", line)
		}
	}
	if !strings.Contains(recipe, "`herdr-app check") {
		t.Error("RECIPE.md lacks the fixed herdr-app check line")
	}
	viewer := readFile(t, "../znd-viewer/RECIPE.md")
	for _, line := range []string{"runs: none", "acts: no"} {
		if !hasLine(viewer, line) {
			t.Errorf("viewer RECIPE.md lacks the line %q", line)
		}
	}
}

func hasLine(text, want string) bool {
	for _, l := range strings.Split(text, "\n") {
		if strings.TrimSpace(l) == want {
			return true
		}
	}
	return false
}

var themeNames = map[string]bool{
	"background": true, "canvas": true, "chrome": true, "surface": true, "popover": true, "raised": true,
	"hover": true, "selected": true, "border": true, "input": true, "foreground": true, "muted": true,
	"dim": true, "accent": true, "accent_foreground": true, "solid": true, "solid_foreground": true,
	"selection": true, "working": true, "blocked": true, "done": true, "idle": true, "unknown": true,
}

// The token file maps each name to a Herdr theme colour name, never a value,
// and every token name main.js asks for exists in it.
func TestTokens(t *testing.T) {
	var tf struct {
		Tokens map[string]string `json:"tokens"`
	}
	if err := json.Unmarshal([]byte(readFile(t, root+"/herdr-app/tokens/znd.json")), &tf); err != nil {
		t.Fatal(err)
	}
	if len(tf.Tokens) == 0 {
		t.Fatal("token file has no tokens")
	}
	for name, theme := range tf.Tokens {
		if !themeNames[theme] {
			t.Errorf("token %q maps to %q, not a theme colour name", name, theme)
		}
	}
	re := regexp.MustCompile(`tok\("([a-z_]+)"\)`)
	used := 0
	for _, f := range []string{"main.js", "../znd-viewer/main.js"} {
		for _, m := range re.FindAllStringSubmatch(readFile(t, f), -1) {
			used++
			if _, ok := tf.Tokens[m[1]]; !ok {
				t.Errorf("%s asks for token %q, which the token file lacks", f, m[1])
			}
		}
	}
	if used == 0 {
		t.Error("no tok(\"name\") call found")
	}
	for _, f := range []string{"main.js", "../znd-viewer/main.js"} {
		if regexp.MustCompile(`#[0-9a-fA-F]{6}`).MatchString(readFile(t, f)) {
			t.Errorf("%s holds a colour value; colours come from the token file only", f)
		}
	}
}

type node struct {
	ID       string          `json:"id"`
	Type     string          `json:"type"`
	Active   string          `json:"active"`
	Size     map[string]int  `json:"size"`
	Content  map[string]any  `json:"content"`
	Children []node          `json:"children"`
	Extra    map[string]any  `json:"-"`
	Raw      json.RawMessage `json:"-"`
}

func walk(n node, f func(node)) {
	f(n)
	for _, c := range n.Children {
		walk(c, f)
	}
}

// The layout has the five zones, a centre stack that starts on Terminals, a
// unique id per node, and no size that Herdr's own layout uses (A-L8).
func TestLayout(t *testing.T) {
	raw := readFile(t, root+"/herdr-app/layouts/groundwork.json")
	var n node
	if err := json.Unmarshal([]byte(raw), &n); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	byID := map[string]node{}
	walk(n, func(x node) {
		if x.ID == "" {
			t.Errorf("a node has no id: %+v", x)
		}
		if seen[x.ID] {
			t.Errorf("id %q is not unique", x.ID)
		}
		seen[x.ID] = true
		byID[x.ID] = x
	})
	for _, zone := range []string{"banner", "units", "centre", "rail", "panels", "burn-line"} {
		if !seen[zone] {
			t.Errorf("zone %q is missing", zone)
		}
	}
	centre := byID["centre"]
	if centre.Type != "stack" || centre.Active != "terminals" || len(centre.Children) < 2 {
		t.Fatalf("centre = %+v, want a stack that starts on terminals with a view child", centre)
	}
	if centre.Children[0].ID != "terminals" || centre.Children[1].ID != "settings" {
		t.Errorf("centre children = %s, %s; want terminals first, then settings", centre.Children[0].ID, centre.Children[1].ID)
	}
	if m := byID["panel-waits"].Content["mod"]; m != "next-move" {
		t.Errorf("panel-waits block names mod %v, want next-move", m)
	}
	shipped := map[int]bool{268: true, 46: true, 69: true, 42: true, 368: true, 28: true}
	walk(n, func(x node) {
		if px, ok := x.Size["px"]; ok && shipped[px] {
			t.Errorf("node %q uses size %d, which Herdr's own main layout uses", x.ID, px)
		}
	})
	if regexp.MustCompile(`#[0-9a-fA-F]{6}`).MatchString(raw) {
		t.Error("the layout holds a colour value")
	}
}

// The units rail is one block of this mod (it replaced Herdr's spaces and agents lists, DA.03),
// and a tabs strip sits above the centre stack, as in Herdr's own main layout (K4).
func TestLayoutAgentsAndTabs(t *testing.T) {
	var n node
	if err := json.Unmarshal([]byte(readFile(t, root+"/herdr-app/layouts/groundwork.json")), &n); err != nil {
		t.Fatal(err)
	}
	byID := map[string]node{}
	parent := map[string]string{}
	walk(n, func(x node) {
		byID[x.ID] = x
		for _, c := range x.Children {
			parent[c.ID] = x.ID
		}
	})
	units := byID["units"]
	if units.Type != "block" || units.Content["mod"] != "next-move" {
		t.Fatalf("units = %+v, want a block of the next-move mod", units)
	}
	tabs := byID["tabs"]
	if tabs.Content["mod"] != "tabs" || tabs.Size["px"] == 0 {
		t.Fatalf("tabs = %+v, want a block of the tabs mod with a fixed height", tabs)
	}
	work := byID[parent["tabs"]]
	if work.Type != "column" || len(work.Children) != 2 || work.Children[0].ID != "tabs" || work.Children[1].ID != "centre" {
		t.Errorf("tabs parent = %+v, want a column with tabs above centre", work)
	}
}

// The catalog rows exist, the catalog check passes, and next-move needs the
// layout, znd and the viewer.
func TestCatalogRows(t *testing.T) {
	fails, err := catalog.Check(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range fails {
		t.Errorf("catalog check: %s", f)
	}
	var rows []struct {
		ID         string   `json:"id"`
		Kind       string   `json:"kind"`
		Needs      []string `json:"needs"`
		Setup      string   `json:"setup"`
		Recommends []struct {
			ID     string `json:"id"`
			Reason string `json:"reason"`
		} `json:"recommends"`
		Does string `json:"does"`
	}
	if err := json.Unmarshal([]byte(readFile(t, root+"/herdr-app/catalog.json")), &rows); err != nil {
		t.Fatal(err)
	}
	by := map[string]int{}
	for i, r := range rows {
		by[r.ID] = i
	}
	for _, id := range []string{"groundwork-layout", "next-move", "znd-viewer"} {
		if _, ok := by[id]; !ok {
			t.Fatalf("catalog has no row %q", id)
		}
	}
	nm := rows[by["next-move"]]
	if strings.Join(nm.Needs, ",") != "groundwork-layout,znd,znd-viewer" {
		t.Errorf("next-move needs %v", nm.Needs)
	}
	if nm.Does != "Shows what waits on you; runs znd answer on a spec gate after your confirm." {
		t.Errorf("next-move does = %q", nm.Does)
	}
	if nm.Setup != "Set foreman_root in burnmon.json, so the list works with BurnMon closed." {
		t.Errorf("next-move setup = %q", nm.Setup)
	}
	if len(nm.Recommends) != 1 || nm.Recommends[0].ID != "burnmon-dev" || nm.Recommends[0].Reason != "Writes the snapshot that lists your waits" {
		t.Errorf("next-move recommends = %+v", nm.Recommends)
	}
	if d := rows[by["groundwork-layout"]].Does; d != "Lays out banner, units, terminals, dock and burn line; lists installed views." {
		t.Errorf("groundwork-layout does = %q", d)
	}
	if rows[by["groundwork-layout"]].Kind != "layout" || rows[by["znd-viewer"]].Kind != "mod" {
		t.Error("kinds are wrong")
	}
}

// Every mod file the build writes is a mod folder Herdr can load.
func TestModFolders(t *testing.T) {
	for _, d := range []string{".", "../znd-viewer"} {
		if _, err := os.Stat(filepath.Join(d, "mod.json")); err != nil {
			t.Errorf("%s has no mod.json", d)
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(readFile(t, d+"/mod.json")), &m); err != nil {
			t.Errorf("%s/mod.json: %v", d, err)
		}
		if !strings.Contains(readFile(t, d+"/main.js"), "export default class") {
			t.Errorf("%s/main.js has no default exported View class", d)
		}
	}
}

// The Views list holds more views of one row (run B11): the git row lists Review next to Git, and an entry of
// the rail with a centre view and no panel opens that view by one press and toggles back by the next.
func TestViewsListHoldsTheReviewViewOfGit(t *testing.T) {
	src := readFile(t, "main.js")
	for _, need := range []string{"Array.isArray(c.views)", `e.centre && !e.child`} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	var real []struct {
		ID    string `json:"id"`
		Views []struct {
			ID    string `json:"id"`
			Title string `json:"title"`
		} `json:"views"`
	}
	if err := json.Unmarshal([]byte(readFile(t, root+"/herdr-app/catalog.json")), &real); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, r := range real {
		if r.ID == "git" && len(r.Views) == 1 && r.Views[0].ID == "review" && r.Views[0].Title == "Review" {
			found = true
		}
	}
	if !found {
		t.Error("the git catalog row does not list the view review")
	}
}
