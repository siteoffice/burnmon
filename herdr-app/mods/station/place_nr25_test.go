package station

// Night run NR, turn NR.25 (block P, the second pass): changes of the order file
// 2026-12-06_nr_second_pass.md. The drawing script is read as source. No Python runs here.

import (
	"strings"
	"testing"
)

// Change 6: the painted zone of the war room has no yellow L corners (they read as selection boxes). It
// carries dashed lane markings along its two long edges, as the brief of the floor asks.
func TestWarRoomZonePatchHasNoCorners(t *testing.T) {
	src := readFile(t, "../../../tools/station_atlas/place_war_room_more.py")
	i := strings.Index(src, "def zone_patch")
	if i < 0 {
		t.Fatal("no zone_patch")
	}
	body := src[i:]
	if j := strings.Index(body, "\ndef "); j > 0 {
		body = body[:j]
	}
	if strings.Contains(body, "sx * 7") || strings.Contains(body, "sy * 7") {
		t.Error("zone_patch still draws L corners")
	}
	if !strings.Contains(body, "lane marking") {
		t.Error("zone_patch does not say it draws lane markings")
	}
}
