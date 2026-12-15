#!/usr/bin/env python3
"""moon_base_3d_art.py: the scene moon-base-3d (title "Moon base 3D"), a base of domes on a slab of moon.

Own drawing on the toolkit of iso_art.py: a glass dome per unit, astronauts at consoles in front of it, a rocket, a
dish and solar panels. Night is the lunar night, day the same ground in the sun.

  python -B moon_base_3d_art.py [--check | --png]
"""
import os
import sys

from iso_art import SCENES, Iso, artboard, astronaut, board, board_meter, build, cap_helmet, grid_plots, house, lin, n, rad, run, shade, style, texts, walk

NAME = "moon-base-3d"
X, Y = 14.6, 13.4
I = Iso(652, 116)
PAL = {
    "night": dict(sky0="#0a0d22", sky1="#1b1f46", ground="#7d84a0", dark="#646b88", side="#4a4f6c", pad="#4c5474", glass="#8fe0ff", gop=".3", on="#ffe08a", metal="#aab4cc"),
    "day": dict(sky0="#1d2a5c", sky1="#4a5ca8", ground="#d3d7e2", dark="#b7bccc", side="#8d93aa", pad="#98a1bb", glass="#bdf0ff", gop=".45", on="#fff1b8", metal="#eef1f7"),
}
COLS = ["#38bdf8", "#fb7185", "#4ade80", "#fbbf24", "#a78bfa", "#2dd4bf"]
PX, PY = [.6, 5.4, 10.2], [.5, 7.1]
for _l, _p in PAL.items():
    lin("mb-sky-" + _l, [(0, _p["sky0"], None), (1, _p["sky1"], None)])
rad("mb-earth", [(0, "#8fdcff", None), (.7, "#2f7fd8", None), (1, "#164a98", None)], ' cx=".35" cy=".35" r=".75"')
rad("mb-halo", [(0, "#6fc0ff", ".45"), (1, "#6fc0ff", 0)])


def theme(l):
    k = 1 if l == "day" else .78
    return {"ink": "#101830", "actor": astronaut, "desk": shade("#e6ebf4", k), "seat": shade("#4f66a8", k), "metal": "#2a3350", "screen": ["#0f5f86", "#37415e", "#1a2036"], "code": "#a8f4ff",
            "looks": [("#38bdf8", "", ""), ("#fb7185", "", ""), ("#fbbf24", "", ""), ("#4ade80", "", ""), ("#94a3b8", "", "")]}


def stars(w, m):
    return "".join("M%d %dh.1" % (k * 137 * (k + 3) % w, k * 71 % 690) for k in range(1, m))


def crater(x, y, r, c):
    return I.disc(x, y, r, shade(c["dark"], .86)) + I.disc(x + .06, y + .06, r * .86, c["dark"]) + I.disc(x + .16, y + .16, r * .6, shade(c["dark"], 1.12))


def back(l):
    c = PAL[l]
    o = ['<rect width="1360" height="700" fill="url(#mb-sky-%s)"/><path d="%s" stroke="#ffffff" stroke-opacity=".85" stroke-width="2.2" stroke-linecap="round"/>' % (l, stars(1360, 110))]
    # the earth with its land and clouds
    o.append('<circle cx="330" cy="172" r="86" fill="url(#mb-halo)"/><circle cx="330" cy="172" r="52" fill="url(#mb-earth)"/>'
             '<path d="M296 150q14 -18 30 -12q8 10 -4 18q-2 14 -14 16q-14 -6 -12 -22zM336 176q18 -8 30 2q2 16 -12 26q-14 -4 -18 -28z" fill="#5fc978"/>'
             '<path d="M288 186q20 8 44 2M318 134q18 4 36 14" stroke="#ffffff" stroke-opacity=".8" stroke-width="5" stroke-linecap="round" fill="none"/>')
    # the slab: a broken edge of rock
    low = lambda q: -(10 + 5 * (q * 5 % 4))
    for q in range(15):
        a, b = q * X / 15, (q + 1) * X / 15
        o.append(I.poly([(a, Y, 0), (b, Y, 0), (b, Y, low(q + 1)), (a, Y, low(q))], shade(c["side"], .95 - .07 * (q % 2)), 'stroke="none"'))
    for q in range(13):
        a, b = Y - q * Y / 13, Y - (q + 1) * Y / 13
        o.append(I.poly([(X, a, 0), (X, b, 0), (X, b, low(q + 16)), (X, a, low(q + 15))], shade(c["side"], .72 - .06 * (q % 2)), 'stroke="none"'))
    o.append(I.flat(0, 0, X, Y, c["ground"]))
    o += [crater(x, y, r, c) for x, y, r in ((4.9, .9, .3), (9.75, 2.6, .28), (.4, 6.5, .22), (14.2, 6.5, .24), (5.0, 9.2, .26), (9.7, 10.2, .3), (2.2, 12.95, .22), (11.9, 13.0, .22), (14.2, .6, .25), (.35, 2.2, .2))]
    for a, b in ((4.7, 3.1), (9.6, .5), (.3, 9.1), (7.2, 13.0), (14.2, 9.3), (4.9, 11.4), (9.8, 6.0)):
        x, y = I.p(a, b)
        o.append('<ellipse cx="%s" cy="%s" rx="4" ry="2" fill="%s"/>' % (n(x), n(y), shade(c["dark"], .9)))
    # the road with its lights and the plates of the units
    o.append(I.flat(0, 6.22, X, .62, c["pad"]))
    o += [I.flat(.3 + .9 * k, 6.49, .4, .08, "#ffd166") for k in range(16)]
    for j, b in enumerate(PY):
        for i, a in enumerate(PX):
            col = COLS[j * 3 + i]
            o += [I.box(a - .2, b - .15, 4.25, 5.7, 4, c["pad"], -2), I.flat(a - .08, b - .03, 4.01, 5.46, shade(c["pad"], 1.14), 2.2)]
            o += [I.flat(a - .08, b + 5.33, 4.01, .1, col, 2.4), I.flat(a + 3.83, b - .03, .1, 5.46, col, 2.4)]
    return "".join(o)


