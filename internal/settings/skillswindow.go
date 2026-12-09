package settings

import "encoding/json"

// SkillsWindowName is the znd.json key for the days that count as recent in the Skills panel.
const SkillsWindowName = "skills_window_days"

// DefaultSkillsWindowDays is the window when the file says nothing usable.
const DefaultSkillsWindowDays = 30

// SkillsWindowDays reads skills_window_days from znd.json. A missing file, a missing key, a value that
// is not a whole number from 1 to 365, or a file that is not valid JSON gives the default of 30. The key
// has no row in the settings table, so no screen edits it yet.
func SkillsWindowDays(exeDir, dataDir string) int {
	file, exists, _ := Locate(exeDir, dataDir)
	if !exists {
		return DefaultSkillsWindowDays
	}
	obj, _, err := ReadObject(file)
	if err != nil {
		return DefaultSkillsWindowDays
	}
	var n int
	if raw, ok := obj[SkillsWindowName]; ok && json.Unmarshal(raw, &n) == nil && n >= 1 && n <= 365 {
		return n
	}
	return DefaultSkillsWindowDays
}
