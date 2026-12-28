package burn

// These tests check the DATA of the mod (rules.json, tokens, layout, recipe,
// catalog row) and the SOURCE of main.js. No JavaScript is executed: no runner
// is started or installed (rule A-L6). The decision rules (fresh file, collector
// throttle, stale word, match key, both document shapes) are checked as small Go
// models that read the same numbers from rules.json as the mod does, and the
// source tests check that main.js reads those numbers from rules.json and holds
// none of its own. herdr-app check renders the mod; the report says so.

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"burnmon/internal/catalog"
	"burnmon/internal/livecmd"
	"burnmon/internal/livecmd/livecmdtest"
	"burnmon/internal/pricing"
	"burnmon/internal/snapshot"
	"burnmon/internal/store"
)

const root = "../../.."

type rules struct {
	Schema       int `json:"schema"`
	StaleFactor  int `json:"stale_factor"`
	PollMS       int `json:"poll_ms"`
	HiddenPollMS int `json:"hidden_poll_ms"`
	Collector    struct {
		Program       string   `json:"program"`
		Argv          []string `json:"argv"`
		TimeoutMS     int      `json:"timeout_ms"`
		MinIntervalMS int      `json:"min_interval_ms"`
	} `json:"collector"`
	CaseInsensitive []string          `json:"case_insensitive_platforms"`
	AgeUnits        []ageUnit         `json:"age_units"`
	TokenUnits      []tokenUnit       `json:"token_units"`
	RowPX           int               `json:"row_px"`
	DetailRows      int               `json:"detail_rows"`
	Words           map[string]string `json:"words"`
	StateWords      map[string]string `json:"state_words"`
}

type ageUnit struct {
	Min  int64  `json:"min"`
	Div  int64  `json:"div"`
	Unit string `json:"unit"`
}

