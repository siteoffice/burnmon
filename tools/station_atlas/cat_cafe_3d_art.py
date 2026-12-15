#!/usr/bin/env python3
"""cat_cafe_3d_art.py: the scene cat-cafe-3d (title "Cat cafe 3D"), a cafe where every agent is a cat at a low table.

Own drawing on the toolkit of iso_art.py: a counter with cakes, cat trees, window light and a round rug per unit.

  python -B cat_cafe_3d_art.py [--check | --png]
"""
import os
import sys

from iso_art import SCENES, Iso, artboard, board, board_meter, build, cap_small, cat, grid_plots, laptop, lin, n, run, shade, sky, style, texts, walk

NAME = "cat-cafe-3d"
X, Y, WALL = 14.6, 12, 100
I = Iso(628, 134)
PAL = {
    "day": dict(bg0="#fdf1e0", bg1="#f3d9bd", tile="#f6e3c4", tile2="#eccfa4", base="#a9743f", wall_l="#8fc9b4", wall_r="#6fae99", low="#fbf3e4", win="#e4f7ff", beam=".4", wood="#b5783f"),
    "night": dict(bg0="#2a1d2b", bg1="#150e18", tile="#a67c58", tile2="#96694a", base="#50321f", wall_l="#3d6660", wall_r="#2d4f4b", low="#8a7565", win="#27365c", beam="0", wood="#85552c"),
}
RUGS = ["#f08a6c", "#6fa8dc", "#f2bf4e", "#b48ad8", "#7cc08a", "#ee8fb0"]
PX, PY = [.9, 5.5, 10.1], [1.6, 6.8]
for _l, _p in PAL.items():
    lin("cc3-bg-" + _l, [(0, _p["bg0"], None), (1, _p["bg1"], None)])


def place(S, T, l, pose):
    """A low round table with a laptop and a cup; the cat sits on a cushion in front of it."""
    k = 1 if l == "day" else .78
    wood = shade("#c98a4b", k)
    cx, cy = S.p(1.02, .42)
    o = [S.disc(1.02, .42, .66, "#000000", 0, 'fill-opacity=".2"'), '<path d="M%s %sv-20" stroke="%s" stroke-width="9"/>' % (n(cx), n(cy), shade(wood, .6))]
    o += ['<path d="M%s %sv5a38 19 0 0 0 76 0v-5z" fill="%s"/><ellipse cx="%s" cy="%s" rx="38" ry="19" fill="%s"/>' % (n(cx - 38), n(cy - 25), shade(wood, .7), n(cx), n(cy - 25), shade(wood, 1.12))]
    o.append(laptop(S, .86, .2, 25, pose in ("a", "b", "needs", "done"), "#ffe6a8", "#5a3a66"))
    ux, uy = S.p(.62, .3, 25)
    o.append('<path d="M%s %sh9v5a4.5 3 0 0 1 -9 0z" fill="#ffffff"/><ellipse cx="%s" cy="%s" rx="4.5" ry="2.2" fill="#8a5a34"/>' % (n(ux - 4), n(uy - 5), n(ux + .5), n(uy - 5)))
    if pose == "done":
        o.append('<path d="M%s %sl9 -5l4 4l-4 4zM%s %sl-5 -4v8z" fill="#6fa8dc"/>' % (n(ux + 4), n(uy + 8), n(ux + 5), n(uy + 8)))
    hx, hy = S.p(.5, 1.3)
    cushion = shade(T["seat"], k)
    o.append('<ellipse cx="%s" cy="%s" rx="29" ry="14" fill="#000000" fill-opacity=".2"/><path d="M%s %sv6a26 12 0 0 0 52 0v-6z" fill="%s"/><ellipse cx="%s" cy="%s" rx="26" ry="12" fill="%s"/>' % (
        n(hx), n(hy + 4), n(hx - 26), n(hy - 6), shade(cushion, .75), n(hx), n(hy - 6), cushion))
    return "".join(o), ""


