#!/usr/bin/env python3
"""evening_office_3d_art.py: the scene evening-office-3d (title "Evening office 3D"), an isometric room seen from a corner.

After our own design drawing W2-WarmOffice.svg (hub design source of 2026-12-07): a tiled floor, two walls with
windows, book shelves and a chart, six carpets with three desks each. One carpet per unit, one desk per agent.

  python -B evening_office_3d_art.py [--check | --png]
"""
import os
import sys

from iso_art import SCENES, Iso, agents, board_meter, build, lin, run, shade, spot, style, walk

NAME = "evening-office-3d"
X, Y, WALL = 14.6, 12, 104
I = Iso(628, 136)
PAL = {
    "night": dict(bg0="#1c1622", bg1="#0e0b12", tile="#c98a4b", tile2="#b87b40", wall_l="#3b2f5c", wall_r="#2a2244", win="#ffe7a8", beam=".26", trim="#6a4a30", frame="#1d1730", base="#5b3a22"),
    "day": dict(bg0="#efe6dc", bg1="#dccdbd", tile="#e0ad70", tile2="#d39c5e", wall_l="#8675b8", wall_r="#6c5c9e", win="#dff1ff", beam=".34", trim="#8a6240", frame="#f6efe6", base="#8a5c38"),
}
CARPETS = ["#4e6fae", "#b0503f", "#3d8a6a", "#8a5aa8", "#b5852f", "#4a8f9c"]
PX, PY = [.9, 5.5, 10.1], [1.4, 6.6]
for _l, _p in PAL.items():
    lin("eo-bg-" + _l, [(0, _p["bg0"], None), (1, _p["bg1"], None)])


def theme(l):
    return {"ink": "#2a1c18", "desk": "#a8683a" if l == "night" else "#b97a48", "seat": "#39345a", "metal": "#2c2a38", "screen": ["#1f4a44", "#27303c", "#14161e"], "code": "#8ff0b8", "lamp": "#ffd98a",
            "looks": [("#3f7d5c", "#3a2620", "#f0c29a"), ("#7a56a8", "#c2542f", "#f3c9a5"), ("#c8862f", "#1f1a1c", "#b9794e"), ("#2f7fa8", "#5a3420", "#dca27a"), ("#8c8f98", "#d8d2c4", "#f0c6a4")]}


def shelf(x, w):
    o = [I.shadow(x - .05, .05, w + .25, .75), I.box(x, .05, w, .5, 92, "#8a4a24")]
    cols = ["#c2483c", "#e0a63a", "#3f8a5a", "#4a6fb0", "#8a5aa8"]
    for r in range(4):
        o.append(I.left(x + .08, .56, w - .16, 6 + 21 * r, 18, "#4a2614"))
        t, k = x + .12, r * 2
        while t < x + w - .2:
            b = .09 + .03 * (k * 7 % 3)
            o.append(I.left(t, .57, b, 6 + 21 * r, 12 + k * 5 % 5, cols[(k * 3 + r) % 5]))
            t, k = t + b + .015 + (.12 if k % 5 == 4 else 0), k + 1
    return "".join(o)


def back(l):
    c = PAL[l]
    o = ['<rect width="1360" height="700" fill="url(#eo-bg-%s)"/>' % l]
    # the slab, the floor and its tiles
    o += [I.left(0, Y, X, -18, 18, shade(c["base"], .8)), I.right(X, 0, Y, -18, 18, shade(c["base"], .6)), I.flat(0, 0, X, Y, c["tile"])]
    for a in range(15):
        for b in range(12):
            if (a + b) % 2:
                o.append(I.flat(a, b, min(1, X - a), 1, c["tile2"]))
    # the left wall (x = 0, with the windows) and the right wall (y = 0)
    o += [I.right(0, 0, Y, 0, WALL, c["wall_l"]), I.left(0, 0, X, 0, WALL, c["wall_r"])]
    o += [I.right(0, 0, Y, 0, 7, c["trim"]), I.left(0, 0, X, 0, 7, shade(c["trim"], .8))]
    o += [I.flat(-.22, -.22, .22, Y + .22, shade(c["wall_l"], 1.25), WALL), I.flat(0, -.22, X, .22, shade(c["wall_r"], 1.25), WALL), I.right(0, 0, .02, 0, WALL, shade(c["wall_r"], .7))]
    for y in (1.3, 4.8, 8.3):
        o += [I.right(.01, y - .1, 2.4, 26, 62, c["frame"]), I.right(.02, y, 2.2, 30, 54, c["win"])]
        o += [I.right(.03, y, 2.2, 30 + 11 * k, 1.8, c["frame"]) for k in range(1, 5)] + [I.right(.03, y + 1.06, .08, 30, 54, c["frame"])]
        o.append(I.poly([(0, y, 0), (0, y + 2.2, 0), (4.6, y + 3.6, 0), (4.6, y + 1.4, 0)], "#fff0c0", 'fill-opacity="%s"' % c["beam"]))
    # six carpets
    for j, b in enumerate(PY):
        for i, a in enumerate(PX):
            col = CARPETS[j * 3 + i]
            o += [I.flat(a - .3, b - .3, 4.3, 4.35, shade(col, .72)), I.flat(a - .2, b - .2, 4.1, 4.15, shade(col, .95)), I.flat(a - .08, b - .08, 3.86, 3.91, shade(col, .82))]
    # what stands against the right wall
    o += [shelf(1.0, 1.7), shelf(2.9, 1.7)]
    o += [I.left(5.6, .02, 3.6, 34, 58, "#5a4632"), I.left(5.7, .03, 3.4, 38, 50, "#f6ead0")]
    o += [I.left(5.95 + .5 * k, .04, .34, 42, h, "#e8a13a" if k != 3 else "#d9573f") for k, h in enumerate((14, 24, 18, 38, 28, 33))]
    o += [I.box(10.0, .08, 1.5, .55, 34, "#6f7f92"), I.left(10.1, .64, 1.3, 5, 11, "#55657a"), I.left(10.1, .64, 1.3, 19, 11, "#55657a"), I.box(10.3, .2, .5, .3, 12, "#e9edf2", 34), I.left(10.36, .51, .38, 37, 6, "#2c3a4a")]
    o += [I.box(12.2, .1, .62, .55, 44, "#dfe8ee"), I.box(12.28, .18, .46, .4, 24, "#7cc4ea", 44)]
    o += [I.tree(.55, .75, 1.35, "#b8603a"), I.tree(13.9, .8, 1.35, "#b8603a"), I.tree(.6, 11.4, 1.3, "#b8603a"), I.tree(.5, 4.2, .95, "#b8603a"), I.tree(.5, 7.7, .95, "#b8603a")]
    return "".join(o)


