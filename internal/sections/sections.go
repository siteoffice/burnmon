// Package sections is the part model of BurnMon Dev: four groups of fifteen
// parts, which of them each mode shows (one checkbox per part per mode), and
// one Overall scrollbar flag. There are two modes, Standard and Plain, one
// switch for the mode and one list of part switches per mode. It holds no page
// code and no snapshot logic. The choice is stored in burnmon-dev-view.json,
// next to the light or dark theme. A file from R8 (seven sections) is migrated
// in memory and written out in the new shape on the first save.
package sections

import (
	"encoding/json"
	"fmt"

	"burnmon/internal/fsutil"
)

// Part ids.
const (
	Waits            = "waits"
	Outcomes         = "outcomes"
	Burn             = "burn"
	Git              = "git"
	AgentsMap        = "agents_map"
	SessionsList     = "sessions_list"
	Burn30           = "burn_30min"
	VendorStrip      = "vendor_strip"
	Activity         = "activity"
	Heatmap          = "heatmap"
	TurnTicker       = "turn_ticker"
	System           = "system"
	ProcessGroups    = "process_groups"
	Processes        = "processes"
	Todo             = "todo"
)

// Part is one switchable part of the page.
type Part struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// Group is a heading in the gear list with its parts.
type Group struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Parts []Part `json:"parts"`
}

// Groups is the gear list: four groups, in page order.
var Groups = []Group{
	{ID: "status", Label: SectionNames["status"], Parts: []Part{
		{Waits, "Waits on you"}, {Outcomes, "Outcomes"}, {Burn, "Burn"},
		{Git, "Git"}, {AgentsMap, "Agents map"},
	}},
	{ID: "sessions_30min", Label: SectionNames["sessions_30min"], Parts: []Part{
		{Burn30, PaneNames["burn_30min"]}, {SessionsList, PaneNames["sessions_list"]}, {VendorStrip, "Vendor strip"},
		{Activity, "Activity"}, {Heatmap, "Heatmap harness x minute"},
		{TurnTicker, "Turn ticker"},
	}},
	{ID: "processes_30min", Label: SectionNames["processes_30min"], Parts: []Part{
		{System, "System"},
		{ProcessGroups, "Process groups (with memory, disks and network)"},
		{Processes, "Processes"},
	}},
	{ID: "todo", Label: SectionNames["todo"], Parts: []Part{{Todo, "To Do"}}},
}

// IDs lists every part id in group order.
var IDs = func() []string {
	var ids []string
	for _, g := range Groups {
		for _, p := range g.Parts {
			ids = append(ids, p.ID)
		}
	}
	return ids
}()

// Mode names.
const (
	ModeStandard = "standard"
	ModePlain    = "plain"
)

// State is the mode, the Overall scrollbar flag and one list of switches per
// mode. Plain Mode means plain words and the Plain list. It makes no model
// call. The key "plain_mode" keeps the name the first R8 cut gave it.
type State struct {
	Plain     bool            `json:"plain_mode"`
	Scrollbar bool            `json:"overall_scrollbar"`
	Standard  map[string]bool `json:"parts_standard"`
	PlainSet  map[string]bool `json:"parts_plain"`
	// Controls holds one switch per control (ControlIDs). Every control is off
	// until the person turns it on; a missing key is off.
	Controls map[string]bool `json:"controls"`
	// SectionsPct and PanesPct hold the typed sizes per mode (pct.go): mode to
	// section id (a Group id) or pane id (Panes) to a whole percent, 1 to 100.
	// A missing key is an empty box. A file without them loads the defaults
	// (DefaultSectionsPct, DefaultPanesPct); an empty mode stays empty.
	SectionsPct map[string]map[string]int `json:"sections_pct"`
	PanesPct    map[string]map[string]int `json:"panes_pct"`
}

// ControlIDs are the control switch ids, the same list as controls.All (a test
// keeps them equal; this package does not import controls).
var ControlIDs = []string{"stop", "attach", "approve", "send_back", "close_sprint"}

