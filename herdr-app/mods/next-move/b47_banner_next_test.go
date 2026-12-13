package nextmove

// Run B47: under "Nothing waits on you" the banner shows the next fixed date, in secondary text. The date comes
// from the shared slot that the Hub pass panel writes after each deadlines read. No date: no second line.

import (
	"burnmon/internal/testexec"
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
)

func runBannerNext(t *testing.T, slot string) map[string]interface{} {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	src := readFile(t, "main.js")
	var fns strings.Builder
	for _, sig := range []string{"function fill(", "function pad2(", "function fmtAge(", "function bannerNextLine(", "function bannerState("} {
		fns.WriteString(meterTopFunc(t, src, sig))
	}
	js := `const rules = JSON.parse(require("fs").readFileSync("rules.json", "utf8"));
` + fns.String() + `
const st = { err: null, loaded: true, items: [], nextMove: null, slowNote: "", staleNote: "" };
const line = bannerNextLine(rules, ` + slot + `);
const view = bannerState(rules, Object.assign({}, st, { nextLine: line }), null, null);
console.log(JSON.stringify({ line: line, state: view.state, text: view.text, secondary: view.secondary }));`
	out, err := testexec.Command(node, "-e", js).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, out)
	}
	s := strings.TrimSpace(string(out))
	if i := strings.LastIndex(s, "\n"); i >= 0 {
		s = s[i+1:]
	}
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		t.Fatalf("node output %q: %v", out, err)
	}
	return m
}

func TestEmptyBannerShowsTheNextDateInSecondaryText(t *testing.T) {
	m := runBannerNext(t, `"2026-12-19"`)
	if m["state"] != "empty" || m["text"] != "Nothing waits on you" {
		t.Fatalf("empty banner = %v", m)
	}
	if !strings.Contains(m["secondary"].(string), "2026-12-19") || !strings.HasPrefix(m["secondary"].(string), "Next") {
		t.Errorf("secondary = %q, want the next date after the word Next", m["secondary"])
	}
}

func TestEmptyBannerHasNoSecondLineWithoutADate(t *testing.T) {
	for _, slot := range []string{`""`, `undefined`, `null`, `"   "`} {
		m := runBannerNext(t, slot)
		if m["secondary"] != "" {
			t.Errorf("slot %s: secondary = %q, want nothing", slot, m["secondary"])
		}
	}
}

func TestBannerReadsTheDateSlotOfTheHubPass(t *testing.T) {
	src := readFile(t, "main.js")
	if !strings.Contains(src, `const DEADLINE_SLOT = "znd.deadline.next"`) {
		t.Error("next-move lacks the shared slot name znd.deadline.next")
	}
	body := fnBody(t, src, "renderBanner(cx) {", "\n  demoTag()")
	if !strings.Contains(body, "bannerNextLine(this.rules, shared(DEADLINE_SLOT))") {
		t.Error("renderBanner does not read the date slot")
	}
}
