package modrender

// Run B44, item (c): Open on a wait that has an agent and no file focuses the agent's terminal. The cases run
// next-move in the render harness with recorded run() calls.

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"burnmon/internal/testexec"
)

type actCase struct {
	View   string            `json:"view"`
	State  string            `json:"state"`
	Shared map[string]string `json:"shared,omitempty"`
	Act    string            `json:"act"`
	Live   bool              `json:"live,omitempty"`
	Fx     string            `json:"fx,omitempty"`
}

type actResult struct {
	Marks  int             `json:"marks"`
	Error  string          `json:"error"`
	Result json.RawMessage `json:"result"`
	Calls  []struct {
		Name string         `json:"name"`
		Args map[string]any `json:"args"`
	} `json:"calls"`
}

// runAct renders one view of one mod, then runs the JavaScript of act against the live instance and returns its result.
func runAct(t *testing.T, mod string, c actCase) actResult {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	home := appHome(t)
	driver, _ := filepath.Abs(filepath.Join("testdata", "driver.js"))
	fixtures, _ := filepath.Abs(filepath.Join("testdata", "fixtures.json"))
	if _, err := os.Stat(driver); err != nil {
		t.Fatal(err)
	}
	cj, _ := json.Marshal([]actCase{c})
	out, err := testexec.Command(node, driver, home, mod, string(cj), fixtures).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, out)
	}
	var r actResult
	line := strings.TrimSpace(string(out))
	if err := json.Unmarshal([]byte(line), &r); err != nil {
		t.Fatalf("not a result line: %s", line)
	}
	if r.Error != "" {
		t.Fatalf("%s: %s", mod, r.Error)
	}
	return r
}

const openPrefix = `await new Promise((r) => setTimeout(r, 30));
const items = inst.state.items;
const pick = (id) => items.find((i) => i.id === id) || { id: id, kind: "session", title: "x" };
`

func callNames(r actResult) []string {
	var out []string
	for _, c := range r.Calls {
		s := c.Name
		for _, k := range []string{"id", "terminal", "mod"} {
			if v, ok := c.Args[k].(string); ok {
				s += " " + k + "=" + v
			}
		}
		out = append(out, s)
	}
	return out
}

func TestOpenOfAnAgentWaitFocusesItsTerminal(t *testing.T) {
	r := runAct(t, "next-move", actCase{View: "panel", State: "full", Live: true, Shared: map[string]string{"znd.panel": "waits"}, Act: openPrefix + `
const it = pick("agentview:pid:4200");
const openable = inst.openable(it);
inst.openItem(it);
return { openable: openable, n: items.length };`})
	var res struct {
		Openable bool `json:"openable"`
		N        int  `json:"n"`
	}
	if err := json.Unmarshal(r.Result, &res); err != nil {
		t.Fatal(err)
	}
	if res.N != 2 {
		t.Fatalf("the fixture waits were not read: %d items", res.N)
	}
	if !res.Openable {
		t.Error("an agent wait with a terminal is not openable")
	}
	got := strings.Join(callNames(r), " | ")
	for _, want := range []string{"space.select id=s1", "tab.select id=t2", "pane.focus terminal=s1/t2/p2"} {
		if !strings.Contains(got, want) {
			t.Errorf("calls %q lack %q", got, want)
		}
	}
}

func TestOpenOfASessionWaitFindsTheAgentOfItsProject(t *testing.T) {
	r := runAct(t, "next-move", actCase{View: "panel", State: "full", Live: true, Shared: map[string]string{"znd.panel": "waits"}, Act: openPrefix + `
const it = { id: "session:anthropic:abc", kind: "session", title: "waits", project: "project-a" };
const openable = inst.openable(it);
inst.openItem(it);
return { openable: openable };`})
	got := strings.Join(callNames(r), " | ")
	if !strings.Contains(got, "pane.focus terminal=s1/t2/p2") {
		t.Errorf("a session wait whose project names a space did not focus a terminal: %q", got)
	}
}

func TestOpenOfAWaitWithNoAgentAndNoFileIsOff(t *testing.T) {
	r := runAct(t, "next-move", actCase{View: "panel", State: "full", Live: true, Shared: map[string]string{"znd.panel": "waits"}, Act: openPrefix + `
const it = { id: "agentview:pid:99999", kind: "prompt", title: "x", project: "nowhere" };
const openable = inst.openable(it);
inst.openItem(it);
return { openable: openable };`})
	var res struct {
		Openable bool `json:"openable"`
	}
	_ = json.Unmarshal(r.Result, &res)
	if res.Openable || len(r.Calls) != 0 {
		t.Errorf("openable=%v calls=%v, want off and no call", res.Openable, callNames(r))
	}
}

