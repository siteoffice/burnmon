package zndsettings

// These tests check the DATA of the mod (rules.json, tokens, layout, recipe,
// catalog row) and the SOURCE of main.js. No JavaScript is executed: no runner
// is started or installed (rule A-L6). herdr-app check renders the mod; the
// sprint report says so.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"burnmon/internal/catalog"
	"burnmon/internal/settings"
)

const root = "../../.."

type rules struct {
	Schema        int               `json:"schema"`
	ShowArgv      []string          `json:"show_argv"`
	DryRunArgv    []string          `json:"dry_run_argv"`
	ConfirmArgv   []string          `json:"confirm_argv"`
	StdoutLimit   int               `json:"stdout_limit"`
	ExitText      map[string]string `json:"exit_text"`
	StripTitle    string            `json:"strip_title"`
	EmptyStrip    string            `json:"empty_strip"`
	NoFileLine    string            `json:"no_file_line"`
	SecondLine    string            `json:"second_file_line"`
	InactiveLine  string            `json:"inactive_line"`
	InvalidLine   string            `json:"invalid_line"`
	NoZndText     string            `json:"no_znd_text"`
	BadJSONText   string            `json:"bad_json_text"`
	OversizeText  string            `json:"oversize_text"`
	RowPx         int               `json:"row_px"`
	StripRows     int               `json:"strip_rows"`
	GearLabel     string            `json:"gear_label"`
	ViewerModName string            `json:"viewer_mod"`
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

// show_argv: the page builds znd settings show --json.
func TestShowArgv(t *testing.T) {
	r := loadRules(t)
	if got := strings.Join(r.ShowArgv, " "); got != "settings show --json" {
		t.Errorf("show argv = %q", got)
	}
	src := readFile(t, "main.js")
	if !strings.Contains(src, "this.rules.show_argv") {
		t.Error("main.js does not run the show argv from rules.json")
	}
}

// set_argv: a value button builds the dry run, and Confirm builds the same with --yes.
func TestSetArgv(t *testing.T) {
	r := loadRules(t)
	gate, mode := "gate_without_snapshot", "foreman_read"
	kv := map[string]string{"key": gate, "value": mode}
	if got := strings.Join(fillAll(r.DryRunArgv, kv), " "); got != "settings set gate_without_snapshot foreman_read --dry-run" {
		t.Errorf("dry run argv = %q", got)
	}
	if got := strings.Join(fillAll(r.ConfirmArgv, kv), " "); got != "settings set gate_without_snapshot foreman_read --yes" {
		t.Errorf("confirm argv = %q", got)
	}
	src := readFile(t, "main.js")
	for _, need := range []string{"this.rules.dry_run_argv", "this.rules.confirm_argv"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	// Both argv are known to znd's own table: the key and values name real settings.
	if s, ok := settings.Find(kv["key"]); !ok || !s.Allowed(kv["value"]) {
		t.Error("the sample key and value are not in internal\\settings")
	}
}

// exit_text: exit codes 0, 2, 4, 5 and 9 give the five texts of the recipe.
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
		0: "Saved",
		2: "znd refused the call (usage): why",
		4: "Value not allowed; nothing saved: why",
		5: "Refused: why",
		9: "znd failed with exit 9: why",
	}
	for code, w := range want {
		if got := text(code); got != w {
			t.Errorf("exit %d: %q, want %q", code, got, w)
		}
	}
	if r.StripTitle != "Change {title} to {label}?" || r.EmptyStrip != "Pick a value to change a setting" {
		t.Errorf("strip words = %q, %q", r.StripTitle, r.EmptyStrip)
	}
}

// inactive_line: a row with active false shows "Takes effect with skin packs" and keeps its buttons.
func TestInactiveLine(t *testing.T) {
	r := loadRules(t)
	if r.InactiveLine != "Takes effect with skin packs" {
		t.Errorf("inactive line = %q", r.InactiveLine)
	}
	if r.InvalidLine != "Not a valid value; znd uses {default}" || r.NoFileLine != "No settings file yet; defaults in use" ||
		r.SecondLine != "Second file ignored: {path}" {
		t.Errorf("head and row lines = %q, %q, %q", r.InvalidLine, r.NoFileLine, r.SecondLine)
	}
	src := readFile(t, "main.js")
	if !strings.Contains(src, "active === false") || !strings.Contains(src, "rules.inactive_line") {
		t.Error("main.js does not show the inactive line for active false")
	}
	// The value buttons of a row never read the active flag, so they stay on.
	i := strings.Index(src, "valueButton(")
	if i < 0 {
		t.Fatal("main.js has no valueButton")
	}
	body := src[i:]
	if j := strings.Index(body, "\n  }\n"); j > 0 {
		body = body[:j]
	}
	// The pressed look of rule 19 is the gpui style `.active(`; only a read of the flag counts here.
	if strings.Contains(strings.ReplaceAll(body, ".active(", ""), "active") {
		t.Error("valueButton reads active, so an inactive row would lose its buttons")
	}
}

