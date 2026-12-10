package rulespanel

// Run B26, turn B26.4 (findings F6 and F7 of the blind check): the viewer helper is one text in every mod
// that opens the viewer, and closing the viewer returns to the view that was showing before it.

import (
	"encoding/json"
	"os/exec"
	"strings"
	"testing"

	"burnmon/internal/testexec"
)

// methodSource is a class method of main.js from its two-space indent to the next method.
func methodSource(t *testing.T, src, name string) string {
	t.Helper()
	i := strings.Index(src, "\n  "+name+"(")
	if i < 0 {
		t.Fatalf("method %s not found", name)
	}
	j := strings.Index(src[i+1:], "\n  }\n")
	if j < 0 {
		t.Fatalf("end of method %s not found", name)
	}
	return src[i+1 : i+1+j+5]
}

// A mod cannot import another mod, so each one holds a copy of the viewer helper. One test keeps the
// copies the same text, so a change in one mod fails until the others follow (rule 16).
func TestViewerHelperIsTheSameInEveryMod(t *testing.T) {
	mods := []string{"rules", "znd-settings", "next-move"}
	var fn, method string
	for _, m := range mods {
		src := readFile(t, "../"+m+"/main.js")
		f := fnSource(t, src, "viewerSteps")
		me := methodSource(t, src, "openInViewer")
		if fn == "" {
			fn, method = f, me
			continue
		}
		if f != fn {
			t.Errorf("viewerSteps in %s differs from the one in %s", m, mods[0])
		}
		if me != method {
			t.Errorf("openInViewer in %s differs from the one in %s", m, mods[0])
		}
	}
	nm := readFile(t, "../next-move/main.js")
	open := methodSource(t, nm, "openItem")
	if strings.Contains(open, `run("pane.split"`) || !strings.Contains(open, "this.openInViewer(") {
		t.Error("next-move openItem must go through openInViewer, not call pane.split itself")
	}
}

// The helper keeps znd.view.before on every open, also from Terminals, so a stale view never returns.
func TestViewerHelperAlwaysSetsTheKeptView(t *testing.T) {
	for _, m := range []string{"rules", "znd-settings", "next-move"} {
		me := methodSource(t, readFile(t, "../"+m+"/main.js"), "openInViewer")
		i := strings.Index(me, "if (p.terminals)")
		before := strings.Index(me, `setShared("znd.view.before", p.before)`)
		if before < 0 || (i >= 0 && before > i) {
			t.Errorf("%s: openInViewer must set znd.view.before before the terminals branch, for every open", m)
		}
	}
}

func runViewerJS(t *testing.T, scenario string) map[string]interface{} {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	src := readFile(t, "../znd-viewer/main.js")
	js := fnSource(t, src, "restoreChild") + "\nlet out = {};\n" + scenario + "\nconsole.log(JSON.stringify(out));"
	res, err := testexec.Command(node, "-e", js).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, res)
	}
	line := strings.TrimSpace(string(res))
	if i := strings.LastIndex(line, "\n"); i >= 0 {
		line = line[i+1:]
	}
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(line), &m); err != nil {
		t.Fatalf("node output %q: %v", res, err)
	}
	return m
}

func TestViewerRestoreChild(t *testing.T) {
	m := runViewerJS(t, `out.a = restoreChild("rules"); out.b = restoreChild("settings"); out.c = restoreChild("world");
out.d = restoreChild(""); out.e = restoreChild("terminals"); out.f = restoreChild(undefined); out.g = restoreChild("nonsense");`)
	want := map[string]string{"a": "rules", "b": "settings", "c": "world", "d": "", "e": "", "f": "", "g": ""}
	for k, w := range want {
		if got, _ := m[k].(string); got != w {
			t.Errorf("restoreChild case %s = %q, want %q", k, got, w)
		}
	}
}

func TestViewerCloseReturnsToTheKeptView(t *testing.T) {
	src := readFile(t, "../znd-viewer/main.js")
	closeFn := methodSource(t, src, "closeViewer")
	for _, want := range []string{`run("pane.close"`, `shared("znd.view.before")`, "restoreChild(", `setShared("znd.view.before", "")`,
		`run("layout.select"`, `setShared("znd.view"`} {
		if !strings.Contains(closeFn, want) {
			t.Errorf("closeViewer lacks %s", want)
		}
	}
	if !strings.Contains(src, "shared, setShared") && !strings.Contains(src, "setShared,") {
		t.Error("znd-viewer must import shared and setShared from herdr")
	}
}
