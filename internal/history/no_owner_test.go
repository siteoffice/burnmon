package history

import (
	"testing"
	"time"

	"burnmon/internal/dataset"
	"burnmon/internal/pricing"
	"burnmon/internal/schema"
)

// Without owner rules in the settings no owner name leaves the data, also not
// one that was stored while there were rules.
func TestNoOwnerWithoutRules(t *testing.T) {
	events := []schema.Event{{Vendor: "claude", SessionID: "s1", At: time.Now().UTC(), Owner: "example-owner"}}
	cfg := &pricing.Config{}
	if p := Build(events, cfg, Filter{Period: "day"}); len(p.Owners) != 0 {
		t.Errorf("history owners without rules: %v", p.Owners)
	}
	for _, s := range dataset.SessionsFromEvents(events, cfg) {
		if s.Owner != "" {
			t.Errorf("session owner without rules: %q", s.Owner)
		}
	}
	cfg.Owners = []pricing.OwnerRule{{Match: `C:\example\*`, Owner: "example-owner"}}
	if p := Build(events, cfg, Filter{Period: "day"}); len(p.Owners) != 1 {
		t.Errorf("history owners with a rule: %v", p.Owners)
	}
}
