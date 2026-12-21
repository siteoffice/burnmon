package controls

import (
	"strings"
	"testing"
)

// A refused address can hold a user name and a password. No audit line may keep them, whichever command wrote it.
func TestAuditMasksUserAndPasswordInEveryField(t *testing.T) {
	for _, raw := range []string{
		`ftp://user:URLSECRET@h/`,
		`https://user:URLSECRET@example.org/a?b=c`,
		`https://URLSECRET@example.org/`,
		`https://user:pa/URLSECRET@example.org/`,
		`https://user:pa#URLSECRET@example.org/`,
		`https://user:p@URLSECRET@example.org/`,
	} {
		var sb strings.Builder
		text := `not an http or https address: "` + raw + `"`
		if err := WriteAudit(&sb, AuditLine{Time: "t", Control: "c", Target: raw, Command: "znd x " + raw, Refused: text, Via: raw}); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(sb.String(), "URLSECRET") || strings.Contains(sb.String(), "user") {
			t.Errorf("%s: the line keeps the user part: %s", raw, sb.String())
		}
		if !strings.Contains(sb.String(), "***@") {
			t.Errorf("%s: the mask is missing: %s", raw, sb.String())
		}
	}
}

func TestAuditMaskLeavesOtherTextAlone(t *testing.T) {
	for _, s := range []string{
		`C:\ZND\50_projects\burnmon`, `git@github.com:siteoffice/burnmon.git`, `https://unpkg.com/react@18.3.1/index.js`,
		`http://127.0.0.1:5173/@vite/client`, `https://example.org/a b@c`, "", `mail info@zerononsense.dev`,
	} {
		if got := MaskUserinfo(s); got != s {
			t.Errorf("%q became %q", s, got)
		}
	}
}
