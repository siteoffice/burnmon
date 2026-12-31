//go:build windows || darwin

// sections_view.go is the Go side of the gear list: what the page asks for
// (the part switches per mode, the overall scrollbar flag, the newest
// snapshot) and what it sends back. The switches live in
// burnmon-dev-view.json via internal/sections. The snapshot is read from disk
// only, never over a port.
package main

import (
	"fmt"
	"os"
	"time"

	"burnmon/internal/agentmap"
	"burnmon/internal/controls"
	"burnmon/internal/sections"
	"burnmon/internal/snapshot"
	"burnmon/internal/snapshotwriter"
	"burnmon/internal/waitlist"
)

// sectionsPayload is bdevSections' return value. The embedded state carries
// plain_mode, overall_scrollbar and both lists; Parts is the list of the
// current mode, so the page can draw without choosing. Groups gives the page
// the labels and order of the gear list.
type sectionsPayload struct {
	sections.State
	Mode   string           `json:"mode"`
	Parts  map[string]bool  `json:"parts"`
	Groups []sections.Group `json:"groups"`
	// Defaults is the install state: the gear's "Default layout" button fills
	// the Layout tab from it.
	Defaults sections.State `json:"defaults"`
	// Panes gives the page the panes of each section for the size boxes.
	Panes []sections.Pane `json:"panes"`
	// StationTheme is the saved startup theme ("space" or "site") for the
	// gear's "Station starts as" setting.
	StationTheme string `json:"station_theme"`
	// ToastEnabled is the saved toast_enabled for the gear's notification switch.
	ToastEnabled bool             `json:"toast_enabled"`
	// CloudPull is the saved cloud_pull for the gear's "Read Cowork (Cloud)
	// sessions" switch, read from burnmon.json by the bdevSections binding.
	CloudPull bool `json:"cloud_pull"`
	// CloudLine is the one line of the Cowork (Cloud) block in the settings of
	// Glass, filled by the bdevSections binding.
	CloudLine string `json:"cloud_line,omitempty"`
	// ConfigNotes is one line per settings file with a mistake, never null.
	ConfigNotes []string `json:"config_notes"`
	// Lamp is the saved lamp keys for the gear's Lamp group, filled by the
	// bdevSections binding.
	Lamp lampGearPayload `json:"lamp"`
	Reading      snapshot.Reading `json:"reading"`
	// Waiting is the red number and the small things of Glass (waiting.go),
	// filled by the bdevSections binding.
	Waiting *waitlist.Count `json:"waiting,omitempty"`
	// AgentMap is the live map for the Agents map section, nil unless the
	// snapshot is current. History is a separate call (agentmap_view.go).
	AgentMap *agentmap.View `json:"agent_map"`
	// Controls is the control switches, which controls are ready and why not,
	// and the gate verdict table. It shadows State.Controls (the raw switches).
	Controls controlsPayload `json:"controls"`
	// Writer is this process's snapshot writer state (state "" when unknown);
	// Line is the header sentence built from it and Reading (snapshot_line.go).
	Writer snapshotwriter.StatusView `json:"writer"`
	Line   snapshotLine              `json:"snapshot_line"`
	// AgentViewLine says why the snapshot writer's agent view is off or
	// refused (agentview_line.go); empty when it runs or the snapshot is not
	// current.
	AgentViewLine string `json:"agent_view_line,omitempty"`
}

// lampGearPayload is the lamp object of bdevSections: the saved values the
// gear shows. It lives here, not in lamp_child.go, so the darwin build
// without cgo still compiles sectionsPayload.
type lampGearPayload struct {
	Enabled      bool   `json:"enabled"`
	Position     string `json:"position"`
	Language     string `json:"language"`
	Lines        bool   `json:"lines"`
	ForemanItems bool   `json:"foreman_items"`
	TickerRows   int    `json:"ticker_rows"`
	Size         int    `json:"size"`    // lamp_size, a percentage from 100 to 200
	Monitor      string `json:"monitor"` // lamp_monitor, empty is the primary screen
	Theme        string `json:"theme"`
	Motion       string `json:"motion"`
	Quiet        string `json:"quiet"`
	Backdrop     string `json:"backdrop"`
	BurnFloor    int    `json:"burn_floor"` // lamp_burn_floor_tpm, tokens a minute from which Glim sweats; 0 is off
}

