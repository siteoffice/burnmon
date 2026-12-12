package statewords

// Run B39, design views work: the full view layout v2 and the views Waits, Run, Review and Git. The mods run their
// pure functions in node; the drawing is checked by source because gpui-kit needs Herdr.

import (
	"encoding/json"
	"strings"
	"testing"
)

func modJS(t *testing.T, mod string, names ...string) []string {
	out := []string{modRules(t, mod)}
	for _, n := range names {
		out = append(out, modFunc(t, mod, n))
	}
	return out
}

func runJSFuncs(t *testing.T, names ...string) []string {
	return modJS(t, "run", append([]string{"fill", "fmtAge", "lastPart", "rowState"}, names...)...)
}

// The Foreman output of run B35 (shape measured in the B35 worktree, quick_job.py list): specs with state and
// evidence, projects with allowed, last_project and the old ready alias.
const foremanFixture = `({
  source: "Foreman at C:\\hub", runner: "on",
  specs: [
    { path: "C:\\s\\a.md", title: "Kettle spec", project: "kettle", age: 600, state: "not built" },
    { path: "C:\\s\\b.md", title: "Lamp spec", project: "lamp", age: 90, state: "not built" },
    { path: "C:\\s\\c.md", title: "Old spec", project: "kettle", age: 9000, state: "built", evidence: "merged in pull request 12" }
  ],
  ready: [{ path: "C:\\s\\a.md", title: "Kettle spec", project: "kettle", age: 600 }, { path: "C:\\s\\b.md", title: "Lamp spec", project: "lamp", age: 90 }],
  flows: [],
  projects: [{ name: "kettle", allowed: true, reason: "" }, { name: "secret", allowed: false, reason: "refused" }, { name: "lamp", allowed: true, reason: "" }],
  last_project: "lamp"
})`

func TestFirstSelectionIsTheSameInEveryViewMod(t *testing.T) {
	for _, m := range []string{"run", "git", "next-move"} {
		var o struct {
			Keep, Drop, Empty, None string
		}
		js := []string{modFunc(t, m, "firstSelection")}
		nodeJSON(t, js, `({ Keep: firstSelection(["a","b"], "b"), Drop: firstSelection(["a","b"], "z"), Empty: firstSelection([], "z"), None: firstSelection(["a"], "") })`, &o)
		if o.Keep != "b" || o.Drop != "a" || o.Empty != "" || o.None != "a" {
			t.Errorf("%s: %+v", m, o)
		}
	}
}

func TestWaitsAreOldestFirst(t *testing.T) {
	var ids []string
	nodeJSON(t, []string{modFunc(t, "next-move", "orderWaits")},
		`orderWaits([{id:"b",age_seconds:60},{id:"a",age_seconds:900},{id:"c",age_seconds:60},{id:"d"}]).map((i) => i.id)`, &ids)
	if strings.Join(ids, ",") != "a,b,c,d" {
		t.Errorf("order %v", ids)
	}
}

type runRows struct {
	NotBuilt []struct{ Word, Title, Key string }
	Built    []struct{ Word, Title, Evidence string }
}

func TestRunListsOnlyWhatIsNotBuiltAndTheBuiltFilter(t *testing.T) {
	var o runRows
	nodeJSON(t, runJSFuncs(t, "rowsOf"), `(() => { const l = rowsOf(rules, `+foremanFixture+`, 1000, 1000); return { NotBuilt: l.ready, Built: l.built }; })()`, &o)
	if len(o.NotBuilt) != 2 || o.NotBuilt[0].Word != "not built" || o.NotBuilt[0].Title != "Kettle spec" {
		t.Errorf("not built rows %+v", o.NotBuilt)
	}
	if len(o.Built) != 1 || o.Built[0].Word != "built" || o.Built[0].Evidence != "merged in pull request 12" {
		t.Errorf("built rows %+v", o.Built)
	}
}

