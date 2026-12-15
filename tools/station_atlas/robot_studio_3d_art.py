#!/usr/bin/env python3
"""robot_studio_3d_art.py: the scene robot-studio-3d (title "Robot studio 3D"), a bright hall where small robots work.

After our own design drawing W2-RobotStudio.svg (hub design source of 2026-12-07): white robots, server racks and
light floors, with a conveyor belt between the two rows of cells.

  python -B robot_studio_3d_art.py [--check | --png]
"""
import os
import sys

from iso_art import SCENES, Iso, artboard, board, board_meter, build, cap_light, grid_plots, lin, robot_worker, run, shade, sky, style, texts, walk

NAME = "robot-studio-3d"
X, Y, WALL = 14.6, 12.2, 84
I = Iso(632, 124)
PAL = {
    "day": dict(bg0="#f4f7fb", bg1="#d5dfea", tile="#eef2f6", tile2="#e0e7ee", base="#9aa8b8", wall_l="#5f7186", wall_r="#48586c", strip="#36d6c3", belt="#3b4654", box="#e0a860"),
    "night": dict(bg0="#141c2a", bg1="#0a0f18", tile="#4b586c", tile2="#424e61", base="#2c3747", wall_l="#2c394c", wall_r="#212c3c", strip="#46ffe6", belt="#1a212c", box="#a87c48"),
}
CELLS = ["#38bdf8", "#fb7185", "#4ade80", "#a78bfa", "#fbbf24", "#2dd4bf"]
PX, PY = [.9, 5.5, 10.1], [1.2, 7.1]
for _l, _p in PAL.items():
    lin("rs-bg-" + _l, [(0, _p["bg0"], None), (1, _p["bg1"], None)])


def theme(l):
    k = 1 if l == "day" else .74
    return {"ink": "#16202c", "actor": robot_worker, "desk": shade("#ffffff", k), "seat": shade("#7d8da0", k), "metal": "#2d3846", "screen": ["#0f5f74", "#3a4757", "#1a222c"], "code": "#9ffcff",
            "looks": [("#38bdf8", "", ""), ("#fb7185", "", ""), ("#fbbf24", "", ""), ("#4ade80", "", ""), ("#94a3b8", "", "")]}


def rack(x, l):
    o = [I.shadow(x - .05, .05, 1.0, .9), I.box(x, .08, .85, .7, 70, "#27313f")]
    for r in range(7):
        o.append(I.left(x + .07, .785, .71, 6 + 9 * r, 6.5, "#131a23"))
        o += [I.left(x + .12 + .13 * k, .79, .07, 8 + 9 * r, 2.4, ("#46ffb0", "#38bdf8", "#fbbf24")[(k * 2 + r) % 3] if (k + r) % 4 else "#314050") for k in range(5)]
    return "".join(o)


