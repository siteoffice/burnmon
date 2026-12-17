//go:build !windows

package browser

import "path/filepath"

func finalPath(p string) (string, error) { return filepath.EvalSymlinks(p) }