func controlsOf(on func(id string) bool) map[string]bool {
	m := make(map[string]bool, len(ControlIDs))
	for _, id := range ControlIDs {
		m[id] = on(id)
	}
	return m
}

func listOf(on func(id string) bool) map[string]bool {
	m := make(map[string]bool, len(IDs))
	for _, id := range IDs {
		m[id] = on(id)
	}
	return m
}

// Default is what a fresh install starts with (Wilco, 2026-11-16): Standard
// mode, the Overall scrollbar off, one part list per mode, every control off and
// the sizes of DefaultSectionsPct and DefaultPanesPct. Standard shows Waits on
// you, Agents map, the Sessions, last 30 min parts (Chart, Sessions list, Vendor
// strip, Activity, Heatmap, Turn ticker) and System and Process groups. Plain
// shows Waits on you, Agents map, Chart, Sessions list, Vendor strip and System.
func Default() State {
	standard := map[string]bool{Waits: true, AgentsMap: true, SessionsList: true,
		Burn30: true, VendorStrip: true, Activity: true, Heatmap: true, TurnTicker: true,
		System: true, ProcessGroups: true}
	plain := map[string]bool{Waits: true, AgentsMap: true, SessionsList: true,
		Burn30: true, VendorStrip: true, System: true}
	return State{
		Scrollbar:   false,
		Standard:    listOf(func(id string) bool { return standard[id] }),
		PlainSet:    listOf(func(id string) bool { return plain[id] }),
		Controls:    controlsOf(func(string) bool { return false }),
		SectionsPct: defaultPct(DefaultSectionsPct),
		PanesPct:    defaultPct(DefaultPanesPct),
	}
}

// Mode is "plain" or "standard".
func (s State) Mode() string {
	if s.Plain {
		return ModePlain
	}
	return ModeStandard
}

func (s State) list(mode string) map[string]bool {
	switch mode {
	case ModeStandard:
		return s.Standard
	case ModePlain:
		return s.PlainSet
	}
	return nil
}

// OnIn reports whether a part is on in the given mode. Unknown is off.
func (s State) OnIn(mode, id string) bool { return s.list(mode)[id] }

// On reports whether a part is on in the current mode.
func (s State) On(id string) bool { return s.OnIn(s.Mode(), id) }

// Current is the switch list of the current mode.
func (s State) Current() map[string]bool { return s.list(s.Mode()) }

// With returns a copy with one part switched in one mode. An unknown mode
// or part changes nothing.
func (s State) With(mode, id string, on bool) State {
	out := s.Normalize()
	if l := out.list(mode); l != nil {
		if _, ok := l[id]; ok {
			l[id] = on
		}
	}
	return out
}

// WithPlain returns a copy with the mode switched.
func (s State) WithPlain(plain bool) State {
	out := s.Normalize()
	out.Plain = plain
	return out
}

// WithControl returns a copy with one control switched. An unknown id changes
// nothing.
func (s State) WithControl(id string, on bool) State {
	out := s.Normalize()
	if _, ok := out.Controls[id]; ok {
		out.Controls[id] = on
	}
	return out
}

// WithScrollbar returns a copy with the Overall scrollbar switched.
func (s State) WithScrollbar(on bool) State {
	out := s.Normalize()
	out.Scrollbar = on
	return out
}

// Normalize returns a copy with exactly the known parts in each list: unknown
// ids are dropped, and one missing from a saved file takes its default.
func (s State) Normalize() State {
	d := Default()
	pick := func(saved, def map[string]bool) map[string]bool {
		return listOf(func(id string) bool {
			if v, ok := saved[id]; ok {
				return v
			}
			return def[id]
		})
	}
	ctl := controlsOf(func(id string) bool { return s.Controls[id] })
	return State{Plain: s.Plain, Scrollbar: s.Scrollbar, Standard: pick(s.Standard, d.Standard), PlainSet: pick(s.PlainSet, d.PlainSet), Controls: ctl, SectionsPct: cleanPct(s.SectionsPct, sectionKnown), PanesPct: cleanPct(s.PanesPct, paneKnown)}
}

