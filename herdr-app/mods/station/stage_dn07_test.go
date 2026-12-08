package station

// Run DN, turn DN.07 (repair of C:\ZND\10_holding\04_assets\2026-12-07_dn_site_diff.md): B1, the world view
// top bar and the night bar must read one count line with done; P5, a wait count of zero is not red; P10,
// No.Far does not say a hut sign's words; P11, the join sits on the word before it, so no comma floats.
// No JavaScript runs: main.js is read as source, stage.json as data, the pure rule is mirrored in Go.

import (
	"encoding/json"
	"strings"
	"testing"
)

type dn7Stage struct {
	Topbar struct {
		Counts      string
		CountsWords []string `json:"counts_words"`
		Join        string
		NeedsTok    string `json:"needs_tok"`
	}
	Nofar struct{ Lines []string }
}

func dn7Load(t *testing.T) dn7Stage {
	t.Helper()
	var s dn7Stage
	if err := json.Unmarshal([]byte(readFile(t, dnScene+"/stage.json")), &s); err != nil {
		t.Fatal(err)
	}
	return s
}

func dn7Line(segs []dn5Seg) string {
	var l string
	for _, s := range segs {
		l += s.Txt
	}
	return strings.TrimSpace(l)
}

// B1: the top bar of the world view and the night bar take the same words, so the two lines agree for every cast.
func TestDN07TopBarCountsAgreeWithTheNightBar(t *testing.T) {
	S := dn7Load(t)
	var night []string
	for _, x := range dn5Load(t).Texts {
		if x.ID == "counts" {
			for _, w := range x.Words.([]interface{}) {
				night = append(night, w.(string))
			}
		}
	}
	if len(S.Topbar.CountsWords) != 4 {
		t.Fatalf("topbar.counts_words = %v, want four words with done", S.Topbar.CountsWords)
	}
	for i, w := range S.Topbar.CountsWords {
		if strings.ToUpper(w) != strings.ToUpper(night[i]) {
			t.Errorf("topbar word %d = %q, night bar word = %q", i, w, night[i])
		}
	}
	for _, c := range [][4]int{{3, 1, 0, 1}, {7, 3, 1, 3}, {0, 0, 0, 1}} {
		top := dn7Line(dn5Segments(S.Topbar.CountsWords, S.Topbar.Join, S.Topbar.NeedsTok, c[0], c[1], c[2], c[3]))
		bar := dn7Line(dn5Segments(night, ", ", "state_needs_you", c[0], c[1], c[2], c[3]))
		if strings.ToUpper(top) != bar {
			t.Errorf("cast %v: top bar %q, night bar %q", c, top, bar)
		}
	}
	bar := fnBody(t, readFile(t, "main.js"), "  renderStageBar() {")
	if !strings.Contains(bar, "stageCountSegments(") || !strings.Contains(bar, "counts_words") {
		t.Error("renderStageBar must build its counts from counts_words with stageCountSegments")
	}
}

// N4: the old scene building-site keeps its own count line.
func TestDN07OldSceneKeepsItsCounts(t *testing.T) {
	old := readFile(t, "../../scenes/building-site/stage.json")
	if !strings.Contains(old, `"counts": "{working} working, {needs} needs you, {idle} idle"`) || strings.Contains(old, "counts_words") {
		t.Error("the scene building-site must keep its counts line as run DA2 built it")
	}
}

// P5: a wait count of zero takes no token; a real wait does. P11: the join belongs to the word before it.
func TestDN07SegmentsZeroWaitAndJoin(t *testing.T) {
	S := dn7Load(t)
	for _, s := range dn5Segments(S.Topbar.CountsWords, S.Topbar.Join, S.Topbar.NeedsTok, 2, 0, 0, 1) {
		if s.Tok != "" {
			t.Errorf("segment %q has token %q with no wait", s.Txt, s.Tok)
		}
	}
	got := false
	for _, s := range dn5Segments(S.Topbar.CountsWords, S.Topbar.Join, S.Topbar.NeedsTok, 2, 1, 0, 1) {
		if s.Tok == "state_needs_you" {
			got = true
		}
		if strings.TrimSpace(s.Txt) == "," {
			t.Errorf("a segment holds only the join %q: it floats", s.Txt)
		}
	}
	if !got {
		t.Error("a wait count of one must take the wait token")
	}
	fn := fnBody(t, stageSrc(t), "function stageCountSegments(T, c) {")
	if !strings.Contains(fn, "> 0") {
		t.Error("stageCountSegments must give the wait token only for a count above zero")
	}
	if strings.Contains(fn, `out.push({ txt: T.join || ", ", tok: "" })`) {
		t.Error("stageCountSegments must not push the join as a segment of its own")
	}
}

// P10: his lines are not the words of an agent's sign.
func TestDN07NoFarSaysNoSignWords(t *testing.T) {
	for _, l := range dn7Load(t).Nofar.Lines {
		if strings.EqualFold(l, "hub pass") {
			t.Errorf("No.Far says %q, the sign of the hut agent", l)
		}
	}
}
