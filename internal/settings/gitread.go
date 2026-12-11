package settings

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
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
// every other key and its bytes stay. The value must be checked by the caller.
func setKey(exeDir, dataDir, key, value string) error {
	file, exists, _ := Locate(exeDir, dataDir)
	data := []byte("{}\n")
	if exists {
		b, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		data = b
	}
	out, err := SetRaw(data, key, value)
	if err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	tmp := file + ".tmp"
	if err := os.WriteFile(tmp, out, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, file)
}