func TestRunFallsBackOnReadyAndStillSaysNotBuilt(t *testing.T) {
	var o runRows
	nodeJSON(t, runJSFuncs(t, "rowsOf"), `(() => { const l = rowsOf(rules, { ready: [{ path: "C:\\x.md", title: "X", project: "p", age: 5 }], flows: [] }, 0, 0); return { NotBuilt: l.ready, Built: l.built }; })()`, &o)
	if len(o.NotBuilt) != 1 || o.NotBuilt[0].Word != "not built" || len(o.Built) != 0 {
		t.Errorf("fallback %+v", o)
	}
}

func TestRunChipsListOnlyAllowedProjectsAndDefaultToLastProject(t *testing.T) {
	var o struct {
		Names []string
		Def   string
		Odd   string
		Old   []string
	}
	nodeJSON(t, runJSFuncs(t, "projectsOf", "defaultProject"), `(() => {
  const d = `+foremanFixture+`;
  const names = projectsOf(rules, "secret", d);
  const odd = defaultProject(rules, names, { projects: d.projects, last_project: "secret" });
  return { Names: names, Def: defaultProject(rules, names, d), Odd: odd, Old: projectsOf(rules, "a b", { ready: [{ project: "p1" }], flows: [] }) };
})()`, &o)
	if strings.Join(o.Names, ",") != "kettle,lamp" {
		t.Errorf("chips %v: a refused project must never show, even as the space name", o.Names)
	}
	if o.Def != "lamp" {
		t.Errorf("default chip %q, want last_project lamp", o.Def)
	}
	if o.Odd != "kettle" {
		t.Errorf("a refused last_project must give the first allowed chip, got %q", o.Odd)
	}
	if strings.Join(o.Old, ",") != "p1" {
		t.Errorf("without a projects key the old rule holds: %v", o.Old)
	}
}

func TestRunDetailNamesEvidenceOfABuiltSpec(t *testing.T) {
	var labels []string
	nodeJSON(t, runJSFuncs(t, "rowsOf", "detailRows", "fmtExact", "pad2"), `(() => {
  const l = rowsOf(rules, `+foremanFixture+`, 0, 0);
  return detailRows(rules, l.built[0], `+foremanFixture+`, null, 0).map((r) => r[0]);
})()`, &labels)
	if !strings.Contains(strings.Join(labels, ","), "EVIDENCE") {
		t.Errorf("labels %v", labels)
	}
}

func TestRunWordsSayNotBuiltAndNeverReady(t *testing.T) {
	var r struct {
		StateWords  map[string]string `json:"state_words"`
		StateTokens map[string]string `json:"state_tokens"`
		Words       map[string]string `json:"words"`
	}
	if err := json.Unmarshal(appFile(t, "mods/run/rules.json"), &r); err != nil {
		t.Fatal(err)
	}
	if _, ok := r.StateWords["ready"]; ok {
		t.Error("state_words still has ready")
	}
	for _, k := range []string{"not built", "built"} {
		if r.StateWords[k] != k || r.StateTokens[k] != "state_idle" {
			t.Errorf("state %q: word %q token %q", k, r.StateWords[k], r.StateTokens[k])
		}
	}
	if r.Words["empty"] != "Every approved spec is built" {
		t.Errorf("empty %q", r.Words["empty"])
	}
	if !strings.HasPrefix(r.Words["head_ready"], "NOT BUILT") {
		t.Errorf("head %q", r.Words["head_ready"])
	}
	if !strings.Contains(r.Words["line_counts"], "{ready} not built") {
		t.Errorf("count line %q", r.Words["line_counts"])
	}
	if r.Words["built_chip"] != "Built" {
		t.Errorf("filter chip %q", r.Words["built_chip"])
	}
}

func TestEveryViewHasItsTitleAndEmptySentence(t *testing.T) {
	want := map[string]map[string]string{
		"run":       {"title": "Run", "empty": "Every approved spec is built"},
		"next-move": {"title": "Waits", "empty_banner": "Nothing waits on you"},
		"git":       {"title": "Git", "no_repos": "No repo in this unit", "review_title": "Review", "review_empty": "No open changes"},
	}
	for m, kv := range want {
		var r struct {
			Words map[string]string `json:"words"`
			Top   map[string]any    `json:"-"`
		}
		b := appFile(t, "mods/"+m+"/rules.json")
		if err := json.Unmarshal(b, &r); err != nil {
			t.Fatal(err)
		}
		var top map[string]any
		_ = json.Unmarshal(b, &top)
		for k, v := range kv {
			got, _ := r.Words[k]
			if s, ok := top[k].(string); ok {
				got = s
			}
			if got != v {
				t.Errorf("%s %s = %q, want %q", m, k, got, v)
			}
		}
	}
}