// stdout_limit: stdout over 64 KiB gives the error state.
func TestStdoutLimit(t *testing.T) {
	r := loadRules(t)
	if r.StdoutLimit != 64*1024 {
		t.Errorf("stdout limit = %d, want 65536", r.StdoutLimit)
	}
	if r.OversizeText == "" {
		t.Error("no text for the oversize state")
	}
	src := readFile(t, "main.js")
	if !strings.Contains(src, "stdout.length > this.rules.stdout_limit") || !strings.Contains(src, "oversize_text") {
		t.Error("main.js does not check the stdout limit")
	}
}

// error states: the texts of the spec, and buttons off in every error state.
func TestErrorStates(t *testing.T) {
	r := loadRules(t)
	if r.NoZndText != "znd not found; install it from the catalog" {
		t.Errorf("no znd text = %q", r.NoZndText)
	}
	if r.BadJSONText != "znd.json is not valid JSON; fix it by hand. Nothing is written." {
		t.Errorf("bad json text = %q", r.BadJSONText)
	}
	src := readFile(t, "main.js")
	if !strings.Contains(src, "this.err") || !strings.Contains(src, "enabled = !this.err") {
		t.Error("main.js does not switch the value buttons off in an error state")
	}
}

// no_write: the mod module calls no write host call, and imports no file module.
func TestNoWrite(t *testing.T) {
	src := readFile(t, "main.js")
	for _, bad := range []string{"writeTextFile", "fs/promises", "writeFile", "appendFile", "localStorage.setItem"} {
		if strings.Contains(src, bad) {
			t.Errorf("main.js uses %q", bad)
		}
	}
}

// The only exec call sits in zndRun, and zndRun returns before it while checking() is true.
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
	if strings.Index(src[start:at], "if (checking()) return") < 0 {
		t.Fatal("zndRun does not return while checking() is true before it runs a program")
	}
}

// no_network: no mod makes a network call (A-L7). No timer and no folder watch (call C9).
func TestNoNetworkNoTimer(t *testing.T) {
	src := readFile(t, "main.js")
	for _, bad := range []string{"fetch(", "XMLHttpRequest", "WebSocket", "http://", "https://", "timer.every", "watchFolder", "setInterval"} {
		if strings.Contains(src, bad) {
			t.Errorf("main.js contains %q", bad)
		}
	}
}

// Cut text has hover text (rule 12), the mouse back button returns (rule 14),
// and a single click on the path opens znd.json in the viewer (rule 13 as changed on 2026-12-02, A14).
func TestBehaviourSource(t *testing.T) {
	src := readFile(t, "main.js")
	for _, need := range []string{".tooltip(", `on_mouse_down("back"`, `showCentre("terminals")`,
		`"pane.split"`, "rules.viewer_mod", `"escape"`, `"enter"`} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %s", need)
		}
	}
	if r := loadRules(t); r.ViewerModName != "znd-viewer" {
		t.Errorf("viewer mod = %q", r.ViewerModName)
	}
	if !strings.Contains(src, "settings show") && !strings.Contains(src, "show_argv") {
		t.Error("the page does not read through znd settings show")
	}
}

