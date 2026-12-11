package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"burnmon/internal/centre"
	"burnmon/internal/controlsenv"
	"burnmon/internal/settings"
)

const planUsage = "usage: znd plan show --json --root <folder> [--root <folder> ...] [--weeks 2|4] [--company]   (read command, at most 12 roots)"

const (
	planMaxRoots = 12
	// planMaxFile is the size cap of a plan file. It lives here, not in centre.LoadPlan, so the Control Centre does
	// not change (chosen by lane A, for the gate).
	planMaxFile = 1 << 20
)

type planCounts struct {
	Dates int `json:"dates"`
	Fixed int `json:"fixed"`
}

// planRoot is one project folder. Name is the last folder name only (Q23): no path leaves the command.
type planRoot struct {
	Name      string           `json:"name"`
	HasPlan   bool             `json:"has_plan"`
	PlanFile  string           `json:"plan_file"`
	Problem   string           `json:"problem"`
	Planning  centre.Planning  `json:"planning"`
	NextFixed *centre.PlanDate `json:"next_fixed"`
	Counts    planCounts       `json:"counts"`
	// FromCompany is true when the folder has no plan file of its own and the company plan file (--company) was
	// read in its place. Items are then the items whose unit is this folder's name.
	FromCompany bool              `json:"from_company"`
	Items       []centre.PlanNode `json:"items,omitempty"`
}

type planDoc struct {
	Weeks     int        `json:"weeks"`
	WeeksNote string     `json:"weeks_note"`
	Now       string     `json:"now"`
	Roots     []planRoot `json:"roots"`
}

// runPlan is the read command plan: show lays out the plan file of each root as a grid of two or four weeks. It
// takes neither --dry-run nor --yes, changes nothing and writes no audit line.
func runPlan(args []string, stdout, stderr io.Writer, d deps) int {
	if len(args) == 0 || args[0] != "show" {
		fmt.Fprintln(stderr, planUsage)
		return exitUsage
	}
	var roots []string
	jsonFlag := false
	company := false
	weeks := 0
	rest := args[1:]
	for i := 0; i < len(rest); i++ {
		switch a := rest[i]; a {
		case "--dry-run", "--yes":
			fmt.Fprintln(stderr, "znd plan is a read command: it takes no --dry-run and no --yes")
			return exitUsage
		case "--company":
			company = true
		case "--json", "-json":
			jsonFlag = true
		case "--root":
			if i+1 >= len(rest) {
				fmt.Fprintf(stderr, "--root needs a value\n%s\n", planUsage)
				return exitUsage
			}
			i++
			roots = append(roots, rest[i])
		case "--weeks":
			if i+1 >= len(rest) {
				fmt.Fprintf(stderr, "--weeks needs a value\n%s\n", planUsage)
				return exitUsage
			}
			i++
			if rest[i] != "2" && rest[i] != "4" {
				fmt.Fprintf(stderr, "weeks must be 2 or 4, got %q\n", rest[i])
				return exitUsage
			}
			weeks, _ = strconv.Atoi(rest[i])
		default:
			fmt.Fprintf(stderr, "unknown argument %s\n%s\n", a, planUsage)
			return exitUsage
		}
	}
	if !jsonFlag {
		fmt.Fprintf(stderr, "znd plan show needs --json\n%s\n", planUsage)
		return exitUsage
	}
	if len(roots) == 0 {
		fmt.Fprintf(stderr, "znd plan show needs at least one --root\n%s\n", planUsage)
		return exitUsage
	}
	if len(roots) > planMaxRoots {
		fmt.Fprintf(stderr, "znd plan show takes at most %d roots\n", planMaxRoots)
		return exitUsage
	}
	for _, r := range roots {
		if hubIsDriveRoot(r) {
			fmt.Fprintf(stderr, "root %q is a drive root, give a folder\n", r)
			return exitUsage
		}
		if fi, err := os.Stat(r); err != nil || !fi.IsDir() {
			fmt.Fprintf(stderr, "root %q is not a folder\n", r)
			return exitUsage
		}
	}
	note := ""
	if weeks == 0 {
		weeks, note = planHorizon(d)
	}
	now := time.Now()
	if d.now != nil {
		now = d.now()
	}
	doc := planDoc{Weeks: weeks, WeeksNote: note, Now: now.Format(time.RFC3339), Roots: []planRoot{}}
	var companyPlan *centre.Plan
	if company {
		companyPlan = planLoadCompany(d)
	}
	for _, r := range roots {
		doc.Roots = append(doc.Roots, planShowRoot(r, weeks, now, companyPlan))
	}
	b, err := json.Marshal(doc)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitFailed
	}
	fmt.Fprintln(stdout, string(b))
	return exitOK
}

