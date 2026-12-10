package settings

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// Run B8, turn B8.2: machine_thresholds and machine_scanners are file settings of znd.json (spec step 3,
// rule 16). A missing key or a bad entry gives the default for that check only.

func writeZnd(t *testing.T, body string) string {
	t.Helper()
	data := t.TempDir()
	if body != "" {
		os.WriteFile(filepath.Join(data, FileName), []byte(body), 0o644)
	}
	return data
}

func TestMachineThresholdDefaults(t *testing.T) {
	got := MachineThresholds("", writeZnd(t, ""))
	want := map[string]MachineLimit{
		"W1": {60, 85}, "W2": {100, 150}, "W3": {2000, 10000}, "W4": {0.5, 1.5}, "W5": {10, 100},
		"W6": {15, 5}, "W7": {7, 14}, "W8": {500, 800},
		"D1": {60, 85}, "D2": {25, 75}, "D3": {15, 5}, "D4": {7, 14}, "D5": {500, 800},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("defaults = %v, want %v", got, want)
	}
}

func TestMachineThresholdsFromFile(t *testing.T) {
	cases := []struct {
		name, body, id string
		want           MachineLimit
	}{
		{"one id overridden", `{"machine_thresholds":{"W1":{"watch":70,"critical":90}}}`, "W1", MachineLimit{70, 90}},
		{"other ids keep the default", `{"machine_thresholds":{"W1":{"watch":70,"critical":90}}}`, "W2", MachineLimit{100, 150}},
		{"disk free is lower is worse", `{"machine_thresholds":{"W6":{"watch":20,"critical":10}}}`, "W6", MachineLimit{20, 10}},
		{"disk free with the wrong order", `{"machine_thresholds":{"W6":{"watch":5,"critical":20}}}`, "W6", MachineLimit{15, 5}},
		{"higher is worse with the wrong order", `{"machine_thresholds":{"W7":{"watch":14,"critical":7}}}`, "W7", MachineLimit{7, 14}},
		{"a string", `{"machine_thresholds":{"W7":{"watch":"3","critical":9}}}`, "W7", MachineLimit{7, 14}},
		{"a missing half", `{"machine_thresholds":{"W7":{"watch":3}}}`, "W7", MachineLimit{7, 14}},
		{"not an object", `{"machine_thresholds":5}`, "W7", MachineLimit{7, 14}},
		{"broken file", `{no`, "W7", MachineLimit{7, 14}},
		{"an unknown id is ignored", `{"machine_thresholds":{"X9":{"watch":1,"critical":2}}}`, "W7", MachineLimit{7, 14}},
	}
	for _, c := range cases {
		got := MachineThresholds("", writeZnd(t, c.body))
		if got[c.id] != c.want {
			t.Errorf("%s: %s = %v, want %v", c.name, c.id, got[c.id], c.want)
		}
		if _, ok := got["X9"]; ok {
			t.Errorf("%s: an unknown id must not appear", c.name)
		}
	}
}

func TestLowerIsWorse(t *testing.T) {
	if !LowerIsWorse("W6") || !LowerIsWorse("D3") || LowerIsWorse("W1") || LowerIsWorse("W7") {
		t.Error("only the disk free checks W6 and D3 read lower as worse")
	}
}

func TestMachineScanners(t *testing.T) {
	cases := []struct {
		name, body string
		want       []string
	}{
		{"no file", "", nil},
		{"not set", `{"skin":"x"}`, nil},
		{"names", `{"machine_scanners":["Scan.exe"," other.EXE ",""]}`, []string{"scan.exe", "other.exe"}},
		{"not strings are dropped", `{"machine_scanners":["a.exe",5,null]}`, []string{"a.exe"}},
		{"not a list", `{"machine_scanners":"a.exe"}`, nil},
		{"broken file", `{no`, nil},
	}
	for _, c := range cases {
		got := MachineScanners("", writeZnd(t, c.body))
		if len(got) == 0 && len(c.want) == 0 {
			continue
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