func TestOpenOfAWaitWithAFileStillOpensTheViewer(t *testing.T) {
	r := runAct(t, "next-move", actCase{View: "panel", State: "full", Live: true, Shared: map[string]string{"znd.panel": "waits"}, Act: openPrefix + `
const it = { id: "gate:x", kind: "gate", title: "x", spec_path: "C:/fixture/spec.md" };
const openable = inst.openable(it);
inst.openItem(it);
return { openable: openable };`})
	got := strings.Join(callNames(r), " | ")
	if !strings.Contains(got, "pane.split mod=znd-viewer") {
		t.Errorf("a wait with a file did not open the viewer: %q", got)
	}
}

// Item (d): exactly one rail entry is lit, the one whose view is open.
func TestExactlyOneRailEntryIsLit(t *testing.T) {
	r := runAct(t, "next-move", actCase{View: "rail", State: "full", Act: `
const out = {};
for (const view of ["terminals", "burn", "world", "themes", "settings"]) {
  for (const panel of ["waits", "burn", "pass", "files"]) {
    const lit = inst.rules.rail.filter((e) => e.id !== "divider" && inst.railLit(e, panel, view)).map((e) => e.id);
    out[view + "/" + panel] = lit;
  }
}
return out;`})
	var res map[string][]string
	if err := json.Unmarshal(r.Result, &res); err != nil {
		t.Fatal(err)
	}
	for k, lit := range res {
		if len(lit) != 1 {
			t.Errorf("%s: lit entries %v, want exactly one", k, lit)
		}
	}
	if got := res["world/pass"]; len(got) == 1 && got[0] != "world" {
		t.Errorf("World open with Pass in the dock lights %v, want world", got)
	}
	if got := res["themes/pass"]; len(got) == 1 && got[0] != "theme" {
		t.Errorf("Theme open lights %v, want theme", got)
	}
}

// Item (e): the Review full view lists the open pull requests of the compact panel while it reads the detail.
func TestReviewFullViewListsOpenPullRequestsWhileItReadsTheDetail(t *testing.T) {
	r := runAct(t, "git", actCase{View: "review", State: "full", Live: true, Shared: map[string]string{"znd.view": "review"}, Act: `
await new Promise((r) => setTimeout(r, 80));
host.renderIds();
await new Promise((r) => setTimeout(r, 80));
host.renderIds();
await new Promise((r) => setTimeout(r, 80));
const ids = host.renderIds();
return { ids: ids, loading: !!(inst.rv && inst.rv.loading), pick: inst.reviewPick };`})
	var res struct {
		Ids     []string `json:"ids"`
		Loading bool     `json:"loading"`
		Pick    string   `json:"pick"`
	}
	if err := json.Unmarshal(r.Result, &res); err != nil {
		t.Fatal(err)
	}
	has := func(id string) bool {
		for _, x := range res.Ids {
			if x == id {
				return true
			}
		}
		return false
	}
	if !has("review-pick-C:/fixture/repo-one|7") || !has("review-pick-C:/fixture/repo-one|9") || !has("review-pick-C:/fixture/repo-two|3") {
		t.Errorf("the open pull requests are not listed: %v", res.Ids)
	}
	if has("review-pick-C:/fixture/repo-three|1") {
		t.Errorf("a repo with no open pull request is listed: %v", res.Ids)
	}
	if res.Pick != "C:/fixture/repo-one|7" {
		t.Errorf("first row selected = %q, want the oldest pull request, repo-one 7", res.Pick)
	}
	if !res.Loading {
		t.Error("the detail of the selected repo is not read in the background")
	}
}

// Item (e), the failing look: a read of one pull request that does not end must not hide the list.
func TestReviewFullViewKeepsTheListWhileAReadIsOpen(t *testing.T) {
	r := runAct(t, "git", actCase{View: "review", State: "full", Live: true, Shared: map[string]string{"znd.view": "review", "znd.review.pr": "C:/fixture/repo-one|current"}, Act: `
host.setShared("znd.git.state", { snap: { read_at: new Date().toISOString(), repos: [] }, atMs: Date.now(), err: "", repos: [{ id: "r1", name: "repo-one", path: "C:/fixture/repo-one", github: true, prs: 2 }] });
await new Promise((r) => setTimeout(r, 60));
host.renderIds();
await new Promise((r) => setTimeout(r, 30));
return { ids: host.renderIds(), loading: !!(inst.rv && inst.rv.loading) };`})
	var res struct {
		Ids     []string `json:"ids"`
		Loading bool     `json:"loading"`
	}
	if err := json.Unmarshal(r.Result, &res); err != nil {
		t.Fatal(err)
	}
	if !res.Loading {
		t.Fatal("the fixture read is not open: the test does not hold the look it names")
	}
	if !strings.Contains(strings.Join(res.Ids, " "), "review-pick-C:/fixture/repo-one|") {
		t.Errorf("a read that has not ended hides the list: %v", res.Ids)
	}
	if r.Marks < 1 {
		t.Error("the Review view says it is reading and draws no moving mark")
	}
}

