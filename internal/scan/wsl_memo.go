package scan

import (
	"sync"
	"time"
)

// wslMemoTTL is how long a WSL probe result is kept. A stopped WSL 2 distro
// can make the probe run into its 5 s deadline, and every short-lived read
// command (znd live, znd waits) paid that on each run. The registry says which
// distros exist; where their transcripts sit does not change by the minute.
const wslMemoTTL = 10 * time.Minute

// probeMemo keeps the result of a named probe for ttl. An empty result is kept
// too: a timed-out or absent WSL is exactly the slow case.
type probeMemo struct {
	mu  sync.Mutex
	ttl time.Duration
	now func() time.Time
	hit map[string]probeHit
}

type probeHit struct {
	at  time.Time
	out []string
}

func newProbeMemo(ttl time.Duration) *probeMemo {
	return &probeMemo{ttl: ttl, now: time.Now, hit: map[string]probeHit{}}
}

// get returns the kept result for key, or runs probe and keeps its result.
// The probe runs outside the lock so two keys can probe at the same time. The
// slice handed back is a copy.
func (m *probeMemo) get(key string, probe func() []string) []string {
	m.mu.Lock()
	h, ok := m.hit[key]
	if ok && m.now().Sub(h.at) < m.ttl {
		out := append([]string(nil), h.out...)
		m.mu.Unlock()
		return out
	}
	m.mu.Unlock()

	out := probe()
	m.mu.Lock()
	m.hit[key] = probeHit{at: m.now(), out: append([]string(nil), out...)}
	m.mu.Unlock()
	return append([]string(nil), out...)
}

// wslMemo is the one memo of the process.
var wslMemo = newProbeMemo(wslMemoTTL)