func TestEveryViewModHasTheFiveStateWords(t *testing.T) {
	for _, m := range []string{"run", "git", "next-move"} {
		var r struct {
			ViewWords map[string]string `json:"view_words"`
		}
		if err := json.Unmarshal(appFile(t, "mods/"+m+"/rules.json"), &r); err != nil {
			t.Fatal(err)
		}
		for _, k := range []string{"loading", "partial", "error", "error_todo", "empty"} {
			if strings.TrimSpace(r.ViewWords[k]) == "" {
				t.Errorf("%s view_words lacks %s", m, k)
			}
		}
		if !strings.Contains(r.ViewWords["loading"], "{source}") {
			t.Errorf("%s loading must name its source: %q", m, r.ViewWords["loading"])
		}
	}
}

func TestListColumnIs232300And360AtTheThreeWidths(t *testing.T) {
	tf := string(appFile(t, "tokens/znd.json"))
	var parsed struct {
		Layout any `json:"layout"`
	}
	if err := json.Unmarshal([]byte(tf), &parsed); err != nil {
		t.Fatal(err)
	}
	lay, _ := json.Marshal(parsed.Layout)
	for _, m := range []string{"run", "git", "next-move"} {
		var px []float64
		nodeJSON(t, []string{modFunc(t, m, "listColumnPx")}, `[1152, 1536, 1920].map((w) => listColumnPx(`+string(lay)+`, w))`, &px)
		if len(px) != 3 || px[0] != 232 || px[1] != 300 || px[2] != 360 {
			t.Errorf("%s: %v", m, px)
		}
	}
}

// Layout v2: the body row holds the list column at listPx and the detail with the rest; the list never hides.
func TestFullLayoutKeepsTheListAtEveryWidth(t *testing.T) {
	for _, m := range []string{"run", "git", "next-move"} {
		fn := modFunc(t, m, "fullLayout")
		for _, need := range []string{".w(parts.listPx).flex_none()", `"-detail").flex_1().min_w(0)`, `"-body").flex_1().min_h(0)`, "moreBelow(parts.listScroll"} {
			if !strings.Contains(fn, need) {
				t.Errorf("%s fullLayout lacks %s", m, need)
			}
		}
		for _, bad := range []string{".hidden()", "display_none"} {
			if strings.Contains(fn, bad) {
				t.Errorf("%s fullLayout hides something: %s", m, bad)
			}
		}
	}
}

func between(src, a, b string) string {
	i := strings.Index(src, a)
	if i < 0 {
		return ""
	}
	j := strings.Index(src[i:], b)
	if j < 0 {
		return ""
	}
	return src[i : i+j]
}

func inOrder(t *testing.T, name, body string, marks ...string) {
	t.Helper()
	last := -1
	for _, m := range marks {
		i := strings.Index(body, m)
		if i < 0 {
			t.Errorf("%s: head row lacks %s", name, m)
			return
		}
		if i < last {
			t.Errorf("%s: %s is out of order in the head row", name, m)
		}
		last = i
	}
}

// Head row: Back at the far left, the title, the source and its age, Refresh.
func TestHeadRowOrderBackTitleSourceRefresh(t *testing.T) {
	run := modSource(t, "run")
	inOrder(t, "run", between(run, "    const head = [\n", "];\n    const list"), `"run-back"`, "w.title", "line.text", `"run-refresh"`)
	git := modSource(t, "git")
	inOrder(t, "git", between(git, "const head = [", "];\n    let rows"), `"git-back"`, "w.title", "tooltip(count)", `"git-refresh"`)
	inOrder(t, "review", between(git, "const busy = !!rv && rv.loading;", "if (!doc) return frame"), `"review-back"`, "w.review_title", "headText", "source", `"review-refresh"`)
	nm := modSource(t, "next-move")
	inOrder(t, "waits", between(nm, "const count = this.countLine();", "return fullLayout(ui, r.grid, {\n      id: \"waits\""), `"back"`, "r.words.title", "tooltip(count)", `"waits-refresh"`)
}

