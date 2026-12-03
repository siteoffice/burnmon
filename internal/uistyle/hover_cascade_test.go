package uistyle

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
)

// RU.1: a small CSS reader for the button contrast test. It finds every button rule of a page
// itself, works out which rules apply to one button look and takes the cascade winner per
// property (specificity, then source order). It reads the plain selectors the three pages use;
// it is not a full CSS engine. A value it cannot read is reported as "not judged", never
// passed silently.

type cssRule struct {
	body   map[string]string
	order  int
	spec   int
	prefix string   // everything before the last compound, combinators folded to a space
	parts  []string // tag, .class, #id and [attr] of the last compound
	state  string   // "", "hover" or "active"
	skip   bool     // focus, disabled and other looks this test does not judge
	wild   bool     // :where(button,...) shared rule: matches every button
}

var (
	commentRe = regexp.MustCompile(`(?s)/\*.*?\*/`)
	styleRe   = regexp.MustCompile(`(?s)<style[^>]*>(.*?)</style>`)
	combRe    = regexp.MustCompile(`\s*[>+~]\s*|\s+`)
	whereRe   = regexp.MustCompile(`:where\([^)]*\)`)
	notRe     = regexp.MustCompile(`:not\(([^)]*)\)`)
	clsRe     = regexp.MustCompile(`\.[\w-]+|\[[^\]]*\]|(?:^|[^:]):[\w-]+`)
	typeRe    = regexp.MustCompile(`(?:^|\s)[a-zA-Z][\w-]*`)
	partRe    = regexp.MustCompile(`^[a-zA-Z][\w-]*|\.[\w-]+|#[\w-]+|\[[^\]]*\]|::?[\w-]+(?:\((?:[^()]|\([^)]*\))*\))?`)
)

func styleText(page string) string {
	var b strings.Builder
	for _, m := range styleRe.FindAllStringSubmatch(page, -1) {
		b.WriteString(m[1])
		b.WriteString("\n")
	}
	return commentRe.ReplaceAllString(b.String(), "")
}

func declMap(body string) map[string]string {
	out := map[string]string{}
	for _, d := range splitTop(body, ';') {
		i := strings.IndexByte(d, ':')
		if i < 0 {
			continue
		}
		name := strings.ToLower(strings.TrimSpace(d[:i]))
		val := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(d[i+1:]), "!important"))
		if name != "" {
			out[name] = val
		}
	}
	return out
}

func parseSheet(css string, order *int) []cssRule {
	var out []cssRule
	i := 0
	for i < len(css) {
		j := strings.IndexByte(css[i:], '{')
		if j < 0 {
			break
		}
		head := strings.TrimSpace(css[i : i+j])
		depth, k := 1, i+j+1
		for k < len(css) && depth > 0 {
			switch css[k] {
			case '{':
				depth++
			case '}':
				depth--
			}
			k++
		}
		inner := css[i+j+1 : k-1]
		i = k
		if strings.HasPrefix(head, "@") {
			if strings.HasPrefix(head, "@media") || strings.HasPrefix(head, "@supports") {
				out = append(out, parseSheet(inner, order)...)
			}
			continue
		}
		body := declMap(inner)
		for _, s := range splitTop(head, ',') {
			*order++
			out = append(out, newRule(s, body, *order))
		}
	}
	return out
}

func specOf(sel string) int {
	s := whereRe.ReplaceAllString(sel, "")
	s = notRe.ReplaceAllString(s, "$1")
	s = combRe.ReplaceAllString(s, " ")
	return strings.Count(s, "#")*10000 + len(clsRe.FindAllString(s, -1))*100 + len(typeRe.FindAllString(s, -1))
}

