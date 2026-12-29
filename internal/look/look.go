// Package look holds the shared look of the ZND apps: one style file, two
// fonts, three.js and the 3D base every scene starts from. Everything is
// embedded, so a page that uses it loads nothing from the internet.
//
// A page puts FontCSS and CSS in a style element, then ThreeJS and BaseJS in
// two script elements, in that order. It puts class "kit" on its root and
// sets data-t to "dark" or "light"; for the system theme it picks one of both.
package look

import (
	"embed"
	"encoding/base64"
	"fmt"
	"io/fs"
	"path"
	"strings"
	"sync"
)

// CSS is the style file: the colour tokens and the parts.
//
//go:embed look.css
var CSS string

// BaseJS defines window.ZBase(canvas, fov): renderer, light, materials,
// floor, theme and the frame loop. It returns {ok:false} without WebGL or
// without three.js, and the page then shows a still picture.
//
//go:embed base.js
var BaseJS string

// FrameJS defines window.ZLook, the glass formula and the age words, and
// window.ZFrame, the one frame of every app.
//
//go:embed frame.js
var FrameJS string

// FrameCSS is the style of the frame. It goes after CSS.
//
//go:embed frame.css
var FrameCSS string

// ThreeJS is three.js 0.128.0, the minified build.
//
//go:embed three.min.js
var ThreeJS string

// Fonts holds the woff2 files, Latin only, weights 400, 500 and 600.
//
//go:embed fonts/*.woff2
var Fonts embed.FS

// Licenses holds the licence text of each part that is not ours.
//
//go:embed licenses/*.txt
var Licenses embed.FS

var families = map[string]string{
	"ibm-plex-sans":  "IBM Plex Sans",
	"jetbrains-mono": "JetBrains Mono",
}

// FontCSS returns the @font-face rules with each font as a data: address. A
// page that is loaded as a string has no folder for a relative address.
var FontCSS = sync.OnceValue(func() string {
	names, err := fs.Glob(Fonts, "fonts/*.woff2")
	if err != nil {
		panic(err) // the pattern is fixed
	}
	var b strings.Builder
	for _, name := range names {
		// <family>-latin-<weight>-normal.woff2
		family, rest, _ := strings.Cut(path.Base(name), "-latin-")
		weight, _, _ := strings.Cut(rest, "-")
		data, err := Fonts.ReadFile(name)
		if err != nil {
			panic(err) // the file is in the program
		}
		fmt.Fprintf(&b, "@font-face{font-family:%q;font-style:normal;font-weight:%s;font-display:swap;src:url(data:font/woff2;base64,%s) format(\"woff2\")}\n",
			families[family], weight, base64.StdEncoding.EncodeToString(data))
	}
	return b.String()
})