ORG = (80, 130)
DB = (0, 0, 260, 250)


def tank(E, x0, y0, c, col):
    x, y = E.p(x0, y0)
    return ('<path d="M%s %sv-34a13 7 0 0 1 26 0v34a13 7 0 0 1 -26 0z" fill="%s"/><path d="M%s %sv-38q12 1 12 4v34q-4 4 -12 5z" fill="#000000" fill-opacity=".16"/><path d="M%s %sa13 7 0 0 0 26 0v7a13 7 0 0 1 -26 0z" fill="%s"/>'
            % (n(x - 13), n(y - 4), c["metal"], n(x + 1), n(y - 2), n(x - 13), n(y - 26), col))


def dish(E, c, col):
    x, y = E.p(3.1, .75)
    bowl = lambda dx, dy, rx, ry, f: '<ellipse cx="%s" cy="%s" rx="%d" ry="%d" transform="rotate(-28 %s %s)" fill="%s"/>' % (n(x + dx), n(y + dy), rx, ry, n(x + dx), n(y + dy), f)
    return (E.disc(3.1, .75, .34, "#000000", 0, 'fill-opacity=".25"') + '<path d="M%s %sl-9 34h18z" fill="%s"/>' % (n(x), n(y - 34), shade(c["metal"], .6)) + bowl(0, -46, 27, 20, shade(c["metal"], .8)) + bowl(2, -48, 22, 15, shade(c["metal"], 1.2))
            + '<path d="M%s %sl12 -18" stroke="%s" stroke-width="3"/><circle cx="%s" cy="%s" r="4" fill="%s"/>' % (n(x + 2), n(y - 48), shade(c["metal"], .5), n(x + 15), n(y - 68), col))


def rocket(E, c):
    x, y = E.p(3.05, .8)
    return (E.disc(3.05, .8, .55, shade(c["pad"], .7)) + '<path d="M%s %sl-16 14v-26zM%s %sl16 14v-26z" fill="#e0483c"/>' % (n(x - 10), n(y - 18), n(x + 10), n(y - 18))
            + '<path d="M%s %sv-62q2 -30 15 -42q13 12 15 42v62q-15 8 -30 0z" fill="#f4f6fa"/><path d="M%s %sv-66q0 -26 -2 -38q15 12 17 42v62q-6 3 -15 4z" fill="#bcc6d6"/>' % (n(x - 15), n(y - 10), n(x), n(y - 6))
            + '<path d="M%s %sq4 -14 12 -22q8 8 12 22q-12 5 -24 0z" fill="#e0483c"/><circle cx="%s" cy="%s" r="7.5" fill="#2a3350"/><circle cx="%s" cy="%s" r="5" fill="%s"/>' % (n(x - 12), n(y - 92), n(x), n(y - 62), n(x), n(y - 62), c["glass"]))


def panels(E, c):
    o = []
    for a in (2.75, 3.47):
        o += [E.box(a + .28, .7, .08, .08, 20, shade(c["metal"], .6)), E.poly([(a, .95, 14), (a + .62, .95, 14), (a + .62, .35, 40), (a, .35, 40)], "#2c56b8"),
              E.poly([(a + .29, .95, 14), (a + .33, .95, 14), (a + .33, .35, 40), (a + .29, .35, 40)], "#8fb4ff"), E.poly([(a, .66, 26.5), (a + .62, .66, 26.5), (a + .62, .62, 28.3), (a, .62, 28.3)], "#8fb4ff")]
    return "".join(o)


