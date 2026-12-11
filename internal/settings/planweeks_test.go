package settings

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// PlanWeeks: znd.json wins; with no plan_weeks key the old weeks of controlcentre.json is read; a bad value
// gives 2 and the words of znd plan show. Temp folders only.
func TestPlanWeeksResolve(t *testing.T) {
	cases := []struct {
		name, znd, centre string
		want              int
		wantNote          string
	}{
		{"key 4", `{"plan_weeks":"4"}`, "", 4, ""},
		{"key 2 beats old 4", `{"plan_weeks":"2"}`, `{"weeks":4}`, 2, ""},
		{"no key, old weeks 4", `{"scene":"x"}`, `{"weeks":4}`, 4, ""},
		{"no znd.json, old weeks 4", "", `{"weeks":4}`, 4, ""},
		{"no key, no old file", `{}`, "", 2, ""},
		{"no key, old weeks 3", `{}`, `{"weeks":3}`, 2, ""},
		{"no key, old file unreadable", `{}`, `not json`, 2, ""},
		{"empty value uses old", `{"plan_weeks":""}`, `{"weeks":4}`, 4, ""},
		{"bad value 7", `{"plan_weeks":"7"}`, `{"weeks":4}`, 2, `plan_weeks is "7", it must be 2 or 4, showing 2 weeks`},
		{"bad value not a string", `{"plan_weeks":4}`, "", 2, `plan_weeks is "4", it must be 2 or 4, showing 2 weeks`},
		{"znd.json unreadable", `not json`, `{"weeks":4}`, 2, "znd.json cannot be read, showing 2 weeks"},
	}
	for _, c := range cases {
		dir := t.TempDir()
		if c.znd != "" {
			write(t, dir, FileName, c.znd)
		}
		if c.centre != "" {
			write(t, dir, "controlcentre.json", c.centre)
		}
		got, note := PlanWeeks("", dir)
		if got != c.want || note != c.wantNote {
			t.Errorf("%s: PlanWeeks = %d, %q; want %d, %q", c.name, got, note, c.want, c.wantNote)
		}
	}
}

// The migration reads only: nothing is written while plan_weeks is missing.
func TestPlanWeeksMigrationWritesNothing(t *testing.T) {
	dir := t.TempDir()
	zp := write(t, dir, FileName, `{"scene":"x"}`)
	cp := write(t, dir, "controlcentre.json", `{"weeks":4}`)
	zb, _ := os.ReadFile(zp)
	cb, _ := os.ReadFile(cp)
	if got, _ := PlanWeeks("", dir); got != 4 {
		t.Fatalf("PlanWeeks = %d, want 4", got)
	}
	za, _ := os.ReadFile(zp)
	ca, _ := os.ReadFile(cp)
	if string(zb) != string(za) || string(cb) != string(ca) {
		t.Error("a read changed a file")
	}
}

func TestSetPlanWeeksKeepsOtherKeys(t *testing.T) {
	dir := t.TempDir()
	body := "{\n  \"scene\": \"night\",\n  \"git_read\":  \"off\"\n}\n"
	p := write(t, dir, FileName, body)
	if err := SetPlanWeeks("", dir, 4); err != nil {
		t.Fatal(err)
	}
	if got, note := PlanWeeks("", dir); got != 4 || note != "" {
		t.Errorf("after Set: %d, %q", got, note)
	}
	b, _ := os.ReadFile(p)
	s := string(b)
	for _, keep := range []string{`"scene": "night"`, `"git_read":  "off"`, `"plan_weeks"`} {
		if !strings.Contains(s, keep) {
			t.Errorf("file lost %q:\n%s", keep, s)
		}
	}
	if err := SetPlanWeeks("", dir, 2); err != nil {
		t.Fatal(err)
	}
	if got, _ := PlanWeeks("", dir); got != 2 {
		t.Errorf("after Set 2: %d", got)
	}
}

func TestSetPlanWeeksCreatesFileAndRefusesOthers(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data")
	if err := SetPlanWeeks("", dir, 3); err == nil {
		t.Error("3 was accepted")
	}
	if _, err := os.Stat(filepath.Join(dir, FileName)); err == nil {
		t.Error("a refused value created a file")
	}
	if err := SetPlanWeeks("", dir, 4); err != nil {
		t.Fatal(err)
	}
	if got, _ := PlanWeeks("", dir); got != 4 {
		t.Errorf("created file reads %d", got)
	}
}
