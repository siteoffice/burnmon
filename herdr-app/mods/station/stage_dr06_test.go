package station

// Run DR, turn DR.06 (repair of C:\ZND\10_holding\04_assets\2026-12-08_dr_diff.md): P1, the night
// backdrop is darker than its wing at the left edge from the street down (the prop wedge starts hard at
// x 0); P2, a one pixel line of the window colour stands between the left wing and the backdrop in the
// street. The art is read as SVG source and stage.json as data. No renderer runs.

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"
)

type dr06Stage struct {
	Parts map[string]struct {
		File string `json:"file"`
		W    int    `json:"w"`
		H    int    `json:"h"`
	} `json:"parts"`
	Layers []struct {
		Part string `json:"part"`
		X    int    `json:"x"`
		Y    int    `json:"y"`
		W    int    `json:"w"`
		H    int    `json:"h"`
	} `json:"layers"`
}

func dr06Load(t *testing.T) dr06Stage {
	t.Helper()
	var s dr06Stage
	if err := json.Unmarshal([]byte(readFile(t, dnScene+"/stage.json")), &s); err != nil {
		t.Fatal(err)
	}
	return s
}

// P1: the prop wedge at the left edge fades in from nothing at x 0, so it meets the wing with no step.
func TestDR06PropWedgeFadesAtTheEdge(t *testing.T) {
	s := dr06Load(t)
	if f := s.Parts["front_props"].File; f != "front_props_e.svg" {
		t.Fatalf("front_props file = %q, want front_props_e.svg (a changed part gets a new name, Q4)", f)
	}
	svg := readFile(t, dnScene+"/parts/night/front_props_e.svg")
	if strings.Contains(svg, `<path d="M0 660 V580 q40 10 60 80 z"/>`) {
		t.Error("the wedge still starts as a hard solid shape at x 0")
	}
	m := regexp.MustCompile(`<path d="M0 660 V580 q40 10 60 80 z" fill="url\(#([^)]+)\)"/>`).FindStringSubmatch(svg)
	if m == nil {
		t.Fatal("the wedge must be filled by a gradient id")
	}
	stops, attrs := drGradient(t, svg, m[1])
	if len(stops) < 2 || stops[0].off != 0 || stops[0].alpha != 0 || stops[len(stops)-1].alpha != 1 {
		t.Errorf("wedge gradient stops %v, want opacity 0 at offset 0 rising to 1", stops)
	}
	if drAttr(attrs, "x1") != 0 || drAttr(attrs, "x2") != 1 || drAttr(attrs, "y2") != 0 {
		t.Errorf("wedge gradient attrs %q, want a horizontal gradient from x1 0 to x2 1", attrs)
	}
}

// P2: a seam part (the right edge of the street wing) lies over the backdrop and crosses its left edge by
// one design pixel, so a gap between wing and backdrop shows the street, not the window.
func TestDR06SeamFillerUnderTheBackdropEdge(t *testing.T) {
	s := dr06Load(t)
	if s.Parts["seam_street"].File != "seam_street_o.svg" {
		t.Fatalf("parts.seam_street = %+v", s.Parts["seam_street"])
	}
	back, seam := -1, -1
	for i, l := range s.Layers {
		switch l.Part {
		case "back":
			back = i
		case "seam_street":
			seam = i
			if l.X >= 0 || l.X+l.W <= 0 || l.Y != 600 || l.H != 100 {
				t.Errorf("seam layer %+v must cross x 0 and cover the street from y 600 to 700", l)
			}
		}
	}
	if seam < 0 || back < 0 || seam < back {
		t.Errorf("the seam layer (index %d) must come after the backdrop (index %d): it paints the street over the edge", seam, back)
	}
	for _, set := range []string{"day", "night"} {
		wing := readFile(t, dnScene+"/parts/"+set+"/wing_street_r.svg")
		sm := readFile(t, dnScene+"/parts/"+set+"/seam_street_o.svg")
		if !strings.Contains(sm, `viewBox="311 600 9 100"`) {
			t.Errorf("%s seam_street: want the right 9 columns of the street wing", set)
		}
		// the same paint as the wing: its body after the defs is the same string
		body := func(x string) string { return x[strings.Index(x, "</defs>")+7:] }
		if !strings.Contains(wing, "</defs>") || body(wing) != body(sm) {
			t.Errorf("%s seam_street must paint exactly what wing_street paints", set)
		}
	}
}
