//go:build windows

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"burnmon/internal/live"
	"burnmon/internal/look"
	"burnmon/internal/pricing"
	"burnmon/internal/schema"
	"burnmon/internal/sections"
	"burnmon/internal/store"
	"burnmon/internal/sysmon"
)

func writeView(t *testing.T, dir, body string) {
	t.Helper()
	if err := os.WriteFile(viewStatePath(dir), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestLookDefault(t *testing.T) {
	dir := t.TempDir()
	if got := loadLook(dir); got != "glass" {
		t.Errorf("no file: %q, want glass", got)
	}
	for _, body := range []string{`{"look": `, `{"look": "neon"}`, `{}`} {
		writeView(t, dir, body)
		if got := loadLook(dir); got != "glass" {
			t.Errorf("%s: %q, want glass", body, got)
		}
	}
	writeView(t, dir, `{"ui_theme": "light", "later_key": 7}`)
	if err := saveLook(dir, "classic"); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(viewStatePath(dir))
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	if m["look"] != "classic" || m["ui_theme"] != "light" || m["later_key"] != float64(7) {
		t.Errorf("after the save the file holds %s", b)
	}
	if err := saveLook(dir, "neon"); err == nil || loadLook(dir) != "classic" {
		t.Error("an unknown look must be refused")
	}
}

func TestSceneViewSaved(t *testing.T) {
	dir := t.TempDir()
	if got := loadSceneView(dir); got != "lanes" {
		t.Errorf("no file: %q, want lanes", got)
	}
	for _, v := range []string{"lanes", "crew", "station"} {
		if err := saveSceneView(dir, v); err != nil {
			t.Fatal(err)
		}
		if got := loadSceneView(dir); got != v {
			t.Errorf("saved %s, loaded %q", v, got)
		}
	}
	if err := saveSceneView(dir, "street"); err == nil || loadSceneView(dir) != "station" {
		t.Error("another word must be refused")
	}
}

func TestUIThemeSystem(t *testing.T) {
	dir := t.TempDir()
	if err := saveUITheme(dir, "system"); err != nil {
		t.Fatal(err)
	}
	if got := loadThemeChoice(dir); got != "system" {
		t.Errorf("loaded %q, want system", got)
	}
	// The older readers know two words: system reads as the default there.
	if got := loadUITheme(dir); got != "dark" {
		t.Errorf("loadUITheme: %q, want dark", got)
	}
}

func hashOf(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// classicParts are the style block and the body markup of page.html, without
// the Look row of the gear and the parts of the switch per tool.
func classicParts(t *testing.T) (style, body string) {
	t.Helper()
	p := strings.ReplaceAll(pageHTML, "\r\n", "\n")
	p = regexp.MustCompile(`(?s)[ ]*<!--look-row-->.*?<!--/look-row-->\n`).ReplaceAllString(p, "")
	p = regexp.MustCompile(`(?s)[ ]*<!--tools-row-->.*?<!--/tools-row-->\n`).ReplaceAllString(p, "")
	p = regexp.MustCompile(`(?s)/\*tools-row\*/\n.*?/\*/tools-row\*/\n`).ReplaceAllString(p, "")
	a, b := strings.Index(p, "<style>"), strings.Index(p, "</style>")
	c, d := strings.Index(p, "<body>"), strings.Index(p, stationMarker)
	if a < 0 || b < a || c < 0 || d < c {
		t.Fatal("page.html lost its parts")
	}
	return p[a:b], p[c:d]
}

// The hashes are those of commit 80a289e: Classic is the page of before.
func TestClassicKept(t *testing.T) {
	style, body := classicParts(t)
	if got := hashOf(style); got != classicStyleHash {
		t.Errorf("the style block changed: %s", got)
	}
	if got := hashOf(body); got != classicBodyHash {
		t.Errorf("the body markup changed: %s", got)
	}
}

func TestGlassPageSize(t *testing.T) {
	page := assemblePage("space", "dark")
	if len(page) > 1_200_000 {
		t.Errorf("the page is %d bytes, over 1.2 MB", len(page))
	}
	if strings.Contains(page, look.ThreeJS[:200]) || strings.Contains(page, "data:font/woff2") {
		t.Error("three.js or a font is in the page; both load after the first tick")
	}
	for _, m := range []string{glassMarkupMarker, glassScriptMarker, glassStyleMarker} {
		if strings.Contains(page, m) {
			t.Errorf("marker %s is still in the page", m)
		}
	}
}

func TestGlassNothingFromTheInternet(t *testing.T) {
	bad := regexp.MustCompile(`(?i)https?://|//fonts\.|@import|\bimport\s*\(|url\(\s*['"]?(?:https?:)?//`)
	for name, body := range map[string]string{"glass.html": glassHTML, "glass.css": glassCSS, "glass.js": glassJS, "scenes.js": glassScenesJS} {
		if m := bad.FindString(body); m != "" {
			t.Errorf("%s reaches out: %q", name, m)
		}
	}
}

func TestLookCSSScoped(t *testing.T) {
	page := assemblePage("space", "dark")
	open := "@scope (#glassScope, html.look-glass #mapStage) to (#pageScroll){\n"
	i := strings.Index(page, open)
	if i < 0 || strings.Count(page, look.CSS) != 1 || !strings.Contains(page, open+look.CSS+"\n}") {
		t.Fatal("look.css must sit once, inside the scope of the glass root")
	}
	if n := strings.Count(look.CSS, "{") - strings.Count(look.CSS, "}"); n != 0 {
		t.Errorf("look.css braces are off by %d, so the scope would end early", n)
	}
	if !strings.Contains(page, `<div id="glassScope">`) {
		t.Error("no scope root in the markup")
	}
}

func TestGlassEveryPartHasAPlace(t *testing.T) {
	m := regexp.MustCompile(`(?s)var GL_PLACES = \{(.*?)\n  \};`).FindStringSubmatch(glassJS)
	if m == nil {
		t.Fatal("glass.js has no GL_PLACES table")
	}
	for _, id := range sections.IDs {
		if !regexp.MustCompile(`(?m)^\s*` + id + `:\s*\[`).MatchString(m[1]) {
			t.Errorf("part %s has no place in Glass", id)
		}
	}
}

func TestLaneSums(t *testing.T) {
	start := time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC)
	chart := make([]live.Bucket, 180) // 30 minutes of 10 s slots
	for i := range chart {
		chart[i] = live.Bucket{At: start.Add(time.Duration(i) * 10 * time.Second).Format(time.RFC3339), BySession: map[string]live.ClassCounts{}}
	}
	chart[0].BySession["p"] = live.ClassCounts{Fresh: 1, Output: 2}
	chart[5].BySession["helper"] = live.ClassCounts{CacheRead: 4}
	chart[179].BySession["other"] = live.ClassCounts{CacheWrite: 8}
	parents := parentsOf([]schema.Event{{SessionID: "helper", ParentID: "p"}, {SessionID: "p"}})
	got := laneSums(chart, start.Format(time.RFC3339), parents)
	if len(got) != 2 || got["helper"] != nil {
		t.Fatalf("lanes: %v", got)
	}
	if len(got["p"]) != 30 || len(got["other"]) != 30 {
		t.Fatalf("want 30 slots: %d, %d", len(got["p"]), len(got["other"]))
	}
	if got["p"][0] != 7 || got["other"][29] != 8 {
		t.Errorf("p[0]=%d other[29]=%d, want 7 and 8", got["p"][0], got["other"][29])
	}
	var sum int64
	for _, l := range got {
		for _, v := range l {
			sum += v
		}
	}
	if sum != 15 {
		t.Errorf("the lanes hold %d tokens, the chart 15", sum)
	}
}

func TestOpenAppRefusesUnknownID(t *testing.T) {
	started := ""
	env := appEnv{
		window: func(string) uintptr { return 0 },
		find:   func(string) string { return `C:\made\up.exe` },
		start:  func(p string) error { started = p; return nil },
		raise:  func(uintptr) {},
	}
	for _, id := range []string{"", "glim", `C:\Windows\notepad.exe`} {
		if err := env.open(id); err == nil {
			t.Errorf("open %q: want an error", id)
		}
	}
	if started != "" {
		t.Errorf("an unknown id started %s", started)
	}
	if err := env.open("90days"); err != nil || started == "" {
		t.Errorf("90days: %v, started %q", err, started)
	}
}

func TestAppMissingGivesReason(t *testing.T) {
	raised := uintptr(0)
	env := appEnv{
		window: func(string) uintptr { return 0 },
		find:   func(string) string { return "" },
		start:  func(string) error { t.Fatal("nothing to start"); return nil },
		raise:  func(h uintptr) { raised = h },
	}
	for _, id := range appIDs {
		s := env.status()[id]
		if s.OK || s.Reason == "" {
			t.Errorf("%s: %+v, want off with a reason", id, s)
		}
		if err := env.open(id); err == nil {
			t.Errorf("open %s: want an error", id)
		}
	}
	env.window = func(string) uintptr { return 42 }
	if s := env.status()["terminals"]; !s.OK {
		t.Errorf("a running window: %+v", s)
	}
	if err := env.open("90days"); err != nil || raised != 42 {
		t.Errorf("a running window is brought forward: %v, %d", err, raised)
	}
	mac := appEnv{off: "not built for the Mac yet"}
	if s := mac.status()["90days"]; s.OK || s.Reason != "not built for the Mac yet" {
		t.Errorf("mac: %+v", s)
	}
}

func TestTitlesStayLocal(t *testing.T) {
	const madeUp = "made up title zq81"
	st, err := store.Open(filepath.Join(t.TempDir(), "burnmon.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	now := time.Now()
	ev := []schema.Event{{Vendor: "anthropic", Agent: "claude-code", SessionID: "s1", RequestID: "r1", At: now.Add(-time.Minute), Model: "claude-made-up", Project: "demo", Title: madeUp, Input: 5, Output: 5}}
	if err := st.UpsertEvents(ev); err != nil {
		t.Fatal(err)
	}
	var c titleCache
	got := c.get(st, []titleRef{{Vendor: "anthropic", Session: "s1"}, {Vendor: "anthropic", Session: "none"}})
	if got["s1"] != madeUp || len(got) != 1 {
		t.Fatalf("titles: %v", got)
	}
	// The snapshot file.
	a := &app{cfg: pricing.Defaults()}
	snap := filepath.Join(t.TempDir(), "snapshot.json")
	if err := a.newSnapshotWriter(st, snap).Once(); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(snap)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), madeUp) {
		t.Error("the title is in snapshot.json")
	}
	// The export.
	sys, err := sysmon.Open(filepath.Join(t.TempDir(), "sys.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer sys.Close()
	bundle, err := buildExportBundle(st, sys, &a.cfg, now.Add(-24*time.Hour), now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	out, err := json.Marshal(bundle)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), madeUp) {
		t.Error("the title is in the export")
	}
}

const (
	classicStyleHash = "825c0725677accf8f5ef8866a953f1f7ac08c07a8cba2a852acab01637900414"
	classicBodyHash  = "aacc1c4bb6c3094d5c083ddee2c7a38d6600fb9edf1c061f55f4f5de353a8011"
)
