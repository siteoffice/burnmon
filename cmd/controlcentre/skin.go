//go:build windows || darwin

package main

import (
	"burnmon/internal/store"
	"burnmon/internal/uistyle"
)

// skinNow reads the ZND skin for the Control Centre: znd.json next to the exe or in the data
// folder (BURNMON_SKIN_SETTINGS_DIR points a check at a scratch folder), the theme file in the
// Herdr app home. Tests replace it.
var skinNow = func() uistyle.SkinState {
	exe, data := uistyle.Dirs(store.ExeAndDataDir())
	return uistyle.Centre.Real(exe, data, uistyle.HerdrAppHome())
}

// setSkinFollow is the ccSkinFollowSet handler: it writes the app's own follow key of znd.json.
func setSkinFollow(follow bool) error {
	exe, data := uistyle.Dirs(store.ExeAndDataDir())
	return uistyle.Centre.SetFollow(exe, data, follow)
}
