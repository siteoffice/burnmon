package nextmove

// Run RP, turn RP.6: repairs of the RP.5 findings that touch the Herdr mods.
// Source checks only: no JavaScript is run (rule A-L6).

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"
)

var modFiles = []string{"main.js", "../burn/main.js", "../znd-settings/main.js", "../znd-viewer/main.js"}

// F1: herdr's gpui-kit.d.ts says focus_handle() belongs in init or a handler, never in
// render. No mod may call it through the render context, and every call sits before the
// first render method.
func TestRP6NoFocusHandleInRender(t *testing.T) {
	for _, f := range modFiles {
		src := readFile(t, f)
		if strings.Contains(src, "rcx.focus_handle") {
			t.Errorf("%s calls focus_handle through the render context", f)
		}
		first := strings.Index(src, "\n  render(cx")
		if first < 0 {
			t.Fatalf("%s has no render method", f)
		}
		for _, m := range regexp.MustCompile(`focus_handle\(`).FindAllStringIndex(src, -1) {
			if m[0] > first {
				t.Errorf("%s calls focus_handle after render starts (offset %d)", f, m[0])
			}
		}
		for _, need := range []string{"fhPool", "fhSeen"} {
			if !strings.Contains(src, need) {
				t.Errorf("%s lacks %s: the handle pool made in init", f, need)
			}
		}
	}
}

// F4: a copy that meets a pending `znd waits` run uses the last finished result, so the
// later of two copies updates every tick instead of never.
func TestRP6WaitsPendingUsesLastResult(t *testing.T) {
	src := readFile(t, "main.js")
	i := strings.Index(src, "async waitsRead(")
	j := strings.Index(src, "\n  tok(name)")
	if i < 0 || j < i {
		t.Fatal("waitsRead not found")
	}
	body := src[i:j]
	if strings.Contains(body, "return undefined") {
		t.Error("a pending slot still returns undefined")
	}
	for _, need := range []string{"slot.last", "last:"} {
		if !strings.Contains(body, need) {
			t.Errorf("waitsRead lacks %q", need)
		}
	}
}

// F7: every failure text of exit_text, in both mods that have one, carries the first
// error line ({stderr}), so a failure is never only "znd failed". Only "0" is a success.
func TestRP6ExitTextCarriesStderr(t *testing.T) {
	for _, f := range []string{"rules.json", "../znd-settings/rules.json"} {
		var r struct {
			ExitText map[string]string `json:"exit_text"`
		}
		if err := json.Unmarshal([]byte(readFile(t, f)), &r); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for code, text := range r.ExitText {
			if code != "0" && !strings.Contains(text, "{stderr}") {
				t.Errorf("%s exit_text[%s] = %q has no {stderr}", f, code, text)
			}
		}
	}
	for _, f := range []string{"main.js", "../znd-settings/main.js"} {
		if !strings.Contains(readFile(t, f), `.replace(/:\s*$/, "")`) {
			t.Errorf("%s leaves a dangling colon when stderr is empty", f)
		}
	}
}
