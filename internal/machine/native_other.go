//go:build !windows && !darwin

package machine

// native has nothing to read on this OS: every native check reads "not measured".
func native(in *Input, full bool) {}
