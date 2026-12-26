package settings

import (
	"encoding/json"
	"fmt"

	"burnmon/internal/fsutil"
)

const idGitRead = "git_read"

// centreFile is the Control Centre settings file. Only its old git_prs key is read here,
// as a fallback, so this package needs no import of the Control Centre code.
const centreFile = "controlcentre.json"

// GitRead is the current value of git_read: off, local or github. znd.json wins. While it has
// no usable git_read and controlcentre.json has git_prs true, the answer is github, so a user
// who turned pull requests on keeps them. Otherwise local.
func GitRead(exeDir, dataDir string) string {
	if file, exists, _ := Locate(exeDir, dataDir); exists {
		if obj, _, err := ReadObject(file); err == nil {
			var v string
			if raw, ok := obj[idGitRead]; ok && json.Unmarshal(raw, &v) == nil {
				if s, _ := Find(idGitRead); v != "" && s.Allowed(v) {
					return v
				}
			}
		}
	}
	cfile, cexists, _ := LocateFile(centreFile, exeDir, dataDir)
	if cexists {
		if obj, _, err := ReadObject(cfile); err == nil {
			var on bool
			if raw, ok := obj["git_prs"]; ok && json.Unmarshal(raw, &on) == nil && on {
				return "github"
			}
		}
	}
	return "local"
}

// SetGitRead saves git_read to znd.json by editing its bytes, as znd settings set does.
// A value outside the list is refused. A missing file is created in dataDir.
func SetGitRead(exeDir, dataDir, value string) error {
	s, _ := Find(idGitRead)
	if !s.Allowed(value) {
		return fmt.Errorf("git_read must be %s", s.AllowedList())
	}
	return setKey(exeDir, dataDir, idGitRead, value)
}

// setKey writes one string key to znd.json (beside the exe first, else in dataDir) through SetRaw, so
// every other key and its bytes stay. A file that cannot be read or is not a JSON object is refused.
// The value must be checked by the caller.
func setKey(exeDir, dataDir, key, value string) error {
	file, _, _ := Locate(exeDir, dataDir)
	return fsutil.UpdateFile(file, fsutil.Options{}, func(old []byte, exists bool) ([]byte, error) {
		if !exists {
			old = []byte("{}\n")
		}
		return SetRaw(old, key, value)
	})
}