// controlsPayload is what the page needs to draw the control chips and the
// gear block. Ready already includes the switch.
type controlsPayload struct {
	On       map[string]bool              `json:"on"`
	Ready    map[string]bool              `json:"ready"`
	Why      map[string]string            `json:"why,omitempty"`
	Verdicts map[string]map[string]string `json:"verdicts"`
	// Foreman is true when foreman_root is set. Without it the page hides the
	// Close switch and every Close chip, with no error text.
	Foreman bool `json:"foreman"`
}

// sectionsChange is what the page sends: the mode toggle (Plain), the overall
// scrollbar flag (Scrollbar), or one part switch (Mode, Section and On
// together, Section being a part id). Exactly one kind per call; anything else
// is refused.
type sectionsChange struct {
	Plain     *bool  `json:"plain,omitempty"`
	Scrollbar *bool  `json:"scrollbar,omitempty"`
	Mode      string `json:"mode,omitempty"`
	Section   string `json:"section,omitempty"`
	On        *bool  `json:"on,omitempty"`
	// Control with On, alone, switches one control (sections.ControlIDs).
	Control string `json:"control,omitempty"`
	// Pct, alone, replaces the section and pane numbers of the modes it names
	// (the gear's one Save sends both). Each mode is checked with the page's
	// rules (sections.CheckPct); one refused mode saves nothing.
	Pct map[string]pctModeChange `json:"pct,omitempty"`
	// Layout, alone, is what the gear's Layout tab saves with one press: the
	// ticks and the numbers of the modes it names, in one write.
	Layout *sections.Layout `json:"layout,omitempty"`
}

// pctModeChange is one mode's numbers: section id or pane id to a percent.
// A missing key is an empty box.
type pctModeChange struct {
	Sections map[string]int `json:"sections"`
	Panes    map[string]int `json:"panes"`
}

func loadSections(dataDir string) sections.State {
	return sections.Load(viewStatePath(dataDir))
}

func saveSections(dataDir string, s sections.State) error {
	return sections.Save(viewStatePath(dataDir), s)
}

// sectionsPayloadFor is sectionsPayloadWith without a controls service (no
// control is ready) and without writer state (unknown).
func sectionsPayloadFor(dataDir, snapPath string, now time.Time) sectionsPayload {
	return sectionsPayloadWith(dataDir, snapPath, now, nil, nil)
}

// sectionsPayloadWith builds the payload; avail reports the controls service's
// availability (nil: nothing is ready) and writer the snapshot writer's state
// (nil: unknown).
func sectionsPayloadWith(dataDir, snapPath string, now time.Time, avail func() controls.Availability, writer func() snapshotwriter.StatusView) sectionsPayload {
	st := loadSections(dataDir)
	dc := loadDevConfig(dataDir)
	p := sectionsPayload{
		State:        st,
		ConfigNotes:  []string{},
		Mode:         st.Mode(),
		Parts:        st.Current(),
		Groups:       sections.Groups,
		Defaults:     sections.Default(),
		Panes:        sections.Panes,
		StationTheme: dc.StationTheme,
		ToastEnabled: dc.ToastEnabled,
		Reading:      snapshot.Load(snapPath, now),
	}
	if writer != nil {
		p.Writer = writer()
	}
	p.Line = lineFor(p.Writer, p.Reading)
	p.Controls = controlsPayload{On: st.Controls, Ready: map[string]bool{}, Verdicts: controls.Verdicts()}
	var a controls.Availability
	if avail != nil {
		a = avail()
	}
	for _, id := range controls.All {
		p.Controls.Ready[id] = a.Ready[id]
	}
	p.Controls.Foreman = a.Foreman
	if len(a.Why) > 0 {
		p.Controls.Why = a.Why
	}
	if p.Reading.Status == snapshot.StatusOK && p.Reading.Snapshot != nil {
		v := agentmap.BuildFor(agentmap.OpenOnly(p.Reading.Snapshot.Nodes), p.Reading.Snapshot.Edges, avail != nil && !a.Foreman)
		// One count: the overview reads the snapshot's wait_counts, like the full map.
		v.Counts.Waiting, v.Counts.YourTurn = p.Reading.Snapshot.WaitCounts.Blocked, p.Reading.Snapshot.WaitCounts.YourTurn
		p.AgentMap = &v
		p.AgentViewLine = agentViewLine(p.Reading.Snapshot.AgentView)
	}
	return p
}

