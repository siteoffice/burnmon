package report

import (
	"regexp"
	"strings"
	"testing"

	"burnmon/internal/uistyle"
)

// D-H1: the History page of BurnMon has a list "Unattended runs": ended,
// project, model, turns, tokens, price, newest first. It reads
// payload.unattended_runs and shows "no price" for an unpriced model.
func TestReportUnattendedRuns(t *testing.T) {
	section := tpl[strings.Index(tpl, `<section id="history"`):]
	section = section[:strings.Index(section, "</section>")]
	if !strings.Contains(section, `<h2>Unattended runs</h2>`) {
		t.Fatal("the History section has no heading 'Unattended runs'")
	}
	m := regexp.MustCompile(`(?s)<table id="t_history_unattended">.*?</table>`).FindString(section)
	if m == "" {
		t.Fatal("no table t_history_unattended in the History section")
	}
	last := -1
	for _, col := range []string{"Ended", "Project", "Model", "Turns", "Tokens", "Price"} {
		i := strings.Index(m, ">"+col+"<")
		if i < 0 || i < last {
			t.Fatalf("column %q is missing or out of order", col)
		}
		last = i
	}
	fn := tpl[strings.Index(tpl, "function renderHistUnattended("):]
	fn = fn[:strings.Index(fn, "\n}\n")]
	for _, want := range []string{"payload.unattended_runs", "no_price", "no price", "title="} {
		if !strings.Contains(fn, want) {
			t.Errorf("renderHistUnattended does not use %q", want)
		}
	}
	if !strings.Contains(tpl, "renderHistUnattended(payload)") {
		t.Error("renderHistory does not call renderHistUnattended")
	}
}

// D-B1, D-B2, D-B3: the rendered page carries the one shared block of rule 19.
func TestRule19Styles(t *testing.T) {
	if !strings.Contains(tpl, uistyle.Marker) {
		t.Fatal("template.html lacks the marker of the shared block")
	}
	out, err := Render([]byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, uistyle.Marker) {
		t.Fatal("the marker is still in the rendered page")
	}
	for _, want := range []string{":hover", ":active", ":focus-visible", `[aria-disabled="true"]`, ":disabled", "outline:2px solid"} {
		if !strings.Contains(out, want) {
			t.Errorf("rendered page lacks %s", want)
		}
	}
	for _, m := range regexp.MustCompile(`transition:([^;}]*)`).FindAllStringSubmatch(uistyle.Buttons, -1) {
		for _, d := range regexp.MustCompile(`(\d+)ms`).FindAllStringSubmatch(m[1], -1) {
			if len(d[1]) > 2 && d[1] != "100" {
				t.Errorf("transition %sms is over 100 ms", d[1])
			}
		}
	}
}

// D-B2: BurnMon's own palette feeds the shared block through --bm-* variables.
func TestRule19UsesAppPalette(t *testing.T) {
	if !regexp.MustCompile(`--bm-edge:\s*var\(--`).MatchString(tpl) {
		t.Error("template.html does not map --bm-edge to its own palette")
	}
}
