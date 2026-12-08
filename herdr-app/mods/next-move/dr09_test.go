package nextmove

// Run DR, turn DR.09 (polish P1 of the skins diff): the skin arcade sets every text of the mod in the
// mono face. The skins table of the token file carries a flag mono_ui for it, and styled() follows the
// flag. Source and data checks only: no JavaScript runs.

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestDR09ArcadeSetsTheMonoFlag(t *testing.T) {
	b, err := os.ReadFile("../../tokens/znd.json")
	if err != nil {
		t.Fatal(err)
	}
	var tf struct {
		Skins map[string]map[string]any `json:"skins"`
	}
	if err := json.Unmarshal(b, &tf); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]bool{"arcade": true, "znd-dark": false, "znd-light": false} {
		e, ok := tf.Skins[name]
		if !ok {
			t.Fatalf("skins table lacks %s", name)
		}
		got, _ := e["mono_ui"].(bool)
		if got != want {
			t.Errorf("skin %s mono_ui = %v, want %v", name, got, want)
		}
	}
}

func TestDR09StyledFollowsTheFlag(t *testing.T) {
	src := readFile(t, "main.js")
	for _, need := range []string{"monoUi()", "e.mono_ui"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	if !strings.Contains(src, "if ((spec.mono || this.monoUi()) && s.font_mono)") {
		t.Error("styled() does not set the mono face when the skin asks for it")
	}
	if !strings.Contains(src, "else if (!spec.mono && !this.monoUi() && s.font_ui)") {
		t.Error("styled() sets the UI face although the skin asks for mono")
	}
}
