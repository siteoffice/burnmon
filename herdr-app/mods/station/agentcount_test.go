package station

// The world line of the one agent count (spec 2026-12-16-burnmon-herdr-one-agent-count.md): "2 here, 3 elsewhere".

import (
	"burnmon/internal/testexec"
	"os/exec"
	"strings"
	"testing"
)

func TestElsewhereCount(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	src := readFile(t, "main.js")
	i := strings.Index(src, "function elsewhereCount(")
	if i < 0 {
		t.Fatal("main.js has no elsewhereCount")
	}
	js := src[i:i+strings.Index(src[i:], "\n}\n")+3] + `
const open = [{pid: 10}, {pid: 11}, {pid: 12}, {session_id: "codex", estimated: true}];
console.log([elsewhereCount(open, ["9", "10"]), elsewhereCount(open, ["10", "11", "12"]), elsewhereCount([], []), elsewhereCount(null, ["1"]), elsewhereCount(undefined, [])].join("|"));`
	out, err := testexec.Command(node, "-e", js).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, out)
	}
	if got := strings.TrimSpace(string(out)); got != "2|0|0||" {
		t.Fatalf("got %q", got)
	}
}

// Every world shows the line: the burn line through the world status, and the bar over the centre world. An older
// file gives only "N here", and the source text says what is needed.
func TestWorldLineIsDrawn(t *testing.T) {
	src := readFile(t, "main.js")
	for fn, want := range map[string]string{"countLine(list) {": "this.hereText(list)", "renderStageBar() {": "this.hereText(", "sourceLine() {": "count_needs_newer", "hereText(list) {": "this.pidsOf(t)"} {
		if !strings.Contains(fnBody(t, src, fn), want) {
			t.Errorf("%s lacks %q", fn, want)
		}
	}
}
