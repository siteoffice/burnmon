package statewords

// Run B42, repair round of turn B42.4: the findings of the blind check (F1, F2, F4, F5, F6, F7, F3 words, F8).

import (
	"encoding/json"
	"strings"
	"testing"
)

// fnBody returns the source of one method from its first line to the next line that closes a method.
func fnBody(src, start string) string {
	i := strings.Index(src, start)
	if i < 0 {
		return ""
	}
	rest := src[i:]
	j := strings.Index(rest, "\n  }\n")
	if j < 0 {
		return rest
	}
	return rest[:j]
}

// F1: showPanel keeps the panel child; every Back path of World and Theme puts the dock back.
func TestBackFromWorldAndThemeRestoresTheDockPanel(t *testing.T) {
	nm := modSource(t, "next-move")
	if !strings.Contains(fnBody(nm, "  showPanel(panel, child) {"), `setShared("znd.panel.child", child)`) {
		t.Error("showPanel does not keep the panel child")
	}
	for _, m := range []string{"next-move", "burn", "station"} {
		src := modSource(t, m)
		if !strings.Contains(src, "  restorePanel() {") {
			t.Errorf("%s has no restorePanel", m)
		}
		if !strings.Contains(fnBody(src, "  backView(own) {"), "this.restorePanel()") {
			t.Errorf("%s backView does not restore the dock panel", m)
		}
	}
	if !strings.Contains(fnBody(modSource(t, "station"), "  goBackThemes() {"), "this.restorePanel()") {
		t.Error("station goBackThemes does not restore the dock panel")
	}
}

// F2: Save names the tab that holds the change, else the selected tab.
func TestSaveNamesThePendingTab(t *testing.T) {
	var o struct{ Pending, Selected string }
	js := []string{modFunc(t, "znd-settings", "saveTabName")}
	nodeJSON(t, js, `({ Pending: saveTabName("Weeks", "Lamp"), Selected: saveTabName("", "Lamp") })`, &o)
	if o.Pending != "Weeks" || o.Selected != "Lamp" {
		t.Errorf("%+v", o)
	}
	if !strings.Contains(fnBody(modSource(t, "znd-settings"), "  renderStrip() {"), "saveTabName(this.pendingTab(), this.tab)") {
		t.Error("the strip does not label Save with the pending tab")
	}
}

// F4: the empty sentence shows on every scene kind when no space is open and no demo runs.
func TestEmptyRoomSentenceShowsOnEverySceneKind(t *testing.T) {
	var o struct{ NoSpace, WithRooms, Demo bool }
	js := []string{modFunc(t, "station", "worldIsEmpty")}
	nodeJSON(t, js, `({ NoSpace: worldIsEmpty(0, false), WithRooms: worldIsEmpty(2, false), Demo: worldIsEmpty(0, true) })`, &o)
	if !o.NoSpace || o.WithRooms || o.Demo {
		t.Errorf("%+v", o)
	}
	body := fnBody(modSource(t, "station"), "  renderFloor(_cx) {")
	if !strings.Contains(body, "worldIsEmpty(") || strings.Index(body, "this.renderEmptyRoom()") < strings.Index(body, "this.renderPlace()") {
		t.Error("renderFloor does not draw the empty room after every scene branch")
	}
}

// F5: the grid floor has no wheel zoom; the pan is bound; Back resets zoom and pan.
func TestSceneZoomAndPanAreBoundAndReset(t *testing.T) {
	var o struct {
		Place, Stage, Grid, None bool
		Far                      []float64
	}
	js := []string{modFunc(t, "station", "sceneMoves"), modFunc(t, "station", "scenePan")}
	nodeJSON(t, js, `({ Place: sceneMoves({ kind: "place" }), Stage: sceneMoves({ kind: "stage" }), Grid: sceneMoves({ kind: "grid" }), None: sceneMoves(null),
		Far: scenePan([0, 0], [5000, -5000], { x: 0, y: 0, w: 400, h: 300 }, { x: 100, y: 100 }) })`, &o)
	if !o.Place || !o.Stage || o.Grid || o.None {
		t.Errorf("sceneMoves %+v", o)
	}
	if len(o.Far) != 2 || o.Far[0] != 200 || o.Far[1] != -150 {
		t.Errorf("pan is not bound to half the scene: %v", o.Far)
	}
	src := modSource(t, "station")
	if !strings.Contains(fnBody(src, "  sceneWheel(ctrlZoom) {"), "sceneMoves(this.scene)") {
		t.Error("the scene wheel does not skip the grid floor")
	}
	for _, f := range []string{"  goBack() {", "  goBackThemes() {"} {
		if !strings.Contains(fnBody(src, f), "this.resetScene()") {
			t.Errorf("%s does not reset zoom and pan", f)
		}
	}
}

// F6: the Theme gallery body and the Plan day items carry a count row under the thin bar.
func TestScrollingSectionsHaveACountRow(t *testing.T) {
	st := modSource(t, "station")
	for _, need := range []string{"this.themesScroll = ScrollHandle.new()", ".track_scroll(this.themesScroll)", `"themes-more"`} {
		if !strings.Contains(st, need) {
			t.Errorf("station lacks %s", need)
		}
	}
	pl := modSource(t, "plan")
	for _, need := range []string{"this.dayScroll = ScrollHandle.new()", "parts.dayScroll", `"-daymore"`} {
		if !strings.Contains(pl, need) {
			t.Errorf("plan lacks %s", need)
		}
	}
}

// F7: the compact Theme panel names the step the rail really takes.
func TestCompactThemeFootIsTrue(t *testing.T) {
	var r struct {
		Words map[string]string `json:"words"`
	}
	if err := json.Unmarshal(appFile(t, "mods/station/rules.json"), &r); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(r.Words["foot_compact"], "full view") || r.Words["foot_compact"] == "" {
		t.Errorf("foot_compact: %q", r.Words["foot_compact"])
	}
}

// F3 (words): Settings and Plan say what they read while they wait.
func TestLoadingWordsNameTheSource(t *testing.T) {
	var s struct {
		ViewWords map[string]string `json:"view_words"`
	}
	if err := json.Unmarshal(appFile(t, "mods/znd-settings/rules.json"), &s); err != nil {
		t.Fatal(err)
	}
	// Run B43: the word is the chrome pattern "reading {source}", the source is filled in by settingsState.
	if s.ViewWords["loading"] != "reading {source}" {
		t.Errorf("settings loading: %q", s.ViewWords["loading"])
	}
	if strings.Contains(fnBody(modSource(t, "znd-settings"), "  render(cx) {"), `"Loading"`) {
		t.Error("settings still draws the bare word Loading")
	}
	if strings.Contains(modSource(t, "plan"), `child("Loading")`) {
		t.Error("plan still draws the bare word Loading")
	}
}

// F8: the picker and skin card code of the old Theme view stays, because older tests pin it, and says so in one
// comment above it.
func TestKeptThemeCodeSaysWhy(t *testing.T) {
	src := modSource(t, "station")
	if !strings.Contains(src, "// Kept, not drawn: since run B42") {
		t.Error("the unused picker and skin code has no comment that says why it stays")
	}
}
