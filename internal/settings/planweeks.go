package settings

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// PlanWeeksUnreadable is the note when znd.json cannot be read. znd plan show and the Control Centre
// say it with the same words (rule 16).
const PlanWeeksUnreadable = "znd.json cannot be read, showing 2 weeks"

// PlanWeeksBadNote is the note for a plan_weeks value that is not 2 or 4.
func PlanWeeksBadNote(raw string) string {
	return fmt.Sprintf("plan_weeks is %q, it must be 2 or 4, showing 2 weeks", raw)
}

// PlanWeeks is the planning horizon, 2 or 4 weeks, and a note that names a fault, or "". znd.json wins.
// While it has no plan_weeks, the old weeks of controlcentre.json is read, so a person who chose 4 there
// keeps 4. Nothing is written. A bad value gives 2 and a note.
func PlanWeeks(exeDir, dataDir string) (int, string) {
	rep, err := Show(exeDir, dataDir, "")
	if err != nil {
		return 2, PlanWeeksUnreadable
	}
	e := rep.Entry(idPlanWeeks)
	if !e.Valid {
		return 2, PlanWeeksBadNote(e.Raw)
	}
	if e.Set {
		w, _ := strconv.Atoi(e.Current)
		return w, ""
	}
	return oldCentreWeeks(exeDir, dataDir), ""
}

// oldCentreWeeks reads the weeks key that controlcentre.json held before plan_weeks: 2 or 4, else 2.
func oldCentreWeeks(exeDir, dataDir string) int {
	cfile, exists, _ := LocateFile(centreFile, exeDir, dataDir)
	if !exists {
		return 2
	}
	obj, _, err := ReadObject(cfile)
	if err != nil {
		return 2
	}
	var w int
	if raw, ok := obj["weeks"]; ok && json.Unmarshal(raw, &w) == nil && (w == 2 || w == 4) {
		return w
	}
	return 2
}

// SetPlanWeeks saves plan_weeks to znd.json by editing its bytes, as znd settings set does. A value
// other than 2 or 4 is refused. A missing file is created in dataDir.
func SetPlanWeeks(exeDir, dataDir string, weeks int) error {
	s, _ := Find(idPlanWeeks)
	v := strconv.Itoa(weeks)
	if !s.Allowed(v) {
		return fmt.Errorf("plan_weeks must be %s", s.AllowedList())
	}
	return setKey(exeDir, dataDir, idPlanWeeks, v)
}
