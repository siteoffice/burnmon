package repocheck

import (
	"encoding/json"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Run B22b, turn B22b.2: znd.exe carries the approved ZND mark. winres\znd.json names the seven
// znd-icon-<size>.png files, each a square of its own size, and build.ps1 makes the resource before
// it builds znd.exe, with the same warning on failure as the other programs.
func TestWinresZndNamesSevenIcons(t *testing.T) {
	var w struct {
		Icon     map[string]map[string][]string `json:"RT_GROUP_ICON"`
		Manifest map[string]map[string]struct {
			Identity struct {
				Name string `json:"name"`
			} `json:"identity"`
			Description string `json:"description"`
		} `json:"RT_MANIFEST"`
		Version map[string]map[string]struct {
			Info map[string]map[string]string `json:"info"`
		} `json:"RT_VERSION"`
	}
	if err := json.Unmarshal([]byte(readLF(t, "../../winres/znd.json")), &w); err != nil {
		t.Fatal(err)
	}
	sizes := []int{256, 128, 64, 48, 32, 24, 16}
	var want []string
	for _, n := range sizes {
		want = append(want, fmt.Sprintf("znd-icon-%d.png", n))
	}
	if got := w.Icon["#1"]["0000"]; !reflect.DeepEqual(got, want) {
		t.Errorf("RT_GROUP_ICON %v, want %v", got, want)
	}
	for i, name := range want {
		f, err := os.Open(filepath.Join("..", "..", "winres", name))
		if err != nil {
			t.Fatal(err)
		}
		c, err := png.DecodeConfig(f)
		f.Close()
		if err != nil || c.Width != sizes[i] || c.Height != sizes[i] {
			t.Errorf("%s: %dx%d (%v), want %d px square", name, c.Width, c.Height, err, sizes[i])
		}
	}
	m := w.Manifest["#1"]["0409"]
	if m.Identity.Name != "znd" || m.Description != "znd, the ZND program for the Herdr panels" {
		t.Errorf("manifest %q / %q", m.Identity.Name, m.Description)
	}
	if got := w.Version["#1"]["0000"].Info["0409"]["OriginalFilename"]; got != "znd.exe" {
		t.Errorf("OriginalFilename %q, want znd.exe", got)
	}
}

func TestBuildScriptMakesZndResource(t *testing.T) {
	text := readLF(t, "../../build.ps1")
	make := `& $goWinres make --in winres\znd.json --out cmd\znd\rsrc`
	i := strings.Index(text, make)
	if i < 0 {
		t.Fatalf("build.ps1 lacks %s", make)
	}
	if b := strings.Index(text, `-o znd.exe .\cmd\znd`); b < i {
		t.Error("the znd resource must be made before the znd build line")
	}
	line := text[i:]
	line = line[strings.Index(line, "\n")+1:]
	line = line[:strings.Index(line, "\n")]
	if !strings.Contains(line, "go-winres failed for znd; building without icon.") {
		t.Errorf("the line after the znd make is %q, want the warning for znd", line)
	}
}
