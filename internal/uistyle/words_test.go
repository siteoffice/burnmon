package uistyle

import (
	"regexp"
	"strings"
	"testing"
)

// Gate 3 (skins spec scope 7): the state word a person reads is "needs you" where it said
// "blocked". One word file serves both apps (rule 15); the snapshot field names do not change.

func TestStateWordsFile(t *testing.T) {
	if StateWords["blocked"] != "needs you" {
		t.Fatalf("blocked must read needs you, got %q", StateWords["blocked"])
	}
	// One word, one meaning: no two states share a word, and no word is another state's key.
	seen := map[string]string{}
	for state, word := range StateWords {
		if other, dup := seen[word]; dup {
			t.Errorf("%s and %s both read %q", state, other, word)
		}
		seen[word] = state
		if _, isKey := StateWords[word]; isKey && word != state {
			t.Errorf("the word %q for %s is also a state name", word, state)
		}
	}
}

func TestInjectCarriesTheStateWords(t *testing.T) {
	out := Inject("a " + StateWordsMarker + " b")
	if !strings.Contains(out, `var BM_STATE_WORDS={`) || !strings.Contains(out, `"blocked":"needs you"`) || !strings.Contains(out, `"ready":"ready"`) || !strings.Contains(out, `"not built":"not built"`) {
		t.Errorf("the word table is not injected: %q", out)
	}
	if strings.Contains(out, StateWordsMarker) {
		t.Error("the marker is still there")
	}
}

// Both pages carry the marker, read the table, and show no raw "blocked" as screen text.
func TestPagesUseTheStateWords(t *testing.T) {
	for name, path := range map[string]string{"BurnMon Dev": "../../cmd/burnmon-dev/page.html", "Control Centre": "../../cmd/controlcentre/page.html"} {
		page := readPage(t, path)
		if !strings.Contains(page, StateWordsMarker) {
			t.Errorf("%s: no %s in the page", name, StateWordsMarker)
		}
		if !strings.Contains(page, "BM_STATE_WORDS") {
			t.Errorf("%s: the page never reads BM_STATE_WORDS", name)
		}
		// A quoted string that a person reads: 'Blocked', "Blocked", 'blocked, ' ... but not the state key
		// compared in code. Screen text is the label, so look for the capitalised word and phrases.
		for _, bad := range []string{`'Blocked'`, `"Blocked"`, `Stuck, needs you`, `>Blocked<`} {
			if strings.Contains(page, bad) {
				t.Errorf("%s: the page still shows %s", name, bad)
			}
		}
		if re := regexp.MustCompile(`chips\.push\(\[r\.state,`); re.MatchString(page) {
			t.Errorf("%s: a chip shows the raw state", name)
		}
	}
}
