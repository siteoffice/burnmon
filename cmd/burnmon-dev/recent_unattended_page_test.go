//go:build windows

package main

import (
	"strings"
	"testing"
)

// Lane A run E: the Now page lists recent unattended runs under Sessions.

func TestRecentUnattendedPaneFollowsSessions(t *testing.T) {
	page := idlePage()
	if !strings.Contains(page, "var SEC_ORDER = ['waits','outcomes','burn','git','agents_map','sessions','recent_unattended'];") {
		t.Error("SEC_ORDER does not put recent_unattended right after sessions")
	}
	a := strings.Index(page, "{ id:'sessions', label:'Sessions'")
	b := strings.Index(page, "{ id:'recent_unattended'")
	if a < 0 || b < a {
		t.Error("PCT_PANES lacks pane recent_unattended after pane sessions")
	}
}

func TestRecentUnattendedBody(t *testing.T) {
	body := idleFn(t, "secBodyRecentUnattended")
	for _, want := range []string{
		"snap.recent_unattended",
		"'Ended','Project','Model','Turns','Tokens', secState.plain ? 'Price at list' : 'API price equiv.'",
		`title="`,
		"secDur(",
		"No unattended runs in the last ",
		`class="seclist seclist-tbl recunat"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("secBodyRecentUnattended lacks %q", want)
		}
	}
}

func TestRecentUnattendedTableIsFixedAndClipped(t *testing.T) {
	page := idlePage()
	s := strings.Index(page, ".recunat table{")
	if s < 0 {
		t.Fatal("no .recunat table rule")
	}
	rule := page[s : s+strings.Index(page[s:], "}")]
	if !strings.Contains(rule, "table-layout:fixed") {
		t.Errorf("rule lacks table-layout:fixed: %s", rule)
	}
	if !strings.Contains(page, `#secPanels > [data-sec="recent_unattended"]`) {
		t.Error("pane box list lacks recent_unattended")
	}
}

// A row whose model has no rate shows "no price", not a zero cost.
func TestRecentUnattendedBodyShowsNoPrice(t *testing.T) {
	body := idleFn(t, "secBodyRecentUnattended")
	for _, want := range []string{"x.no_price", "'no price'"} {
		if !strings.Contains(body, want) {
			t.Errorf("secBodyRecentUnattended lacks %q", want)
		}
	}
}
