package burn

// Run B32 (spec 2026-12-10-herdr-burn-strip-sort.md): the foot strip puts the sessions that ask for a look
// first, then the working live ones, then the live idle ones, then the rest, each group by tokens high first.
// "+N more" names how many of the hidden rows are live. node runs the real pure functions stripRows and
// detailRows; the tests skip when node is missing.

import (
	"burnmon/internal/statewords"
	"burnmon/internal/testexec"
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
)

type stripOut struct {
	Shown []struct {
		ID     string `json:"id"`
		State  string `json:"state"`
		Tokens int64  `json:"tokens"`
		Live   bool   `json:"live"`
	} `json:"shown"`
	More string `json:"more"`
}

// runStripRows feeds sessions (the burn_units[].sessions[] shape) to detailRows and stripRows in node.
func runStripRows(t *testing.T, sessions string) stripOut {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	src := readFile(t, "main.js")
	var fns strings.Builder
	for _, sig := range []string{"function fill(", "function detailRows(", "function stripRows("} {
		fns.WriteString(topFunc(t, src, sig))
	}
	js := `const rules = JSON.parse(require("fs").readFileSync("rules.json", "utf8"));
` + fns.String() + `
const data = {units: [{project: "p", sessions: ` + sessions + `}], sessions: []};
const out = stripRows(Object.assign({}, rules, {detail_rows: 8}), detailRows(data, "p"));
console.log(JSON.stringify({shown: out.shown.map((s) => ({id: s.id, state: s.state, tokens: s.tokens, live: s.live})), more: out.more}));`
	out, err := testexec.Command(node, "-e", js).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, out)
	}
	line := strings.TrimSpace(string(out))
	if i := strings.LastIndex(line, "\n"); i >= 0 {
		line = line[i+1:]
	}
	var res stripOut
	if err := json.Unmarshal([]byte(line), &res); err != nil {
		t.Fatalf("node output %q: %v", out, err)
	}
	return res
}

func (o stripOut) ids() string {
	var ids []string
	for _, s := range o.Shown {
		ids = append(ids, s.ID)
	}
	return strings.Join(ids, ",")
}

// Ten sessions: a live idle one with 0 tokens, two ended ones with the most tokens, one that waits for a look,
// working ones, and a tie. Order: waiting, live working, live idle, rest; tokens high first inside a group;
// a tie keeps the input order.
const b32Ten = `[
  {"id":"ended-a","state":"dormant","tokens":9000},
  {"id":"ended-b","state":"dormant","tokens":8000},
  {"id":"idle-live","state":"dormant","tokens":0,"live":true},
  {"id":"work-low","state":"coding","tokens":10,"live":true},
  {"id":"work-high","state":"running","tokens":500,"live":true},
  {"id":"wait-low","state":"waiting","tokens":5,"live":true},
  {"id":"idle-big","state":"dormant","tokens":300,"live":true},
  {"id":"tie-1","state":"dormant","tokens":7,"live":true},
  {"id":"tie-2","state":"dormant","tokens":7,"live":true},
  {"id":"ended-c","state":"dormant","tokens":6000}
]`

func TestStripLiveIdleShowsInTheFirstSevenRows(t *testing.T) {
	o := runStripRows(t, b32Ten)
	if len(o.Shown) != 7 {
		t.Fatalf("shown %d rows (%s), want 7 and a more line", len(o.Shown), o.ids())
	}
	found := false
	for _, s := range o.Shown {
		if s.ID == "idle-live" {
			found = true
		}
	}
	if !found {
		t.Errorf("the live idle session with 0 tokens is hidden: %s", o.ids())
	}
}

func TestStripGroupOrderAndTokensInsideAGroup(t *testing.T) {
	o := runStripRows(t, b32Ten)
	want := "wait-low,work-high,work-low,idle-big,tie-1,tie-2,idle-live"
	if o.ids() != want {
		t.Errorf("order %s, want %s", o.ids(), want)
	}
}

