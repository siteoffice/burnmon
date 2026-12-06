package station

// Run A2, turn N2.3: the inspector in the dock, selection, Open terminal, the answer
// path of next-move, the Views entry, the catalog row, the layout blocks and the dock
// button. Like mod_test.go these tests read the DATA (rules.json, layout, catalog) and
// the SOURCE of main.js; no JavaScript runs (no runner on main, A-L6). The question
// lookup, the verdict rule and the source line are small Go models that read the same
// rules.json as the mod, so a changed word or pattern fails here first.

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"burnmon/internal/catalog"
)

type waitItem struct {
	ID, Kind, Title, Detail, Project string
}

type inspectorRules struct {
	GateIDPattern   string            `json:"gate_id_pattern"`
	QuestionKinds   []string          `json:"question_kinds"`
	AgentviewPrefix string            `json:"agentview_prefix"`
	StaleFactor     float64           `json:"stale_factor"`
	PollMS          int               `json:"poll_ms"`
	WaitsMinMS      int               `json:"waits_min_interval_ms"`
	DryRunArgv      []string          `json:"dry_run_argv"`
	ConfirmArgv     []string          `json:"confirm_argv"`
	WaitsArgv       []string          `json:"waits_argv"`
	OpenCommands    []string          `json:"open_commands"`
	SourceWords     map[string]string `json:"source_words"`
	Words           map[string]string `json:"words"`
	Reads           []string          `json:"reads"`
	Runs            []string          `json:"runs"`
	Commands        []string          `json:"commands"`
	InspectorRowPx  int               `json:"inspector_row_px"`
	InspectorHeight int               `json:"inspector_height_px"`
	Verdicts        []struct {
		ID    string `json:"id"`
		Label string `json:"label"`
		Title string `json:"title"`
	} `json:"verdicts"`
}

func loadInspector(t *testing.T) inspectorRules {
	t.Helper()
	var r inspectorRules
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatalf("rules.json: %v", err)
	}
	return r
}

// pickQuestion is the Go model of the mod's question lookup (spec scope 4): the entry
// whose id is agentview:pid:<pid>, else the first entry of this project whose kind is a
// gate or a session wait, else nothing (the mod then shows words.no_match).
func pickQuestion(r inspectorRules, items []waitItem, pid, project string) *waitItem {
	for i := range items {
		if items[i].ID == r.AgentviewPrefix+pid {
			return &items[i]
		}
	}
	for i := range items {
		if items[i].Project != project {
			continue
		}
		for _, k := range r.QuestionKinds {
			if items[i].Kind == k {
				return &items[i]
			}
		}
	}
	return nil
}

func TestInspectorRulesData(t *testing.T) {
	r := loadInspector(t)
	if r.GateIDPattern != "^gate:[^:]+:spec$" || r.AgentviewPrefix != "agentview:pid:" {
		t.Errorf("gate_id_pattern %q or agentview_prefix %q is not the next-move form", r.GateIDPattern, r.AgentviewPrefix)
	}
	if strings.Join(r.QuestionKinds, ",") != "gate,session" {
		t.Errorf("question_kinds = %v, want gate, session (spec scope 4)", r.QuestionKinds)
	}
	if len(r.Verdicts) != 2 || r.Verdicts[0].Label != "Approve" || r.Verdicts[1].Label != "Send back" {
		t.Errorf("verdicts = %+v, want Approve and Send back", r.Verdicts)
	}
	if strings.Join(r.DryRunArgv, " ") != "answer {id} {verdict} --dry-run" || strings.Join(r.ConfirmArgv, " ") != "answer {id} {verdict} --yes" {
		t.Errorf("answer argv = %v / %v, want the next-move dry run and --yes", r.DryRunArgv, r.ConfirmArgv)
	}
	if strings.Join(r.WaitsArgv, " ") != "waits --json" || r.WaitsMinMS != 15000 {
		t.Errorf("waits argv %v or spacing %d ms, want waits --json at 15000 ms", r.WaitsArgv, r.WaitsMinMS)
	}
	if strings.Join(r.OpenCommands, ",") != "space.select,tab.select,pane.focus" {
		t.Errorf("open_commands = %v, want space.select, tab.select, pane.focus in that order", r.OpenCommands)
	}
	want := map[string]string{
		"snapshot": "from BurnMon Dev's snapshot",
		"foreman":  "from Foreman, BurnMon closed",
		"none":     "no list: start BurnMon Dev, or set foreman_root in burnmon.json",
	}
	for k, v := range want {
		if r.SourceWords[k] != v {
			t.Errorf("source_words.%s = %q, want %q (spec scope 6)", k, r.SourceWords[k], v)
		}
	}
	for k, v := range map[string]string{"no_match": "This agent needs you in its terminal.", "select_hint": "Select a desk", "open_terminal": "Open terminal", "back": "Back"} {
		if r.Words[k] != v {
			t.Errorf("words.%s = %q, want %q", k, r.Words[k], v)
		}
	}
	if r.InspectorRowPx <= 0 || r.InspectorHeight <= 0 {
		t.Error("rules.json lacks inspector_row_px or inspector_height_px")
	}
}

