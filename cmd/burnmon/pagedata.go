package main

import (
	"bytes"
	"encoding/json"
	"os"
	"strconv"
	"sync"
)

// pageData is bmPageData: what the page on screen swaps in after a collection,
// so it never has to load again.
type pageData struct {
	Version string          `json:"version"` // another version: the page does load again
	Data    json.RawMessage `json:"data"`    // the dataset, as report.Render takes it
	Modal   string          `json:"modal"`   // the settings dialog with the values of now
	WSL     string          `json:"wsl"`     // the "WSL data as of" part of the stamp
}

// updatePageJS tells the page on screen that there is a new collection. A page
// without ccUpdate or without the functions loads again. The small first page
// stays as it is.
const updatePageJS = "window.bmStartPage || (window.ccUpdate && window.bmPageData ? ccUpdate() : location.reload())"

func (a *app) setPageBlob(blob []byte) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.pageBlob = blob
}

// pageDataNow is nil until the first collection of this run.
func (a *app) pageDataNow() *pageData {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.pageBlob == nil {
		return nil
	}
	return &pageData{Version: pageStamp(), Data: a.pageBlob, Modal: a.settingsModalHTML(), WSL: a.wslStampHTML()}
}

// pageStamp names this build: two builds can carry one version number.
var pageStamp = sync.OnceValue(func() string {
	exe, err := os.Executable()
	if err != nil {
		return version
	}
	info, err := os.Stat(exe)
	if err != nil {
		return version
	}
	return version + "+" + strconv.FormatInt(info.Size(), 36) + "-" + strconv.FormatInt(info.ModTime().UnixNano(), 36)
})

// buildMark stands in every dashboard this build writes.
func buildMark() string { return "<!-- bm-build " + pageStamp() + " -->" }

// olderPage is true for a dashboard file that another build wrote.
func olderPage(path string) bool {
	b, err := os.ReadFile(path)
	return err == nil && !bytes.Contains(b, []byte(buildMark()))
}
