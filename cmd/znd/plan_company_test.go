package main

// Run B44, item (j): a project folder with no siteoffice.plan.json reads the company plan file at the dev root of
// foreman_root (the parent of the hub folder) when --company is given, and shows the items of that unit and the
// company dates. Every fixture is a temp folder with made-up titles.

import (
	"os"
	"path/filepath"
	"testing"
)

const companyPlan = `{
 "schemaVersion": 1,
 "goals": [{"id":"g1","title":"Goal one","kind":"Goal 1"}],
 "lines": [{"id":"l1","title":"Line one","kind":"Line"}],
 "items": [
  {"id":"i-alpha","title":"Alpha item","kind":"Project","unit":"alpha"},
  {"id":"i-beta","title":"Beta item","kind":"Project","unit":"beta"}
 ],
 "links": [],
 "dates": [
  {"date":"2026-11-18","title":"Alpha date","ids":["i-alpha"],"fixed":true},
  {"date":"2026-11-19","title":"Beta date","ids":["i-beta"],"fixed":true},
  {"date":"2026-11-20","title":"Company date","fixed":true},
  {"date":"2026-11-23","title":"Goal date","ids":["g1"],"fixed":false}
 ],
 "weekNotes": []
}`

// companySetup makes <dev>\10_holding (the foreman_root), <dev>\siteoffice.plan.json and a burnmon.json in dataDir.
func companySetup(t *testing.T, plan string) (deps, string) {
	t.Helper()
	dev := t.TempDir()
	hub := filepath.Join(dev, "10_holding")
	if err := os.MkdirAll(hub, 0o755); err != nil {
		t.Fatal(err)
	}
	if plan != "" {
		if err := os.WriteFile(filepath.Join(dev, "siteoffice.plan.json"), []byte(plan), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	data := t.TempDir()
	cfg := `{"foreman_root": ` + jsonString(hub) + `}`
	if err := os.WriteFile(filepath.Join(data, "burnmon.json"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	return planDeps(planNow, t.TempDir(), data), dev
}

func jsonString(s string) string {
	b := []byte{'"'}
	for _, r := range s {
		if r == '\\' || r == '"' {
			b = append(b, '\\')
		}
		b = append(b, string(r)...)
	}
	return string(append(b, '"'))
}

func planTitles(doc planDoc) []string {
	var out []string
	for _, row := range doc.Roots[0].Planning.Rows {
		for _, day := range row.Days {
			for _, d := range day.Dates {
				out = append(out, d.Title)
			}
		}
	}
	return out
}

func has(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func TestPlanShowReadsTheCompanyFileForAFolderWithoutOne(t *testing.T) {
	d, _ := companySetup(t, companyPlan)
	root := planFolder(t, "alpha", "")
	doc := planShow(t, d, "--json", "--company", "--root", root, "--weeks", "2")
	r := doc.Roots[0]
	if !r.HasPlan || r.Problem != "" || !r.FromCompany {
		t.Fatalf("root = %+v, want has_plan, no problem, from_company", r)
	}
	titles := planTitles(doc)
	for _, want := range []string{"Alpha date", "Company date", "Goal date"} {
		if !has(titles, want) {
			t.Errorf("dates %v lack %q", titles, want)
		}
	}
	if has(titles, "Beta date") {
		t.Errorf("dates %v hold a date of another unit", titles)
	}
	if len(r.Items) != 1 || r.Items[0].ID != "i-alpha" {
		t.Errorf("items = %+v, want only the item of unit alpha", r.Items)
	}
}

func TestPlanShowOwnFileWinsOverTheCompanyFile(t *testing.T) {
	d, _ := companySetup(t, companyPlan)
	root := planFolder(t, "alpha", planFixture(t))
	doc := planShow(t, d, "--json", "--company", "--root", root, "--weeks", "2")
	if doc.Roots[0].FromCompany {
		t.Error("a folder with its own plan file read the company file")
	}
}

func TestPlanShowWithoutBothFilesSaysNoPlan(t *testing.T) {
	d, _ := companySetup(t, "")
	root := planFolder(t, "alpha", "")
	doc := planShow(t, d, "--json", "--company", "--root", root, "--weeks", "2")
	if doc.Roots[0].HasPlan || doc.Roots[0].FromCompany {
		t.Errorf("root = %+v, want no plan when neither file exists", doc.Roots[0])
	}
}

func TestPlanShowWithoutCompanyFlagKeepsTheOldAnswer(t *testing.T) {
	d, _ := companySetup(t, companyPlan)
	root := planFolder(t, "alpha", "")
	doc := planShow(t, d, "--json", "--root", root, "--weeks", "2")
	if doc.Roots[0].HasPlan {
		t.Error("the company file was read without --company")
	}
}
