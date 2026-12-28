package main

import (
	"strings"
	"testing"
)

// A row with priced and unpriced calls shows the money of the priced calls and
// says that part of the session has no price.
func TestSessionsListShowsPartMoney(t *testing.T) {
	html := nodeRun(t, listJS(t, `[{vendor:'anthropic',session_id:'a',project:'p',model:'m',kind:'interactive',state:'ended',last_turn:new Date().toISOString(),turns:2,tokens:99,cost_usd:1.5,no_price:true,subagents:0}]`))
	if !strings.Contains(html, "EUR 1.50 + no price") {
		t.Errorf("mixed row lacks money and note:\n%s", html)
	}
}

// The turn popup says no price for a model without one, never EUR 0.00.
func TestTurnPopupSaysNoPrice(t *testing.T) {
	js := nodeStubs + idleFn(t, "turnCostText") +
		"\nconsole.log([turnCostText({cost:0,no_price:true}), turnCostText({cost:1.5})].join('|'));"
	if got := nodeRun(t, js); got != "no price|EUR 1.50" {
		t.Errorf("popup cost %q", got)
	}
	if !strings.Contains(idlePage(), "' &middot; ' + turnCostText(d) + '</div>'") {
		t.Error("the popup head does not use turnCostText")
	}
}
