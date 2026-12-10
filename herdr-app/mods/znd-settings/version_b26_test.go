package zndsettings

// Run B26, step 11: the Settings page shows one line with the znd version, each installed mod with its
// commit or "no stamp", and the active layout. A mod whose commit differs from znd's shows the word
// older, newer or differs with a square mark. The parse is a pure function, run here in node.

import (
	"burnmon/internal/testexec"
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
)

func fnCut(t *testing.T, src, name string) string {
	t.Helper()
	i := strings.Index(src, "\nfunction "+name+"(")
	if i < 0 {
		t.Fatalf("function %s not found in main.js", name)
	}
	j := strings.Index(src[i+1:], "\n}\n")
	if j < 0 {
		t.Fatalf("end of function %s not found", name)
	}
	return src[i+1 : i+1+j+3]
}

func TestVersionParts(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	src := readFile(t, "main.js")
	script := "const rules = " + readFile(t, "rules.json") + ";\n" + fnCut(t, src, "versionParts") + `
const out = {};
out.same = versionParts(rules, "znd 0.1.0 (7485df6, 2026-12-09)", { git: { commit: "7485df6", date: "2026-12-09" } }, "groundwork");
out.mix = versionParts(rules, "znd 0.1.0 (7485df6, 2026-12-09)", { git: { commit: "abc1234", date: "2026-12-01" }, burn: { commit: "def5678", date: "2026-12-10" }, rules: null }, "main");
out.unstamped = versionParts(rules, "znd 0.1.0 (no stamp)", {}, "");
out.none = versionParts(rules, "", {}, "");
console.log(JSON.stringify(out));
`
	cmd := testexec.Command(node, "-e", script)
	b, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, b)
	}
	var m map[string]struct {
		Text string `json:"text"`
		Mods []struct {
			Name, State string
			Mark        bool
		} `json:"mods"`
	}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("%v\n%s", err, b)
	}
	if !strings.Contains(m["same"].Text, "znd 0.1.0 (7485df6, 2026-12-09)") || !strings.Contains(m["same"].Text, "groundwork") {
		t.Errorf("same text = %q", m["same"].Text)
	}
	if len(m["same"].Mods) != 1 || m["same"].Mods[0].State != "same" || m["same"].Mods[0].Mark {
		t.Errorf("same mods = %+v", m["same"].Mods)
	}
	got := map[string]string{}
	marks := map[string]bool{}
	for _, mod := range m["mix"].Mods {
		got[mod.Name] = mod.State
		marks[mod.Name] = mod.Mark
	}
	if got["git"] != "older" || got["burn"] != "newer" || got["rules"] != "nostamp" || !marks["git"] || !marks["burn"] || !marks["rules"] {
		t.Errorf("mix = %v marks %v", got, marks)
	}
	if !strings.Contains(m["unstamped"].Text, "no stamp") {
		t.Errorf("unstamped text = %q", m["unstamped"].Text)
	}
	if m["none"].Text == "" {
		t.Error("an empty --version answer gives an empty line")
	}
}

func TestVersionLineIsDrawnOnce(t *testing.T) {
	src := readFile(t, "main.js")
	if !strings.Contains(src, `["--version"]`) || !strings.Contains(src, `"/stamp.json"`) || !strings.Contains(src, `shared("layout")`) {
		t.Error("the page must read znd --version, each stamp.json and the layout name")
	}
	if !strings.Contains(src, `id("version-line")`) {
		t.Error("the version line row is missing")
	}
	if strings.Contains(src, "writeTextFile") {
		t.Error("the page writes no file")
	}
}