// planHorizon reads plan_weeks through the same report as znd settings show. A value that is not 2 or 4, or a
// znd.json that cannot be read, gives 2 and a note that names the cause.
func planHorizon(d deps) (int, string) {
	if d.settings == nil {
		return 2, ""
	}
	env := d.settings()
	rep, err := settings.Show(env.ExeDir, env.DataDir, "")
	if err != nil {
		return 2, settings.PlanWeeksUnreadable
	}
	e := rep.Entry("plan_weeks")
	if !e.Valid {
		return 2, settings.PlanWeeksBadNote(e.Raw)
	}
	w, _ := strconv.Atoi(e.Current)
	return w, ""
}

// planIsLink: no link is followed, so a plan file that is a symlink or a reparse point is refused, never read. A
// junction shows as irregular on Windows.
func planIsLink(fi os.FileInfo) bool { return fi.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 }

// planShowRoot reads the plan file of one root (the root itself only) and lays out the grid. The grid and the
// next fixed date come from internal\centre, so the Control Centre and Herdr agree (rule 16).
func planShowRoot(root string, weeks int, now time.Time, company *centre.Plan) planRoot {
	out := planRoot{Name: filepath.Base(filepath.Clean(root)), PlanFile: centre.PlanFile}
	var plan *centre.Plan
	file := filepath.Join(root, centre.PlanFile)
	switch fi, err := os.Lstat(file); {
	case err != nil && os.IsNotExist(err):
		// No plan file of its own: the company file, when it was asked for and could be read, filtered to this unit.
		if company != nil {
			out.HasPlan, out.FromCompany = true, true
			plan = planForUnit(company, out.Name)
			out.Items = plan.Items
		}
	case err != nil:
		// The file cannot be seen (a locked folder, for one): a problem of this root, not an empty project. The
		// system error holds a full path, so it is not printed.
		out.HasPlan, out.Problem = true, "cannot read plan file: "+centre.PlanFile+" cannot be seen"
	case planIsLink(fi):
		out.HasPlan, out.Problem = true, "plan file is a link"
	case fi.Size() > planMaxFile:
		out.HasPlan, out.Problem = true, "plan file over 1 MiB"
	default:
		out.HasPlan = true
		var prob *centre.Problem
		if plan, prob = centre.LoadPlan(root); prob != nil {
			// A system read error names the full file path; keep the file name only (no folder path in output).
			out.Problem = strings.ReplaceAll(prob.Message, file, centre.PlanFile)
			out.Problem = strings.ReplaceAll(out.Problem, root, "")
		}
	}
	out.Planning = centre.PlanningGrid(centre.MondayOf(now), weeks, now, plan)
	out.NextFixed = centre.NextFixed(plan, now)
	for _, row := range out.Planning.Rows {
		for _, day := range row.Days {
			for _, pd := range day.Dates {
				out.Counts.Dates++
				if pd.Fixed {
					out.Counts.Fixed++
				}
			}
		}
	}
	return out
}

// planLoadCompany reads the company plan file at the dev root of foreman_root, the parent of the hub folder (the file
// sits beside the hub, as the Control Centre's plan does). A missing, unreadable, linked or oversized file gives nil:
// the folder then says it has no plan file, as before.
func planLoadCompany(d deps) *centre.Plan {
	if d.settings == nil {
		return nil
	}
	env := d.settings()
	hub := controlsenv.LoadBurnmonConfig(env.ExeDir, env.DataDir).ForemanRoot
	if hub == "" {
		return nil
	}
	dir := filepath.Dir(filepath.Clean(hub))
	fi, err := os.Lstat(filepath.Join(dir, centre.PlanFile))
	if err != nil || planIsLink(fi) || fi.Size() > planMaxFile {
		return nil
	}
	plan, prob := centre.LoadPlan(dir)
	if prob != nil {
		return nil
	}
	return plan
}

// planForUnit keeps of a company plan what belongs to one unit: the items whose unit is the folder name, and the
// dates that name no item (company dates), name a goal or a line, or name one of those items. A date that names
// only the items of other units is dropped.
func planForUnit(p *centre.Plan, unit string) *centre.Plan {
	out := &centre.Plan{SchemaVersion: p.SchemaVersion, Goals: p.Goals, Lines: p.Lines, Items: []centre.PlanNode{}, Links: p.Links, WeekNotes: p.WeekNotes, Dates: []centre.PlanDate{}}
	keep := map[string]bool{}
	for _, n := range p.Goals {
		keep[n.ID] = true
	}
	for _, n := range p.Lines {
		keep[n.ID] = true
	}
	for _, n := range p.Items {
		if strings.EqualFold(n.Unit, unit) {
			out.Items = append(out.Items, n)
			keep[n.ID] = true
		}
	}
	for _, d := range p.Dates {
		if len(d.IDs) == 0 {
			out.Dates = append(out.Dates, d)
			continue
		}
		for _, id := range d.IDs {
			if keep[id] {
				out.Dates = append(out.Dates, d)
				break
			}
		}
	}
	return out
}