def wing(l):
    return '<rect width="320" height="700" fill="url(#eo-bg-%s)"/>' % l


def meter(l):
    return '<rect x="2" y="2" width="140" height="100" rx="6" fill="#5a4632"/><rect x="8" y="8" width="128" height="88" rx="3" fill="#f6ead0"/>'


plots = []
for _j, _b in enumerate(PY):
    for _i, _a in enumerate(PX):
        _x, _y = I.p(_a + .45, _b + 3.05)
        plots.append({"label": {"x": round(_x), "y": round(_y) - 9}, "spots": [spot(I, _a + dx, _b + dy) for dx, dy in ((.05, 0), (2.05, 0), (2.05, 2.05))]})

SCENE = {
    "name": NAME, "title": "Evening office 3D", "script": "evening_office_3d_art.py", "blurb": "A 3D office at dusk: a carpet per unit, a desk per agent.",
    "theme": theme, "plots": plots, "preview_light": "night", "lamp": (1236, 58), "lamp_col": "#8a8fa8", "more": (40, 100),
    "boxes": {"back": ((0, 0, 1360, 700), back), "wing": ((0, 0, 320, 700), wing), "meter": ((0, 0, 144, 104), meter)},
    "style": lambda l: style(("#fffaf0", "#17110f", "#17110f"), ("#2b2036", "#ffe7a8"), ("#ffe7a8", "#17110f"), {"x": 1100, "y": 84}, board_meter(1194, 120, "#8a5a32", "#2a1c18", "#8a5a32"), ("#fffaf0", "#17110f", "#17110f")),
    "texts": lambda l: [{"id": "title", "source": "scene_title", "words": "{title}", "x": 40, "y": 30, "w": 440, "h": 40, "px": 32, "col": "#ffe7a8" if l == "night" else "#4a3424", "align": "left"},
                        {"id": "subtitle", "source": "scene_title", "words": "every unit a carpet, every agent a desk", "x": 42, "y": 72, "w": 420, "h": 18, "px": 14, "col": "#c9a98a" if l == "night" else "#7a5a40", "align": "left"},
                        {"id": "legend", "source": "legend", "x": 40, "y": 672, "w": 560, "h": 18, "px": 12, "col": "#c9a98a" if l == "night" else "#7a5a40", "align": "left"}],
    "meter": {"x": 1194, "y": 120, "label": "OFFICE METER"},
    "nofar": dict(walk(I, 1.2, 13.6, 11.4, 12), **{"lines": ["swish, swish", "can I help you?", "beep, beep", "the floor is mine", "nothing to sweep"]}),
    "legend": "carpet = unit, desk = agent, cap colour = state, red light = something needs you",
    "artboard": agents(("GROUNDWORK", [(1, "working", "npm run verify"), (2, "idle", "idle, tea"), (3, "working", "builds the exe", 1)]), ("BURNMON", [(1, "needs_you", "merge or not?"), (3, "done", "report ready")]),
                       ("WEBSITE", [(2, "working", "cloud pull"), (3, "idle", "idle 1 h")]), ("SITEOFFICE", []), ("HOLDING", [(1, "working", "hub pass")])),
}

if __name__ == "__main__":
    sys.exit(run(os.path.join(SCENES, NAME), build(SCENE), png_x0=58))
