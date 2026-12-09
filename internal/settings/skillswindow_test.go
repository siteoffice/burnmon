package settings

import (
	"os"
	"path/filepath"
	"testing"
)

// Run B7, turn B7.2: skills_window_days is a file setting of znd.json (spec step 3, rule 16), default 30.

func TestSkillsWindowDays(t *testing.T) {
	cases := []struct {
		name, body string
		want       int
	}{
		{"no file", "", 30},
		{"not set", `{"skin":"znd-dark"}`, 30},
		{"set", `{"skills_window_days":14}`, 14},
		{"too small", `{"skills_window_days":0}`, 30},
		{"too large", `{"skills_window_days":4000}`, 30},
		{"a string", `{"skills_window_days":"14"}`, 30},
		{"broken file", `{no`, 30},
	}
	for _, c := range cases {
		data := t.TempDir()
		if c.body != "" {
			os.WriteFile(filepath.Join(data, FileName), []byte(c.body), 0o644)
		}
		if got := SkillsWindowDays("", data); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}
}