// snapshotStamp is the snapshot file's modification time and size, "" when
// the file is missing. The page's 1 s tick compares it to see a new snapshot
// (B8). It is one os.Stat and nothing else: bdevSnapshotStamp runs it on the
// UI thread.
func snapshotStamp(path string) string {
	fi, err := os.Stat(path)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%d:%d", fi.ModTime().UnixNano(), fi.Size())
}

// applySectionsChange validates a change from the page and saves it. A change
// it does not understand is refused and the file is left as it was.
func applySectionsChange(dataDir string, c sectionsChange) error {
	return sections.Update(viewStatePath(dataDir), func(cur sections.State) (sections.State, error) {
		return changedSections(cur, c)
	})
}

// changedSections is cur with the change applied.
func changedSections(cur sections.State, c sectionsChange) (sections.State, error) {
	hasPart := c.Mode != "" || c.Section != "" || c.On != nil || c.Control != "" || c.Pct != nil || c.Layout != nil
	switch {
	case c.Layout != nil:
		if c.Plain != nil || c.Scrollbar != nil || c.Mode != "" || c.Section != "" || c.On != nil || c.Control != "" || c.Pct != nil {
			return cur, fmt.Errorf("layout is a change of its own")
		}
		next, err := cur.WithLayout(*c.Layout)
		if err != nil {
			return cur, err
		}
		return next, nil
	case c.Plain != nil && c.Scrollbar == nil && !hasPart:
		return cur.WithPlain(*c.Plain), nil
	case c.Scrollbar != nil && c.Plain == nil && !hasPart:
		return cur.WithScrollbar(*c.Scrollbar), nil
	case c.Plain == nil && c.Scrollbar == nil && c.Control == "" && c.Pct == nil && c.Mode != "" && c.Section != "" && c.On != nil:
		if c.Mode != sections.ModeStandard && c.Mode != sections.ModePlain {
			return cur, fmt.Errorf("mode %q is not standard or plain", c.Mode)
		}
		for _, id := range sections.IDs {
			if id == c.Section {
				return cur.With(c.Mode, id, *c.On), nil
			}
		}
		return cur, fmt.Errorf("part %q is not known", c.Section)
	case c.Plain == nil && c.Scrollbar == nil && c.Mode == "" && c.Section == "" && c.Pct == nil && c.Control != "" && c.On != nil:
		for _, id := range sections.ControlIDs {
			if id == c.Control {
				return cur.WithControl(id, *c.On), nil
			}
		}
		return cur, fmt.Errorf("control %q is not known", c.Control)
	case c.Pct != nil && c.Plain == nil && c.Scrollbar == nil && c.Mode == "" && c.Section == "" && c.On == nil && c.Control == "":
		if len(c.Pct) == 0 {
			return cur, fmt.Errorf("pct names no mode")
		}
		for mode := range c.Pct {
			if mode != sections.ModeStandard && mode != sections.ModePlain {
				return cur, fmt.Errorf("mode %q is not standard or plain", mode)
			}
		}
		next := cur
		for _, mode := range []string{sections.ModeStandard, sections.ModePlain} {
			m, ok := c.Pct[mode]
			if !ok {
				continue
			}
			if err := cur.CheckPct(mode, m.Sections, m.Panes); err != nil {
				return cur, fmt.Errorf("%s: %w", mode, err)
			}
			next = next.WithPct(mode, m.Sections, m.Panes)
		}
		return next, nil
	}
	return cur, fmt.Errorf("sections change needs plain, scrollbar, control with on, mode with section and on, pct or layout")
}
