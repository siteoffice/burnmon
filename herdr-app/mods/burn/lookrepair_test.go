package burn

// Two defects of the Herdr look of 2026-12-01. (1) A copy that started before
// the token file was in the app home kept an empty token map for its life, so
// every colour fell back to the theme foreground and the zone drew foreground
// on foreground: nothing to see. (2) Herdr's exec did not find znd by its bare
// name ("program not found", read from the Burn slot in shared.json), so the
// collector never gave data and the panel kept the old file.

import (
	"encoding/json"
	"strings"
	"testing"
)

// A missing token file shows a sentence in the zone, and the data timer reads
// the file again until it loads; the copy does not stay blank.
func TestTokenFileMissingShowsAndRetries(t *testing.T) {
	r := loadRules(t)
	if strings.TrimSpace(r.Words["colour_map_missing"]) == "" {
		t.Fatal("rules.json words lacks colour_map_missing")
	}
	src := readFile(t, "main.js")
	for _, need := range []string{"this.tokensOk", "words.colour_map_missing", "if (!this.tokensOk) await this.loadStatic()", "renderNoTokens("} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	at := strings.Index(src, "render(cx) {")
	if at < 0 || !strings.Contains(src[at:at+200], "if (!this.tokensOk)") {
		t.Error("render does not check the token file before it draws with tokens")
	}
}

// The view comes from props() of the herdr module (herdr.d.ts: "The props this
// copy of the mod was given in the layout"). After the token repair the layout
// copies drew, but each drew the default view: the first argument of init did
// not carry the layout props (MEASURED in the shot of turn B4.6).
func TestViewFromProps(t *testing.T) {
	src := readFile(t, "main.js")
	imported := false
	for _, l := range strings.Split(src, "\n") {
		if strings.HasPrefix(l, "import {") && strings.Contains(l, `from "herdr"`) {
			imported = strings.Contains(l, " props,") || strings.Contains(l, " props }")
		}
	}
	if !imported {
		t.Error("main.js does not import props from herdr")
	}
	if !strings.Contains(src, "const given = props() || initProps || {};") || !strings.Contains(src, "this.kind = given.view ||") {
		t.Error("init does not take the view from props()")
	}
}

// A "collecting" mark older than the collector bound is no run: the copy that
// set it was reloaded or closed and its task stopped, and shared() keeps the
// mark, even over a restart. MEASURED in turn B4.6: collecting true for over
// six minutes after a reload, and no copy started the collector again.
func TestStaleCollectingMarkExpires(t *testing.T) {
	src := readFile(t, "main.js")
	for _, fn := range []string{"function mayCollect", "function headerWord"} {
		start := strings.Index(src, fn)
		if start < 0 {
			t.Fatalf("no %s", fn)
		}
		body := src[start : start+strings.Index(src[start:], "\n}\n")]
		if !strings.Contains(body, "isCollecting(rules, st, nowMs)") {
			t.Errorf("%s reads the collecting mark without its age", fn)
		}
	}
	start := strings.Index(src, "function isCollecting")
	if start < 0 {
		t.Fatal("no function isCollecting")
	}
	body := src[start : start+strings.Index(src[start:], "\n}\n")]
	if !strings.Contains(body, "rules.collector.timeout_ms") || !strings.Contains(body, "st.lastStartMs") {
		t.Error("isCollecting does not bound the mark by the collector timeout")
	}
}

// The collector runs znd by its bare name only. No fallback path stays in
// rules.json or main.js (Wilco, 2026-12-02, B4.8), and "not found" shows the
// words of the Next move spec.
func TestCollectorBareNameOnly(t *testing.T) {
	rules := readFile(t, "rules.json")
	src := readFile(t, "main.js")
	for name, text := range map[string]string{"rules.json": rules, "main.js": src} {
		for _, bad := range []string{"fallbacks", "Programs/znd", "AppData", "znd.exe", "{home}"} {
			if strings.Contains(text, bad) {
				t.Errorf("%s still holds %q", name, bad)
			}
		}
	}
	start := strings.Index(src, "function collectorRun")
	if start < 0 {
		t.Fatal("no function collectorRun")
	}
	end := strings.Index(src[start:], "\n}\n")
	if end < 0 {
		t.Fatal("collectorRun has no end")
	}
	fn := src[start : start+end]
	if !strings.Contains(fn, "rules.collector.program") || strings.Contains(fn, "for (const program") {
		t.Error("collectorRun does not run rules.collector.program once")
	}
	var raw struct {
		Words map[string]string `json:"words"`
	}
	if err := json.Unmarshal([]byte(rules), &raw); err != nil {
		t.Fatal(err)
	}
	if got := raw.Words["no_znd"]; got != "znd not found; install it from the catalog" {
		t.Errorf("words.no_znd = %q, want the Next move spec words", got)
	}
	if !strings.Contains(src, "words.no_znd") {
		t.Error("main.js does not show words.no_znd when the program is not found")
	}
}
