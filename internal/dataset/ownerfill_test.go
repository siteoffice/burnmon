package dataset

import (
	"testing"

	"burnmon/internal/pricing"
)

func ownersOf(t *testing.T, env *keepHistoryEnv) map[[2]string]int {
	t.Helper()
	events, err := env.st.AllEvents()
	if err != nil {
		t.Fatal(err)
	}
	got := map[[2]string]int{}
	for _, e := range events {
		got[[2]string{e.Owner, e.Client}]++
	}
	return got
}

func collect(t *testing.T, c *Cache, cfg *pricing.Config, sources ...string) {
	t.Helper()
	opts := CollectOpts{Seat: "Standard", MonthsN: 1200, Sources: sources, RefreshSlow: true}
	if _, err := c.Collect(cfg, opts, nil); err != nil {
		t.Fatal(err)
	}
}

func ruleConfig(owner, client string) pricing.Config {
	cfg := pricing.Defaults()
	cfg.Owners = []pricing.OwnerRule{{Match: `C:\proj\demo*`, Owner: owner, Client: client}}
	return cfg
}

// A row read first without rules has its owner after the next read with rules,
// also when its token counts are equal.
func TestRowReadWithoutRulesGetsOwner(t *testing.T) {
	env := newKeepHistoryEnv(t)
	plain := pricing.Defaults()
	collect(t, &env.c, &plain, env.srcDir)
	if got := ownersOf(t, env); got[[2]string{"", "unassigned"}] == 0 || len(got) != 1 {
		t.Fatalf("read without rules: %v", got)
	}

	cfg := ruleConfig("acme", "widgets")
	collect(t, &env.c, &cfg, env.srcDir)
	if got := ownersOf(t, env); got[[2]string{"acme", "widgets"}] == 0 || len(got) != 1 {
		t.Fatalf("after the read with rules: %v", got)
	}

	// An owner that is set is not changed by a read, also a forced full one
	// and one without rules.
	other := ruleConfig("other", "else")
	for _, c := range []*pricing.Config{&other, &plain} {
		opts := CollectOpts{Seat: "Standard", MonthsN: 1200, Sources: []string{env.srcDir}, ForceFull: true}
		if _, err := env.c.Collect(c, opts, nil); err != nil {
			t.Fatal(err)
		}
		if got := ownersOf(t, env); got[[2]string{"acme", "widgets"}] == 0 || len(got) != 1 {
			t.Fatalf("a later read changed the owner: %v", got)
		}
	}
}
