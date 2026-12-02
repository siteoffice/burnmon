package centre

import "time"

// The tests shell out to the real git. Under the load of a full go test run a
// git status can pass 5 s, which read as a failed scan. The production bound
// stays GitStatusTimeout; its own test reads that constant (Q24, run RP).
func init() { gitStatusTimeout = time.Minute }