def back(l):
    c = PAL[l]
    o = ['<rect width="1360" height="700" fill="url(#rs-bg-%s)"/>' % l, I.left(0, Y, X, -18, 18, shade(c["base"], .85)), I.right(X, 0, Y, -18, 18, shade(c["base"], .65)), I.flat(0, 0, X, Y, c["tile"])]
    o += [I.flat(a, b, min(2, X - a), min(2, Y - b), c["tile2"]) for a in range(0, 15, 2) for b in range(0, 12, 2) if (a + b) % 4]
    o += [I.right(0, 0, Y, 0, WALL, c["wall_l"]), I.left(0, 0, X, 0, WALL, c["wall_r"])]
    o += [I.right(.01, 0, Y, WALL - 14, 4, c["strip"]), I.left(0, .01, X, WALL - 14, 4, shade(c["strip"], .85)), I.flat(-.2, -.2, .2, Y + .2, shade(c["wall_l"], 1.3), WALL), I.flat(0, -.2, X, .2, shade(c["wall_r"], 1.3), WALL)]
    # big status screens on the left wall
    for y in (2.0, 5.6, 9.2):
        o += [I.right(.02, y - .9, 2.5, 18, 44, "#101822"), I.right(.03, y - .8, 2.3, 21, 38, "#0f3a4c")]
        o += [I.right(.04, y - .65 + .4 * k, .24, 25, h, CELLS[(k + int(y)) % 6]) for k, h in enumerate((12, 22, 16, 28, 20))]
    # racks, charging poles and a parts wall along the right wall
    o += [rack(.9 + 1.05 * k, l) for k in range(3)]
    for k in range(4):
        x = 5.2 + 1.0 * k
        o += [I.box(x, .1, .6, .5, 44, shade("#ffffff", 1 if l == "day" else .7)), I.left(x + .12, .61, .36, 22, 14, "#16202c"), I.left(x + .2, .615, .2, 26, 7, "#4ade80"), I.flat(x - .05, .65, .7, .5, "#36d6c3", .5, 'fill-opacity=".5"')]
    o.append(I.box(9.9, .08, 3.9, .6, 8, "#aab6c4"))
    o += [I.box(10.0 + .74 * k, .14, .6, .46, 14 + 9 * (k * 3 % 4), c["box"] if k % 2 else shade(c["box"], .85), 8) for k in range(5)]
    # the cells: a coloured floor with a bright edge
    for j, b in enumerate(PY):
        for i, a in enumerate(PX):
            col = CELLS[j * 3 + i]
            o += [I.flat(a - .3, b - .25, 4.3, 4.2, col), I.flat(a - .2, b - .15, 4.1, 4.0, shade(col, 1.72) if l == "day" else shade(col, .34))]
    # the belt between the rows, with parcels
    o += [I.shadow(.5, 5.45, 13.7, 1.1), I.box(.4, 5.4, 13.8, .95, 13, "#8494a6"), I.flat(.5, 5.5, 13.6, .75, c["belt"], 13.2)]
    o += [I.flat(.7 + .5 * k, 5.5, .06, .75, shade(c["belt"], 1.25), 13.3) for k in range(27)]
    o += [I.box(1.2 + 1.9 * k, 5.62, .55, .5, 12 + 3 * (k % 3), c["box"] if k % 3 else CELLS[k % 6], 13.4) for k in range(7)]
    return "".join(o)


SCENE = {
    "name": NAME, "title": "Robot studio 3D", "script": "robot_studio_3d_art.py", "blurb": "A bright 3D hall: a cell per unit, a robot per agent.",
    "theme": theme, "cap": cap_light, "preview_light": "day", "lamp": (1236, 58), "lamp_col": "#5f7186", "more": (40, 100), "robot": "#fbbf24",
    "plots": grid_plots(I, PX, PY, ((.05, 0), (2.05, 0), (2.05, 2.0)), (.45, 2.95)),
    "boxes": {"back": ((0, 0, 1360, 700), back), "wing": ((0, 0, 320, 700), sky("rs-bg")), "meter": ((0, 0, 144, 104), board({"day": "#36475a", "night": "#36475a"}, {"day": "#ffffff", "night": "#101822"}))},
    "style": lambda l: style(("#ffffff", "#16202c", "#16202c"), ("#16202c", "#ffffff"), ("#fbbf24", "#16202c"), {"x": 1100, "y": 84},
                             board_meter(1194, 120, "#5f7186" if l == "day" else "#8fd8ff", "#16202c" if l == "day" else "#ffffff", "#5f7186" if l == "day" else "#8fd8ff"), ("#ffffff", "#16202c", "#16202c")),
    "texts": texts("every unit a cell, every agent a robot", {"day": "#16202c", "night": "#ffffff"}, {"day": "#4c5d70", "night": "#a9bdd4"}),
    "meter": {"x": 1194, "y": 120, "label": "STUDIO METER"},
    "nofar": dict(walk(I, 1.2, 13.6, 11.75, 12), **{"lines": ["hello, cousins", "can I help you?", "beep, beep", "battery at 90", "nothing to sweep"]}),
    "legend": "cell = unit, robot = agent, head light = state, red light = something needs you", "artboard": artboard(),
}

if __name__ == "__main__":
    sys.exit(run(os.path.join(SCENES, NAME), build(SCENE), png_x0=58))
