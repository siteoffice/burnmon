package sections

import "fmt"

// PctMode is one mode's section and pane numbers: id to a percent. A missing
// key is an empty box.
type PctMode struct {
	Sections map[string]int `json:"sections"`
	Panes    map[string]int `json:"panes"`
}

// Layout is everything the gear's Layout tab saves with one press of Save: the
// ticks (mode to part id to on) and the numbers (mode to PctMode). A mode it
// does not name keeps what it has.
type Layout struct {
	Parts map[string]map[string]bool `json:"parts,omitempty"`
	Pct   map[string]PctMode         `json:"pct,omitempty"`
}

// WithLayout returns a copy with the ticks and numbers of l applied, or an
// error with the page's sentence when a mode, a part or a number is refused.
// The numbers are checked against the new ticks, so a pane switched off in the
// same call needs no number.
func (s State) WithLayout(l Layout) (State, error) {
	next := s.Normalize()
	for mode, parts := range l.Parts {
		if mode != ModeStandard && mode != ModePlain {
			return s, fmt.Errorf("mode %q is not standard or plain", mode)
		}
		for id, on := range parts {
			known := false
			for _, k := range IDs {
				if k == id {
					known = true
					break
				}
			}
			if !known {
				return s, fmt.Errorf("part %q is not known", id)
			}
			next = next.With(mode, id, on)
		}
	}
	for mode := range l.Pct {
		if mode != ModeStandard && mode != ModePlain {
			return s, fmt.Errorf("mode %q is not standard or plain", mode)
		}
	}
	for _, mode := range []string{ModeStandard, ModePlain} {
		m, ok := l.Pct[mode]
		if !ok {
			continue
		}
		if err := next.CheckPct(mode, m.Sections, m.Panes); err != nil {
			return s, fmt.Errorf("%s: %w", mode, err)
		}
		next = next.WithPct(mode, m.Sections, m.Panes)
	}
	return next, nil
}

// SetLayout loads the view file at path, applies l and writes the file once.
// A refused layout writes nothing.
func SetLayout(path string, l Layout) error {
	next, err := Load(path).WithLayout(l)
	if err != nil {
		return err
	}
	return Save(path, next)
}
