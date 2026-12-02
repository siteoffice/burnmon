package snapshot

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"
)

func unitSession(project, state string, tokens int64, usd, eur float64, last time.Time) Session {
	return Session{
		Vendor: "anthropic", Agent: "claude-code", Project: project, State: state, Tokens: tokens,
		Cost:         Cost{USD: usd, EUR: eur, Label: CostLabel},
		LastActivity: last.UTC().Format(time.RFC3339), Source: sourceStore,
	}
}

func unitByProject(t *testing.T, units []BurnUnit, project string) BurnUnit {
	t.Helper()
	for _, u := range units {
		if u.Project == project {
			return u
		}
	}
	t.Fatalf("no unit %q in %+v", project, units)
	return BurnUnit{}
}

// rollup_sum: three sessions in two projects give two units with the summed
// tokens and cost, the newest last_activity and the label kept.
func TestRollupSum(t *testing.T) {
	sessions := []Session{
		unitSession("app", "coding", 100, 1.0, 0.5, t0.Add(-60*time.Second)),
		unitSession("app", "reading", 50, 0.5, 0.25, t0.Add(-10*time.Second)),
		unitSession("lib", "coding", 7, 0.1, 0.05, t0.Add(-5*time.Second)),
	}
	units := BurnUnits(sessions, t0)
	if len(units) != 2 {
		t.Fatalf("want 2 units, got %d: %+v", len(units), units)
	}
	app := unitByProject(t, units, "app")
	if app.SessionCount != 2 || app.Tokens != 150 {
		t.Fatalf("app: count %d tokens %d, want 2 and 150", app.SessionCount, app.Tokens)
	}
	if app.Cost.USD != 1.5 || app.Cost.EUR != 0.75 || app.Cost.Label != CostLabel {
		t.Fatalf("app cost %+v, want usd 1.5 eur 0.75 and the label", app.Cost)
	}
	if want := t0.Add(-10 * time.Second).UTC().Format(time.RFC3339); app.LastActivity != want {
		t.Fatalf("app last_activity %s, want %s", app.LastActivity, want)
	}
	if app.Source != sourceStore || app.AgeSeconds != 10 {
		t.Fatalf("app source %q age %d, want store and 10", app.Source, app.AgeSeconds)
	}
	if lib := unitByProject(t, units, "lib"); lib.SessionCount != 1 || lib.Tokens != 7 {
		t.Fatalf("lib: %+v", lib)
	}
}

