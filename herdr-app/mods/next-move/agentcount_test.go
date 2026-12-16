package nextmove

import (
	"strings"
	"testing"
)

// The agents list says which space it lists, so its number explains itself next to BurnMon's count.
func TestAgentsLabelNamesTheSpace(t *testing.T) {
	if !strings.Contains(readFile(t, "rules.json"), `"agents_label_in": "AGENTS IN {space}"`) {
		t.Error("rules.json lacks agents_label_in")
	}
	src := readFile(t, "main.js")
	for _, want := range []string{"fill(r.agents_label_in, { space: sp.name })", "this.label(title).flex_1().min_w(0).truncate().tooltip(title)"} {
		if !strings.Contains(src, want) {
			t.Errorf("main.js lacks %q", want)
		}
	}
}
