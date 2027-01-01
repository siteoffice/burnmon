package main

// The bound functions of the pages Street and Will it last, and of the look
// settings. Shared by the app window and the browser bridge.

import (
	"fmt"
	"log"
	"math"
	"path/filepath"
	"slices"
	"time"

	"burnmon/internal/cloudpull"
	"burnmon/internal/forecast"
	"burnmon/internal/look"
	"burnmon/internal/meter"
	"burnmon/internal/store"
	"burnmon/internal/street"
	"burnmon/internal/toolswitch"
)

// streetPayload is bmStreet: the 90 days, from the whole store.
func (a *app) streetPayload(st *store.Store) (street.Payload, error) {
	cfg := a.cfgSnapshot()
	start := time.Now()
	events, err := st.AllEvents()
	if err != nil {
		return street.Payload{}, err
	}
	plugin, _ := cloudDelivered() // zero when the plugin delivered nothing
	p := street.Build(events, &cfg, time.Now(), street.Sources{
		CloudPlugin: plugin, CloudCopy: cloudpull.ReadStatus(cloudpull.StatePath()), Off: st.HiddenAgents(),
	})
	if elapsed := time.Since(start); elapsed > 50*time.Millisecond {
		log.Printf("bound bmStreet: %v, %d rows", elapsed, len(events))
	}
	return p, nil
}

// limitReading is one plan limit with its end at the average pace.
type limitReading struct {
	meter.Limit
	End forecast.LimitResult `json:"end"`
}

type toolLine struct {
	Tool string `json:"tool"`
	Text string `json:"text"`
}

// limitsPayload is bmLimits: what the page "Will it last" shows. A limit that
// is not known has a reason and no number.
type limitsPayload struct {
	Week           *limitReading `json:"week,omitempty"`
	WeekReason     string        `json:"week_reason,omitempty"`
	FiveHour       *limitReading `json:"five_hour,omitempty"`
	FiveHourReason string        `json:"five_hour_reason,omitempty"`
	Tools          []toolLine    `json:"tools"`
	// Helps is what would save on the Claude plan, by the stored turns of the
	// last 7 days.
	Helps []street.Help `json:"helps"`
}

const (
	noMeterText    = "Not measured. Claude Code has not given BurnMon a limit. `znd meter install` turns it on."
	noWeekText     = "Not measured. Claude Code gives no week limit for this login. Team and Enterprise seats do not get it."
	noFiveHourText = "Not measured. Claude Code gives no 5 hour limit for this login."
	noToolText     = "Not measured. BurnMon stores no limit of this tool."
)

func (a *app) dataFolder() string { return filepath.Dir(a.htmlPath) }

func (a *app) limitsPayload(st *store.Store, now time.Time) limitsPayload {
	var p limitsPayload
	reading := func(l *meter.Limit, w forecast.Window) *limitReading {
		if l == nil {
			return nil
		}
		return &limitReading{Limit: *l, End: forecast.LimitEnd(*l, w, now)}
	}
	b := meter.Read(filepath.Join(a.dataFolder(), "meter"), now)
	if b == nil {
		p.WeekReason, p.FiveHourReason = noMeterText, noMeterText
	} else {
		if p.Week = reading(b.SevenDay, forecast.WeekWindow); p.Week == nil {
			p.WeekReason = noWeekText
			if b.SevenDayPassed {
				p.WeekReason = "Not measured. The week limit has reset since the last reading."
			}
		}
		if p.FiveHour = reading(b.FiveHour, forecast.FiveHourWindow); p.FiveHour == nil {
			p.FiveHourReason = noFiveHourText
			if b.FiveHourPassed {
				p.FiveHourReason = "Not measured. The 5 hour limit has reset since the last reading."
			}
		}
	}
	// A tool that is switched off has no line.
	off := toolswitch.Labels(st.HiddenAgents())
	p.Tools = []toolLine{}
	if !slices.Contains(off, "Codex") {
		p.Tools = append(p.Tools, toolLine{"Codex", codexLimitText(st, now)})
	}
	for _, tool := range []string{"Cowork", "Copilot CLI", "Copilot (VS Code)", "Hermes"} {
		if !slices.Contains(off, tool) {
			p.Tools = append(p.Tools, toolLine{tool, noToolText})
		}
	}
	events, err := st.EventsSince(now.Add(-7 * 24 * time.Hour))
	cfg := a.cfgSnapshot()
	if err != nil {
		log.Println("bmLimits:", err)
		p.Helps = []street.Help{{Title: "Not measured", Text: "BurnMon could not read its store."}}
	} else {
		p.Helps = street.Helps(events, now, &cfg)
	}
	return p
}

// codexLimitText reads the newest Codex turn that names its limit. The store
// has no window length, so there is no day on which it is empty.
func codexLimitText(st *store.Store, now time.Time) string {
	const none = "Not measured. BurnMon has no Codex limit with a reset still ahead."
	events, err := st.EventsSince(now.Add(-8 * 24 * time.Hour))
	if err != nil {
		log.Println("bmLimits:", err)
		return "Not measured. BurnMon could not read its store."
	}
	for i := len(events) - 1; i >= 0; i-- {
		e := events[i]
		if e.Agent != "codex" || e.WindowUsed == nil || e.WindowReset == nil {
			continue
		}
		if !e.WindowReset.After(now) {
			return none
		}
		return fmt.Sprintf("%d%% used, resets %s. BurnMon does not store the length of this window.",
			int(math.Round(*e.WindowUsed)), e.WindowReset.In(time.Local).Format("Mon 2 January 15:04"))
	}
	return none
}

func (a *app) lookPath() string { return filepath.Join(a.dataFolder(), look.SettingsFile) }

// lookSettings is bmLook.
func (a *app) lookSettings() look.Settings { return look.LoadSettings(a.lookPath()) }

// saveLook is bmSaveLook.
func (a *app) saveLook(s look.Settings) error { return look.SaveSettings(a.lookPath(), s) }