func newRule(sel string, body map[string]string, order int) cssRule {
	r := cssRule{body: body, order: order, spec: specOf(sel)}
	sel = combRe.ReplaceAllString(strings.TrimSpace(sel), " ")
	cut, depth := -1, 0
	for i := len(sel) - 1; i >= 0 && cut < 0; i-- {
		switch sel[i] {
		case ')', ']':
			depth++
		case '(', '[':
			depth--
		case ' ':
			if depth == 0 {
				cut = i
			}
		}
	}
	last := sel
	if cut >= 0 {
		r.prefix, last = sel[:cut], sel[cut+1:]
	}
	r.wild = strings.HasPrefix(last, ":where(")
	for _, m := range partRe.FindAllString(last, -1) {
		switch {
		case strings.HasPrefix(m, ":where("):
		case m == ":hover":
			r.state = "hover"
		case m == ":active":
			r.state = "active"
		case m == ":focus" || m == ":focus-visible" || m == ":focus-within" || m == ":disabled" || m == "[disabled]" || strings.HasPrefix(m, "[aria-disabled"):
			r.skip = true
		case strings.HasPrefix(m, ":"):
		default:
			r.parts = append(r.parts, m)
		}
	}
	return r
}

// look is one distinct button styling: a prefix and the parts of its last compound.
type look struct {
	prefix string
	parts  []string
}

func (l look) name() string { return strings.TrimSpace(l.prefix + " " + strings.Join(l.parts, "")) }

