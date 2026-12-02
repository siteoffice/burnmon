package zndsettings

// Two defects of the Herdr look of 2026-12-01: a copy that started before the
// token file was in the app home stayed blank for its life, and Herdr's exec
// did not find znd by its bare name ("program not found").

import (
	"encoding/json"
	"strings"
	"testing"
)

func rawRules(t *testing.T) map[string]any {
	t.Helper()
	m := map[string]any{}
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// The page shows a sentence while the token file is missing, and each refresh
// (on open and after Confirm; no timer, call C9) reads it again.
func TestTokenFileMissingShowsAndRetries(t *testing.T) {
	if s, _ := rawRules(t)["colour_map_missing"].(string); strings.TrimSpace(s) == "" {
		t.Fatal("rules.json lacks colour_map_missing")
	}
	src := readFile(t, "main.js")
	for _, need := range []string{"this.tokensOk", "rules.colour_map_missing", "renderNoTokens(", "if (!this.tokensOk) await this.loadStatic()"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	at := strings.Index(src, "render(cx) {")
	if at < 0 || !strings.Contains(src[at:at+300], "if (!this.tokensOk)") {
		t.Error("render does not check the token file before it draws with tokens")
	}
}

// zndRun runs znd by its bare name only. No fallback path stays in rules.json
// or main.js (Wilco, 2026-12-02, B4.8), and "not found" shows the Next move
// spec words.
func TestZndBareNameOnly(t *testing.T) {
	rules := readFile(t, "rules.json")
	src := readFile(t, "main.js")
	for name, text := range map[string]string{"rules.json": rules, "main.js": src} {
		for _, bad := range []string{"znd_fallbacks", "Programs/znd", "AppData", "znd.exe", "{home}"} {
			if strings.Contains(text, bad) {
				t.Errorf("%s still holds %q", name, bad)
			}
		}
	}
	if got, _ := rawRules(t)["no_znd_text"].(string); got != "znd not found; install it from the catalog" {
		t.Errorf("no_znd_text = %q, want the Next move spec words", got)
	}
	start := strings.Index(src, "function zndRun")
	if start < 0 {
		t.Fatal("no function zndRun")
	}
	end := strings.Index(src[start:], "\n}\n")
	if end < 0 {
		t.Fatal("zndRun has no end")
	}
	fn := src[start : start+end]
	if !strings.Contains(fn, `exec("znd"`) || strings.Contains(fn, "for (const program") {
		t.Error("zndRun does not run znd by its bare name once")
	}
}