def dome(k, lit):
    """A low ring with a lit room under glass; by plot it has tanks, a dish, the rocket or solar panels beside it."""
    def draw(l):
        c, col = PAL[l], COLS[k]
        D = Iso(*ORG)
        cx, cy = D.p(1.15, .8)
        R, r = 62, 31
        ring = lambda y, h, f: '<path d="M%s %sv%da%d %d 0 0 0 %d 0v-%dz" fill="%s"/>' % (n(cx - R), n(cy + y), h, R, r, 2 * R, h, f)
        o = [D.disc(1.15, .8, 1.2, "#000000", 0, 'fill-opacity=".22"'), ring(-12, 12, shade(c["metal"], .75)), ring(-9, 5, col)]
        o.append('<ellipse cx="%s" cy="%s" rx="%d" ry="%d" fill="%s"/><ellipse cx="%s" cy="%s" rx="%d" ry="%d" fill="%s"/>' % (n(cx), n(cy - 12), R, r, c["metal"], n(cx), n(cy - 12), R - 7, r - 4, shade(c["on"], .9) if lit else shade(c["pad"], .55)))
        # what stands under the glass, then the glass
        G = Iso(cx, cy - 12)
        o += [G.box(-.7, -.2, .5, .5, 10, "#4f9a68"), G.box(.1, -.6, .6, .4, 12, "#7f8fb8"), G.box(.2, .2, .4, .4, 8, "#d98a5a")]
        g = R - 5
        o.append('<path d="M%s %sa%d 58 0 0 1 %d 0a%d %d 0 0 1 -%d 0z" fill="%s" fill-opacity="%s" stroke="#ffffff" stroke-opacity=".7" stroke-width="1.6"/>' % (n(cx - g), n(cy - 12), g, 2 * g, g, r - 3, 2 * g, c["glass"], c["gop"]))
        o.append('<path d="M%s %sq8 -34 34 -44" fill="none" stroke="#ffffff" stroke-opacity=".75" stroke-width="5" stroke-linecap="round"/>' % (n(cx - R + 16), n(cy - 22)))
        o.append('<path d="M%s %sv57m0 -57q-34 22 -30 80m30 -80q34 22 30 80" fill="none" stroke="#ffffff" stroke-opacity=".28" stroke-width="1.6"/>' % (n(cx), n(cy - 69)))
        # the air lock
        o += [D.box(1.5, 1.35, .7, .5, 24, c["metal"]), D.left(1.65, 1.855, .4, 0, 18, shade(c["on"], .95) if lit else "#39415c")]
        o.append({0: lambda: tank(D, 2.75, .55, c, col) + tank(D, 3.37, .8, c, col), 1: lambda: dish(D, c, col), 2: lambda: rocket(D, c),
                  3: lambda: panels(D, c), 4: lambda: dish(D, c, col), 5: lambda: tank(D, 2.75, .55, c, col) + tank(D, 3.37, .8, c, col)}[k]())
        return "".join(o)
    return draw


def wing(l):
    return '<rect width="320" height="700" fill="url(#mb-sky-%s)"/><path d="%s" stroke="#ffffff" stroke-opacity=".85" stroke-width="2.2" stroke-linecap="round"/>' % (l, stars(316, 26))


boxes = {"back": ((0, 0, 1360, 700), back), "wing": ((0, 0, 320, 700), wing), "meter": ((0, 0, 144, 104), board({"day": "#4a5680", "night": "#4a5680"}, {"day": "#f4f6fb", "night": "#0e1430"}))}
for _k in range(6):
    boxes["dome_%d" % _k], boxes["dome_%d_off" % _k] = (DB, dome(_k, True)), (DB, dome(_k, False))

SCENE = {
    "name": NAME, "title": "Moon base 3D", "script": "moon_base_3d_art.py", "blurb": "A 3D base on the moon: a dome per unit, an astronaut per agent.",
    "theme": theme, "cap": cap_helmet, "preview_light": "night", "lamp": (1236, 58), "lamp_col": "#7c89b0", "more": (40, 100), "robot": "#fbbf24", "free": False,
    "plots": grid_plots(I, PX, PY, ((.1, 2.7), (2.1, 2.7), (2.1, 4.15)), (.5, 4.95), lambda k, a, b: [house(I, "dome_%d" % k, a + .1, b + .1, 3.8, 1.5, ORG, DB)]),
    "boxes": boxes,
    "style": lambda l: style(("#ffffff", "#141c3c", "#141c3c"), ("#141c3c", "#ffffff"), ("#fbbf24", "#141c3c"), {"x": 1100, "y": 84},
                             board_meter(1194, 120, "#55628c" if l == "day" else "#9fb8ff", "#141c3c" if l == "day" else "#ffffff", "#55628c" if l == "day" else "#9fb8ff"), ("#ffffff", "#141c3c", "#141c3c")),
    "texts": texts("every unit a dome, every agent an astronaut", {"day": "#ffffff", "night": "#ffffff"}, {"day": "#d4dcf8", "night": "#aeb9e0"}),
    "meter": {"x": 1194, "y": 120, "label": "BASE METER"},
    "nofar": dict(walk(I, 1.2, 13.6, 13.0, 12), **{"lines": ["so much dust", "can I help you?", "one small sweep", "beep, beep", "no wind here"]}),
    "legend": "dome = unit, astronaut = agent, helmet band = state, red light = something needs you", "artboard": artboard(),
}

if __name__ == "__main__":
    sys.exit(run(os.path.join(SCENES, NAME), build(SCENE), png_x0=58))
