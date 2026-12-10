package meter

import (
	"encoding/json"
	"strings"
	"testing"
)

func statusLine(t *testing.T, b []byte) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, b)
	}
	sl, _ := m["statusLine"].(map[string]any)
	return sl
}

// Install with an old command: the command moves to the chain, the other keys
// of statusLine and of the file stay.
func TestInstallKeepsOldCommandAsChain(t *testing.T) {
	old := `{"theme":"dark","statusLine":{"type":"command","command":"pwsh -NoProfile -File C:/a.ps1","refreshInterval":30}}`
	next, chain, changed, err := Install([]byte(old))
	if err != nil || !changed {
		t.Fatalf("changed %v, err %v", changed, err)
	}
	if chain != "pwsh -NoProfile -File C:/a.ps1" {
		t.Fatalf("chain = %q", chain)
	}
	sl := statusLine(t, next)
	if sl["command"] != Command || sl["type"] != "command" || sl["refreshInterval"] != float64(30) {
		t.Fatalf("statusLine = %v", sl)
	}
	var m map[string]any
	_ = json.Unmarshal(next, &m)
	if m["theme"] != "dark" {
		t.Fatalf("theme lost: %v", m)
	}
}

// Install with no file and with no statusLine: a plain statusLine, no chain.
func TestInstallWithoutOldCommand(t *testing.T) {
	for _, in := range []string{"", `{"theme":"dark"}`, `{"statusLine":null}`} {
		next, chain, changed, err := Install([]byte(in))
		if err != nil || !changed || chain != "" {
			t.Fatalf("%q: changed %v, chain %q, err %v", in, changed, chain, err)
		}
		sl := statusLine(t, next)
		if sl["command"] != Command || sl["type"] != "command" {
			t.Fatalf("%q: statusLine = %v", in, sl)
		}
	}
}

// Install twice changes nothing the second time.
func TestInstallTwice(t *testing.T) {
	first, _, _, _ := Install([]byte(`{"statusLine":{"type":"command","command":"x y"}}`))
	_, chain, changed, err := Install(first)
	if err != nil || changed || chain != "" {
		t.Fatalf("second install: changed %v, chain %q, err %v", changed, chain, err)
	}
}

// A statusLine of another type is refused, and a file that is not JSON too.
func TestInstallRefuses(t *testing.T) {
	for _, in := range []string{`{"statusLine":{"type":"static","text":"x"}}`, `{"statusLine":"x"}`, `{`, `[]`} {
		if _, _, _, err := Install([]byte(in)); err == nil {
			t.Fatalf("%q: no error", in)
		}
	}
}

// Finding F3 of the B24.3 blind check: a command that is itself the meter, in any spelling (the exe name, a
// full path, quotes, extra spaces), is refused, or every write would start another write.
func TestInstallRefusesAMeterCommand(t *testing.T) {
	for _, cmd := range []string{`znd.exe meter write`, `C:/Users/u/AppData/Local/Programs/znd/znd.exe meter write`,
		`"C:/Program Files/znd/znd.exe" meter  write`, `/usr/local/bin/znd meter write | cat`, `ZND METER WRITE`} {
		in := `{"statusLine":{"type":"command","command":` + strconvQuote(cmd) + `}}`
		if _, _, _, err := Install([]byte(in)); err == nil {
			t.Errorf("%q: no error", cmd)
		}
	}
	if _, _, _, err := Install([]byte(`{"statusLine":{"type":"command","command":"pwsh -File C:/meter write.ps1"}}`)); err != nil {
		t.Errorf("a command that only holds the words apart was refused: %v", err)
	}
}

func strconvQuote(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

// Uninstall puts the chain back as the command and keeps the other keys.
func TestUninstallRestoresChain(t *testing.T) {
	in := `{"theme":"dark","statusLine":{"type":"command","command":"znd meter write","refreshInterval":30}}`
	next, changed, err := Uninstall([]byte(in), "pwsh -File C:/a.ps1")
	if err != nil || !changed {
		t.Fatalf("changed %v, err %v", changed, err)
	}
	sl := statusLine(t, next)
	if sl["command"] != "pwsh -File C:/a.ps1" || sl["refreshInterval"] != float64(30) {
		t.Fatalf("statusLine = %v", sl)
	}
}

// With no chain the statusLine goes away: it did not exist before the install.
func TestUninstallWithoutChain(t *testing.T) {
	next, changed, err := Uninstall([]byte(`{"theme":"dark","statusLine":{"type":"command","command":"znd meter write"}}`), "")
	if err != nil || !changed {
		t.Fatalf("changed %v, err %v", changed, err)
	}
	if strings.Contains(string(next), "statusLine") || !strings.Contains(string(next), "dark") {
		t.Fatalf("next = %s", next)
	}
}

// A statusLine that is not ours is left alone.
func TestUninstallNotInstalled(t *testing.T) {
	for _, in := range []string{"", `{}`, `{"statusLine":{"type":"command","command":"other"}}`} {
		next, changed, err := Uninstall([]byte(in), "chain")
		if err != nil || changed || next != nil {
			t.Fatalf("%q: next %q, changed %v, err %v", in, next, changed, err)
		}
	}
}
