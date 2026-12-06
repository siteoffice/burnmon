package uistyle

import (
	"fmt"
	"os"
	"path/filepath"

	"burnmon/internal/settings"
	"burnmon/internal/skin"
)

// SkinState is what a page needs to follow the ZND skin: whether it follows, the skin, the
// CSS to apply, and the one line the gear shows (rule 20: plain words, also when something is
// missing).
type SkinState struct {
	Follow  bool   `json:"follow"`  // the app's own follow key says follow
	Applied bool   `json:"applied"` // a skin is applied now (CSS is not empty)
	Name    string `json:"name"`
	Light   bool   `json:"light"`
	CSS     string `json:"css"`
	Line    string `json:"line"`
}

// HerdrAppHome is the folder that holds catalog.json and themes\: the Herdr app home.
func HerdrAppHome() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "herdr-app")
}

// Dirs returns the folders znd.json is looked for in. The variable BURNMON_SKIN_SETTINGS_DIR
// points a check at a scratch folder instead (the uicheck turns of the skins run); unset, the
// folders pass through.
func Dirs(exeDir, dataDir string) (string, string) {
	if d := os.Getenv("BURNMON_SKIN_SETTINGS_DIR"); d != "" {
		return "", d
	}
	return exeDir, dataDir
}

// Real reads znd.json from exeDir and dataDir and the skin from appHome, then resolves the state
// of the app the map is for. A missing znd.json, catalog entry or theme file gives no CSS and a
// line that says what is missing: the app keeps its own look.
func (m AppMap) Real(exeDir, dataDir, appHome string) SkinState {
	rep, err := settings.Show(exeDir, dataDir, filepath.Join(appHome, "catalog.json"))
	if err != nil {
		return SkinState{Line: "znd.json cannot be read (" + err.Error() + "), so " + m.App + " keeps its own look."}
	}
	if !rep.Exists {
		return SkinState{Line: "No znd.json at " + rep.File + ", so " + m.App + " keeps its own look. Run: znd settings set skin znd-dark --yes"}
	}
	follow := rep.Entry(m.FollowSetting)
	name := rep.Entry("skin").Current
	st := SkinState{Follow: follow.Current != "opt_out", Name: name}
	if !st.Follow {
		st.Line = m.App + " does not follow the ZND skin " + name + ", it keeps its own look."
		return st
	}
	if !follow.Active {
		st.Line = "The catalog at " + filepath.Join(appHome, "catalog.json") + " has no skin-packs entry, so " + m.App + " keeps its own look."
		return st
	}
	e := skin.Read(appHome, name)
	if e.Source == "missing" {
		st.Line = e.Note + " " + m.App + " keeps its own look."
		return st
	}
	st.CSS = m.CSS(e)
	st.Light = e.Light
	st.Applied = st.CSS != ""
	if st.Applied {
		st.Line = "Follows the ZND skin " + name + "."
	} else {
		st.Line = "The skin " + name + " names none of the colours " + m.App + " uses, so it keeps its own look."
	}
	return st
}

// SetFollow writes the app's own follow key of znd.json: follow or opt_out. It refuses, in plain
// words, when znd.json does not exist: the file is made by znd settings set, not by an app.
func (m AppMap) SetFollow(exeDir, dataDir string, follow bool) error {
	file, exists, _ := settings.Locate(exeDir, dataDir)
	if !exists {
		return fmt.Errorf("there is no znd.json at %s, so the setting cannot be saved. Run: znd settings set skin znd-dark --yes", file)
	}
	b, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("znd.json cannot be read: %w", err)
	}
	val := "follow"
	if !follow {
		val = "opt_out"
	}
	next, err := settings.SetRaw(b, m.FollowSetting, val)
	if err != nil {
		return fmt.Errorf("%s cannot be changed: %w", file, err)
	}
	tmp := file + ".tmp"
	if err := os.WriteFile(tmp, next, 0o644); err != nil {
		return fmt.Errorf("znd.json cannot be written: %w", err)
	}
	if err := os.Rename(tmp, file); err != nil {
		return fmt.Errorf("znd.json cannot be replaced: %w", err)
	}
	return nil
}