func TestListTitlesUseTheCondensedFont(t *testing.T) {
	for _, m := range []string{"run", "git", "next-move"} {
		if !strings.Contains(modSource(t, m), "font_cond") {
			t.Errorf("%s never draws font_cond", m)
		}
	}
	if !strings.Contains(between(modSource(t, "run"), "  listRow(row, cx) {", "  // renderFull"), "this.cond(") {
		t.Error("run list titles are not condensed")
	}
	if !strings.Contains(between(modSource(t, "git"), "  renderRow(repo) {", "  // renderDetail"), "this.cond(") {
		t.Error("git list titles are not condensed")
	}
	if !strings.Contains(between(modSource(t, "next-move"), "  renderWaits(cx) {", "  renderWaitDetail"), "textCond(") {
		t.Error("waits list titles are not condensed")
	}
}

func TestEveryViewSelectsAFirstRowSoTheDetailNeverSaysNoneSelected(t *testing.T) {
	run := modSource(t, "run")
	if !strings.Contains(between(run, "  render(cx) {", "  renderNoTokens"), "firstSelection(") {
		t.Error("run does not pick a first selection")
	}
	git := modSource(t, "git")
	if !strings.Contains(between(git, "  renderFull(cx) {", "  renderReview(cx) {"), "firstSelection(") {
		t.Error("git does not pick the first repo")
	}
	if !strings.Contains(between(git, "  renderReview(cx) {", "  renderReviewEmpty"), "firstSelection(") {
		t.Error("review does not pick a first file")
	}
	nm := modSource(t, "next-move")
	if !strings.Contains(between(nm, "  renderWaits(cx) {", "  renderWaitDetail"), "firstSelection(") {
		t.Error("waits does not pick the oldest wait")
	}
	if !strings.Contains(between(nm, "  renderWaits(cx) {", "  renderWaitDetail"), "orderWaits(") {
		t.Error("waits are not ordered oldest first")
	}
}

func TestGitFootHoldsTheFiveButtonsAtOneWidth(t *testing.T) {
	var r struct {
		Recipes []string          `json:"recipes"`
		Labels  map[string]string `json:"recipe_labels"`
	}
	if err := json.Unmarshal(appFile(t, "mods/git/rules.json"), &r); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, k := range r.Recipes {
		got = append(got, r.Labels[k])
	}
	if strings.Join(got, ",") != "Save,Share,Land,Tag,Sync" {
		t.Errorf("foot buttons %v", got)
	}
	src := modSource(t, "git")
	strip := between(src, "  renderStrip(repo, cx) {", "  renderForm(repo, s, cx) {")
	if !strings.Contains(strip, "this.footButtons(repo)") || !strings.Contains(between(src, "  footButtons(repo) {", "  renderStrip(repo, cx) {"), "for (const recipe of r.recipes)") {
		t.Error("the five recipe buttons are not in the foot strip")
	}
	if strings.Contains(between(src, "  renderDetail(repo, st) {", "  // footButtons:"), "for (const recipe of r.recipes)") {
		t.Error("the recipe buttons are still in the detail")
	}
}

func TestReviewFootHasOpenReviewAndLand(t *testing.T) {
	var r struct {
		Words map[string]string `json:"words"`
	}
	if err := json.Unmarshal(appFile(t, "mods/git/rules.json"), &r); err != nil {
		t.Fatal(err)
	}
	if r.Words["open_review"] != "Open review" {
		t.Errorf("open_review %q", r.Words["open_review"])
	}
}

