package rules

import (
	"os"
	"path/filepath"
	"testing"
)

// Run B7, turn B7.2: the Skills panel shares the plugin lookup and the wall terms of this package
// (spec A2 and step 5), so a second copy of that code never grows.

func TestEnabledPluginsListsOnlyEnabledWithAFolder(t *testing.T) {
	claude := t.TempDir()
	write := func(p, s string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(claude, "settings.json"),
		`{"enabledPlugins":{"alpha@mkt":true,"beta@mkt":true,"gone@mkt":true,"off@mkt":false}}`)
	write(filepath.Join(claude, "plugins", "cache", "mkt", "alpha", "1.2.0", "x.txt"), "x")
	write(filepath.Join(claude, "plugins", "cache", "mkt", "alpha", "1.10.0", "x.txt"), "x")
	write(filepath.Join(claude, "plugins", "cache", "mkt", "beta", "0.1.0", "x.txt"), "x")
	write(filepath.Join(claude, "plugins", "cache", "mkt", "off", "0.1.0", "x.txt"), "x")

	got := EnabledPlugins(claude)
	if len(got) != 2 {
		t.Fatalf("want alpha and beta, got %+v", got)
	}
	if got[0].ID != "alpha@mkt" || got[0].Name != "alpha" || filepath.Base(got[0].Dir) != "1.10.0" {
		t.Errorf("alpha: %+v (the newest version folder wins)", got[0])
	}
	if got[1].ID != "beta@mkt" || got[1].Name != "beta" {
		t.Errorf("beta: %+v", got[1])
	}
}

func TestEnabledPluginsWithoutSettingsIsEmpty(t *testing.T) {
	if got := EnabledPlugins(t.TempDir()); len(got) != 0 {
		t.Errorf("got %+v", got)
	}
}

func TestWallTermsReadsWallRulesOnly(t *testing.T) {
	data := t.TempDir()
	os.WriteFile(filepath.Join(data, "rules.json"), []byte(`{"rules":[
{"id":"w1","sentence":"A wall.","kind":"wall","wall":"one","terms":["Zebracorp","Yak"]},
{"id":"plain","sentence":"No wall."},
{"id":"w2","sentence":"Empty wall.","kind":"wall","wall":"two"}]}`), 0o644)
	walls, err := WallTerms(Env{DataDir: data})
	if err != nil || len(walls) != 1 || walls[0].Name != "one" || len(walls[0].Terms) != 2 {
		t.Fatalf("walls %+v", walls)
	}
}

func TestWallTermsWithoutFileIsEmpty(t *testing.T) {
	if walls, err := WallTerms(Env{DataDir: t.TempDir()}); err != nil || len(walls) != 0 {
		t.Errorf("walls %+v", walls)
	}
}
