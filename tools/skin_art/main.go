// Command skin_art draws the window backgrounds of the skins blueprint, orbit and comic into
// herdr-app\skins\<name>\background.png. The pictures are our own drawings (a grid, a star field and
// halftone dots) made from plain rules, with no copied art. hi-vis has no picture: its background is a
// gradient in the token file. Usage: go run ./tools/skin_art [-out herdr-app/skins]
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

const (
	width  = 1920
	height = 1080
)

func rgb(r, g, b uint8) color.NRGBA { return color.NRGBA{r, g, b, 255} }

func mix(a, b color.NRGBA, t float64) color.NRGBA {
	l := func(x, y uint8) uint8 { return uint8(math.Round(float64(x)*(1-t) + float64(y)*t)) }
	return rgb(l(a.R, b.R), l(a.G, b.G), l(a.B, b.B))
}

func fill(img *image.NRGBA, c color.NRGBA) {
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.SetNRGBA(x, y, c)
		}
	}
}

// blueprint: deep blue ground, a fine grid every 24 px and a stronger line every 120 px.
func blueprint() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	ground, fine, major := rgb(0x0A, 0x25, 0x40), rgb(0x10, 0x31, 0x55), rgb(0x18, 0x45, 0x75)
	fill(img, ground)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			switch {
			case x%120 == 0 || y%120 == 0:
				img.SetNRGBA(x, y, major)
			case x%24 == 0 || y%24 == 0:
				img.SetNRGBA(x, y, fine)
			}
		}
	}
	return img
}

// orbit: near-black violet sky with a soft glow at the lower right and a star field from a fixed seed.
func orbit() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	top, bottom := rgb(0x0D, 0x0A, 0x1A), rgb(0x1A, 0x12, 0x35)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			t := float64(y) / float64(height-1)
			glow := math.Max(0, 1-math.Hypot(float64(x-width), float64(y-height))/1100)
			img.SetNRGBA(x, y, mix(mix(top, bottom, t), rgb(0x2A, 0x1B, 0x52), glow*0.6))
		}
	}
	seed := uint32(2026)
	next := func() uint32 { seed = seed*1664525 + 1013904223; return seed >> 8 }
	tints := []color.NRGBA{rgb(0x9A, 0x96, 0xB8), rgb(0x38, 0xE1, 0xF2), rgb(0xF0, 0x6C, 0xC8)}
	for i := 0; i < 260; i++ {
		x, y := int(next()%width), int(next()%height)
		c := tints[0]
		if next()%9 == 0 {
			c = tints[1+int(next()%2)]
		}
		c = mix(img.NRGBAAt(x, y), c, 0.35+float64(next()%50)/100)
		img.SetNRGBA(x, y, c)
		if next()%5 == 0 { // a few brighter stars get a small cross
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				px, py := x+d[0], y+d[1]
				if px >= 0 && py >= 0 && px < width && py < height {
					img.SetNRGBA(px, py, mix(img.NRGBAAt(px, py), c, 0.5))
				}
			}
		}
	}
	return img
}

// comic: cream paper with halftone dots in pale red, large at the top right and shrinking away from it.
func comic() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	paper, ink := rgb(0xFB, 0xF3, 0xDC), rgb(0xF0, 0xCF, 0xB8)
	fill(img, paper)
	const step = 28
	reach := math.Hypot(width, height) * 0.8
	for cy := step / 2; cy < height; cy += step {
		for cx := step / 2; cx < width; cx += step {
			t := 1 - math.Min(1, math.Hypot(float64(cx-width), float64(cy))/reach)
			r := t * step * 0.46
			if r < 0.8 {
				continue
			}
			for y := cy - step/2; y <= cy+step/2; y++ {
				for x := cx - step/2; x <= cx+step/2; x++ {
					if x >= 0 && y >= 0 && x < width && y < height && math.Hypot(float64(x-cx), float64(y-cy)) <= r {
						img.SetNRGBA(x, y, ink)
					}
				}
			}
		}
	}
	return img
}

func write(dir string) error {
	for name, draw := range map[string]func() *image.NRGBA{"blueprint": blueprint, "orbit": orbit, "comic": comic} {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(p, 0o755); err != nil {
			return err
		}
		f, err := os.Create(filepath.Join(p, "background.png"))
		if err != nil {
			return err
		}
		err = png.Encode(f, draw())
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func main() {
	out := flag.String("out", filepath.Join("herdr-app", "skins"), "folder that receives <name>\\background.png")
	flag.Parse()
	if err := write(*out); err != nil {
		fmt.Fprintln(os.Stderr, "skin_art:", err)
		os.Exit(1)
	}
}
