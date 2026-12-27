package live

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
	"time"

	"burnmon/internal/schema"
)

// One priced and one unpriced model in a session: the list row and the run row
// keep the money of the priced calls and say that a call has no price.
func TestMixedSessionKeepsThePricedMoney(t *testing.T) {
	now := time.Date(2026, 12, 1, 20, 0, 0, 0, time.UTC)
	priced := listEvent("mixed", "sdk-cli", "claude-sonnet-5", now.Add(-4*time.Minute), "")
	unknown := listEvent("mixed", "sdk-cli", "claude-haiku-9-9", now.Add(-3*time.Minute), "")
	unknown.RequestID = priced.RequestID + "-2"
	want, _, _, _ := testConfig().EventCost(priced)
	if want <= 0 {
		t.Fatalf("the priced call costs %v", want)
	}
	rows, _, st := buildList(t, []schema.Event{priced, unknown}, nil, now)
	if len(rows) != 1 || !rows[0].NoPrice || math.Abs(rows[0].CostUSD-want) > 1e-12 {
		t.Errorf("list rows %+v, want cost %v with no_price", rows, want)
	}
	runs, err := BuildRecentUnattended(st, testConfig(), now.Add(2*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 1 || !runs[0].NoPrice || math.Abs(runs[0].CostUSD-want) > 1e-12 {
		t.Errorf("run rows %+v, want cost %v with no_price", runs, want)
	}
}

// The turn detail of a model without a price says so.
func TestTurnDetailSaysNoPrice(t *testing.T) {
	at := time.Date(2026, 12, 1, 20, 0, 0, 0, time.UTC)
	st := recentStore(t, []schema.Event{listEvent("mystery", "cli", "claude-haiku-9-9", at, "")})
	d, err := BuildTurnDetail(st, testConfig(), "mystery", 1)
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"no_price":true`) {
		t.Errorf("turn detail %s lacks no_price", b)
	}
}
