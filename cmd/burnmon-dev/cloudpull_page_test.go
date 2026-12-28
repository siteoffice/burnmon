//go:build windows || darwin

package main

import (
	"strings"
	"testing"

	"burnmon/internal/cloudpull"
)

// The gear carries the switch "Read Cowork (Cloud) sessions" with the same
// lines as burnmon.exe (cloudpull.SwitchLines is the one source), saves it
// through bdevSetCloudPull on Save controls and ticks it from the payload's cloud_pull.
func TestPageCloudPullSwitch(t *testing.T) {
	for _, want := range append([]string{
		`id="secCloudPull"> ` + cloudpull.SwitchLabel + `</label>`,
		"gearCall('bdevSetCloudPull', cp.checked)",
		"cloudPull:!!p.cloud_pull",
		"gearSync(document.getElementById('secCloudPull'), secState.cloudPull ? '1' : '0')",
	}, cloudpull.SwitchLines...) {
		if !strings.Contains(pageHTML, want) {
			t.Errorf("page.html lacks %q", want)
		}
	}
}
