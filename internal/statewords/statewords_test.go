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

// Run B9: a spec that waits to be started reads "ready" in the Run panel. It is the one new state word; the
// other three rows of that panel use words that exist ("working", "needs you", "done").
func TestReadyIsTheOneNewRunWord(t *testing.T) {
	if Word("ready") != "ready" || Cap("ready") != "Ready" {
		t.Fatalf("got %q and %q", Word("ready"), Cap("ready"))
	}
	if _, ok := Words["ready"]; !ok {
		t.Error("ready has no entry in the word file")
	}
	for _, other := range []string{"working", "done"} {
		if Word(other) != other {
			t.Errorf("%q reads %q", other, Word(other))
		}
	}
	if Word("ready") == Word("blocked") {
		t.Error("ready reads like a person who waits")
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
	if len(RuleWords) != 4 {
		t.Fatalf("%d rule states, want 4", len(RuleWords))
	}
	for state, word := range RuleWords {
		if word != state || word == "" {
			t.Errorf("rule state %q reads %q", state, word)
		}
	}
}

func TestMachineWordsAreTheFourVerdictsAndTheThreeLaneKinds(t *testing.T) {
	want := []string{"ok", "watch", "critical", "not measured", "night lane", "test run", "headless browser"}
	if len(MachineWords) != len(want) {
		t.Fatalf("%d machine words, want %d", len(MachineWords), len(want))
	}
	for _, w := range want {
		if MachineWords[w] != w {
			t.Errorf("machine word %q reads %q", w, MachineWords[w])
		}
	}
	for _, v := range []string{"ok", "watch", "critical", "not measured"} {
		if MachineWords[v] == Word("blocked") {
			t.Errorf("verdict %q reads like a person who waits", v)
		}
	}
}

func TestFileWordsAreWrittenEditedAndGone(t *testing.T) {
	want := []string{"written", "edited", "gone"}
	if len(FileWords) != len(want) {
		t.Fatalf("%d file words, want %d", len(FileWords), len(want))
	}
	for _, w := range want {
		if FileWords[w] != w {
			t.Errorf("file word %q reads %q", w, FileWords[w])
		}
	}
	for _, w := range FileWords {
		for _, state := range []string{"working", "needs you", "idle", "done"} {
			if w == state {
				t.Errorf("file word %q reuses the state word %q (a file has no state of the agent, rule 15)", w, state)
			}
		}
	}
}

func TestLayerWordsAreTheSixLayers(t *testing.T) {
	want := []string{"policy", "build", "acting", "code", "tests", "docs"}
	if len(LayerWords) != len(want) {
		t.Fatalf("%d layer words, want %d", len(LayerWords), len(want))
	}
	for _, w := range want {
		if LayerWords[w] != w {
			t.Errorf("layer word %q reads %q", w, LayerWords[w])
		}
	}
	for _, w := range LayerWords {
		for _, state := range []string{"working", "needs you", "idle", "done", "waiting", "blocked"} {
			if w == state {
				t.Errorf("layer word %q reuses the state word %q (a layer is a kind of file, rule 15)", w, state)
			}
		}
	}
}

// Run B13: the Hub pass view has four words of its own. "done" is the agent word and is reused, not added; the
// pass states "empty" and "unknown" read as the words the panel shows, and none of the four repeats a word of
// another map (rule 15).
func TestHubWordsAreNewChangedWaitingAndLate(t *testing.T) {
	want := []string{"new", "changed", "waiting", "late"}
	if len(HubWords) != len(want) {
		t.Fatalf("%d hub words, want %d", len(HubWords), len(want))
	}
	for _, w := range want {
		if HubWords[w] != w {
			t.Errorf("hub word %q reads %q", w, HubWords[w])
		}
	}
	if _, ok := HubWords["done"]; ok {
		t.Error(`"done" is the agent word and is reused, not added to HubWords`)
	}
	others := []map[string]string{Words, RuleWords, SkillWords, MachineWords, FileWords, LayerWords}
	for _, w := range HubWords {
		for _, m := range others {
			for _, o := range m {
				if o == w {
					t.Errorf("hub word %q repeats a word of another map (rule 15, one word per meaning)", w)
				}
			}
		}
	}
}

// Run B12: a plan date is fixed or planned (rule 15). The two words repeat no word of another map, so the
// Control Centre can read the file later.
func TestPlanWordsAreFixedAndPlanned(t *testing.T) {
	want := []string{"fixed", "planned"}
	if len(PlanWords) != len(want) {
		t.Fatalf("%d plan words, want %d", len(PlanWords), len(want))
	}
	for _, w := range want {
		if PlanWords[w] != w {
			t.Errorf("plan word %q reads %q", w, PlanWords[w])
		}
	}
	others := []map[string]string{Words, RuleWords, SkillWords, MachineWords, FileWords, LayerWords, HubWords}
	for _, w := range PlanWords {
		for _, m := range others {
			for _, o := range m {
				if o == w {
					t.Errorf("plan word %q repeats a word of another map (rule 15, one word per meaning)", w)
				}
			}
		}
	}
}
