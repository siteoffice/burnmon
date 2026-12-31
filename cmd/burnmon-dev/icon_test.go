package main

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

var iconSizes = []int{256, 128, 64, 48, 32, 24, 16}

func winres(name string) string { return filepath.Join("..", "..", "winres", name) }

// marked is the BurnMon icon with an amber dot in the lower right, 38 percent of
// the width. Each pixel takes 16 samples, so the edge is smooth at 16 px too.
func marked(base image.Image) *image.NRGBA {
	w := base.Bounds().Dx()
	out := image.NewNRGBA(image.Rect(0, 0, w, w))
	draw.Draw(out, out.Bounds(), base, base.Bounds().Min, draw.Src)
	r := float64(w) * 0.19
	c := float64(w) - r
	amber := color.NRGBA{R: 0xF5, G: 0xB4, B: 0x45, A: 0xFF}
	for y := 0; y < w; y++ {
		for x := 0; x < w; x++ {
			in := 0
			for i := 0; i < 16; i++ {
				dx := float64(x) + (float64(i%4)+.5)/4 - c
				dy := float64(y) + (float64(i/4)+.5)/4 - c
				if dx*dx+dy*dy <= r*r {
					in++
				}
			}
			if in == 0 {
				continue
			}
			p := out.NRGBAAt(x, y)
			a := float64(in) / 16
			old := float64(p.A) / 255 * (1 - a)
			mix := func(top, under uint8) uint8 { return uint8((float64(top)*a+float64(under)*old)/(a+old) + .5) }
			out.SetNRGBA(x, y, color.NRGBA{mix(amber.R, p.R), mix(amber.G, p.G), mix(amber.B, p.B), uint8((a+old)*255 + .5)})
		}
	}
	return out
}

func readPNG(t *testing.T, path string) image.Image {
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
	return img
}

// BurnMon Dev must be told apart from BurnMon on the taskbar. To draw the files
// again after the BurnMon icon changes: set BURNMON_WRITE_ICONS=1 and run this test.
func TestDevIconMark(t *testing.T) {
	var want []string
	for _, n := range iconSizes {
		name := fmt.Sprintf("dev-icon-%d.png", n)
		want = append(want, name)
		icon := marked(readPNG(t, winres(fmt.Sprintf("icon-%d.png", n))))
		if os.Getenv("BURNMON_WRITE_ICONS") == "1" {
			f, err := os.Create(winres(name))
			if err != nil {
				t.Fatal(err)
			}
			if err := png.Encode(f, icon); err != nil {
				t.Fatal(err)
			}
			if err := f.Close(); err != nil {
				t.Fatal(err)
			}
		}
		got := readPNG(t, winres(name))
		same := got.Bounds() == icon.Bounds()
		for y := 0; same && y < n; y++ {
			for x := 0; same && x < n; x++ {
				same = color.NRGBAModel.Convert(got.At(x, y)) == color.NRGBAModel.Convert(icon.At(x, y))
			}
		}
		if !same {
			t.Errorf("%s is not the BurnMon icon with the mark", name)
		}
	}
	var w struct {
		Icon map[string]map[string][]string `json:"RT_GROUP_ICON"`
	}
	b, err := os.ReadFile(winres("burnmon-dev.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &w); err != nil {
		t.Fatal(err)
	}
	if got := w.Icon["#1"]["0000"]; !reflect.DeepEqual(got, want) {
		t.Errorf("RT_GROUP_ICON %v, want %v", got, want)
	}
}

func TestBurnMonFileDescription(t *testing.T) {
	var w struct {
		Manifest map[string]map[string]struct {
			Description string `json:"description"`
		} `json:"RT_MANIFEST"`
		Version map[string]map[string]struct {
			Info map[string]map[string]string `json:"info"`
		} `json:"RT_VERSION"`
	}
	b, err := os.ReadFile(winres("app.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &w); err != nil {
		t.Fatal(err)
	}
	const want = "BurnMon, AI usage dashboard"
	m, v := w.Manifest["#1"]["0409"].Description, w.Version["#1"]["0000"].Info["0409"]["FileDescription"]
	if m != want || v != want {
		t.Errorf("manifest %q, file %q, want %q", m, v, want)
	}
}
