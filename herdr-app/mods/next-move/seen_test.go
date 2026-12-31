package nextmove

import (
	"strings"
	"testing"

	"burnmon/internal/testexec"
	"os/exec"
)

// runSeen runs a script against the two plan helpers of main.js.
func runSeen(t *testing.T, script string) string {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	src := readFile(t, "main.js")
	js := ""
	for _, name := range []string{"cutPlan", "withSeen"} {
		i := strings.Index(src, "\nfunction "+name+"(")
		if i < 0 {
			t.Fatalf("function %s not found in main.js", name)
		}
		j := strings.Index(src[i+1:], "\n}\n")
		js += src[i+1 : i+1+j+3]
	}
	out, err := testexec.Command(node, "-e", js+script).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, out)
	}
	return strings.TrimSpace(string(out))
}

// The dry run ends with the hash of its plan; the Confirm passes it back.
func TestConfirmPassesSeen(t *testing.T) {
	got := runSeen(t, `const c = cutPlan("gate G2\nrun it\n# plan abc123\n"); console.log(JSON.stringify([c.text, withSeen(["answer","x","--yes"], c.seen)]));`)
	if want := `["gate G2\nrun it",["answer","x","--yes","--seen","abc123"]]`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	src := readFile(t, "main.js")
	for _, need := range []string{"cutPlan(r.stdout)", "withSeen(this.rules.confirm_argv"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
}

// A znd without a plan line takes no --seen.
func TestOldZndText(t *testing.T) {
	got := runSeen(t, `const c = cutPlan("gate G2\n"); console.log(JSON.stringify([c.text, withSeen(["answer","--yes"], c.seen)]));`)
	if want := `["gate G2",["answer","--yes"]]`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
