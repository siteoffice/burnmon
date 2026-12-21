package nextmove

// The first start on a clean Herdr home: no panel was ever chosen, and no `znd waits` run has ended yet.

import (
	"os/exec"
	"strings"
	"testing"

	"burnmon/internal/testexec"
)

func nodeOut(t *testing.T, script string) string {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	out, err := testexec.Command(node, "-e", script).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, out)
	}
	return strings.TrimSpace(string(out))
}

// The rail marks Waits while no panel was chosen, so the Waits panel must read then.
func TestFirstStartTheWaitsPanelReads(t *testing.T) {
	src := readFile(t, "main.js")
	i := strings.Index(src, "function waitsReads(")
	if i < 0 {
		t.Fatal("waitsReads not found")
	}
	fn := src[i:]
	fn = fn[:strings.Index(fn, "\n}\n")+3]
	got := nodeOut(t, fn+`console.log([undefined, null, "", "waits", "git"].map((p) => waitsReads("panel", p, "terminals")).join());`)
	if got != "true,true,true,true,false" {
		t.Errorf("panel unset, null, empty, waits, git: %s", got)
	}
}

// Herdr hands an undefined field of a shared value back as null. A run under way with no result before it is "nothing
// yet" (undefined), never null: null means that herdr-app check loads the mod.
func TestFirstStartARunUnderWayIsNoCheck(t *testing.T) {
	body := methodBody(t, readFile(t, "main.js"), "  async waitsRead(") + "\n  }"
	got := nodeOut(t, `const WAITS_SLOT = "s", WAITS_PENDING_MS = 20000;
let slot; const shared = () => slot, setShared = (k, v) => { slot = v; }, zndRun = async () => ({ code: 0 });
class M { constructor() { this.rules = { waits_min_interval_ms: 15000 }; }
`+body+`
}
(async () => {
  const m = new M(), now = Date.now(), out = [];
  for (const last of [undefined, null, { code: 7 }]) { slot = { startMs: now, last: last }; const r = await m.waitsRead(now + 1); out.push(r === undefined ? "undefined" : JSON.stringify(r)); }
  console.log(out.join(" "));
})();`)
	if got != `undefined undefined {"code":7}` {
		t.Errorf("a run under way gives %s", got)
	}
}
