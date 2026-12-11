//go:build windows || darwin

package main

import (
	"reflect"
	"sort"
	"testing"

	"burnmon/internal/winbind"
)

func TestCCBindingNamesMatchPage(t *testing.T) {
	// 17 since 2026-11-15: ccControls and ccControlSet (the four controls moved from BurnMon Dev's gear).
	// 19 since RP.3 (2026-12-02): ccHeld and ccCloseNow, the close guard.
	// 21 since SK.3 (2026-12-06): ccSkin and ccSkinFollowSet, the ZND skin.
	// 23 since B26.4 (2026-12-09): ccGitRead and ccGitReadSet, the Git reading row.
	// 25 since B23.2 (2026-12-11): ccPlanWeeks and ccPlanWeeksSet, the Planning horizon row.
	if len(ccBindingNames) != 25 {
		t.Fatalf("ccBindingNames has %d names, want 25", len(ccBindingNames))
	}
	seen := map[string]bool{}
	for _, n := range ccBindingNames {
		if seen[n] {
			t.Errorf("duplicate binding name %q", n)
		}
		seen[n] = true
	}
	want := append([]string(nil), ccBindingNames...)
	sort.Strings(want)
	if got := winbind.PageCalls(pageHTML, "cc"); !reflect.DeepEqual(got, want) {
		t.Fatalf("page calls differ from ccBindingNames\n got: %v\nwant: %v", got, want)
	}
}
