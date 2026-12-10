//go:build windows || (darwin && cgo)

// Command controlcentre is the Control Centre: a local window (WebView2 on
// Windows, WKWebView via webview_go on macOS) over the units, flows and
// sprints below one root. No server, no port, no network call. Spec:
// C:\ZND\10_holding\05_docs\superpowers\specs\2026-11-11-burnmon-control-centre-slice-1.md
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"burnmon/internal/centre"
	"burnmon/internal/controls"
	"burnmon/internal/gitrefs"
	"burnmon/internal/snapshot"
	"burnmon/internal/store"
	"burnmon/internal/winbind"
)

const windowTitle = "Control Centre"

func init() {
	// The webview message loop is tied to the thread that created the
	// window; keep that on one OS thread, same as cmd\burnmon-dev.
	runtime.LockOSThread()
}

func main() {
	rootFlag := flag.String("root", "", "the folder to show; default the settings root, else none (Settings asks for one)")
	flag.Parse()

	dataDir := centre.AppDataDir(os.Getenv("LOCALAPPDATA"), os.UserConfigDir)
	exeDir := ""
	if exe, err := os.Executable(); err == nil {
		exeDir = filepath.Dir(exe)
	}
	settings, settingsPath := centre.LoadSettings(exeDir, dataDir)
	cwd, _ := os.Getwd()
	root := centre.ResolveRoot(*rootFlag, settings.Root, cwd)
	snapPath, _ := snapshot.DefaultPath()
	// The audit file sits next to the shared store, the file BurnMon Dev's
	// controls write (choices item 23), derived exactly as burnmon-dev does.
	// Without a store path, decisions are refused with the reason.
	var (
		svc               *controls.Service
		auditPath, svcWhy string
	)
	if storePath, err := store.DefaultPath(); err != nil {
		svcWhy = "the BurnMon data folder cannot be found: " + err.Error()
	} else {
		auditPath = controls.AuditPath(storePath)
		cfg := loadBurnmonConfig(exeDir, dataDir)
		svc = controls.NewService(newDecisionEnv(cfg, dataDir, snapPath, auditPath, exec.LookPath))
	}

	w, ok := openWindow(dataDir)
	if !ok {
		fmt.Fprintln(os.Stderr, "could not create the window; the Control Centre needs the WebView2 runtime on Windows")
		os.Exit(1)
	}
	defer w.Destroy()

	// Dispatch heartbeat: why it exists is in winbind.StartHeartbeat.
	winbind.StartHeartbeat(w)

	// Dev-only eval channel for tools\uicheck: off unless CONTROLCENTRE_UICHECK is set.
	startUICheckServer(w)

	// The Git page: git status and gh run in the background, never on the
	// window thread; worktrees match sessions by folder name in the snapshot.
	status, statusWhy := centre.GitStatusRunner(exec.LookPath)
	git := centre.NewGitScanner(centre.GitDeps{
		Status: status, StatusWhy: statusWhy,
		PRs:    centre.GhPRRunner(exec.LookPath),
		Merged: gitrefs.NewChecker().Merged,
		Sessions: func() map[string][]string {
			return sessionsByFolder(snapshot.Load(snapPath, time.Now()))
		},
	})

	// Closing the window with a change held asks first: the guard swallows the close and asks the page.
	guard := &winbind.CloseGuard{Ask: func() { w.Dispatch(func() { w.Eval("window.ccAskClose && window.ccAskClose()") }) }}
	if !winbind.InstallCloseGuard(w, guard) {
		guard = nil
	}
	rb := newRootBox(root, *rootFlag != "")
	bindAll(bindEnv{
		w: w, root: root, roots: rb, dataDir: dataDir, exeDir: exeDir, settingsPath: settingsPath,
		gitRead: newGitReadBox(func(refresh bool) gitListEnv {
			r, _ := rb.get()
			return gitListEnv{ExeDir: exeDir, DataDir: dataDir, Root: r, Refresh: refresh}
		}),
		snapPath: snapPath, auditPath: auditPath, now: time.Now,
		svc: svc, svcWhy: svcWhy,
		settings: newSettingsBox(settings),
		git:      git, pickFolder: newFolderPicker(w), guard: guard,
	})
	w.SetHtml(assemblePage(settings))
	w.Run()
}
