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

// The committed pictures equal what the script draws now (compared as pixels, not bytes). A colour value may differ by
// 1: an Apple silicon processor rounds a multiply and add once, others round it twice, so a value on the edge flips.
func TestSkinArtCommittedMatches(t *testing.T) {
	dir := t.TempDir()
	if err := write(dir); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"blueprint", "orbit", "comic"} {
		got := readPix(t, filepath.Join(dir, name, "background.png"))
		want := readPix(t, filepath.Join("..", "..", "herdr-app", "skins", name, "background.png"))
		if n, most := pixDiff(got, want); most > 1 {
			t.Errorf("%s: committed background.png differs from the script output (%d values, at most by %d); run with SKIN_ART_WRITE=1", name, n, most)
		}
	}
}

// pixDiff counts the values that differ and gives the largest difference. Another size counts as the largest.
func pixDiff(a, b string) (n, most int) {
	if len(a) != len(b) {
		return max(len(a), len(b)), 255
	}
	for i := range len(a) {
		if d := max(a[i], b[i]) - min(a[i], b[i]); d > 0 {
			n, most = n+1, max(most, int(d))
		}
	}
	return n, most
}

func TestPixDiff(t *testing.T) {
	for _, c := range []struct {
		a, b    string
		n, most int
	}{{"abc", "abc", 0, 0}, {"abc", "abd", 1, 1}, {"abc", "bbf", 2, 3}, {"abc", "ab", 3, 255}} {
		if n, most := pixDiff(c.a, c.b); n != c.n || most != c.most {
			t.Errorf("%q %q: %d values, at most %d", c.a, c.b, n, most)
		}
	}
}

func readPix(t *testing.T, path string) string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	b := img.Bounds()
	out := make([]byte, 0, b.Dx()*b.Dy()*4)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := img.At(x, y).RGBA()
			out = append(out, byte(r>>8), byte(g>>8), byte(bl>>8), byte(a>>8))
		}
	}
	return string(out)
}