func TestCompactCellsOfTheFourViewsAreNotCut(t *testing.T) {
	run := between(modSource(t, "run"), "  renderCompact(cx, lists) {", "  // listRow")
	for _, need := range []string{".w(72).flex_none()", "fmtAge(r, row.age)"} {
		if !strings.Contains(run, need) {
			t.Errorf("run compact lacks %s", need)
		}
	}
	if strings.Contains(between(run, "card.child(h_flex()", "});"), ".w(72).flex_none().truncate()") {
		t.Error("run compact cuts the state word")
	}
}

// Run B39.4 repairs of the blind check findings.

// With every spec built and no flow, the list still draws the Built chip, so the built rows can be shown.
func TestRunEmptySentenceDoesNotHideTheBuiltFilter(t *testing.T) {
	full := between(modSource(t, "run"), "  renderFull(cx, lists) {", "  // footRows")
	if !strings.Contains(full, "else if (note && !lists.built.length)") {
		t.Error("the empty sentence still comes before the Built chip when built rows exist")
	}
}

// A list row keeps the state word and the age whole in a 232 px column: only the title gives way.
func TestListRowsKeepStateWordAndTimeInTheNarrowColumn(t *testing.T) {
	run := between(modSource(t, "run"), "  listRow(row, cx) {", "  // renderFull")
	if strings.Contains(run, "row.project") || strings.Contains(run, ".w(110)") {
		t.Error("run list row still carries the project cell (the detail names the project)")
	}
	if !strings.Contains(run, ".w(72).flex_none()") || !strings.Contains(run, ".w(52).flex_none()") {
		t.Error("run list row word and age are not fixed")
	}
	nm := between(modSource(t, "next-move"), "  renderWaits(cx) {", "    let list;")
	for _, bad := range []string{".w(120)", ".w(140)", ".w(60)", ".truncate().when(true, (el) => textMono(el, this.rules.style, 12, this.tok(\"text_muted\"))).tooltip(this.wordFor(item))"} {
		if strings.Contains(nm, bad) {
			t.Errorf("waits row still has %s", bad)
		}
	}
	if !strings.Contains(nm, "div().flex_none().when(true, (el) => textMono(el, this.rules.style, 12, this.tok(\"text_muted\"))).tooltip(this.wordFor(item))") {
		t.Error("waits kind word is not flex_none")
	}
	if !strings.Contains(nm, "item.project") || !strings.Contains(nm, "textCond(") {
		t.Error("waits row lost the unit or the condensed title")
	}
	git := between(modSource(t, "git"), "  renderRow(repo) {", "  // renderDetail")
	for _, bad := range []string{".w(150)", ".w(110)", "repo.next", "branch"} {
		if strings.Contains(git, bad) {
			t.Errorf("git row still has %s", bad)
		}
	}
	for _, need := range []string{".flex_1().min_w(0).truncate()", "ab", "flex_none()"} {
		if !strings.Contains(git, need) {
			t.Errorf("git row lacks %s", need)
		}
	}
	if strings.Contains(between(modSource(t, "git"), "  renderColumns() {", "  // renderRow"), "cell(c[1], 110)") {
		t.Error("git column head still has the branch column")
	}
}

// The Waits head carries the age of the last read next to the source.
func TestWaitsCountLineCarriesTheAgeOfTheRead(t *testing.T) {
	src := modSource(t, "next-move")
	body := between(src, "  countLine() {", "  // renderWaits:")
	if !strings.Contains(body, "readAtMs") || !strings.Contains(body, "fmtAge(") {
		t.Error("countLine has no age of the last read")
	}
	if !strings.Contains(src, "loaded: true, readAtMs:") && !strings.Contains(src, "readAtMs = now") {
		t.Error("the read never records its time")
	}
}

// The error state is drawn with its words, not only loading.
func TestViewsDrawTheErrorWords(t *testing.T) {
	if !strings.Contains(between(modSource(t, "run"), "  renderFull(cx, lists) {", "  // footRows"), "view_words.error") {
		t.Error("run full view never draws view_words.error")
	}
	if !strings.Contains(between(modSource(t, "next-move"), "  renderWaits(cx) {", "    const ui ="), "view_words.error") {
		t.Error("waits never draws view_words.error")
	}
}