// r8Fill completes an R8 list (seven sections) with its R8 defaults.
func r8Fill(saved map[string]bool, plain bool) map[string]bool {
	ids := []string{"waits", "outcomes", "burn", "agents_map", "sessions", "processes", "git"}
	out := make(map[string]bool, len(ids))
	for _, id := range ids {
		def := true
		if plain && (id == "processes" || id == "git") {
			def = false
		}
		if v, ok := saved[id]; ok {
			def = v
		}
		out[id] = def
	}
	return out
}

// migrateR8 maps the two R8 lists (already filled with R8 defaults) onto the
// parts. Standard: the old burn switch carries the whole burn zone, the old
// processes switch the whole system zone, To Do is on. Plain: R8 Plain never
// showed those zones or To Do, so they stay off.
func migrateR8(plain bool, standard, plainSet map[string]bool) State {
	std := listOf(func(string) bool { return false })
	pl := listOf(func(string) bool { return false })
	for _, id := range []string{Waits, Outcomes, Git, AgentsMap} {
		std[id] = standard[id]
		pl[id] = plainSet[id]
	}
	// The R8 id "sessions" is the Sessions list now.
	std[SessionsList] = standard["sessions"]
	pl[SessionsList] = plainSet["sessions"]
	for _, id := range []string{Burn, Burn30, VendorStrip, Activity, Heatmap, TurnTicker} {
		std[id] = standard[Burn]
	}
	for _, id := range []string{Processes, System, ProcessGroups} {
		std[id] = standard[Processes]
	}
	std[Todo] = true
	pl[Burn] = plainSet[Burn]
	pl[Processes] = plainSet[Processes]
	return State{Plain: plain, Scrollbar: true, Standard: std, PlainSet: pl, Controls: controlsOf(func(string) bool { return false }),
		SectionsPct: defaultPct(DefaultSectionsPct), PanesPct: defaultPct(DefaultPanesPct)}
}

// Load reads the state from the view file at path. A file that is missing or
// cannot be read or parsed gives Default. New keys win over R8 keys; an R8 list
// is migrated. A file from the first R8 cut keeps its mode and takes the
// defaults for both lists, since its single list belonged to no mode.
func Load(path string) State {
	st, _ := LoadErr(path)
	return st
}

// LoadErr is Load with the reason a file gave Default: it cannot be read or
// parsed. A missing file is no error.
func LoadErr(path string) (State, error) {
	b, seen, err := fsutil.ReadSettings(path, 0)
	if err != nil || !seen.Exists {
		return Default(), err
	}
	st, err := parse(b)
	if err != nil {
		return st, fmt.Errorf("%s: %w", path, err)
	}
	return st, nil
}

