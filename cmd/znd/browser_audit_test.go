package main

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"burnmon/internal/browser"
)

// The supervisor writes its own start line, also when the audit folder does not exist yet.
func TestSupervisorAuditLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "new", "controls-audit.ndjson")
	who := func() string { return "agent claude" }
	write := supervisorAudit(auditEnv{Path: path, Now: func() time.Time { return time.Date(2026, 12, 23, 9, 0, 0, 0, time.UTC) }}, who)
	if err := write(browser.AuditRecord{Control: "browser.preview", Target: `C:\w`, Command: "znd browser serve", Via: "a request file", Phase: "start"}); err != nil {
		t.Fatal(err)
	}
	line := slurp(t, path)
	for _, w := range []string{`"time":"2026-12-23T09:00:00Z"`, `"control":"browser.preview"`, `"target":"C:\\w"`, `"via":"a request file"`, `"phase":"start"`, `"exit_code":-1`, `"caller":"agent claude"`} {
		if !strings.Contains(line, w) {
			t.Errorf("the line lacks %s: %s", w, line)
		}
	}
	if err := supervisorAudit(auditEnv{Path: t.TempDir(), Now: time.Now}, who)(browser.AuditRecord{}); err == nil {
		t.Error("a line that cannot be written must be an error")
	}
	if m, ok := realBrowser().(browser.Manager); !ok || m.E.Audit == nil {
		t.Error("the real supervisor has no audit file")
	}
}