// recipe_parts: RECIPE.md has the five part names in the order of RECIPE_FORMAT.md.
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
	if !strings.Contains(recipe, "`herdr-app check") {
		t.Error("RECIPE.md lacks the fixed herdr-app check line")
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

// recipe_runs_acts: RECIPE.md holds the two fixed lines, and the catalog check passes them.
func TestRecipeRunsActs(t *testing.T) {
	recipe := readFile(t, "RECIPE.md")
	for _, line := range []string{"runs: znd settings show --json, znd settings set", "acts: yes"} {
		if !hasLine(recipe, line) {
			t.Errorf("RECIPE.md lacks the line %q", line)
		}
	}
	fails, err := catalog.Check(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range fails {
		t.Errorf("catalog check: %s", f)
	}
}

// The recipe is the section "Recipe" of the spec, word for word: its sections
// carry the spec's own sentences.
func TestRecipeWords(t *testing.T) {
	recipe := strings.Join(strings.Fields(readFile(t, "RECIPE.md")), " ") // the spec wraps some sentences
	for _, want := range []string{
		"Pick a value to change a setting",
		"Takes effect with skin packs",
		"Not a valid value; znd uses <default>",
		"No settings file yet; defaults in use",
		"Second file ignored: <path>",
		"znd.json is not valid JSON; fix it by hand. Nothing is written.",
		"# runs in: znd",
	} {
		if !strings.Contains(recipe, want) {
			t.Errorf("RECIPE.md lacks %q", want)
		}
	}
	if strings.Contains(recipe, "read only") && strings.Contains(recipe, "This panel is read only") {
		t.Error("the recipe must not call the panel read only, because it acts")
	}
}

var themeNames = map[string]bool{
	"background": true, "canvas": true, "chrome": true, "surface": true, "popover": true, "raised": true,
	"hover": true, "selected": true, "border": true, "input": true, "foreground": true, "muted": true,
	"dim": true, "accent": true, "accent_foreground": true, "solid": true, "solid_foreground": true,
	"selection": true, "working": true, "blocked": true, "done": true, "idle": true, "unknown": true,
}

// Every token name main.js asks for exists in the token file, and no colour value is in the mod.
func TestTokens(t *testing.T) {
	var tf struct {
		Tokens map[string]string `json:"tokens"`
	}
	if err := json.Unmarshal([]byte(readFile(t, root+"/herdr-app/tokens/znd.json")), &tf); err != nil {
		t.Fatal(err)
	}
	for name, theme := range tf.Tokens {
		if !themeNames[theme] {
			t.Errorf("token %q maps to %q, not a theme colour name", name, theme)
		}
	}
	src := readFile(t, "main.js")
	used := 0
	for _, m := range regexp.MustCompile(`tok\("([a-z_]+)"\)`).FindAllStringSubmatch(src, -1) {
		used++
		if _, ok := tf.Tokens[m[1]]; !ok {
			t.Errorf("main.js asks for token %q, which the token file lacks", m[1])
		}
	}
	if used == 0 {
		t.Error("no tok(\"name\") call found")
	}
	if regexp.MustCompile(`#[0-9a-fA-F]{6}`).MatchString(src) {
		t.Error("main.js holds a colour value; colours come from the token file only")
	}
}

type node struct {
	ID       string            `json:"id"`
	Type     string            `json:"type"`
	Active   string            `json:"active"`
	Content  map[string]any    `json:"content"`
	Children []node            `json:"children"`
	Props    map[string]string `json:"-"`
}

func walk(n node, f func(node)) {
	f(n)
	for _, c := range n.Children {
		walk(c, f)
	}
}

// The layout has a stack child settings that shows this mod, and the dock
// button of next-move selects it.
func TestLayoutAndDock(t *testing.T) {
	var n node
	if err := json.Unmarshal([]byte(readFile(t, root+"/herdr-app/layouts/groundwork.json")), &n); err != nil {
		t.Fatal(err)
	}
	byID := map[string]node{}
	walk(n, func(x node) { byID[x.ID] = x })
	if m := byID["settings"].Content["mod"]; m != "znd-settings" {
		t.Errorf("settings block names mod %v, want znd-settings", m)
	}
	found := false
	for _, c := range byID["centre"].Children {
		if c.ID == "settings" {
			found = true
		}
	}
	if !found {
		t.Error("the centre stack has no child settings")
	}
	if byID["centre"].Active != "terminals" {
		t.Errorf("centre starts on %q, want terminals", byID["centre"].Active)
	}
	nm := readFile(t, "../next-move/main.js")
	if !strings.Contains(nm, `showCentre("settings")`) || !strings.Contains(nm, `"dock-settings"`) {
		t.Error("the dock of next-move has no button that shows the settings child")
	}
	if r := loadRules(t); r.GearLabel == "" {
		t.Error("rules.json has no gear_label")
	}
	// The Views list does not list the page: the catalog row has no view field.
	var rows []map[string]any
	if err := json.Unmarshal([]byte(readFile(t, root+"/herdr-app/catalog.json")), &rows); err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		if row["id"] == "znd-settings" {
			if _, has := row["view"]; has {
				t.Error("the znd-settings row has a view field, so the Views list would show it")
			}
		}
	}
}

// The catalog row of the spec, step 9.
func TestCatalogRow(t *testing.T) {
	var rows []struct {
		ID         string   `json:"id"`
		Kind       string   `json:"kind"`
		Needs      []string `json:"needs"`
		Does       string   `json:"does"`
		Recipe     string   `json:"recipe"`
		Recommends []struct {
			ID     string `json:"id"`
			Reason string `json:"reason"`
		} `json:"recommends"`
	}
	if err := json.Unmarshal([]byte(readFile(t, root+"/herdr-app/catalog.json")), &rows); err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		if r.ID != "znd-settings" {
			continue
		}
		if r.Kind != "mod" || strings.Join(r.Needs, ",") != "groundwork-layout,znd,znd-viewer" {
			t.Errorf("row = %+v", r)
		}
		if r.Does != "Shows ZND settings via znd; changes one in znd.json after your confirm." {
			t.Errorf("does = %q", r.Does)
		}
		if len(r.Recommends) != 1 || r.Recommends[0].ID != "next-move" || r.Recommends[0].Reason != "Uses the gate answer setting when you answer a spec gate" {
			t.Errorf("recommends = %+v", r.Recommends)
		}
		if r.Recipe != "herdr-app/mods/znd-settings/RECIPE.md" {
			t.Errorf("recipe = %q", r.Recipe)
		}
		return
	}
	t.Fatal("catalog has no row znd-settings")
}

