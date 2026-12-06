package snapshot

import "burnmon/internal/live"

// BurnChart is the history of the last 30 minutes as one token total per chart
// slot, oldest first. A slot with no turn is 0, which a reader draws as a gap.
// BucketSeconds and WindowStart are the live chart's own, so a reader can place
// each slot in time. Tokens is never null.
type BurnChart struct {
	BucketSeconds int     `json:"bucket_seconds"`
	WindowStart   string  `json:"window_start"`
	Tokens        []int64 `json:"tokens"`
}

// BuildBurnChart sums each chart slot over its sessions and the four token
// classes, the same sum Burn uses for its 5 minute rate. The file and the
// "znd live --json" document both call it, so they never disagree.
func BuildBurnChart(l live.Snapshot) BurnChart {
	bc := BurnChart{BucketSeconds: l.BucketSeconds, WindowStart: l.WindowStart, Tokens: make([]int64, 0, len(l.Chart))}
	for _, b := range l.Chart {
		var n int64
		for _, c := range b.BySession {
			n += c.Fresh + c.CacheWrite + c.CacheRead + c.Output
		}
		bc.Tokens = append(bc.Tokens, n)
	}
	return bc
}
