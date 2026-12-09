package settings

import (
	"encoding/json"
	"strings"
)

// Keys of znd.json read by znd machine (spec of the Machine and Lanes panel, step 3).
const (
	MachineThresholdsName = "machine_thresholds"
	MachineScannersName   = "machine_scanners"
)

// MachineLimit is the watch and critical line of one check. For most checks a larger value is worse; for
// the disk free checks (see LowerIsWorse) a smaller one is.
type MachineLimit struct{ Watch, Critical float64 }

// defaultMachineThresholds are the first guesses of the spec (one laptop, one day). The Mac checks D1, D3,
// D4 and D5 share the line of their Windows twin.
var defaultMachineThresholds = map[string]MachineLimit{
	"W1": {60, 85}, "W2": {100, 150}, "W3": {2000, 10000}, "W4": {0.5, 1.5}, "W5": {10, 100},
	"W6": {15, 5}, "W7": {7, 14}, "W8": {500, 800},
	"D1": {60, 85}, "D2": {25, 75}, "D3": {15, 5}, "D4": {7, 14}, "D5": {500, 800},
}

// LowerIsWorse is true for the disk free checks: the less is free, the worse it is.
func LowerIsWorse(id string) bool { return id == "W6" || id == "D3" }

// MachineThresholds returns the line of every check with a number, from machine_thresholds in znd.json. An
// id the file leaves out, or writes in a form that is not two numbers in the right order, keeps its default,
// and so does every id when the file is missing or broken. An id the code does not know is ignored.
func MachineThresholds(exeDir, dataDir string) map[string]MachineLimit {
	out := make(map[string]MachineLimit, len(defaultMachineThresholds))
	for k, v := range defaultMachineThresholds {
		out[k] = v
	}
	file, exists, _ := Locate(exeDir, dataDir)
	if !exists {
		return out
	}
	obj, _, err := ReadObject(file)
	if err != nil {
		return out
	}
	var raw map[string]json.RawMessage
	if r, ok := obj[MachineThresholdsName]; !ok || json.Unmarshal(r, &raw) != nil {
		return out
	}
	for id, r := range raw {
		if _, known := defaultMachineThresholds[id]; !known {
			continue
		}
		var pair struct {
			Watch    *float64 `json:"watch"`
			Critical *float64 `json:"critical"`
		}
		if json.Unmarshal(r, &pair) != nil || pair.Watch == nil || pair.Critical == nil {
			continue
		}
		w, c := *pair.Watch, *pair.Critical
		if (LowerIsWorse(id) && w > c) || (!LowerIsWorse(id) && w < c) {
			out[id] = MachineLimit{w, c}
		}
	}
	return out
}

// MachineScanners returns the process names of the security scanner, lower case, from machine_scanners in
// znd.json. The list is empty when the key is missing, so no vendor name sits in code.
func MachineScanners(exeDir, dataDir string) []string {
	file, exists, _ := Locate(exeDir, dataDir)
	if !exists {
		return nil
	}
	obj, _, err := ReadObject(file)
	if err != nil {
		return nil
	}
	var raw []json.RawMessage
	if r, ok := obj[MachineScannersName]; !ok || json.Unmarshal(r, &raw) != nil {
		return nil
	}
	var out []string
	for _, r := range raw {
		var s string
		if json.Unmarshal(r, &s) != nil {
			continue
		}
		if s = strings.ToLower(strings.TrimSpace(s)); s != "" {
			out = append(out, s)
		}
	}
	return out
}
