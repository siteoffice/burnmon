package statewords

import "testing"

func TestBlockedReadsNeedsYou(t *testing.T) {
	if Word("blocked") != "needs you" || Cap("blocked") != "Needs you" {
		t.Fatalf("got %q and %q", Word("blocked"), Cap("blocked"))
	}
	if Word("working") != "working" || Cap("") != "" {
		t.Error("a state without an entry keeps its name")
	}
}

func TestRuleStatesHaveOneWordEach(t *testing.T) {
	if len(RuleWords) != 3 {
		t.Fatalf("%d rule states, want 3", len(RuleWords))
	}
	for state, word := range RuleWords {
		if word != state || word == "" {
			t.Errorf("rule state %q reads %q", state, word)
		}
	}
}
