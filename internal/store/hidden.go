package store

import (
	"slices"
	"strings"
)

// SetHidden names the tools that are switched off and reports a change. Every
// read of events and tool calls leaves them out. Delete and clean-up by the
// person never use it, so nothing is lost and a switch back shows all again.
func (s *Store) SetHidden(agents []string) bool {
	next := slices.Clone(agents)
	old := s.hidden.Swap(&next)
	if old == nil {
		return len(next) > 0
	}
	return !slices.Equal(*old, next)
}

// HiddenAgents is the list SetHidden took.
func (s *Store) HiddenAgents() []string {
	if p := s.hidden.Load(); p != nil {
		return slices.Clone(*p)
	}
	return nil
}

// Hidden reports whether agent is switched off.
func (s *Store) Hidden(agent string) bool {
	p := s.hidden.Load()
	return p != nil && slices.Contains(*p, agent)
}

// shown is the WHERE part that leaves the hidden tools out of col, with its
// arguments; empty when every tool is on.
func (s *Store) shown(col string) (string, []any) {
	p := s.hidden.Load()
	if p == nil || len(*p) == 0 {
		return "", nil
	}
	args := make([]any, len(*p))
	for i, a := range *p {
		args[i] = a
	}
	return " AND " + col + " NOT IN (?" + strings.Repeat(",?", len(*p)-1) + ")", args
}
