package nextmove

// Two defects of the Herdr look of 2026-12-01: a copy that started before the
// token file (or the catalog) was in the app home stayed blank for its life, and
// Herdr's exec did not find znd by its bare name ("program not found").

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

// Every view of next-move (banner, waits, views, dock) shows a sentence while
// the token file is missing, and a timer reads the static files again until
// the token file and, for the views list, the catalog have loaded.
func TestTokenFileMissingShowsAndRetries(t *testing.T) {
	if s, _ := rawRules(t)["colour_map_missing"].(string); strings.TrimSpace(s) == "" {
		t.Fatal("rules.json lacks colour_map_missing")
	}
	src := readFile(t, "main.js")
	for _, need := range []string{"this.tokensOk", "rules.colour_map_missing", "renderNoTokens(", "this.catalogOk", "staticMissing()"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	at := strings.Index(src, "render(cx) {")
	if at < 0 || !strings.Contains(src[at:at+200], "if (!this.tokensOk)") {
		t.Error("render does not check the token file before it draws with tokens")
	}
	in := strings.Index(src, "init(initProps, cx) {")
	out := strings.Index(src, "async loadStatic()")
	if in < 0 || out < in || !strings.Contains(src[in:out], "this.staticMissing()") {
		t.Error("init starts no retry of the static files for every view")
	}
}

// The view comes from props() of the herdr module (herdr.d.ts: "The props this
// copy of the mod was given in the layout"). After the token repair the layout
// copies drew, but each drew the default view: the first argument of init did
// not carry the layout props (MEASURED in the shot of turn B4.6). The viewer
// takes its file the same way.
func TestViewFromProps(t *testing.T) {
	for _, f := range []string{"main.js", "../znd-viewer/main.js"} {
		src := readFile(t, f)
		if !herdrImports(src, "props") {
			t.Errorf("%s does not import props from herdr", f)
		}
		if !strings.Contains(src, "const given = props() || initProps || {};") {
			t.Errorf("%s init does not read props()", f)
		}
	}
	if !strings.Contains(readFile(t, "main.js"), "this.kind = given.view ||") {
		t.Error("next-move takes its view from somewhere else than props()")
	}
}

// herdrImports reports whether the import line from "herdr" names the function.
func herdrImports(src, name string) bool {
	for _, l := range strings.Split(src, "\n") {
		if strings.HasPrefix(l, "import {") && strings.Contains(l, `from "herdr"`) {
			return strings.Contains(l, " "+name+",") || strings.Contains(l, " "+name+" }")
		}
	}
	return false
}

// The viewer shows a sentence while the token file is missing, too.
func TestViewerTokenFileMissingShows(t *testing.T) {
	src := readFile(t, "../znd-viewer/main.js")
	for _, need := range []string{"this.tokensOk", "renderNoTokens(", "if (!this.tokensOk)"} {
		if !strings.Contains(src, need) {
			t.Errorf("znd-viewer main.js lacks %q", need)
		}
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
