//go:build windows || darwin

package main

import (
	"burnmon/internal/testexec"
	"os/exec"
	"strings"
	"testing"
)

// RP.3 Q1 (rule 13, 2026-12-02): a single click opens. On the lamp, a click on a ticker row opens
// BurnMon Dev. A click on Glim already has a job (the next line), so the double click stays
// there: chosen by lane A, for the gate. The Station canvas double click fits the camera and
// opens nothing; a click on an agent already opens it.
func TestLampTickerRowOpensOnOneClick(t *testing.T) {
	click := between(t, lampHTML, "document.addEventListener('click',function(e){\n  if(!e.target.closest||!e.target.closest('.trow'))return;", "});")
	if !strings.Contains(click, "lampOpenDev()") {
		t.Error("a click on a ticker row does not open BurnMon Dev")
	}
	dbl := between(t, lampHTML, "document.addEventListener('dblclick',function(e){", "});")
	if strings.Contains(dbl, ".trow") {
		t.Error("the double click still opens from a ticker row; the single click does that now")
	}
	if !strings.Contains(dbl, "closest('#hang')") || !strings.Contains(dbl, "lampOpenDev()") {
		t.Error("the double click on Glim no longer opens BurnMon Dev")
	}
}

func between(t *testing.T, s, from, to string) string {
	t.Helper()
	i := strings.Index(s, from)
	if i < 0 {
		t.Fatalf("lamp.html lacks %q", from)
	}
	rest := s[i+len(from):]
	j := strings.Index(rest, to)
	if j < 0 {
		t.Fatalf("lamp.html has no %q after %q", to, from)
	}
	return rest[:j]
}

// RP.3 Q16 (run U F3, rule 15): one word per meaning. The list says "your turn" for a session
// that waits on the person, as Waits on you does, and Plain says "ended" for dormant. No state
// word of the list is the word of another state in the Plain table, and "idle" is gone.
func TestSessionStateWordsHaveOneMeaning(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	i := strings.Index(pageHTML, "var SEC_STATE_PLAIN = {")
	j := strings.Index(pageHTML, "var SES_STATE_WORD = {")
	if i < 0 || j < 0 {
		t.Fatal("page.html lacks SEC_STATE_PLAIN or SES_STATE_WORD")
	}
	js := pageHTML[i:i+strings.Index(pageHTML[i:], "};")+2] + "\n" + pageHTML[j:j+strings.Index(pageHTML[j:], "};")+2] + `
// the list state that each Plain state means, where they mean the same
var same = {dormant: 'ended', waiting: 'your_turn'};
var bad = [];
Object.keys(SES_STATE_WORD).forEach(function(ls) {
  var w = SES_STATE_WORD[ls];
  Object.keys(SEC_STATE_PLAIN).forEach(function(ps) {
    if (SEC_STATE_PLAIN[ps] === w && same[ps] !== ls) bad.push(w + ' is list ' + ls + ' and plain ' + ps);
  });
});
// both mean the same state, so both read the same word (RP.5 F12)
Object.keys(same).forEach(function(ps) { if (SEC_STATE_PLAIN[ps] !== SES_STATE_WORD[same[ps]]) bad.push('plain ' + ps + ' reads ' + SEC_STATE_PLAIN[ps] + ' but list ' + same[ps] + ' reads ' + SES_STATE_WORD[same[ps]]); });
if (SES_STATE_WORD.your_turn !== 'your turn') bad.push('your_turn reads ' + SES_STATE_WORD.your_turn);
if (SEC_STATE_PLAIN.dormant !== 'ended') bad.push('plain dormant reads ' + SEC_STATE_PLAIN.dormant);
Object.keys(SES_STATE_WORD).forEach(function(k) { if (SES_STATE_WORD[k] === 'idle') bad.push('idle word in list'); });
console.log(bad.join('; ') || 'ok');`
	b, err := testexec.Command(node, "-e", js).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, b)
	}
	if got := strings.TrimSpace(string(b)); got != "ok" {
		t.Errorf("state words: %s", got)
	}
	body := between(t, pageHTML, "function sesListHTML(rows, plain){", "\n  }\n")
	if !strings.Contains(body, "SES_STATE_WORD[st]") {
		t.Error("the list does not print its state through SES_STATE_WORD")
	}
}