func subset(a, b []string) bool {
	for _, x := range a {
		found := false
		for _, y := range b {
			if x == y {
				found = true
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func (r cssRule) applies(l look, state string) bool {
	if r.skip {
		return false
	}
	switch r.state {
	case "hover":
		if state == "rest" {
			return false
		}
	case "active":
		if state != "pressed" {
			return false
		}
	}
	if r.wild {
		return true
	}
	return len(r.parts) > 0 && (r.prefix == "" || r.prefix == l.prefix) && subset(r.parts, l.parts)
}

var (
	btnTagRe  = regexp.MustCompile(`<button[^>]*?class=["']([^"']+)["']`)
	btnCallRe = regexp.MustCompile(`h\('button',\s*'([^']*)'`)
	wordRe    = regexp.MustCompile(`^[a-zA-Z][\w-]*$`)
)

// buttonClasses returns every class the page puts on a <button>, from its markup and the
// markup its script builds.
func buttonClasses(page string) map[string]bool {
	out := map[string]bool{}
	for _, re := range []*regexp.Regexp{btnTagRe, btnCallRe} {
		for _, m := range re.FindAllStringSubmatch(page, -1) {
			for _, c := range strings.Fields(m[1]) {
				if wordRe.MatchString(c) {
					out["."+c] = true
				}
			}
		}
	}
	return out
}

// looksOf lists the distinct button looks: every rule without a state whose last compound is
// the tag button or carries a class the page puts on a button.
func looksOf(rules []cssRule, classes map[string]bool) []look {
	seen := map[string]bool{}
	var out []look
	for _, r := range rules {
		if r.skip || r.wild || r.state != "" || len(r.parts) == 0 {
			continue
		}
		isBtn := false
		for _, p := range r.parts {
			if p == "button" || classes[p] {
				isBtn = true
			}
		}
		l := look{r.prefix, r.parts}
		if isBtn && !seen[l.name()] {
			seen[l.name()] = true
			out = append(out, l)
		}
	}
	return out
}

// pick returns the winning value of the first property that any applicable rule sets.
func pick(rules []cssRule, l look, state string, props ...string) (string, bool) {
	bestSpec, bestOrder, val, found := -1, -1, "", false
	for _, r := range rules {
		if !r.applies(l, state) {
			continue
		}
		for _, p := range props {
			if v, ok := r.body[p]; ok {
				if r.spec > bestSpec || (r.spec == bestSpec && r.order > bestOrder) {
					bestSpec, bestOrder, val, found = r.spec, r.order, v, true
				}
				break
			}
		}
	}
	return val, found
}

// customProps gives the custom properties that apply to the look in a state, on top of tok.
func customProps(rules []cssRule, l look, state string, tok map[string]string) map[string]string {
	out := map[string]string{}
	for k, v := range tok {
		out[k] = v
	}
	names := map[string]bool{}
	for _, r := range rules {
		if r.applies(l, state) {
			for k := range r.body {
				if strings.HasPrefix(k, "--") {
					names[k] = true
				}
			}
		}
	}
	for n := range names {
		if v, ok := pick(rules, l, state, n); ok {
			out[strings.TrimPrefix(n, "--")] = v
		}
	}
	return out
}

type rgba struct {
	c rgb
	a float64
}

func parseHex(s string) (rgb, bool) {
	if len(s) == 4 {
		s = "#" + strings.Repeat(string(s[1]), 2) + strings.Repeat(string(s[2]), 2) + strings.Repeat(string(s[3]), 2)
	}
	if len(s) != 7 {
		return rgb{}, false
	}
	var out rgb
	for i := range out {
		v, err := strconv.ParseUint(s[1+2*i:3+2*i], 16, 8)
		if err != nil {
			return rgb{}, false
		}
		out[i] = float64(v)
	}
	return out, true
}

func mixArg(s string) (string, float64, bool) {
	s = strings.TrimSpace(s)
	if strings.HasSuffix(s, "%") {
		if i := strings.LastIndexByte(s, ' '); i > 0 {
			if p, err := strconv.ParseFloat(s[i+1:len(s)-1], 64); err == nil {
				return strings.TrimSpace(s[:i]), p / 100, true
			}
		}
	}
	return s, 0, false
}

// colorOf reads one colour expression against the token map: #rgb, #rrggbb, rgb(a)(), var(),
// color-mix(in srgb, ...) with premultiplied alpha, none and transparent.
func colorOf(expr string, tok map[string]string, depth int) (rgba, error) {
	expr = strings.TrimSpace(expr)
	if depth > 10 {
		return rgba{}, errors.New("token loop")
	}
	switch {
	case expr == "" || expr == "none" || expr == "transparent":
		return rgba{}, nil
	case strings.HasPrefix(expr, "#"):
		if c, ok := parseHex(expr); ok {
			return rgba{c, 1}, nil
		}
	case strings.HasPrefix(expr, "rgba(") || strings.HasPrefix(expr, "rgb("):
		args := splitTop(expr[strings.IndexByte(expr, '(')+1:len(expr)-1], ',')
		if len(args) >= 3 {
			out := rgba{a: 1}
			for i := 0; i < 3; i++ {
				v, err := strconv.ParseFloat(args[i], 64)
				if err != nil {
					return rgba{}, errors.New("bad rgb: " + expr)
				}
				out.c[i] = v
			}
			if len(args) == 4 {
				a, err := strconv.ParseFloat(args[3], 64)
				if err != nil {
					return rgba{}, errors.New("bad alpha: " + expr)
				}
				out.a = a
			}
			return out, nil
		}
	case strings.HasPrefix(expr, "var("):
		args := splitTop(expr[len("var("):len(expr)-1], ',')
		if v, ok := tok[strings.TrimPrefix(args[0], "--")]; ok {
			return colorOf(v, tok, depth+1)
		}
		if len(args) > 1 {
			return colorOf(strings.Join(args[1:], ","), tok, depth+1)
		}
		return rgba{}, errors.New("token " + args[0] + " is not defined")
	case strings.HasPrefix(expr, "color-mix("):
		args := splitTop(expr[len("color-mix("):len(expr)-1], ',')
		if len(args) == 3 && args[0] == "in srgb" {
			ea, pa, ha := mixArg(args[1])
			eb, pb, hb := mixArg(args[2])
			switch {
			case ha && !hb:
				pb = 1 - pa
			case hb && !ha:
				pa = 1 - pb
			case !ha && !hb:
				pa, pb = .5, .5
			}
			ca, err := colorOf(ea, tok, depth+1)
			if err != nil {
				return rgba{}, err
			}
			cb, err := colorOf(eb, tok, depth+1)
			if err != nil {
				return rgba{}, err
			}
			al := pa*ca.a + pb*cb.a
			out := rgba{a: al}
			if al > 0 {
				for i := range out.c {
					out.c[i] = (pa*ca.a*ca.c[i] + pb*cb.a*cb.c[i]) / al
				}
			}
			return out, nil
		}
	}
	return rgba{}, errors.New("not read: " + expr)
}

// flatten draws c over an opaque colour.
func flatten(c rgba, under rgb) rgb {
	var out rgb
	for i := range out {
		out[i] = c.c[i]*c.a + under[i]*(1-c.a)
	}
	return out
}
