package zndsettings

// Run DA2, turn DA.18: the settings key agents_list. A change on the page selects the child of the
// stack unit-agents at once. Source and data checks only: no JavaScript is run (rule A-L6).

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

type agentsListRule struct {
	Key      string            `json:"key"`
	Stack    string            `json:"stack"`
	Children map[string]string `json:"children"`
}

func agentsListOf(t *testing.T, rel string) agentsListRule {
	t.Helper()
	var r struct {
		AgentsList agentsListRule `json:"agents_list"`
	}
	if err := json.Unmarshal([]byte(readFile(t, rel)), &r); err != nil {
		t.Fatal(err)
	}
	return r.AgentsList
}

// The two mods that act on the key hold the same mapping, and it is the one of the layout.
func TestDA18AgentsListRule(t *testing.T) {
	mine := agentsListOf(t, "rules.json")
	theirs := agentsListOf(t, "../next-move/rules.json")
	if !reflect.DeepEqual(mine, theirs) {
		t.Errorf("znd-settings agents_list %+v differs from next-move %+v", mine, theirs)
	}
	if mine.Key != "agents_list" || mine.Stack != "unit-agents" || mine.Children["own"] != "agents-own" || mine.Children["herdr"] != "agents-stock" {
		t.Errorf("agents_list = %+v", mine)
	}
}

// After a Confirm that saved agents_list, the page selects the child of the stack now (no restart).
func TestDA18ConfirmSelectsChild(t *testing.T) {
	src := readFile(t, "main.js")
	i := strings.Index(src, "  confirm(cx) {")
	if i < 0 {
		t.Fatal("confirm(cx) not found")
	}
	body := src[i:]
	body = body[:strings.Index(body, "\n  }\n")]
	for _, need := range []string{"agents_list.key", "agents_list.stack", "agents_list.children", `run("layout.select"`, "r.code === 0"} {
		if !strings.Contains(body, need) {
			t.Errorf("confirm lacks %s", need)
		}
	}
}
