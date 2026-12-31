//go:build windows

package main

import (
	"log"
	"os"
	"path/filepath"

	webview2 "github.com/jchv/go-webview2"

	"burnmon/internal/fullscreen"
	"burnmon/internal/winbind"
)

var _ winbind.Window = webview2.WebView(nil)

// openDevWindow creates the WebView2 window with its saved state, the window
// state saver and the F11 hotkey. It returns false after logging when the
// WebView2 runtime is missing.
func openDevWindow(setDir string) (winbind.Window, windowHooks, bool) {
	wv2Dir := filepath.Join(setDir, "wv2-dev")
	_ = os.MkdirAll(wv2Dir, 0o755)

	// Window, section 10: first launch is a normal 1280x860 window,
	// centered; every launch after that remembers size, position, maximized
	// state and monitor, restoring them only if that monitor still exists
	// (windowstate.go). WindowOptions has no X/Y field, so a restored
	// window is created at this same default size/center and then
	// immediately repositioned via applyWindowState below; a very brief
	// visible jump to the default rect is an accepted tradeoff of
	// go-webview2's WebView interface having no "create hidden, then show"
	// hook to avoid it.
	savedState, hasSavedState := loadWindowState(setDir)
	firstW, firstH := winbind.FirstWindowSize(1280, 860)
	initialWidth, initialHeight := uint(firstW), uint(firstH)
	if hasSavedState {
		initialWidth, initialHeight = uint(savedState.Width), uint(savedState.Height)
	}
	// WEBVIEW2_USER_DATA_FOLDER (alpha.7, found 2026-09-29): go-webview2
	// (pkg/edge/chromium.go) passes DataPath to WebView2Loader as an inline
	// windows.StringToUTF16Ptr that nothing keeps alive, and the loader reads
	// it after the Go buffer can already be freed and reused, so some launches
	// got a user-data folder named after whatever heap text was there (prompt
	// and session-path fragments), created relative to the working directory.
	// The loader also reads this environment variable, which lives in the
	// process environment, not in Go memory, so the folder is always wv2Dir.
	_ = os.Setenv("WEBVIEW2_USER_DATA_FOLDER", wv2Dir)
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		DataPath: wv2Dir,
		WindowOptions: webview2.WindowOptions{
			Title:  windowTitle,
			Width:  initialWidth,
			Height: initialHeight,
			Center: true,
			IconId: 1, // matches the "#1" icon group winres/burnmon-dev.json embeds
		},
	})
	if w == nil {
		log.Println("could not create the WebView2 window; BurnMon Dev needs the WebView2 runtime")
		return nil, windowHooks{}, false
	}
	hwnd := uintptr(w.Window())
	if hasSavedState {
		applyWindowState(hwnd, savedState)
	}

	// The Full screen button and Esc go through the bindings; F11 is a hotkey
	// (internal/fullscreen). fs is made before startWindowStateSaver so that
	// goroutine can skip saving while the window is full screen.
	fs := fullscreen.New(hwnd)
	startWindowStateSaver(hwnd, setDir, fs)

	fs.InstallF11()
	return w, windowHooks{hwnd: hwnd, fs: fs}, true
}
