package statewords

// Run B43, repair A6r, item (a): sentences, labels and empty sentences draw in the ui font, list titles in the
// condensed font, numbers, ages, counts and region labels in the mono font (DESIGN.md, Type). The test reads each
// mod's source and fails when a word of the word file that reads as a sentence is drawn through the mono helper,
// and when a mod names the mono font outside the shared base block and the one region label helper.

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"
)

var fontMods = []string{"burn", "git", "hub-pass", "machine", "next-move", "plan", "rules", "run", "skills", "station", "znd-files", "znd-settings"}

// sentenceWords reports whether a word file value reads as a sentence: three or more words once the {n} slots
// are taken out. A count such as "{n} PRs" or a state word such as "needs you" is not one.
func sentenceWords(v string) bool {
	slot := regexp.MustCompile(`\{[a-z_0-9]+\}`)
	return len(strings.Fields(slot.ReplaceAllString(v, ""))) >= 3
}

func wordsOf(t *testing.T, mod string) map[string]string {
	t.Helper()
	var r struct {
		Words     map[string]string `json:"words"`
		ViewWords map[string]string `json:"view_words"`
	}
	if err := json.Unmarshal(appFile(t, "mods/"+mod+"/rules.json"), &r); err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for k, v := range r.ViewWords {
		out[k] = v
	}
	for k, v := range r.Words {
		out[k] = v
	}
	return out
}

// stripTooltips cuts every .tooltip(...) call out of a line, with its nested brackets.
func stripTooltips(line string) string {
	for {
		i := strings.Index(line, ".tooltip(")
		if i < 0 {
			return line
		}
		depth, j := 0, i+len(".tooltip")
		for ; j < len(line); j++ {
			if line[j] == '(' {
				depth++
			} else if line[j] == ')' {
				depth--
				if depth == 0 {
					break
				}
			}
		}
		if j >= len(line) {
			return line[:i]
		}
		line = line[:i] + line[j+1:]
	}
}

func TestNoSentenceIsDrawnInTheMonoFont(t *testing.T) {
	ref := regexp.MustCompile(`\b(?:rw|w|words|r\.words|this\.rules\.words|r\.view_words|view_words)\.([a-z_0-9]+)`)
	for _, m := range fontMods {
		words := wordsOf(t, m)
		hit := 0
		for i, line := range strings.Split(modSource(t, m), "\n") {
			if !strings.Contains(line, "mono(") || strings.Contains(line, "mono(el") || strings.HasPrefix(strings.TrimSpace(line), "//") {
				continue
			}
			// a hover text may be a sentence in any font: only what the call draws counts
			for _, g := range ref.FindAllStringSubmatch(stripTooltips(line), -1) {
				if v, ok := words[g[1]]; ok && sentenceWords(v) {
					t.Errorf("%s main.js line %d draws the sentence %q (%s) through the mono helper", m, i+1, v, g[1])
					hit++
				}
			}
		}
		_ = hit
	}
}

func TestEveryModDrawsTextThroughTheThreeHelpers(t *testing.T) {
	for _, m := range fontMods {
		src := modSource(t, m)
		for _, need := range []string{"textUi(", "textCond(", "textMono("} {
			if !strings.Contains(src, need) {
				t.Errorf("%s does not call %s", m, need)
			}
		}
		// the font is named in the base block (applyBase and the three helpers) and nowhere else
		blk := helperBlock(t, m)
		rest := withoutStyled(strings.Replace(src, blk, "", 1))
		if n := strings.Count(rest, "font_mono"); n != 0 {
			t.Errorf("%s names font_mono %d times outside the base block", m, n)
		}
		if n := strings.Count(rest, "font_ui") + strings.Count(rest, "font_cond"); n != 0 {
			t.Errorf("%s names font_ui or font_cond %d times outside the base block", m, n)
		}
	}
}

func TestTheThreeHelpersAreInTheBase(t *testing.T) {
	blk := helperBlock(t, "burn")
	for _, need := range []string{
		"function textUi(el, style, size, colour)", "function textCond(el, style, size, colour)", "function textMono(el, style, size, colour)",
		"font_family(style.font_ui)", "font_family(style.font_cond)", "font_family(style.font_mono)",
	} {
		if !strings.Contains(blk, need) {
			t.Errorf("the base block lacks %q", need)
		}
	}
}

// B43.3 F2: a draw call that sets a text size goes through one of the three helpers (a helper method of the class or
// textUi, textCond, textMono). A bare text_size outside the base block draws in Herdr's own face, in no font kind.
func TestEveryTextSizeCallGoesThroughAHelper(t *testing.T) {
	helper := regexp.MustCompile(`(?:textUi|textCond|textMono|this\.(?:ui|cond|mono)|\b(?:ui|cond|mono))\(`)
	for _, m := range fontMods {
		src := modSource(t, m)
		rest := withoutStyled(strings.Replace(src, helperBlock(t, m), "", 1))
		for i, line := range strings.Split(rest, "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "//") || !strings.Contains(line, ".text_size(") {
				continue
			}
			// before the word file is read a mod has no style and no font choice: the Loading line and the missing token
			// file line draw in Herdr's own face
			if strings.Contains(line, "!this.rules)") || strings.Contains(line, `child("Loading")`) || strings.Contains(line, "token file is missing") || strings.Contains(line, "text_color(t.blocked)") {
				continue
			}
			if !helper.MatchString(line) {
				t.Errorf("%s main.js (outside the base block) line %d draws with a bare text_size: %s", m, i+1, strings.TrimSpace(line))
			}
		}
	}
}

// withoutStyled cuts the `styled(el, spec)` method of next-move: it picks the font of one style entry from the
// entry's own `mono` flag, and five entries (sentence, question, body, unit and rail) carry no colour, so they cannot
// go through the three helpers, which set a colour. Every other mod has no such method.
func withoutStyled(src string) string {
	i := strings.Index(src, "  styled(el, spec) {")
	if i < 0 {
		return src
	}
	if c := strings.LastIndex(src[:i], "  // styled applies"); c >= 0 {
		i = c
	}
	j := strings.Index(src[i:], "\n  }\n")
	if j < 0 {
		return src
	}
	return src[:i] + src[i+j:]
}
