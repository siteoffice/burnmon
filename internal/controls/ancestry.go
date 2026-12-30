package controls

import "time"

// Proc is one row of the process table: the parent and the program name.
type Proc struct {
	Parent uint32
	Exe    string
}

// Ancestry is the program names above pid, nearest first. It ends at a parent
// that has exited, at a parent that started after its child (its id was used
// again, so the name says nothing) and on a loop.
func Ancestry(pid uint32, procs map[uint32]Proc, created func(uint32) (time.Time, bool)) []string {
	var out []string
	seen := map[uint32]bool{pid: true}
	childAt, _ := created(pid)
	for cur := pid; ; {
		p, ok := procs[cur]
		if !ok || p.Parent == 0 || seen[p.Parent] {
			return out
		}
		parent, alive := procs[p.Parent]
		if !alive {
			return out
		}
		if at, ok := created(p.Parent); ok {
			if !childAt.IsZero() && at.After(childAt) {
				return out
			}
			childAt = at
		}
		seen[p.Parent] = true
		out = append(out, parent.Exe)
		cur = p.Parent
	}
}