func TestStripMoreLineCountsHiddenLiveRows(t *testing.T) {
	// 3 hidden rows, all ended: "+3 more" with no live count.
	o := runStripRows(t, b32Ten)
	if o.More != "3 more below" {
		t.Errorf("more = %q, want %q (the 3 hidden rows are ended)", o.More, "3 more below")
	}
	// 10 rows: 1 waiting, 8 live idle and 1 ended with the most tokens. The 3 hidden rows are 2 live and the
	// ended one, so the line counts 2 live and no ended row shows.
	var sb strings.Builder
	sb.WriteString(`[{"id":"w","state":"waiting","tokens":1,"live":true}`)
	for i := 0; i < 8; i++ {
		sb.WriteString(`,{"id":"l` + string(rune('a'+i)) + `","state":"dormant","tokens":` + string(rune('1'+i)) + `,"live":true}`)
	}
	sb.WriteString(`,{"id":"gone","state":"dormant","tokens":9999}]`)
	o = runStripRows(t, sb.String())
	if o.More != "3 more below (2 live)" {
		t.Errorf("more = %q, want %q", o.More, "3 more below (2 live)")
	}
	for _, s := range o.Shown {
		if s.ID == "gone" {
			t.Errorf("an ended session shows while live ones hide: %s", o.ids())
		}
	}
	// Eight rows or fewer: no more line, all rows shown.
	o = runStripRows(t, `[{"id":"a","state":"dormant","tokens":1},{"id":"b","state":"coding","tokens":2,"live":true}]`)
	if o.More != "" || len(o.Shown) != 2 {
		t.Errorf("two rows: shown %s, more %q", o.ids(), o.More)
	}
}

// An older BurnMon writes no burn_units[].sessions[]: flatten and detailRows build the rows from the flat
// sessions[] of the document. A collector-shape row (cost is a number) is marked live, a file-shape row is not.
// node runs flatten, detailRows and stripRows on such a document and the strip still sorts it: the waiting row
// first, the live one before the ended one that has more tokens.
func TestStripFlatFallbackKeepsWorking(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	src := readFile(t, "main.js")
	var fns strings.Builder
	for _, sig := range []string{"function fill(", "function lastFolder(", "function flatten(", "function detailRows(", "function stripRows("} {
		fns.WriteString(topFunc(t, src, sig))
	}
	js := `const rules = JSON.parse(require("fs").readFileSync("rules.json", "utf8"));
` + fns.String() + `
const doc = {burn_units: [], sessions: [
  {id: "ended", project: "C:/x/p", state: "dormant", tokens: 900, cost: {eur: 1}},
  {session_id: "live-low", project: "C:/x/p", stage: "coding", tokens: 5, cost: 0.5},
  {id: "wait", project: "C:/x/p", state: "waiting", tokens: 1, cost: {eur: 0}},
  {id: "other-unit", project: "C:/x/q", state: "coding", tokens: 99999, cost: {eur: 0}}
]};
const out = stripRows(rules, detailRows({units: [{project: "p"}], sessions: flatten(doc)}, "p"));
console.log(JSON.stringify({shown: out.shown.map((s) => ({id: s.id, state: s.state, tokens: s.tokens, live: s.live})), more: out.more}));`
	raw, err := testexec.Command(node, "-e", js).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, raw)
	}
	line := strings.TrimSpace(string(raw))
	if i := strings.LastIndex(line, "\n"); i >= 0 {
		line = line[i+1:]
	}
	var res stripOut
	if err := json.Unmarshal([]byte(line), &res); err != nil {
		t.Fatalf("node output %q: %v", raw, err)
	}
	if want := "wait,live-low,ended"; res.ids() != want {
		t.Errorf("flat fallback order %s, want %s", res.ids(), want)
	}
	if len(res.Shown) == 3 && (!res.Shown[1].Live || res.Shown[2].Live) {
		t.Errorf("live marks: collector row %v, file row %v, want true and false", res.Shown[1].Live, res.Shown[2].Live)
	}
	if res.More != "" {
		t.Errorf("more = %q, want none for 3 rows", res.More)
	}
}

func TestRenderDetailUsesStripRowsAndTheWords(t *testing.T) {
	body := b29DetailBody(t)
	if !strings.Contains(body, "stripRows(") {
		t.Error("renderDetail does not call stripRows")
	}
	if strings.Contains(body, `" more"`) || strings.Contains(body, `"+" +`) {
		t.Error("renderDetail still builds the more line from a text literal, the words belong in rules.json")
	}
}

func TestBurnWordLiveEqualsTheWordFile(t *testing.T) {
	r := loadStrip(t)
	if r.Words["live"] != statewords.BurnWords["live"] || r.Words["live"] == "" {
		t.Errorf("rules.json words.live = %q, statewords.BurnWords[live] = %q", r.Words["live"], statewords.BurnWords["live"])
	}
	for _, k := range []string{"more", "live_hidden"} {
		if r.Words[k] == "" {
			t.Errorf("rules.json words.%s is empty", k)
		}
	}
}