// rollup_last_name: sessions[] can hold a full folder (MEASURED in the real
// snapshot.json), so the unit key is the last folder name, Windows or POSIX.
func TestRollupLastFolderName(t *testing.T) {
	units := BurnUnits([]Session{
		unitSession(`C:\ZND\50_projects\app`, "coding", 10, 0, 0, t0),
		unitSession(`D:\other\app\`, "coding", 5, 0, 0, t0),
		unitSession("/home/me/work/app", "coding", 1, 0, 0, t0),
		unitSession("app", "coding", 1, 0, 0, t0),
	}, t0)
	if len(units) != 1 || units[0].Project != "app" || units[0].SessionCount != 4 || units[0].Tokens != 17 {
		t.Fatalf("want one unit app with 4 sessions and 17 tokens, got %+v", units)
	}
}

// rollup_order: units sort by tokens descending, then by project.
func TestRollupOrder(t *testing.T) {
	sessions := []Session{
		unitSession("zeta", "coding", 10, 0, 0, t0),
		unitSession("beta", "coding", 10, 0, 0, t0),
		unitSession("alpha", "coding", 99, 0, 0, t0),
		unitSession("mid", "coding", 10, 0, 0, t0),
	}
	units := BurnUnits(sessions, t0)
	var got []string
	for _, u := range units {
		got = append(got, u.Project)
	}
	want := []string{"alpha", "beta", "mid", "zeta"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

// rollup_unknown: a session with an empty project lands in the unit "unknown".
func TestRollupUnknown(t *testing.T) {
	units := BurnUnits([]Session{
		unitSession("", "coding", 40, 0, 0, t0),
		unitSession("", "waiting", 2, 0, 0, t0),
		unitSession("app", "coding", 1, 0, 0, t0),
	}, t0)
	u := unitByProject(t, units, "unknown")
	if u.SessionCount != 2 || u.Tokens != 42 {
		t.Fatalf("unknown unit: %+v", u)
	}
}

// rollup_state: the state of a unit is the one with the highest attention
// among its sessions: waiting first, then the schema's stage order, dormant last.
func TestRollupState(t *testing.T) {
	cases := []struct {
		name   string
		states []string
		want   string
	}{
		{"waiting beats coding", []string{"coding", "waiting", "reading"}, "waiting"},
		{"stage order, arriving first", []string{"coding", "arriving", "thinking"}, "arriving"},
		{"stage order, compacting after delegating", []string{"compacting", "delegating"}, "delegating"},
		{"dormant last", []string{"dormant", "compacting"}, "compacting"},
		{"dormant alone", []string{"dormant", "dormant"}, "dormant"},
		{"one session", []string{"running"}, "running"},
	}
	for _, c := range cases {
		var ss []Session
		for _, st := range c.states {
			ss = append(ss, unitSession("app", st, 1, 0, 0, t0))
		}
		units := BurnUnits(ss, t0)
		if len(units) != 1 || units[0].State != c.want {
			t.Fatalf("%s: got %+v, want state %s", c.name, units, c.want)
		}
	}
}

// rollup_no_price (B4.3 F1): a unit with one unpriced session carries
// no_price, a unit of priced sessions does not.
func TestRollupNoPrice(t *testing.T) {
	unpriced := unitSession("app", "coding", 941000, 0, 0, t0)
	unpriced.NoPrice = true
	units := BurnUnits([]Session{
		unpriced,
		unitSession("app", "coding", 10, 1, 0.5, t0),
		unitSession("lib", "coding", 7, 0.1, 0.05, t0),
	}, t0)
	if !unitByProject(t, units, "app").NoPrice {
		t.Fatal("unit app has an unpriced session and must carry no_price")
	}
	if unitByProject(t, units, "lib").NoPrice {
		t.Fatal("unit lib has only priced sessions and must not carry no_price")
	}
}

// state_words (B4.3 F10, UI rule 15): the Burn mod keeps one word per stage in
// rules.json, and the stages are the ones this roll-up ranks.
func TestStateWordsCoverEveryStage(t *testing.T) {
	raw, err := os.ReadFile("../../herdr-app/mods/burn/rules.json")
	if err != nil {
		t.Fatal(err)
	}
	var r struct {
		StateWords map[string]string `json:"state_words"`
	}
	if err := json.Unmarshal(raw, &r); err != nil {
		t.Fatal(err)
	}
	for stage := range attentionRank {
		if strings.TrimSpace(r.StateWords[stage]) == "" {
			t.Errorf("rules.json state_words has no word for the stage %q", stage)
		}
	}
	for stage := range r.StateWords {
		if _, ok := attentionRank[stage]; !ok {
			t.Errorf("rules.json state_words holds %q, which is no stage of the roll-up", stage)
		}
	}
}

func TestRollupEmptyIsNotNil(t *testing.T) {
	if units := BurnUnits(nil, t0); units == nil || len(units) != 0 {
		t.Fatalf("want an empty non-nil list, got %#v", units)
	}
}

// snapshot_has_burn_units: a built snapshot holds burn_units equal to the
// function result, and schema_version stays 1.
func TestSnapshotHasBurnUnits(t *testing.T) {
	s := buildFixture()
	if s.SchemaVersion != 1 {
		t.Fatalf("schema_version %d, want 1", s.SchemaVersion)
	}
	want := BurnUnits(s.Sessions, t0)
	if len(want) == 0 {
		t.Fatal("fixture gives no units")
	}
	if len(s.BurnUnits) != len(want) {
		t.Fatalf("burn_units %+v, want %+v", s.BurnUnits, want)
	}
	for i := range want {
		if s.BurnUnits[i] != want[i] {
			t.Fatalf("unit %d: %+v, want %+v", i, s.BurnUnits[i], want[i])
		}
	}
	// The fixture has a parent (coding, 1200, the full folder of burnmon) and a
	// subagent (waiting, 300, no project): two units, "burnmon" and "unknown".
	if len(s.BurnUnits) != 2 || s.BurnUnits[0].Project != "burnmon" || s.BurnUnits[0].Tokens != 1200 || s.BurnUnits[0].State != "coding" ||
		s.BurnUnits[1].Project != "unknown" || s.BurnUnits[1].Tokens != 300 || s.BurnUnits[1].State != "waiting" {
		t.Fatalf("fixture units: %+v", s.BurnUnits)
	}
	empty := Build(Input{Now: t0, TickSeconds: 5})
	if empty.BurnUnits == nil {
		t.Fatal("burn_units must be an empty array, not null")
	}
}

// total_sum: BurnUnitsTotal adds the units up once, keeps the label and carries
// no_price when one unit has it. With no units it is zero, with the label.
func TestBurnUnitsTotal(t *testing.T) {
	units := []BurnUnit{
		{Project: "a", Tokens: 100, Cost: Cost{USD: 1, EUR: 0.5, Label: CostLabel}},
		{Project: "b", Tokens: 20, Cost: Cost{USD: 0.2, EUR: 0.1, Label: CostLabel}, NoPrice: true},
	}
	tot := BurnUnitsTotal(units)
	if tot.Tokens != 120 || tot.Cost.USD != 1.2 || tot.Cost.EUR != 0.6 || tot.Cost.Label != CostLabel || !tot.NoPrice {
		t.Fatalf("total %+v, want 120 tokens, usd 1.2, eur 0.6, the label and no_price", tot)
	}
	zero := BurnUnitsTotal(nil)
	if zero.Tokens != 0 || zero.Cost.Label != CostLabel || zero.NoPrice {
		t.Fatalf("empty total %+v, want zero tokens, the label, no no_price", zero)
	}
}

// snapshot_has_burn_units_total: a built snapshot holds burn_units_total equal
// to the sum of its burn_units, and the JSON name is burn_units_total.
func TestSnapshotHasBurnUnitsTotal(t *testing.T) {
	s := buildFixture()
	if want := BurnUnitsTotal(s.BurnUnits); s.BurnUnitsTotal != want {
		t.Fatalf("burn_units_total %+v, want %+v", s.BurnUnitsTotal, want)
	}
	if s.BurnUnitsTotal.Tokens != 1500 {
		t.Fatalf("fixture total tokens %d, want 1500", s.BurnUnitsTotal.Tokens)
	}
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]json.RawMessage
	json.Unmarshal(b, &doc)
	if _, ok := doc["burn_units_total"]; !ok {
		t.Fatal("burn_units_total missing from the JSON")
	}
	empty := Build(Input{Now: t0, TickSeconds: 5})
	if empty.BurnUnitsTotal.Cost.Label != CostLabel {
		t.Fatalf("empty snapshot total %+v, want the label even with no units", empty.BurnUnitsTotal)
	}
}

// project_last_folder: sessions[].project in the file is the last folder name,
// never the full working folder (Q23, privacy). The fixture parent has
// C:\ZND\50_projects\burnmon.
func TestSnapshotSessionsProjectIsLastFolder(t *testing.T) {
	s := buildFixture()
	for _, ss := range s.Sessions {
		if strings.ContainsAny(ss.Project, `\/`) {
			t.Fatalf("session %s writes the full folder %q", ss.ID, ss.Project)
		}
	}
	if s.Sessions[0].Project != "burnmon" {
		t.Fatalf("parent project %q, want burnmon", s.Sessions[0].Project)
	}
}

// waits_project_last_folder: waits_on_you[].project is the last folder name too (RP.5 F3,
// privacy). A waiting session in a client folder must not write the full path.
func TestSnapshotWaitsOnYouProjectIsLastFolder(t *testing.T) {
	lv := liveFixture()
	lv.Sessions[0].Subagents[0].Project = `C:\Clients\Acme\site`
	s := Build(Input{Now: t0, TickSeconds: 5, FXUSDEUR: 0.5, Live: lv})
	if len(s.WaitsOnYou) != 1 {
		t.Fatalf("want one wait, got %+v", s.WaitsOnYou)
	}
	if got := s.WaitsOnYou[0].Project; got != "site" {
		t.Fatalf("waits_on_you project %q, want the last folder name site", got)
	}
}
