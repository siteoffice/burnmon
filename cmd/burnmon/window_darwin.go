//go:build darwin && cgo

package main

import (
	"log"

	webview "github.com/webview/webview_go"

	"burnmon/internal/winbind"
)

var _ winbind.Window = webview.WebView(nil)

// bindFullscreen: the macOS window has no full screen call. A false answer
// makes the page use the browser's own.
func bindFullscreen(w winbind.Window) {
	for _, name := range []string{"bmToggleFullscreen", "bmExitFullscreen"} {
		if err := w.Bind(name, func() bool { return false }); err != nil {
			log.Println("could not bind "+name+":", err)
		}
	}
}

// newAppWindow opens the native WKWebView window. dataDir is unused on macOS.
func newAppWindow(dataDir string) winbind.Window {
	w := webview.New(false)
	if w == nil {
		return nil
	}
	w.SetTitle(windowTitle)
	// The first window is limited to the visible area of the main screen.
	width, height := winbind.FirstWindowSize(1280, 860)
	w.SetSize(width, height, webview.HintNone)
	return w
}