// Item (f): the value against its limit ("139.3/150") has a cell wide enough for one line.
func TestMachineValueCellFitsTheLongestValueOnOneLine(t *testing.T) {
	r := runAct(t, "machine", actCase{View: "machine", State: "full", Act: `
const cellPx = inst.constructor.__eval("valueCellPx");
const shortValue = inst.constructor.__eval("shortValue");
const checks = [
  { id: "c1", value: 139.3, threshold_critical: 150, threshold_watch: 100, verdict: "watch" },
  { id: "c2", value: 12.7, threshold_critical: 7, threshold_watch: 5, verdict: "critical" },
];
return { text: shortValue(inst.rules, checks[0]), px: cellPx(inst.rules, checks), small: cellPx(inst.rules, [checks[1]]) };`})
	var res struct {
		Text  string `json:"text"`
		Px    int    `json:"px"`
		Small int    `json:"small"`
	}
	if err := json.Unmarshal(r.Result, &res); err != nil {
		t.Fatal(err)
	}
	if res.Text != "139.3/150" {
		t.Fatalf("the fixture value reads %q", res.Text)
	}
	// Segoe UI and Consolas at 11 px draw a character about 6.6 px wide.
	if want := int(float64(len(res.Text)) * 6.6); res.Px < want {
		t.Errorf("cell %d px is narrower than %d px, the width of %q", res.Px, want, res.Text)
	}
	if res.Small < 56 {
		t.Errorf("the cell of a short value is %d px, want at least 56", res.Small)
	}
	src, err := os.ReadFile(filepath.Join(appHome(t), "mods", "machine", "main.js"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(src), "w(cell).flex_none().whitespace_nowrap()") {
		t.Error("the value cell may wrap: no whitespace_nowrap on it")
	}
}

// Item (g), mod side: an agent wait names its project in the Waits detail and the banner does not say it twice.
func TestBannerDoesNotRepeatAProjectThatIsTheTitle(t *testing.T) {
	r := runAct(t, "next-move", actCase{View: "banner", State: "full", Act: `
const bannerState = inst.constructor.__eval("bannerState");
const st = { loaded: true, err: null, slowNote: "", staleNote: "" };
const same = bannerState(inst.rules, st, { id: "agentview:pid:1", kind: "prompt", project: "alpha", title: "alpha", age_seconds: 5 }, null);
const diff = bannerState(inst.rules, st, { id: "gate:x", kind: "gate", project: "alpha", title: "spec", age_seconds: 5 }, null);
return { same: same.text, diff: diff.text };`})
	var res struct{ Same, Diff string }
	if err := json.Unmarshal(r.Result, &res); err != nil {
		t.Fatal(err)
	}
	if res.Same != "alpha" {
		t.Errorf("agent wait sentence = %q, want alpha", res.Same)
	}
	if res.Diff != "alpha asks: spec" {
		t.Errorf("gate sentence = %q, want %q", res.Diff, "alpha asks: spec")
	}
}

// Item (h): in the compact Theme panel the state word keeps its full width; the label is the part that is cut.
func TestThemeCompactRowKeepsTheStateWordWhole(t *testing.T) {
	src, err := os.ReadFile(filepath.Join(appHome(t), "mods", "station", "main.js"))
	if err != nil {
		t.Fatal(err)
	}
	i := strings.Index(string(src), "  renderSkinPanel(cx) {")
	j := strings.Index(string(src), "  countLine(list) {")
	if i < 0 || j < i {
		t.Fatal("renderSkinPanel not found")
	}
	body := string(src[i:j])
	if !strings.Contains(body, "div().flex_none().whitespace_nowrap()") {
		t.Error("the state word of a skin row may be cut: it is not flex_none with no wrap")
	}
	if strings.Contains(body, "div().w(80).flex_none().truncate()") {
		t.Error("the label of a skin row still has a fixed 80 px cell that takes the width of the word")
	}
	if !strings.Contains(body, "div().flex_1().min_w(0).truncate()") {
		t.Error("the label of a skin row is not the part that is cut")
	}
}
