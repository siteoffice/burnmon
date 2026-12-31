//go:build windows || darwin

package main

import (
	"burnmon/internal/adapter/codex"
	"burnmon/internal/pricing"
	"burnmon/internal/scan"
)

// nativeRoots is the folders the live watcher starts on, without WSL.
func (a *app) nativeRoots() (claude, codexRoots []string) {
	a.mu.Lock()
	logins := a.cfg.ClaudeConfigDirs
	a.mu.Unlock()
	return scan.DefaultSourcesWithOptions(false, logins...), codex.NativeSources()
}

// claudeLogins is the gear list of further Claude logins: op "list", "add" or
// "remove". A change is saved at once in the shared burnmon.json and counts for
// the history at the next read; the live chart and the sessions list follow
// after a restart.
func (a *app) claudeLogins(op, dir string) ([]pricing.ClaudeLogin, error) {
	list, err := pricing.EditClaudeLogins(a.cloudCfgPath, op, dir)
	if err == nil && op != "list" {
		a.mu.Lock()
		a.cfg.ClaudeConfigDirs = pricing.LoginPaths(list)
		a.mu.Unlock()
	}
	return list, err
}
