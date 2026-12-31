//go:build windows || darwin

// glass.go is the Go side of the new look (Glass): the page parts, what loads
// after the first tick, the lanes and the session titles. Classic is page.html
// unchanged; Glass is a second root in the same page.
package main

import (
	_ "embed"
	"encoding/json"
	"log"
	"strings"
	"sync"
	"time"

	"burnmon/internal/live"
	"burnmon/internal/look"
	"burnmon/internal/schema"
	"burnmon/internal/sessionname"
	"burnmon/internal/store"
)

//go:embed glass/glass.html
var glassHTML string

//go:embed glass/glass.css
var glassCSS string

//go:embed glass/glass.js
var glassJS string

//go:embed glass/scenes.js
var glassScenesJS string

const (
	glassStyleMarker  = "<!--BM_GLASS_CSS-->"
	glassMarkupMarker = "<!--BM_GLASS-->"
	glassScriptMarker = "/*BM_GLASS_JS*/"
)

// withGlass puts the style, markup and script of the new look in the page.
// look.css has loose names (.num, .row, .logo), so it sits in a scope that
// starts at the glass root, or at the full map of Glass, and stops before the
// old panels.
func withGlass(page string) string {
	css := "<style id=\"bm-glass\">\n@scope (#glassScope, html.look-glass #mapStage) to (#pageScroll){\n" + look.CSS + "\n}\n" + look.FrameCSS + glassCSS + "</style>"
	page = strings.Replace(page, glassStyleMarker, css, 1)
	page = strings.Replace(page, glassMarkupMarker, glassHTML, 1)
	return strings.Replace(page, glassScriptMarker, ";"+look.FrameJS+glassJS, 1)
}

// lookScripts is what Go runs in the page for Glass, in order: three.js, the
// shared base, the scenes and the fonts. None of it is in the page text.
func lookScripts() []string {
	font, err := json.Marshal(look.FontCSS())
	if err != nil {
		panic(err) // a string always marshals
	}
	return []string{look.ThreeJS, look.BaseJS, glassScenesJS,
		"(function(){var s=document.createElement('style');s.textContent=" + string(font) +
			";document.head.appendChild(s);if(window.__bdevLookReady)window.__bdevLookReady();})();"}
}

// parentsOf maps each helper session to the session it works for.
func parentsOf(events []schema.Event) map[string]string {
	m := map[string]string{}
	for _, e := range events {
		if e.ParentID != "" && e.ParentID != e.SessionID {
			m[e.SessionID] = e.ParentID
		}
	}
	return m
}

const laneSlots = 30

// laneSums is one lane per session: tokens per minute over the 30 minutes that
// start at windowStart, oldest first. A helper counts in its parent's lane.
func laneSums(chart []live.Bucket, windowStart string, parents map[string]string) map[string][]int64 {
	out := map[string][]int64{}
	start, err := time.Parse(time.RFC3339, windowStart)
	if err != nil {
		return out
	}
	for _, b := range chart {
		at, err := time.Parse(time.RFC3339, b.At)
		if err != nil {
			continue
		}
		slot := min(max(int(at.Sub(start)/time.Minute), 0), laneSlots-1)
		for sid, c := range b.BySession {
			// Stop after a few steps, so a loop in the data cannot hang the tick.
			for n := 0; n < 8 && parents[sid] != ""; n++ {
				sid = parents[sid]
			}
			if out[sid] == nil {
				out[sid] = make([]int64, laneSlots)
			}
			out[sid][slot] += c.Fresh + c.CacheWrite + c.CacheRead + c.Output
		}
	}
	return out
}

// titleRef names a session the page wants a title for.
type titleRef struct {
	Vendor  string `json:"v"`
	Session string `json:"s"`
}

// titleLimit caps the store reads one tick can ask for.
const titleLimit = 40

// titleCache keeps a title once it is read: the first message does not change.
// A title goes into the tick only, never into snapshot.json or an export.
type titleCache struct {
	mu sync.Mutex
	m  map[titleRef]string
}

func (c *titleCache) get(st *store.Store, refs []titleRef) map[string]string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.m == nil {
		c.m = map[titleRef]string{}
	}
	if len(refs) > titleLimit {
		refs = refs[:titleLimit]
	}
	out := map[string]string{}
	for _, r := range refs {
		t, ok := c.m[r]
		if !ok {
			var err error
			if t, err = st.FirstTitle(r.Vendor, r.Session); err != nil {
				log.Println("session title:", err)
				continue
			}
			if t == "" {
				continue // not written yet: ask again later
			}
			c.m[r] = t
		}
		out[r.Session] = sessionname.Name(t, "", "", r.Session, time.Time{})
	}
	return out
}
