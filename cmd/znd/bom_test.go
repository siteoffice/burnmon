package main

import (
	"strings"
	"testing"
)

const bomMark = "\xef\xbb\xbf"

func TestLoadsAByteOrderMarkWallTermsAndReportDirs(t *testing.T) {
	r := newSettingsRig(t)
	r.put(r.data, bomMark+`{"wall_terms":["Aa"],"review_report_dirs":["d1"]}`)
	if got, _ := readWallTerms(r.data); len(got) != 1 || got[0] != "aa" {
		t.Errorf("wall terms = %v, want [aa]", got)
	}
	if got := readReportDirs(r.data); len(got) != 1 || got[0] != "d1" {
		t.Errorf("report dirs = %v, want [d1]", got)
	}
}

func TestLoadsAByteOrderMarkSettingsSet(t *testing.T) {
	r := newSettingsRig(t)
	p := r.put(r.data, bomMark+`{"wall_terms":["aa"]}`)
	code, out, errOut := r.run("settings", "set", "plan_weeks", "4", "--yes")
	if code != 0 {
		t.Fatalf("exit %d: %s%s", code, out, errOut)
	}
	if got := slurp(t, p); !strings.Contains(got, `"plan_weeks"`) || !strings.Contains(got, `"wall_terms"`) {
		t.Errorf("file = %q, want both keys", got)
	}
}