func TestQuestionLookupPidThenProjectThenFallback(t *testing.T) {
	r := loadInspector(t)
	items := []waitItem{
		{"gate:f1:spec", "gate", "Spec gate A", "d1", "burnmon"},
		{"agentview:pid:77", "prompt", "Permission prompt", "d2", "burnmon"},
		{"x:1", "sprint", "Sprint waits", "d3", "burnmon"},
		{"s:1", "session", "Session waits", "d4", "groundwork"},
	}
	if got := pickQuestion(r, items, "77", "groundwork"); got == nil || got.ID != "agentview:pid:77" {
		t.Errorf("pid 77 gave %+v, want the agentview item (pid beats project)", got)
	}
	if got := pickQuestion(r, items, "5", "burnmon"); got == nil || got.ID != "gate:f1:spec" {
		t.Errorf("project burnmon gave %+v, want the first gate item", got)
	}
	if got := pickQuestion(r, items, "5", "groundwork"); got == nil || got.ID != "s:1" {
		t.Errorf("project groundwork gave %+v, want its session wait", got)
	}
	if got := pickQuestion(r, items, "5", "elsewhere"); got != nil {
		t.Errorf("no match gave %+v, want nil so the fallback line shows", got)
	}
	// A sprint item of the project is not a question kind: with no gate it is skipped.
	if got := pickQuestion(r, items[2:3], "5", "burnmon"); got != nil {
		t.Errorf("a sprint item answered a desk: %+v", got)
	}
	src := readFile(t, "main.js")
	for _, need := range []string{"function pickQuestion(", "rules.agentview_prefix", "rules.question_kinds", "rules.words.no_match"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
}

// Approve and Send back show only on a gate id of the spec form; every other item gets
// Open terminal as its primary button.
func TestVerdictsOnlyOnSpecGateIDs(t *testing.T) {
	r := loadInspector(t)
	re := regexp.MustCompile(r.GateIDPattern)
	for id, want := range map[string]bool{
		"gate:flow1:spec":   true,
		"gate:flow1:ship":   false,
		"gate:a:b:spec":     false,
		"agentview:pid:77":  false,
		"session:abc":       false,
		"gate:flow1:spec2x": false,
	} {
		if got := re.MatchString(id); got != want {
			t.Errorf("id %q spec gate = %v, want %v", id, got, want)
		}
	}
	src := readFile(t, "main.js")
	for _, need := range []string{"isSpecGate(", "rules.gate_id_pattern", "rules.verdicts", "pressVerdict(", "confirm(", "cancel(", "rules.dry_run_argv", "rules.confirm_argv"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
}

// The source line names where the question text came from (rule 20), by the same stale
// rule as next-move: older than stale_factor ticks sends the mod to znd waits --json.
func TestSourceLinePerDataState(t *testing.T) {
	r := loadInspector(t)
	pick := func(snapAgeSec, tick float64, ok bool) string {
		if !ok {
			return "waits"
		}
		if snapAgeSec > r.StaleFactor*tick {
			return "waits"
		}
		return "snapshot"
	}
	if r.StaleFactor != 3 {
		t.Errorf("stale_factor = %v, want 3 (BurnMon's own IsStale rule)", r.StaleFactor)
	}
	if pick(5, 3, true) != "snapshot" || pick(10, 3, true) != "waits" || pick(0, 0, false) != "waits" {
		t.Error("the stale model is wrong")
	}
	src := readFile(t, "main.js")
	for _, need := range []string{"function pickSource(", "rules.stale_factor", "rules.source_words.snapshot", "rules.source_words.foreman", "rules.source_words.none", "snapshot.json", "watchFolder(", "rules.waits_min_interval_ms"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
}

// Open terminal runs the three Herdr commands in order with the right ids (R4 measured
// that pane.focus with a terminal address focuses it).
func TestOpenTerminalRunsThreeCommandsInOrder(t *testing.T) {
	src := readFile(t, "main.js")
	at := strings.Index(src, "openTerminal(a) {")
	if at < 0 {
		t.Fatal("main.js has no openTerminal")
	}
	body := src[at:]
	if end := strings.Index(body, "\n  }\n"); end > 0 {
		body = body[:end]
	}
	space := strings.Index(body, `run("space.select", { id: a.space })`)
	tab := strings.Index(body, `run("tab.select", { id: a.tab })`)
	pane := strings.Index(body, `run("pane.focus", { terminal: a.address })`)
	if space < 0 || tab < 0 || pane < 0 {
		t.Fatalf("openTerminal lacks one of the three run calls (space %d, tab %d, pane %d)", space, tab, pane)
	}
	if !(space < tab && tab < pane) {
		t.Errorf("run order is wrong: space %d, tab %d, pane %d", space, tab, pane)
	}
}

func TestSelectionAndInspectorView(t *testing.T) {
	src := readFile(t, "main.js")
	for _, need := range []string{
		"props()", `"inspector"`, "renderInspector(", "renderFloor(", "SEL_SLOT", "setShared(SEL_SLOT", "shared(SEL_SLOT",
		".on_click(", "selectDesk(", "terminals()", "pid",
	} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	if !herdrImports(src, "props") || !herdrImports(src, "shared") || !herdrImports(src, "setShared") || !herdrImports(src, "run") || !herdrImports(src, "exec") {
		t.Error("main.js does not import props, shared, setShared, run and exec from herdr")
	}
	if !strings.Contains(src, "const given = props() || initProps || {};") {
		t.Error("init does not read the layout props through props() (B4: init's argument carried none)")
	}
	// The inspector shows the counts and the hint when nothing is selected.
	for _, need := range []string{"rules.words.select_hint", "countLine("} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q for the empty inspector", need)
		}
	}
}

func herdrImports(src, name string) bool {
	for _, l := range strings.Split(src, "\n") {
		if strings.HasPrefix(l, "import {") && strings.Contains(l, `from "herdr"`) {
			return strings.Contains(l, " "+name+",") || strings.Contains(l, " "+name+" }")
		}
	}
	return false
}

// Back keeps the selection (it never writes the selection slot), the mouse back button
// acts in the zone and in the window, Esc clears the strip, and Tab then Enter selects.
func TestBackEscAndKeyboard(t *testing.T) {
	src := readFile(t, "main.js")
	for _, need := range []string{
		`.on_mouse_down("back"`, `.on_window_mouse_up("back"`, `this.button("back"`, `layout.select`, `"terminals"`,
		`"escape"`, `"enter"`, "track_focus(", "fhPool",
	} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	at := strings.Index(src, "goBack() {")
	if at < 0 {
		t.Fatal("main.js has no goBack")
	}
	body := src[at:]
	if end := strings.Index(body, "\n  }\n"); end > 0 {
		body = body[:end]
	}
	if strings.Contains(body, "SEL_SLOT") {
		t.Error("goBack touches the selection slot: Back must keep the selection")
	}
}

// Rule 19: every button has the five looks, and an off button names its reason.
func TestButtonsHaveFiveLooks(t *testing.T) {
	src := readFile(t, "main.js")
	at := strings.Index(src, "  button(")
	if at < 0 {
		t.Fatal("main.js has no button helper")
	}
	body := src[at:]
	if end := strings.Index(body, "\n  }\n"); end > 0 {
		body = body[:end]
	}
	for _, need := range []string{".hover(", ".active(", ".focus(", "border_2()", ".tooltip(offTip)", "track_focus("} {
		if !strings.Contains(body, need) {
			t.Errorf("button lacks %q (rule 19)", need)
		}
	}
}

// The mod starts a program in one place only, and not while herdr-app check loads it.
func TestExecOnlyInZndRunAndNotWhileChecking(t *testing.T) {
	src := readFile(t, "main.js")
	if n := strings.Count(src, "exec("); n != 1 {
		t.Fatalf("main.js has %d exec( calls, want 1", n)
	}
	start := strings.Index(src, "function zndRun")
	at := strings.Index(src, "exec(")
	if start < 0 || at < start || !strings.Contains(src[start:at], "if (checking()) return") {
		t.Error("the exec call is not inside zndRun behind checking()")
	}
	if !strings.Contains(src[start:], `exec("znd"`) {
		t.Error("zndRun does not run znd by its bare name")
	}
}

// rules.json lists only the reads, runs and commands the spec's permission delta names.
func TestRulesListOnlyTheSpecPermissions(t *testing.T) {
	r := loadInspector(t)
	// Chain A3, SC.4: the Theme picker adds the one acting call znd settings set scene.
	if strings.Join(r.Runs, ",") != "znd waits --json,znd answer,znd settings set scene,znd settings set skin,znd settings show --json" {
		t.Errorf("runs = %v, want the SC.4 and SK.2 runs", r.Runs)
	}
	if strings.Join(r.Commands, ",") != "space.select,tab.select,pane.focus,pane.split,layout.select,app.theme" {
		t.Errorf("commands = %v, want the five of the spec permissions and app.theme (SK.2)", r.Commands)
	}
	if strings.Join(r.Reads, ",") != "%USERPROFILE%/.burnmon/snapshot.json,herdr-app/catalog.json,herdr-app/tokens/znd.json" {
		t.Errorf("reads = %v", r.Reads)
	}
	src := readFile(t, "main.js")
	for _, m := range regexp.MustCompile(`run\("([a-z]+\.[a-z]+)"`).FindAllStringSubmatch(src, -1) {
		ok := false
		for _, c := range r.Commands {
			if c == m[1] {
				ok = true
			}
		}
		if !ok {
			t.Errorf("main.js runs the Herdr command %s, which rules.json does not list", m[1])
		}
	}
}

type lnode struct {
	ID       string         `json:"id"`
	Type     string         `json:"type"`
	Active   string         `json:"active"`
	Size     map[string]int `json:"size"`
	Content  map[string]any `json:"content"`
	Children []lnode        `json:"children"`
}

func walkLayout(n lnode, f func(lnode, string)) {
	var rec func(x lnode, parent string)
	rec = func(x lnode, parent string) {
		f(x, parent)
		for _, c := range x.Children {
			rec(c, x.ID)
		}
	}
	rec(n, "")
}

// The layout: a station block in the centre stack after the shipped children, and the
// inspector as a fixed-size block of the dock column above the Views list (A3).
func TestLayoutHasStationAndInspector(t *testing.T) {
	var n lnode
	if err := json.Unmarshal([]byte(readFile(t, root+"/herdr-app/layouts/groundwork.json")), &n); err != nil {
		t.Fatal(err)
	}
	byID := map[string]lnode{}
	parent := map[string]string{}
	walkLayout(n, func(x lnode, p string) {
		if _, dup := byID[x.ID]; dup {
			t.Errorf("id %q is not unique", x.ID)
		}
		byID[x.ID] = x
		parent[x.ID] = p
	})
	st := byID["station"]
	props, _ := st.Content["props"].(map[string]any)
	if st.Content["mod"] != "station" || props["view"] != "floor" || parent["station"] != "centre" {
		t.Errorf("station block = %+v, want mod station, view floor, inside centre", st)
	}
	centre := byID["centre"]
	if centre.Active != "terminals" || centre.Children[0].ID != "terminals" || centre.Children[1].ID != "waits" {
		t.Errorf("centre must start on terminals and keep terminals, waits first: %+v", centre)
	}
	in := byID["inspector"]
	ip, _ := in.Content["props"].(map[string]any)
	if in.Content["mod"] != "station" || ip["view"] != "inspector" || parent["inspector"] != "dock" {
		t.Errorf("inspector block = %+v, want mod station, view inspector, inside dock", in)
	}
	r := loadInspector(t)
	if in.Size["px"] != r.InspectorHeight {
		t.Errorf("inspector size %d px, rules inspector_height_px %d: one number", in.Size["px"], r.InspectorHeight)
	}
	dock := byID["dock"]
	if len(dock.Children) != 3 || dock.Children[0].ID != "inspector" || dock.Children[1].ID != "views" || dock.Children[2].ID != "dock-buttons" {
		t.Errorf("dock children = %+v, want inspector, views, dock-buttons", dock.Children)
	}
	shipped := map[int]bool{268: true, 46: true, 69: true, 42: true, 368: true, 28: true}
	if shipped[in.Size["px"]] {
		t.Errorf("inspector size %d is a size Herdr's own layout uses (A-L8)", in.Size["px"])
	}
}

// The catalog row: kind mod, view station, needs the layout, recommends BurnMon Dev,
// and the catalog check passes with acts: yes next to znd answer.
func TestCatalogStationRow(t *testing.T) {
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
		Recipe     string   `json:"recipe"`
		View       string   `json:"view"`
		Recommends []struct {
			ID     string `json:"id"`
			Reason string `json:"reason"`
		} `json:"recommends"`
		Source struct {
			Repo   string `json:"repo"`
			Folder string `json:"folder"`
		} `json:"source"`
	}
	if err := json.Unmarshal([]byte(readFile(t, root+"/herdr-app/catalog.json")), &rows); err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		if r.ID != "station" {
			continue
		}
		if r.Kind != "mod" || r.View != "station" || r.Recipe != "herdr-app/mods/station/RECIPE.md" || r.Source.Folder != "herdr-app/mods/station" {
			t.Errorf("station row = %+v", r)
		}
		if strings.Join(r.Needs, ",") != "groundwork-layout" {
			t.Errorf("station needs %v, want groundwork-layout (spec scope 1)", r.Needs)
		}
		if len(r.Recommends) != 1 || r.Recommends[0].ID != "burnmon-dev" || r.Recommends[0].Reason != "Writes the snapshot that carries the question text" {
			t.Errorf("station recommends %+v", r.Recommends)
		}
		return
	}
	t.Fatal("the catalog has no row station")
}

// The dock button "Station" is the first of the dock buttons row, and it shows the
// station child of the centre stack.
func TestDockButtonStationFirst(t *testing.T) {
	nm := readFile(t, "../next-move/main.js")
	at := strings.Index(nm, "renderDock(cx) {")
	if at < 0 {
		t.Fatal("next-move has no renderDock")
	}
	dock := nm[at:]
	if end := strings.Index(dock, "\n  }\n"); end > 0 {
		dock = dock[:end]
	}
	st := strings.Index(dock, `"dock-station"`)
	tm := strings.Index(dock, `"dock-terminals"`)
	if st < 0 || tm < 0 || st > tm {
		t.Fatalf("dock-station (%d) must come before dock-terminals (%d)", st, tm)
	}
	if !strings.Contains(dock, `this.showCentre("station")`) {
		t.Error(`the Station dock button does not call showCentre("station")`)
	}
}