def theme(l):
    return {"ink": "#2a1c18", "actor": cat, "place": place, "seat": "#d8574e",
            "looks": [("#f0a04b", "#c4702a", "#fff0d8"), ("#8d95a3", "#5f6774", "#eef1f5"), ("#3a3640", "#211e26", "#f3efe9"), ("#fbf4e8", "#d9b48a", "#ffffff"), ("#c99466", "#8a5a34", "#f7e6cf")]}


def cat_tree(x, y, l):
    k = 1 if l == "day" else .75
    post, plush = shade("#d8b98a", k), shade("#7fb0a0", k)
    return (I.shadow(x - .1, y - .1, 1.3, 1.3) + I.box(x, y, 1.1, 1.1, 7, plush) + I.box(x + .42, y + .42, .26, .26, 30, post, 7) + I.box(x + .1, y + .25, .9, .7, 6, plush, 37)
            + I.box(x + .2, y + .3, .22, .22, 26, post, 43) + I.box(x, y + .05, .75, .75, 6, plush, 69))


def back(l):
    c = PAL[l]
    o = ['<rect width="1360" height="700" fill="url(#cc3-bg-%s)"/>' % l, I.left(0, Y, X, -18, 18, shade(c["base"], .85)), I.right(X, 0, Y, -18, 18, shade(c["base"], .65)), I.flat(0, 0, X, Y, c["tile"])]
    o += [I.flat(a, b, min(1, X - a), 1, c["tile2"]) for a in range(15) for b in range(12) if (a + b) % 2]
    o += [I.right(0, 0, Y, 0, WALL, c["wall_l"]), I.left(0, 0, X, 0, WALL, c["wall_r"]), I.right(.01, 0, Y, 0, 28, c["low"]), I.left(0, .01, X, 0, 28, shade(c["low"], .86)), I.right(.02, 0, Y, 28, 3, c["wood"]), I.left(0, .02, X, 28, 3, shade(c["wood"], .8))]
    o += [I.flat(-.22, -.22, .22, Y + .22, shade(c["wall_l"], 1.3), WALL), I.flat(0, -.22, X, .22, shade(c["wall_r"], 1.3), WALL)]
    for y in (1.6, 5.0, 8.4):
        o += [I.right(.02, y - .12, 2.44, 37, 52, "#fffaf0" if l == "day" else "#6a5a52"), I.right(.03, y, 1.06, 41, 44, c["win"]), I.right(.03, y + 1.14, 1.06, 41, 44, c["win"])]
        if l == "day":
            o.append(I.poly([(0, y, 0), (0, y + 2.2, 0), (4.4, y + 3.5, 0), (4.4, y + 1.3, 0)], "#fff6d8", 'fill-opacity="%s"' % c["beam"]))
        else:
            o.append("".join('<circle cx="%s" cy="%s" r="1.3" fill="#ffffff"/>' % tuple(n(v) for v in I.p(.04, y + .3 + .5 * k, 50 + k * 13 % 30)) for k in range(4)))
    # the counter with its cakes, the menu board and the shelf of cups
    o += [I.shadow(1.0, .6, 5.3, 1.1), I.box(1.0, .55, 5.2, .75, 34, c["wood"]), I.box(.9, .5, 5.4, .88, 4, "#fff3de" if l == "day" else "#a8927c", 34)]
    o += [I.left(1.2 + 1.0 * k, 1.305, .8, 6, 22, shade(c["wood"], 1.2)) for k in range(5)]
    for k, col in enumerate(("#f2a0b8", "#8a5a34", "#f6d66a", "#a8d8a0")):
        a, b = I.p(1.5 + .75 * k, .95, 38)
        o.append('<path d="M%s %sv-11h22v11a11 5.5 0 0 1 -22 0z" fill="%s"/><ellipse cx="%s" cy="%s" rx="11" ry="5.5" fill="%s"/><circle cx="%s" cy="%s" r="2.6" fill="#d8404a"/>' % (n(a - 11), n(b), shade(col, .85), n(a), n(b - 11), shade(col, 1.3), n(a), n(b - 14)))
    o += [I.box(4.9, .7, .8, .45, 24, "#c8ced6" if l == "day" else "#7d8590", 38), I.left(5.0, 1.155, .6, 44, 9, "#39424e")]
    o += [I.left(1.5, .03, 2.6, 52, 36, "#3a2a22"), I.left(1.62, .04, 2.36, 55, 30, "#24463c")] + [I.left(1.8, .05, w, 78 - 6 * k, 2, "#f6ead0") for k, w in enumerate((1.4, 1.9, 1.1, 1.7))]
    o += [I.box(4.7, .04, 2.3, .28, 3, c["wood"], 62)] + [I.box(4.85 + .42 * k, .1, .22, .18, 10, RUGS[k % 6], 65) for k in range(5)]
    o += [cat_tree(8.0, .35, l), cat_tree(12.6, .35, l), I.tree(10.6, .75, 1.3, "#d9774f"), I.tree(.6, 4.4, .95, "#d9774f"), I.tree(.6, 8.0, .95, "#d9774f"), I.tree(.6, 11.3, 1.2, "#d9774f")]
    # a framed paw on the wall
    a, b = I.p(9.9, .03, 66)
    o += [I.left(9.3, .03, 1.3, 48, 38, c["wood"]), I.left(9.4, .04, 1.1, 51, 32, "#fff6e4"), '<g fill="#d8574e"><ellipse cx="%s" cy="%s" rx="7" ry="6"/><circle cx="%s" cy="%s" r="3"/><circle cx="%s" cy="%s" r="3"/><circle cx="%s" cy="%s" r="3"/></g>' % tuple(n(v) for v in (a, b + 3, a - 8, b - 6, a, b - 8, a + 8, b - 3))]
    for j, b in enumerate(PY):
        for i, a in enumerate(PX):
            col = shade(RUGS[j * 3 + i], 1 if l == "day" else .68)
            x, y = I.p(a + 1.85, b + 1.75)
            o += ['<ellipse cx="%s" cy="%s" rx="%d" ry="%d" fill="%s"/>' % (n(x), n(y), rx, rx / 2, f) for rx, f in ((155, shade(col, .8)), (148, col), (128, shade(col, 1.35)), (122, shade(col, 1.12)))]
    return "".join(o)


