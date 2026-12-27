package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"burnmon/internal/cloudpull"
	"burnmon/internal/fsutil/settingstest"
	"burnmon/internal/pricing"
)

// The settings overlay carries the switch with the shared text, ticked from
// the config, and Save writes cloud_pull next to the subscription.
func TestSettingsCloudPullSwitch(t *testing.T) {
	a := &app{cfgPath: filepath.Join(t.TempDir(), "burnmon.json"), seat: "Standard"}
	html := a.settingsModalHTML()
	for _, want := range append([]string{
		`id="cc_s_cloudPull" type="checkbox">`,
		cloudpull.SwitchLabel,
		"cloudPull: cloudBox.checked !== cloudBox.defaultChecked ? cloudBox.checked : null",
		"else if(f.type === 'checkbox') f.defaultChecked = f.checked;",
	}, cloudpull.SwitchLines...) {
		if !strings.Contains(html, want) {
			t.Errorf("settings overlay lacks %q", want)
		}
	}
	on := true
	if err := a.applySettings(settingsPayload{YourSeat: "Standard", CloudPull: &on}); err != nil {
		t.Fatal(err)
	}
	if !pricing.ReadCloudPull(a.cfgPath) || !a.cfg.CloudPull {
		t.Fatal("Save did not store cloud_pull true")
	}
	if !strings.Contains(a.settingsModalHTML(), `id="cc_s_cloudPull" type="checkbox" checked>`) {
		t.Error("switch not ticked after saving it on")
	}
}

// A switch that BurnMon Dev turned on stays on when a person saves the seat
// form of a BurnMon that still shows it off.
func TestSaveLeavesACloudSwitchFromBurnMonDev(t *testing.T) {
	p := filepath.Join(t.TempDir(), "burnmon.json")
	a := &app{cfgPath: p, seat: "Standard"}
	if err := pricing.WriteConfigKey(p, "cloud_pull", true); err != nil {
		t.Fatal(err)
	}
	if err := a.applySettings(settingsPayload{YourSeat: "Standard", StandardSeatPriceUSD: 21}); err != nil {
		t.Fatal(err)
	}
	if !pricing.ReadCloudPull(p) || !a.cfg.CloudPull {
		t.Errorf("cloud switch: file %v, memory %v, want both on", pricing.ReadCloudPull(p), a.cfg.CloudPull)
	}
	var got struct {
		Subscription pricing.Subscription `json:"subscription"`
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if price := got.Subscription.SeatPriceUSD["Standard"]; price != 21 {
		t.Errorf("Standard seat price in the file = %v, want 21", price)
	}
}

func TestSaveUntouchedSwitchAddsNoKey(t *testing.T) {
	p := filepath.Join(t.TempDir(), "burnmon.json")
	a := &app{cfgPath: p, seat: "Standard"}
	if err := a.applySettings(settingsPayload{YourSeat: "Standard"}); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "cloud_pull") {
		t.Errorf("file holds cloud_pull after a save without a choice: %s", b)
	}
}

// The previous version is the file before the save, so both keys went in one
// write.
func TestSaveWritesBothKeysInOneUpdate(t *testing.T) {
	p := filepath.Join(t.TempDir(), "burnmon.json")
	if err := os.WriteFile(p, []byte(`{"view":"full"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	a := &app{cfgPath: p, seat: "Standard"}
	on := true
	if err := a.applySettings(settingsPayload{YourSeat: "Standard", CloudPull: &on}); err != nil {
		t.Fatal(err)
	}
	prev, err := os.ReadFile(p + ".prev")
	if err != nil {
		t.Fatal(err)
	}
	if string(prev) != `{"view":"full"}` {
		t.Errorf(".prev = %s, want the file before the save", prev)
	}
}

func TestApplySettingsRefusesBadFiles(t *testing.T) {
	p := filepath.Join(t.TempDir(), "burnmon.json")
	a := &app{cfgPath: p, seat: "Standard"}
	before := a.cfg.Subscription
	on := true
	settingstest.RefusesBadFiles(t, p, `{"view":"full"}`, func() error {
		return a.applySettings(settingsPayload{YourSeat: "Premium", SeatsPurchased: 3, CloudPull: &on})
	})
	if !reflect.DeepEqual(a.cfg.Subscription, before) || a.cfg.CloudPull || a.seat != "Standard" {
		t.Errorf("a refused save changed memory: %+v, cloud %v, seat %s", a.cfg.Subscription, a.cfg.CloudPull, a.seat)
	}
}
