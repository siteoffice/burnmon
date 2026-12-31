package main

import "encoding/json"

// pageData is bmPageData: what the page on screen swaps in after a collection,
// so it never has to load again.
type pageData struct {
	Version string          `json:"version"` // another version: the page does load again
	Data    json.RawMessage `json:"data"`    // the dataset, as report.Render takes it
	Modal   string          `json:"modal"`   // the settings dialog with the values of now
	WSL     string          `json:"wsl"`     // the "WSL data as of" part of the stamp
}

// updatePageJS tells the page on screen that there is a new collection. A page
// written by an older build has no ccUpdate and loads again.
const updatePageJS = "window.ccUpdate ? ccUpdate() : location.reload()"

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
	return &pageData{Version: version, Data: a.pageBlob, Modal: a.settingsModalHTML(), WSL: a.wslStampHTML()}
}
