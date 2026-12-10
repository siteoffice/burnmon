package settings

import (
	"testing"
)

func TestGitReadKey(t *testing.T) {
	s, ok := Find("git_read")
	if !ok {
		t.Fatal("no git_read key")
	}
	if s.Group != "Git" || s.Title != "Git reading" {
		t.Errorf("group %q title %q", s.Group, s.Title)
	}
	want := []Value{{"off", "Off"}, {"local", "Local git only"}, {"github", "Git and GitHub"}}
	if len(s.Values) != 3 || s.Values[0] != want[0] || s.Values[1] != want[1] || s.Values[2] != want[2] {
		t.Errorf("values = %+v", s.Values)
	}
	if s.Default != "local" || !s.Allowed("github") || s.Allowed("on") {
		t.Errorf("default %q", s.Default)
	}
}

// GitRead: the key wins; with no key, controlcentre.json git_prs true gives github, else local.
func TestGitReadResolve(t *testing.T) {
	cases := []struct {
		name, znd, centre, want string
	}{
		{"no files", "", "", "local"},
		{"key off", `{"git_read":"off"}`, `{"git_prs":true}`, "off"},
		{"key github", `{"git_read":"github"}`, "", "github"},
		{"key local beats git_prs", `{"git_read":"local"}`, `{"git_prs":true}`, "local"},
		{"no key, git_prs true", `{"scene":"x"}`, `{"git_prs":true}`, "github"},
		{"no znd.json, git_prs true", "", `{"git_prs":true}`, "github"},
		{"no key, git_prs false", `{}`, `{"git_prs":false}`, "local"},
		{"bad value falls back", `{"git_read":"maybe"}`, `{"git_prs":true}`, "github"},
		{"empty value falls back", `{"git_read":""}`, "", "local"},
		{"unreadable centre file", "", `not json`, "local"},
	}
	for _, c := range cases {
		dir := t.TempDir()
		if c.znd != "" {
			write(t, dir, FileName, c.znd)
		}
		if c.centre != "" {
			write(t, dir, "controlcentre.json", c.centre)
		}
		if got := GitRead("", dir); got != c.want {
			t.Errorf("%s: GitRead = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestSetGitReadWritesZndJSON(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, FileName, `{"scene":"night"}`)
	if err := SetGitRead("", dir, "github"); err != nil {
		t.Fatal(err)
	}
	if got := GitRead("", dir); got != "github" {
		t.Errorf("GitRead after set = %q", got)
	}
	if err := SetGitRead("", dir, "maybe"); err == nil {
		t.Error("a value outside the list was accepted")
	}
}
