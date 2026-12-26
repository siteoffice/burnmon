package pricing

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"burnmon/internal/fsutil/settingstest"
)

func TestWriteConfigKeyKeepsOtherKeys(t *testing.T) {
	p := filepath.Join(t.TempDir(), "burnmon.json")
	if err := os.WriteFile(p, []byte(`{"view":"full","agent_view":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := WriteConfigKey(p, "cloud_pull", true); err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	b, _ := os.ReadFile(p)
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	if m["view"] != "full" || m["agent_view"] != true || m["cloud_pull"] != true {
		t.Fatalf("file = %v", m)
	}
	if !ReadCloudPull(p) {
		t.Error("ReadCloudPull = false after writing true")
	}
	cfg, err := Load(p)
	if err != nil || !cfg.CloudPull {
		t.Fatalf("Load: CloudPull %v, %v", cfg.CloudPull, err)
	}
	if ReadCloudPull(filepath.Join(t.TempDir(), "missing.json")) {
		t.Error("missing file reads as on")
	}
}

// A missing file is created: the first save from a window.
func TestWriteConfigKeyNewFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "sub", "burnmon.json")
	if err := WriteConfigKey(p, "cloud_pull", false); err != nil {
		t.Fatal(err)
	}
	if ReadCloudPull(p) {
		t.Error("ReadCloudPull = true after writing false")
	}
}

func TestWriteConfigKeyRefusesBadFiles(t *testing.T) {
	p := filepath.Join(t.TempDir(), "burnmon.json")
	settingstest.RefusesBadFiles(t, p, `{"view":"full"}`, func() error {
		return WriteConfigKey(p, "cloud_pull", true)
	})
}

func TestWriteConfigKeyKeepsPricesOwnersAndClients(t *testing.T) {
	p := filepath.Join(t.TempDir(), "burnmon.json")
	body := "\xef\xbb\xbf" + `{
  "prices": {"opus": {"label": "Opus", "in": 7, "out": 33}},
  "owners": [{"match": "C:\\work\\*", "owner": "work", "client": "acme"}],
  "future": {"a": [1, 2]}
}`
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := WriteConfigKey(p, "cloud_pull", true); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	if m["future"] == nil || m["cloud_pull"] != true {
		t.Fatalf("file = %s", b)
	}
	cfg, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	want := OwnerRule{Match: `C:\work\*`, Owner: "work", Client: "acme"}
	if len(cfg.Owners) != 1 || cfg.Owners[0] != want {
		t.Errorf("owners = %+v", cfg.Owners)
	}
	if got := cfg.Prices["opus"]; got != (ModelPrice{Label: "Opus", In: 7, Out: 33}) {
		t.Errorf("opus price = %+v", got)
	}
}

func TestWriteConfigKeysWritesAllKeys(t *testing.T) {
	p := filepath.Join(t.TempDir(), "burnmon.json")
	if err := os.WriteFile(p, []byte(`{"view":"full"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := WriteConfigKeys(p, map[string]any{"cloud_pull": true, "wsl_scan": "off"}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p)
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	if m["view"] != "full" || m["cloud_pull"] != true || m["wsl_scan"] != "off" {
		t.Fatalf("file = %v", m)
	}
}