// The mod folder is one Herdr can load, and every file is pure ASCII.
func TestModFolder(t *testing.T) {
	var m map[string]any
	if err := json.Unmarshal([]byte(readFile(t, "mod.json")), &m); err != nil {
		t.Fatalf("mod.json: %v", err)
	}
	if !strings.Contains(readFile(t, "main.js"), "export default class") {
		t.Error("main.js has no default exported View class")
	}
	for _, f := range []string{"mod.json", "main.js", "rules.json", "RECIPE.md", "doc.go", "mod_test.go"} {
		for i, c := range []byte(readFile(t, f)) {
			if c > 127 {
				t.Errorf("%s has a non-ASCII byte at %d", f, i)
				break
			}
		}
	}
}

// B3.4 repairs. These read data and source: no JavaScript runs (rule A-L6).

type ageUnit struct {
	Min  int    `json:"min"`
	Div  int    `json:"div"`
	Unit string `json:"unit"`
}

// F2: rule 17, hours under two days, then days. Same walk as fmtAge in main.js.
func TestAgeRule17(t *testing.T) {
	var f struct {
		Units         []ageUnit `json:"age_units"`
		Recede        string    `json:"recede_group"`
		SnippetPrefix []string  `json:"strip_snippet_prefixes"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &f); err != nil {
		t.Fatal(err)
	}
	age := func(s int) string {
		for _, u := range f.Units {
			if s >= u.Min {
				return strconv.Itoa(s/u.Div) + " " + u.Unit
			}
		}
		return strconv.Itoa(s) + " s"
	}
	for in, want := range map[int]string{59: "59 s", 60: "1 min", 3600: "1 h", 86400: "24 h", 129600: "36 h", 172799: "47 h", 172800: "2 d"} {
		if got := age(in); got != want {
			t.Errorf("age %d s = %q, want %q", in, got, want)
		}
	}
}

// F1: an invalid value keeps every value button on, so it can be set back to the default.
func TestInvalidKeepsButtonsOn(t *testing.T) {
	src := readFile(t, "main.js")
	if !strings.Contains(src, "setting.valid !== false && v.value === current") {
		t.Error("valueButton marks a current value even when the row is invalid")
	}
}

// F3: the confirm strip shows the lines of the snippet that name the change.
func TestStripShowsChangeLines(t *testing.T) {
	var f struct {
		Prefixes []string `json:"strip_snippet_prefixes"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &f); err != nil {
		t.Fatal(err)
	}
	if strings.Join(f.Prefixes, "|") != "# change:|# expect:" {
		t.Errorf("strip_snippet_prefixes = %q", f.Prefixes)
	}
	src := readFile(t, "main.js")
	for _, need := range []string{"strip_snippet_prefixes", "snippetLines(", `String(text || "").split("\n").map((l) => l.trim()).filter((l) => prefixes`} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %s", need)
		}
	}
	if strings.Contains(src, `s.phase === "dry-running" || s.phase === "running" ? "Working" : s.text`) {
		t.Error("the strip still puts the whole snippet in one truncated line")
	}
}

// F4: rule 8. The row with a pending change leads; Theme rows recede.
func TestOneFocus(t *testing.T) {
	var f struct {
		Recede string `json:"recede_group"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &f); err != nil {
		t.Fatal(err)
	}
	if f.Recede != "Theme" {
		t.Errorf("recede_group = %q", f.Recede)
	}
	src := readFile(t, "main.js")
	for _, need := range []string{"pendingKey", "recede_group"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %s", need)
		}
	}
}

// F7: the strip does not say "Refused: refused: ...".
func TestNoDoubleRefused(t *testing.T) {
	src := readFile(t, "main.js")
	if !strings.Contains(src, `replace(/^refused:\s*/i, "")`) {
		t.Error("exitText does not drop the leading refused: of stderr")
	}
}

// F8: a refresh asked while another runs is run again, not skipped.
func TestRefreshNotSkipped(t *testing.T) {
	src := readFile(t, "main.js")
	if !strings.Contains(src, "this.again = true") || !strings.Contains(src, "while (this.again)") {
		t.Error("refresh drops a request made while busy")
	}
}

// F11: the next-move recipe names the Settings dock button.
func TestNextMoveRecipeNamesSettings(t *testing.T) {
	if !strings.Contains(readFile(t, "../next-move/RECIPE.md"), "Settings button") {
		t.Error("next-move RECIPE.md does not name the Settings dock button")
	}
}
