package repocheck

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// No test reaches the real store: a test that asks for the default store path
// names LOCALAPPDATA before that, to point it at a folder of its own.
func TestNoTestOpensTheRealStore(t *testing.T) {
	found := 0
	for _, root := range []string{"../../cmd", "../../internal", "../../herdr-app", "../../tools"} {
		err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, "_test.go") || strings.Contains(filepath.ToSlash(p), "/repocheck/") {
				return err
			}
			b, rerr := os.ReadFile(p)
			if rerr != nil {
				return rerr
			}
			call := `\bstore\.DefaultPath\(\)`
			if strings.Contains(filepath.ToSlash(p), "/internal/store/") {
				call = `\bDefaultPath\(\)`
			}
			at := regexp.MustCompile(call).FindIndex(b)
			if at == nil {
				return nil
			}
			found++
			if !strings.Contains(string(b[:at[0]]), `"LOCALAPPDATA"`) {
				t.Errorf("%s asks for the default store path and sets no LOCALAPPDATA before that", p)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if found == 0 {
		t.Error("the scan saw no test with a default store path, so it proves nothing")
	}
}

// No test reads the real settings: live looks for burnmon.json in the data
// folder, so a test that builds its environment names LOCALAPPDATA before that,
// or its package points it elsewhere in TestMain.
func TestNoLiveTestReadsTheRealSettings(t *testing.T) {
	env := regexp.MustCompile(`\blivecmd\.Env\{`)
	found := 0
	for _, root := range []string{"../../cmd", "../../internal", "../../herdr-app", "../../tools"} {
		err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, "_test.go") || strings.Contains(filepath.ToSlash(p), "/repocheck/") {
				return err
			}
			b, rerr := os.ReadFile(p)
			if rerr != nil {
				return rerr
			}
			at := env.FindIndex(b)
			if at == nil {
				return nil
			}
			found++
			if strings.Contains(string(b[:at[0]]), `"LOCALAPPDATA"`) {
				return nil
			}
			siblings, rerr := filepath.Glob(filepath.Join(filepath.Dir(p), "*_test.go"))
			if rerr != nil {
				return rerr
			}
			for _, s := range siblings {
				other, rerr := os.ReadFile(s)
				if rerr != nil {
					return rerr
				}
				if _, main, ok := strings.Cut(string(other), "func TestMain("); ok && strings.Contains(main, `"LOCALAPPDATA"`) {
					return nil
				}
			}
			t.Errorf("%s runs live and sets no LOCALAPPDATA before that", p)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if found == 0 {
		t.Error("the scan saw no test that runs live, so it proves nothing")
	}
}