type tokenUnit struct {
	Min    float64 `json:"min"`
	Div    float64 `json:"div"`
	Suffix string  `json:"suffix"`
	Digits int     `json:"digits"`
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

// The numbers of the spec: a 5 s data timer, a 60 s read while hidden, a stale
// factor of three ticks (BurnMon's own rule), and the collector as one fixed
// program with one fixed argument list, a 40 s bound and one run per 30 s.
func TestRulesData(t *testing.T) {
	r := loadRules(t)
	if r.Schema != 1 || r.PollMS != 5000 || r.HiddenPollMS != 60000 || r.DetailRows != 40 {
		t.Errorf("rules = %+v", r)
	}
	if r.StaleFactor != snapshot.StaleAfterTicks {
		t.Errorf("stale_factor %d drifted from snapshot.StaleAfterTicks %d", r.StaleFactor, snapshot.StaleAfterTicks)
	}
	if r.Collector.Program != "znd" || strings.Join(r.Collector.Argv, " ") != "live --json" {
		t.Errorf("collector = %s %v, want znd live --json", r.Collector.Program, r.Collector.Argv)
	}
	if r.Collector.MinIntervalMS != 60000 {
		t.Errorf("collector min_interval_ms = %d, want 60000", r.Collector.MinIntervalMS)
	}
}

// collector_bound: the bound is 40000 ms (Wilco, row A17, 2026-12-01) and the
// word "collecting" is in the data and used by the source.
func TestCollectorBoundAndWord(t *testing.T) {
	r := loadRules(t)
	if r.Collector.TimeoutMS != 40000 {
		t.Fatalf("collector timeout_ms = %d, want 40000", r.Collector.TimeoutMS)
	}
	if r.Words["collecting"] != "collecting" {
		t.Fatalf("words.collecting = %q, want the word collecting", r.Words["collecting"])
	}
	src := readFile(t, "main.js")
	for _, need := range []string{"collector.timeout_ms", "words.collecting"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	if strings.Contains(src, "40000") || strings.Contains(src, "10000") {
		t.Error("main.js holds a collector bound of its own")
	}
}

// lastFolder and the case rule, as main.js reads them from rules.json.
func lastFolder(p string) string {
	p = strings.TrimRight(strings.ReplaceAll(p, `\`, "/"), "/")
	return p[strings.LastIndex(p, "/")+1:]
}

func matchKey(r rules, platform, cwd string) string {
	k := lastFolder(cwd)
	for _, p := range r.CaseInsensitive {
		if p == platform {
			return strings.ToLower(k)
		}
	}
	return k
}

// matchTerminals counts the terminals whose folder name equals each unit.
func matchTerminals(r rules, platform string, cwds, units []string) map[string]int {
	out := map[string]int{}
	for _, u := range units {
		out[u] = 0
	}
	for _, cwd := range cwds {
		k := matchKey(r, platform, cwd)
		for _, u := range units {
			if matchKey(r, platform, u) == k {
				out[u]++
			}
		}
	}
	return out
}

// match_last_name: the folders C:\a\app and D:\b\App both match the unit "app"
// on Windows, and the shared mark shows from two terminals on.
func TestMatchLastName(t *testing.T) {
	r := loadRules(t)
	got := matchTerminals(r, "windows", []string{`C:\a\app`, `D:\b\App`}, []string{"app"})
	if got["app"] != 2 {
		t.Fatalf("windows: %v, want 2 terminals on app", got)
	}
	if mac := matchTerminals(r, "macos", []string{"/a/app", "/b/App"}, []string{"app"}); mac["app"] != 1 {
		t.Fatalf("macos is case sensitive: %v, want 1", mac)
	}
	src := readFile(t, "main.js")
	for _, need := range []string{"function lastFolder", "case_insensitive_platforms", "terminals()", ".cwd"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	if strings.Contains(src, ".pid") {
		t.Error("main.js matches by process id; call C7 decided the last folder name")
	}
}

// match_none: a pane folder with no unit gives no burn.
func TestMatchNone(t *testing.T) {
	r := loadRules(t)
	got := matchTerminals(r, "windows", []string{`C:\elsewhere\other`}, []string{"app", "lib"})
	if got["app"] != 0 || got["lib"] != 0 {
		t.Fatalf("got %v, want 0 for both units", got)
	}
}

// pickFile is the data rule of the mod: the file wins while its written_at is
// within stale_factor ticks.
func fileIsFresh(r rules, tick int, ageSec float64) bool {
	return ageSec <= float64(r.StaleFactor*tick)
}

// fresh_file_wins: with a 5 s tick, a snapshot 14 s old means no collector run
// and one 16 s old means a run. The data rule gives the same answer as BurnMon's
// own IsStale.
func TestFreshFileWins(t *testing.T) {
	r := loadRules(t)
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		age   int
		fresh bool
	}{{14, true}, {15, true}, {16, false}} {
		if got := fileIsFresh(r, 5, float64(c.age)); got != c.fresh {
			t.Errorf("age %d: fresh=%v, want %v", c.age, got, c.fresh)
		}
		s := snapshot.Snapshot{TickSeconds: 5, WrittenAt: now.Add(-time.Duration(c.age) * time.Second).Format(time.RFC3339)}
		if s.IsStale(now) == c.fresh {
			t.Errorf("age %d: snapshot.IsStale disagrees with the rules.json factor", c.age)
		}
	}
	src := readFile(t, "main.js")
	for _, need := range []string{"function fileIsFresh", "stale_factor", "tick_seconds", "written_at"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	if strings.Contains(src, "* 3") || strings.Contains(src, "3 *") {
		t.Error("main.js holds a stale factor of its own (UI rule 16)")
	}
}

// mayCollect is the throttle: one run at a time, the next one min_interval after
// the last run ENDED, not after it started (Q10, run RP).
type throttle struct {
	running bool
	lastEnd int64 // ms the last run ended, 0 for never
}

func (th *throttle) may(r rules, nowMS int64) bool {
	if th.running {
		return false
	}
	return th.lastEnd == 0 || nowMS-th.lastEnd >= int64(r.Collector.MinIntervalMS)
}

func (th *throttle) start() { th.running = true }
func (th *throttle) end(nowMS int64) { th.running, th.lastEnd = false, nowMS }

// collector_throttle: a read 10 s after a run ended starts nothing. A run in
// flight blocks a second one. A run that took 40 s still waits 60 s after its
// end, so the gap between two starts is never below the interval.
func TestCollectorThrottle(t *testing.T) {
	r := loadRules(t)
	var th throttle
	t0 := int64(1_000_000)
	if !th.may(r, t0) {
		t.Fatal("the first read must start a run")
	}
	th.start()
	if th.may(r, t0+10_000) {
		t.Error("a run in flight must block a second run")
	}
	th.end(t0 + 40_000) // a slow run: 40 s
	if th.may(r, t0+50_000) {
		t.Error("10 s after the run ended no run is allowed")
	}
	if th.may(r, t0+99_999) {
		t.Error("59.999 s after the run ended no run is allowed")
	}
	if !th.may(r, t0+100_000) {
		t.Error("60 s after the run ended a run is allowed again")
	}
	src := readFile(t, "main.js")
	for _, need := range []string{"function mayCollect", "collector.min_interval_ms", "collecting", "lastEndMs"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	start := strings.Index(src, "function mayCollect")
	body := src[start : start+strings.Index(src[start:], "\n}\n")]
	if strings.Contains(body, "lastStartMs") {
		t.Error("mayCollect still times the interval from the start of the last run")
	}
}

// header is the freshness word of the header line: a result older than its
// window is never current. File data is current for stale_factor ticks, collector
// data for the collector interval (chosen by lane A, for the gate: a result of
// the collector is the newest data there is until the next allowed run).
func header(r rules, source string, tick int, ageSec float64) string {
	limit := float64(r.StaleFactor * tick)
	if source == "collector" {
		limit = float64(r.Collector.MinIntervalMS+r.Collector.TimeoutMS) / 1000
	}
	if ageSec > limit {
		return "stale, " + ageText(r, int64(ageSec))
	}
	return source + ", " + ageText(r, int64(ageSec))
}

// ageText is fmtAge of main.js: the first unit of rules.json whose min the
// seconds reach.
func ageText(r rules, sec int64) string {
	for _, u := range r.AgeUnits {
		if sec >= u.Min {
			return strconv.FormatInt(sec/u.Div, 10) + " " + u.Unit
		}
	}
	return strconv.FormatInt(sec, 10) + " s"
}

// costText is fmtCost of main.js: an unpriced model reads "no price", never 0.00
// (Wilco's verdict on run E, B4.3 F1); a figure with an unpriced part says so.
func costText(r rules, eur float64, noPrice bool) string {
	fig := r.Words["currency"] + " " + strconv.FormatFloat(eur, 'f', 2, 64)
	if !noPrice {
		return fig
	}
	if eur > 0 {
		return fig + " + " + r.Words["no_price"]
	}
	return r.Words["no_price"]
}

// stale_never_current: a result past its window is never shown without "stale".
func TestStaleNeverCurrent(t *testing.T) {
	r := loadRules(t)
	for _, c := range []struct {
		source string
		age    float64
		want   string
	}{{"file", 10, "file, 10 s"}, {"file", 16, "stale, 16 s"}, {"collector", 50, "collector, 50 s"}, {"collector", 65, "collector, 1 min"}, {"collector", 100, "collector, 1 min"}, {"collector", 101, "stale, 1 min"}, {"file", 4, "file, 4 s"}} {
		if got := header(r, c.source, 5, c.age); got != c.want {
			t.Errorf("%s at %.0f s: %q, want %q", c.source, c.age, got, c.want)
		}
	}
	src := readFile(t, "main.js")
	for _, need := range []string{"words.stale", "function headerWord"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	if r.Words["stale"] != "stale" {
		t.Errorf("words.stale = %q", r.Words["stale"])
	}
}

// row is the one shape the detail shows, from either document.
type row struct {
	Vendor, Agent, Model, State, Folder string
	Tokens                              int64
	EUR                                 float64
}

// normFile reads a session of the snapshot file (flat, state, cost object).
func normFile(s map[string]any) row {
	cost, _ := s["cost"].(map[string]any)
	eur, _ := cost["eur"].(float64)
	return row{str(s["vendor"]), str(s["agent"]), str(s["model"]), str(s["state"]), lastFolder(str(s["project"])), int64(num(s["tokens"])), eur}
}

// normLive reads a session of the collector document (live shape: stage, a
// USD number as cost). The euro figure is USD times the fx of the unit, which
// is burn_units[].cost.eur over .cost.usd, the same constant for every session.
func normLive(s map[string]any, fx float64) row {
	usd, _ := s["cost"].(float64)
	return row{str(s["vendor"]), str(s["agent"]), str(s["model"]), str(s["stage"]), lastFolder(str(s["project"])), int64(num(s["tokens"])), usd * fx}
}

func str(v any) string  { s, _ := v.(string); return s }
func num(v any) float64 { f, _ := v.(float64); return f }

// parse_both_shapes: a file document and a collector document built from the
// same sessions give equal rows (vendor, agent, model, state, folder, tokens,
// euro cost). The mod's fields exist in both shapes, so one reader serves both.
func TestParseBothShapes(t *testing.T) {
	var out bytes.Buffer
	// live looks for burnmon.json in the data folder: not the one of this laptop.
	t.Setenv("LOCALAPPDATA", t.TempDir())
	storePath := livecmdtest.Store(t)
	env := livecmd.Env{
		Now:       func() time.Time { return livecmdtest.FixedNow },
		StorePath: storePath,
		Collect:   func(*store.Store, *pricing.Config) error { return nil },
	}
	if code := livecmd.Run(&out, []string{"--json"}, env); code != 0 {
		t.Fatalf("live exit %d", code)
	}
	var coll struct {
		Sessions  []map[string]any `json:"sessions"`
		BurnUnits []struct {
			Project string `json:"project"`
			Cost    struct{ USD, EUR float64 }
		} `json:"burn_units"`
	}
	if err := json.Unmarshal(out.Bytes(), &coll); err != nil || len(coll.Sessions) == 0 {
		t.Fatalf("collector document: %v (%d sessions)", err, len(coll.Sessions))
	}
	fx := map[string]float64{}
	for _, u := range coll.BurnUnits {
		if u.Cost.USD > 0 {
			fx[u.Project] = u.Cost.EUR / u.Cost.USD
		}
	}
	got := map[string]row{}
	for _, s := range coll.Sessions {
		rw := normLive(s, fx[lastFolder(str(s["project"]))])
		got[str(s["session_id"])] = rw
	}

	// The file document, built by the code the snapshot writer calls.
	var fileDoc struct {
		Sessions []map[string]any `json:"sessions"`
	}
	built, err := livecmdtest.FileDocument(storePath, livecmdtest.FixedNow)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(built, &fileDoc); err != nil {
		t.Fatal(err)
	}
	if len(fileDoc.Sessions) != len(got) {
		t.Fatalf("file has %d sessions, collector %d", len(fileDoc.Sessions), len(got))
	}
	for _, s := range fileDoc.Sessions {
		want, ok := got[str(s["id"])]
		if !ok {
			t.Fatalf("file session %v has no collector twin", s["id"])
		}
		have := normFile(s)
		if have.Vendor != want.Vendor || have.Agent != want.Agent || have.Model != want.Model || have.State != want.State ||
			have.Folder != want.Folder || have.Tokens != want.Tokens || !near(have.EUR, want.EUR) {
			t.Errorf("session %v: file row %+v, collector row %+v", s["id"], have, want)
		}
	}
	src := readFile(t, "main.js")
	for _, need := range []string{"session_id", "stage", "subagents", "burn_units", "cost.eur"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q, so it cannot read both shapes", need)
		}
	}
}

func near(a, b float64) bool { d := a - b; return d < 1e-9 && d > -1e-9 }

// age_format: 45, 720, 18000 and 1641600 seconds give "45 s", "12 min", "5 h", "19 d".
// UI rule 17 (B4.3 F2): hours under two days, then days.
func TestAgeFormat(t *testing.T) {
	r := loadRules(t)
	for sec, want := range map[int64]string{45: "45 s", 720: "12 min", 18000: "5 h", 1641600: "19 d", 0: "0 s", 59: "59 s", 60: "1 min",
		86400: "24 h", 100000: "27 h", 172799: "47 h", 172800: "2 d"} {
		if got := ageText(r, sec); got != want {
			t.Errorf("%d s: %q, want %q", sec, got, want)
		}
	}
	for i := 1; i < len(r.AgeUnits); i++ {
		if r.AgeUnits[i-1].Min <= r.AgeUnits[i].Min {
			t.Errorf("age_units must run from the largest unit down: %+v", r.AgeUnits)
		}
	}
}

// no_price (B4.3 F1): the unit row, the detail row and the header read "no price"
// for an unpriced model; the mod carries no_price from both document shapes.
func TestNoPriceReadsNoPrice(t *testing.T) {
	r := loadRules(t)
	if r.Words["no_price"] != "no price" {
		t.Fatalf("words.no_price = %q", r.Words["no_price"])
	}
	for _, c := range []struct {
		eur     float64
		noPrice bool
		want    string
	}{{0, true, "no price"}, {0, false, "EUR 0.00"}, {1.5, false, "EUR 1.50"}, {1.5, true, "EUR 1.50 + no price"}} {
		if got := costText(r, c.eur, c.noPrice); got != c.want {
			t.Errorf("cost %.2f no_price %v: %q, want %q", c.eur, c.noPrice, got, c.want)
		}
	}
	src := readFile(t, "main.js")
	for _, need := range []string{"noPrice: !!s.no_price", "fmtCost(r, u.cost && u.cost.eur, u.no_price)", "fmtCost(r, s.eur, s.noPrice)", "words.no_price"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	if strings.Contains(src, "fmtCost(r, eur)") {
		t.Error("the header still prints its sum without the no_price case")
	}
}

// exact_time_on_hover (B4.3 F4, UI rule 17): the age cells, the header and the
// burn line show the exact local time on hover, 24 hours, from one function.
func TestExactTimeOnHover(t *testing.T) {
	src := readFile(t, "main.js")
	if !strings.Contains(src, "function fmtExact") || !strings.Contains(src, "getHours()") {
		t.Error("main.js has no local 24-hour exact time function")
	}
	if strings.Contains(src, "tooltip(u.last_activity") {
		t.Error("the unit age hover still shows the raw UTC string")
	}
	if n := strings.Count(src, "fmtExact("); n < 4 {
		t.Errorf("fmtExact is used %d times, want the function plus the unit age, the header and the burn line", n)
	}
}

// state_words (B4.3 F10, UI rule 15): the mod holds its state words in
// rules.json and the three state colour keys name stages that have a word.
func TestStateWords(t *testing.T) {
	r := loadRules(t)
	if len(r.StateWords) == 0 {
		t.Fatal("rules.json has no state_words")
	}
	for _, stage := range []string{"waiting", "dormant", "coding", "running", "thinking", "arriving", "reading", "fetching", "planning", "delegating", "compacting"} {
		if strings.TrimSpace(r.StateWords[stage]) == "" {
			t.Errorf("no state word for %q", stage)
		}
	}
	src := readFile(t, "main.js")
	if !strings.Contains(src, "stateWord(") || !strings.Contains(src, "state_words") {
		t.Error("main.js does not read state_words")
	}
}

// cost_basis (B4.3 F9): the recipe names the basis of the cost figure, so a
// difference to the Sessions list of BurnMon Dev reads as basis, not fault.
func TestRecipeNamesCostBasis(t *testing.T) {
	if !strings.Contains(readFile(t, "RECIPE.md"), "Cost basis:") {
		t.Error("RECIPE.md has no line 'Cost basis:' in Watch out")
	}
}

// token_format: the compact token count, from the data.
func TestTokenFormat(t *testing.T) {
	r := loadRules(t)
	format := func(n float64) string {
		for _, u := range r.TokenUnits {
			if n >= u.Min {
				return strconv.FormatFloat(n/u.Div, 'f', u.Digits, 64) + u.Suffix
			}
		}
		return strconv.FormatFloat(n, 'f', 0, 64)
	}
	for n, want := range map[float64]string{12: "12", 999: "999", 1500: "2K", 941000: "941K", 1100000: "1.1M", 2500000000: "2.50B"} {
		if got := format(n); got != want {
			t.Errorf("%.0f: %q, want %q", n, got, want)
		}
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

// no_run_while_checking and the fixed program: the only exec call sits in one
// function, that function returns before it while checking() is true, and the
// program and arguments come from rules.json (znd live --json), never a literal.
func TestOnlyTheFixedCollectorRuns(t *testing.T) {
	src := readFile(t, "main.js")
	if n := strings.Count(src, "exec("); n != 1 {
		t.Fatalf("main.js has %d exec( calls, want 1", n)
	}
	start := strings.Index(src, "function collectorRun")
	at := strings.Index(src, "exec(")
	if start < 0 || at < start {
		t.Fatal("the exec call is not inside function collectorRun")
	}
	if g := strings.Index(src[start:at], "if (checking()) return"); g < 0 {
		t.Fatal("collectorRun does not return while checking() is true before it runs a program")
	}
	// The program comes from rules.json only: collector.program, by bare name.
	call := src[at : at+strings.Index(src[at:], ";")]
	if !strings.Contains(call, "exec(rules.collector.program,") || !strings.Contains(call, "collector.argv") {
		t.Errorf("exec takes its program and arguments from somewhere else than rules.json: %s", call)
	}
	for _, bad := range []string{`"znd"`, `"live"`, `"--json"`, `"answer"`, `"--yes"`, `"--dry-run"`} {
		if strings.Contains(src, bad) {
			t.Errorf("main.js holds the literal %s; the program and arguments live in rules.json", bad)
		}
	}
}

// no_network: no mod makes a network call (A-L7).
func TestNoNetwork(t *testing.T) {
	src := readFile(t, "main.js")
	for _, bad := range []string{"fetch(", "XMLHttpRequest", "WebSocket", "http://", "https://"} {
		if strings.Contains(src, bad) {
			t.Errorf("main.js contains %q", bad)
		}
	}
}

// The data timer reads every poll_ms and drops to hidden_poll_ms while the
// window is hidden (row A16, MEASURED by Wilco: window()?.visible).
func TestTimerAndHiddenPoll(t *testing.T) {
	src := readFile(t, "main.js")
	for _, need := range []string{"cx.timer.every(", "rules.poll_ms", "rules.hidden_poll_ms", "window()", ".visible"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
}

// Cut text has hover text (UI rule 12).
func TestCutTextHasHover(t *testing.T) {
	for _, line := range strings.Split(readFile(t, "main.js"), "\n") {
		if strings.Contains(line, ".truncate()") && !strings.Contains(line, ".tooltip(") {
			t.Errorf("a truncated text has no tooltip: %s", strings.TrimSpace(line))
		}
	}
}

// Rule 14, 13: Back with the mouse back button, a single click on a unit row
// (rule 13 changed on 2026-12-02; rp2_test.go holds the single click test).
func TestBackAndDoubleClick(t *testing.T) {
	src := readFile(t, "main.js")
	for _, need := range []string{`on_mouse_down("back"`, `run("layout.select"`, `"escape"`} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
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

// recipe_parts: RECIPE.md has the five part names in the order of
// RECIPE_FORMAT.md and the two fixed lines.
func TestRecipeParts(t *testing.T) {
	recipe := readFile(t, "RECIPE.md")
	last := -1
	// The part names are matched as headings, because the text of part 1 itself
	// says "see Watch out".
	for i, name := range []string{"What you see", "How it behaves", "Built from", "Watch out", "Done when"} {
		at := strings.Index(recipe, "### "+strconv.Itoa(i+1)+". "+name)
		if at < 0 || at < last {
			t.Fatalf("part %q missing or out of order in RECIPE.md", name)
		}
		last = at
	}
	for _, line := range []string{"runs: znd live --json", "acts: no"} {
		if !hasLine(recipe, line) {
			t.Errorf("RECIPE.md lacks the line %q", line)
		}
	}
	if !strings.Contains(recipe, "`herdr-app check") {
		t.Error("RECIPE.md lacks the fixed herdr-app check line")
	}
}

var themeNames = map[string]bool{
	"background": true, "canvas": true, "chrome": true, "surface": true, "popover": true, "raised": true,
	"hover": true, "selected": true, "border": true, "input": true, "foreground": true, "muted": true,
	"dim": true, "accent": true, "accent_foreground": true, "solid": true, "solid_foreground": true,
	"selection": true, "working": true, "blocked": true, "done": true, "idle": true, "unknown": true,
}

// Only names the panel uses are added to the token file, each mapped to a theme
// colour name (never a value), and every name main.js asks for exists.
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
	for _, name := range []string{"state_waiting", "state_working", "state_idle"} {
		if _, ok := tf.Tokens[name]; !ok {
			t.Errorf("token file lacks %q, the state mark of a unit row", name)
		}
	}
}

type node struct {
	ID       string         `json:"id"`
	Type     string         `json:"type"`
	Content  map[string]any `json:"content"`
	Children []node         `json:"children"`
}

func walk(n node, f func(node)) {
	f(n)
	for _, c := range n.Children {
		walk(c, f)
	}
}

// layout_burn: the burn-line zone holds the burn mod with view line, the centre
// stack has a burn child with view burn, and every node id stays unique.
func TestLayoutBurn(t *testing.T) {
	var n node
	if err := json.Unmarshal([]byte(readFile(t, root+"/herdr-app/layouts/groundwork.json")), &n); err != nil {
		t.Fatal(err)
	}
	byID := map[string]node{}
	walk(n, func(x node) {
		if _, dup := byID[x.ID]; dup {
			t.Errorf("id %q is not unique", x.ID)
		}
		byID[x.ID] = x
	})
	view := func(id string) (string, string) {
		c := byID[id].Content
		props, _ := c["props"].(map[string]any)
		m, _ := c["mod"].(string)
		v, _ := props["view"].(string)
		return m, v
	}
	if m, v := view("burn-line"); m != "burn" || v != "line" {
		t.Errorf("burn-line holds %s/%s, want burn/line", m, v)
	}
	if m, v := view("burn"); m != "burn" || v != "burn" {
		t.Errorf("centre child burn holds %s/%s, want burn/burn", m, v)
	}
	if m, v := view("panel-burn"); m != "burn" || v != "panel" {
		t.Errorf("panel-burn holds %s/%s, want burn/panel", m, v)
	}
	centre := byID["centre"]
	if centre.Children[0].ID != "terminals" || centre.Children[1].ID != "settings" {
		t.Errorf("terminals and settings must stay the first two centre children")
	}
}

// catalog_row: the row burn exists, needs the layout and znd, recommends
// burnmon-dev with the spec's reason, has the spec's does line, and the catalog
// check passes (runs: znd live --json with acts: no).
func TestCatalogRow(t *testing.T) {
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
		Does       string   `json:"does"`
		Recipe     string   `json:"recipe"`
		View       string   `json:"view"`
		Recommends []struct {
			ID     string `json:"id"`
			Reason string `json:"reason"`
		} `json:"recommends"`
	}
	if err := json.Unmarshal([]byte(readFile(t, root+"/herdr-app/catalog.json")), &rows); err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		if r.ID != "burn" {
			continue
		}
		if r.Kind != "mod" || r.View != "burn" || r.Recipe != "herdr-app/mods/burn/RECIPE.md" {
			t.Errorf("burn row = %+v", r)
		}
		if strings.Join(r.Needs, ",") != "groundwork-layout,znd" {
			t.Errorf("burn needs %v", r.Needs)
		}
		if r.Does != "Reads the BurnMon snapshot or runs znd live; shows burn per unit." {
			t.Errorf("burn does = %q", r.Does)
		}
		if len(r.Recommends) != 1 || r.Recommends[0].ID != "burnmon-dev" || r.Recommends[0].Reason != "Writes the snapshot, so no collector run is needed" {
			t.Errorf("burn recommends = %+v", r.Recommends)
		}
		return
	}
	t.Fatal("the catalog has no row burn")
}

// The mod folder is one Herdr can load.
func TestModFolder(t *testing.T) {
	var m map[string]any
	if err := json.Unmarshal([]byte(readFile(t, "mod.json")), &m); err != nil {
		t.Fatalf("mod.json: %v", err)
	}
	if !strings.Contains(readFile(t, "main.js"), "export default class") {
		t.Error("main.js has no default exported View class")
	}
}
