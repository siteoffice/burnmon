package main

// The art script draws three pictures of 1920 x 1080 px from fixed rules. With SKIN_ART_WRITE=1 the test
// writes them into herdr-app\skins (go run is not used in the unattended runs); without it, it draws into a temp folder.

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestSkinArtDraws(t *testing.T) {
	dir := t.TempDir()
	if os.Getenv("SKIN_ART_WRITE") == "1" {
		dir = filepath.Join("..", "..", "herdr-app", "skins")
	}
	if err := write(dir); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"blueprint", "orbit", "comic"} {
		f, err := os.Open(filepath.Join(dir, name, "background.png"))
		if err != nil {
			t.Fatal(err)
		}
		cfg, err := png.DecodeConfig(f)
		f.Close()
		if err != nil || cfg.Width != width || cfg.Height != height {
			t.Errorf("%s: %v %+v", name, err, cfg)
		}
	}
	a, b := orbit(), orbit()
	if string(a.Pix) != string(b.Pix) {
		t.Error("orbit is not repeatable: the star field must come from a fixed seed")
	}
}
