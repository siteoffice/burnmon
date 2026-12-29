package report

import (
	_ "embed"
	"strings"

	"burnmon/internal/look"
)

//go:embed look.css
var shellCSS string

//go:embed lookpage.js
var shellJS string

//go:embed street.js
var streetJS string

//go:embed frameboot.js
var bootJS string

// withLook puts the shared look, the shell and the two new pages in the page.
// look.css has loose names (.num, .row, .bar), so it sits in a scope that stops
// at the old pages. three.js and the 3D base go in the app page only, as text
// that the page runs after the first paint.
func withLook(page string, app bool) string {
	css := "<style id=\"bm-look\">\n" + look.FontCSS() + "@scope (#lookScope) to (.wrap){\n" + look.CSS + "\n}\n" + look.FrameCSS + shellCSS + "</style>"
	libs := "<script>" + look.FrameJS + bootJS + "</script>"
	if app {
		libs += "\n<script type=\"text/plain\" id=\"bm_three\">" + look.ThreeJS + "</script>\n" +
			"<script type=\"text/plain\" id=\"bm_base\">" + look.BaseJS + "</script>"
	}
	page = strings.Replace(page, "<!--BM_LOOK_CSS-->", css, 1)
	page = strings.Replace(page, "<!--BM_LOOK_LIBS-->", libs, 1)
	return strings.Replace(page, "/*BM_LOOK_JS*/", shellJS+streetJS, 1)
}
