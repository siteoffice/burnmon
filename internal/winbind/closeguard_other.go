//go:build !windows

package winbind

// InstallCloseGuard does nothing off Windows: the Mac window closes as before. Built, not
// started: the Mac close path is checked in run M2.
func InstallCloseGuard(w Window, g *CloseGuard) bool { return false }
