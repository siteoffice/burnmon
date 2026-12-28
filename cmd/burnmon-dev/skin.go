//go:build windows || (darwin && cgo)

package main

import (
	"burnmon/internal/store"
	"burnmon/internal/uistyle"
)

// skinReply is what bdevSkin gives the page: the skin state of uistyle.Dev and the app's own
// saved light or dark, which comes back when the app does not follow a skin (opt out).
type skinReply struct {
	uistyle.SkinState
	OwnLight bool `json:"own_light"`
	// OwnSystem is true when the saved theme is "system".
	OwnSystem bool `json:"own_system"`
}

// skinNow reads the ZND skin for BurnMon Dev: znd.json next to the exe or in the data folder
// (BURNMON_SKIN_SETTINGS_DIR points a check at a scratch folder), the theme file in the Herdr
// app home. Tests replace it.
var skinNow = func() uistyle.SkinState {
	exe, data := uistyle.Dirs(store.ExeAndDataDir())
	return uistyle.Dev.Real(exe, data, uistyle.HerdrAppHome())
}

// skinFor is the bdevSkin handler.
func skinFor(setDir string) skinReply {
	return skinReply{SkinState: skinNow(), OwnLight: loadUITheme(setDir) == "light", OwnSystem: loadThemeChoice(setDir) == "system"}
}

// setSkinFollow is the bdevSetSkinFollow handler: it writes the app's own follow key of znd.json.
func setSkinFollow(follow bool) error {
	exe, data := uistyle.Dirs(store.ExeAndDataDir())
	return uistyle.Dev.SetFollow(exe, data, follow)
}
