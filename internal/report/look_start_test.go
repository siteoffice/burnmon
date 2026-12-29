package report_test

import (
	"regexp"
	"strings"
	"testing"

	"burnmon/internal/report"
)

func TestSavedReportOpensOnSessions(t *testing.T) {
	page, err := report.Render([]byte(`{"surface_labels":{},"agent_labels":{},"sessions":[],"months":{}}`))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(page, `var HOME = typeof window.bmStreet === 'function' ? 'street' : 'sessions';`) {
		t.Error("the page has no start rule")
	}
	dom := pageAfterScripts(t, page)
	if !regexp.MustCompile(`<section id="sessions" class="">`).MatchString(dom) {
		t.Error("the saved report does not open on Sessions")
	}
	if !strings.Contains(dom, "This page needs the app.") {
		t.Error("the street does not say that it needs the app")
	}
}
