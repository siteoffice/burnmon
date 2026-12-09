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

// Run B7: the four verdicts of the Skills panel have one word each, and "needs you" is not one of them,
// because that word means a person waits.
func TestSkillVerdictsHaveOneWordEach(t *testing.T) {
	if len(SkillWords) != 4 {
		t.Fatalf("%d skill verdicts, want 4", len(SkillWords))
	}
	for _, state := range []string{"in use", "idle", "unused", "no data"} {
		if SkillWords[state] != state {
			t.Errorf("skill verdict %q reads %q", state, SkillWords[state])
		}
	}
	for _, w := range SkillWords {
		if w == Word("blocked") {
			t.Errorf("a skill verdict reads %q, a word that means a person waits", w)
		}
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
