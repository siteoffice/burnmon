package look

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func lookFile(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), SettingsFile)
	if content != "" {
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return p
}

func TestLookFileRoundTrip(t *testing.T) {
	p := lookFile(t, "")
	def := Settings{Theme: "system", Glass: 62, Width: 80, Movement: true}
	if got := LoadSettings(p); got != def {
		t.Errorf("no file: %+v", got)
	}
	want := Settings{Theme: "light", Glass: 100, Width: 60, Movement: false}
	if err := SaveSettings(p, want); err != nil {
		t.Fatal(err)
	}
	if got := LoadSettings(p); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestLookFileBadValues(t *testing.T) {
	def := Settings{Theme: "system", Glass: 62, Width: 80, Movement: true}
	for _, content := range []string{"not json", "[]", `{"theme":"pink","width":70,"movement":"yes"}`, `{"glass":101}`} {
		if got := LoadSettings(lookFile(t, content)); got != def {
			t.Errorf("%s: %+v", content, got)
		}
	}
	p := lookFile(t, "")
	if err := SaveSettings(p, Settings{Theme: "pink", Glass: 3, Width: 1}); err != nil {
		t.Fatal(err)
	}
	if got := LoadSettings(p); got != (Settings{Theme: "system", Glass: 52, Width: 80}) {
		t.Errorf("saved bad values: %+v", got)
	}
}

func TestLookFileKeepsUnknownKeys(t *testing.T) {
	p := lookFile(t, `{"other":7,"theme":"dark"}`)
	if err := SaveSettings(p, Settings{Theme: "system", Glass: 20, Width: 100, Movement: true}); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(p)
	if err != nil || !strings.Contains(string(b), `"other": 7`) {
		t.Errorf("%s %v", b, err)
	}
}