// parse reads the content of a view file, one JSON object. An object with no
// keys holds no choice and gives Default.
func parse(b []byte) (State, error) {
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(b, &keys); err != nil {
		return Default(), err
	}
	if len(keys) == 0 {
		return Default(), nil
	}
	var f struct {
		Plain       bool                      `json:"plain_mode"`
		Scrollbar   *bool                     `json:"overall_scrollbar"`
		Standard    map[string]bool           `json:"parts_standard"`
		PlainSet    map[string]bool           `json:"parts_plain"`
		R8Std       map[string]bool           `json:"sections_standard"`
		R8Plain     map[string]bool           `json:"sections_plain"`
		Controls    map[string]bool           `json:"controls"`
		SectionsPct map[string]map[string]int `json:"sections_pct"`
		PanesPct    map[string]map[string]int `json:"panes_pct"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		return Default(), err
	}
	st := migrateR8(f.Plain, r8Fill(f.R8Std, false), r8Fill(f.R8Plain, true))
	if f.Standard != nil {
		st.Standard = oldSessionsTick(f.Standard)
	}
	if f.PlainSet != nil {
		st.PlainSet = oldSessionsTick(f.PlainSet)
	}
	if f.Scrollbar != nil {
		st.Scrollbar = *f.Scrollbar
	}
	st.Controls = f.Controls
	// No key: the defaults. A key, even an empty one, is what the person saved.
	st.SectionsPct, st.PanesPct = defaultPct(DefaultSectionsPct), defaultPct(DefaultPanesPct)
	if f.SectionsPct != nil {
		st.SectionsPct = f.SectionsPct
	}
	if f.PanesPct != nil {
		st.PanesPct = dropOldPanePct(f.PanesPct)
	}
	return st.Normalize(), nil
}

// oldSessionsTick carries the tick of the old Sessions part over to the
// Sessions list (run U). A list that already has the new key is left alone; the
// old keys are dropped by Normalize.
func oldSessionsTick(list map[string]bool) map[string]bool {
	out := make(map[string]bool, len(list)+1)
	for k, v := range list {
		out[k] = v
	}
	if _, has := out[SessionsList]; !has {
		if v, ok := out["sessions"]; ok {
			out[SessionsList] = v
		}
	}
	return out
}

// dropOldPanePct gives a mode that names an old pane ("sessions" or
// "recent_unattended") the install numbers for the panes of the section that
// held it: the old numbers add up for panes that no longer exist. Panes of other
// sections keep what was saved, and so does a mode with no old key.
func dropOldPanePct(m map[string]map[string]int) map[string]map[string]int {
	out := map[string]map[string]int{}
	for mode, v := range m {
		out[mode] = v
		_, a := v["sessions"]
		_, b := v["recent_unattended"]
		if !a && !b {
			continue
		}
		kept := copyInts(v)
		delete(kept, "sessions")
		delete(kept, "recent_unattended")
		for _, p := range Panes {
			if p.Section == "sessions_30min" {
				if d, ok := DefaultPanesPct[mode][p.ID]; ok {
					kept[p.ID] = d
				} else {
					delete(kept, p.ID)
				}
			}
		}
		out[mode] = kept
	}
	return out
}

// Save writes the state into the view file at path and keeps every other key
// in it (the theme). The R8 keys ("sections", "sections_standard",
// "sections_plain") are removed. A file that cannot be read or parsed is
// refused, not replaced.
func Save(path string, s State) error {
	return Update(path, func(State) (State, error) { return s, nil })
}

// Update loads the state from the view file, hands it to change and saves the
// result as Save does, all under the lock of the file, so two programs that
// switch different things both keep theirs. An error from change, or a file
// with a value of the wrong type, writes nothing.
func Update(path string, change func(State) (State, error)) error {
	return fsutil.UpdateJSON(path, fsutil.Options{}, func(m map[string]json.RawMessage, _ bool) error {
		b, err := json.Marshal(m)
		if err != nil {
			return err
		}
		cur, err := parse(b)
		if err != nil {
			return err
		}
		s, err := change(cur)
		if err != nil {
			return err
		}
		s = s.Normalize()
		// The R8 keys and the saved drag heights of B7.1 are gone; an old file
		// loses them here.
		for _, key := range []string{"sections", "sections_standard", "sections_plain",
			"heights_standard", "heights_plain", "heights"} {
			delete(m, key)
		}
		for key, v := range map[string]any{
			"plain_mode":        s.Plain,
			"overall_scrollbar": s.Scrollbar,
			"parts_standard":    s.Standard,
			"parts_plain":       s.PlainSet,
			"controls":          s.Controls,
			"sections_pct":      s.SectionsPct,
			"panes_pct":         s.PanesPct,
		} {
			if m[key], err = json.Marshal(v); err != nil {
				return err
			}
		}
		return nil
	})
}