SCENE = {
    "name": NAME, "title": "Cat cafe 3D", "script": "cat_cafe_3d_art.py", "blurb": "A 3D cafe: a round rug per unit, a cat per agent.",
    "theme": theme, "cap": cap_small, "preview_light": "day", "lamp": (1236, 58), "lamp_col": "#8a5a34", "more": (40, 100), "robot": "#f08a6c",
    "plots": grid_plots(I, PX, PY, ((.25, .2), (2.1, .2), (1.95, 2.0)), (.5, 3.0)),
    "boxes": {"back": ((0, 0, 1360, 700), back), "wing": ((0, 0, 320, 700), sky("cc3-bg")), "meter": ((0, 0, 144, 104), board({"day": "#8a5a34", "night": "#6a4428"}, {"day": "#fffaf0", "night": "#2a1c20"}))},
    "style": lambda l: style(("#fffaf0", "#3a2418", "#3a2418"), ("#5a3622", "#fff3de"), ("#f2bf4e", "#3a2418"), {"x": 1100, "y": 84},
                             board_meter(1194, 120, "#9a6a40" if l == "day" else "#f2bf8a", "#3a2418" if l == "day" else "#fff3de", "#9a6a40" if l == "day" else "#f2bf8a"), ("#fffaf0", "#3a2418", "#3a2418")),
    "texts": texts("every unit a rug, every agent a cat", {"day": "#5a3622", "night": "#ffe3bd"}, {"day": "#8a5f40", "night": "#c9a58a"}),
    "meter": {"x": 1194, "y": 120, "label": "MILK METER"},
    "nofar": dict(walk(I, 1.2, 13.6, 11.5, 12), **{"lines": ["so much hair", "can I help you?", "please get off", "beep, not a mouse", "who spilled milk?"]}),
    "legend": "rug = unit, cat = agent, cap colour = state, red light = something needs you", "artboard": artboard(),
}

if __name__ == "__main__":
    sys.exit(run(os.path.join(SCENES, NAME), build(SCENE), png_x0=58))
