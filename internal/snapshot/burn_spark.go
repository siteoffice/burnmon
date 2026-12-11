package snapshot

import (
	"time"

	"burnmon/internal/schema"
)

// Spark window: 5 hours in 30 buckets of 10 minutes, the bar count of the 30
// minute strip.
const (
	sparkWindow  = 5 * time.Hour
	sparkBuckets = 30
	sparkSeconds = int(sparkWindow/time.Second) / sparkBuckets
)

// SparkWindow is how far back the events for BuildBurnSpark reach.
const SparkWindow = sparkWindow

// BurnSpark is one token series per session, oldest bucket first, for the
// sparkline of the Burn full view. A session is listed only when it has a turn in
// the window, so a reader treats a missing id as "no data" and never as zero.
// Run B43: the snapshot file carries it as an optional field, and "znd live
// --json" carries the same object. The series are keyed by the session id alone.
type BurnSpark struct {
	BucketSeconds int                `json:"bucket_seconds"`
	WindowStart   string             `json:"window_start"`
	BySession     map[string][]int64 `json:"sessions"`
}

// BuildBurnSpark sums the four token classes of every real turn of the last 5
// hours per session and bucket, the same sum BuildBurnChart uses. A turn is real
// by the same test as live.isTurn.
func BuildBurnSpark(events []schema.Event, now time.Time) BurnSpark {
	start := now.Add(-sparkWindow)
	bs := BurnSpark{BucketSeconds: sparkSeconds, WindowStart: start.UTC().Format(time.RFC3339), BySession: map[string][]int64{}}
	width := time.Duration(sparkSeconds) * time.Second
	for _, e := range events {
		if (e.Model == "" && e.Input == 0 && e.Output == 0) || e.At.IsZero() || e.At.Before(start) || e.At.After(now) {
			continue
		}
		idx := int(e.At.Sub(start) / width)
		if idx >= sparkBuckets {
			idx = sparkBuckets - 1
		}
		series := bs.BySession[e.SessionID]
		if series == nil {
			series = make([]int64, sparkBuckets)
		}
		n := e.Input + e.Output
		if e.CacheWrite != nil {
			n += *e.CacheWrite
		}
		if e.CacheRead != nil {
			n += *e.CacheRead
		}
		series[idx] += n
		bs.BySession[e.SessionID] = series
	}
	return bs
}
