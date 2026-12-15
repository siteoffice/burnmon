#!/usr/bin/env python3
"""neon_hub_3d_art.py: the scene neon-hub-3d (title "Neon hub 3D"), six floating decks round a command hub.

After our own design drawing W2-NeonHub.svg (hub design source of 2026-12-07): a thick deck with a neon edge per
unit, a console per agent, light roads from every deck to the hub in the middle.

  python -B neon_hub_3d_art.py [--check | --png]
"""
import os
import sys

from iso_art import SCENES, Iso, agents, board_meter, build, n, rad, run, shade, spot, style

NAME = "neon-hub-3d"
DX, DY = 7.3, 2.1
HUB = (680, 376)
PAL = {
    "night": dict(bg0="#1c0b3a", bg1="#07030f", grid="#7a3cff", grid_op=".28", deck=.3, side=.2, glow=".5", hub="#1a1030", road=".55"),
    "day": dict(bg0="#6a58c8", bg1="#37307e", grid="#d8ccff", grid_op=".3", deck=.52, side=.36, glow=".3", hub="#3a3380", road=".75"),
}
COLS = ["#2fe0ff", "#ff4fa3", "#3dffa2", "#b07bff", "#ffc23d", "#5f8bff"]
# the middle of every deck: the units with agents fill them in this order
MID = [(262, 250), (680, 178), (1098, 250), (262, 516), (680, 572), (1098, 516)]
for _l, _p in PAL.items():
    rad("nh-bg-" + _l, [(0, _p["bg0"], None), (1, _p["bg1"], None)], ' cx=".5" cy=".5" r=".5"')
for _k, _c in enumerate(COLS):
    rad("nh-glow-%d" % _k, [(0, _c, ".55"), (1, _c, 0)])
rad("nh-hub", [(0, "#ff7ad9", ".6"), (1, "#ff7ad9", 0)])


def iso(k):
    a, b = MID[k]
    return Iso(a - (DX - DY) * 20, b - (DX + DY) * 10)


def theme(l):
    return {"ink": "#12081f", "line": "#5ff2ff" if l == "night" else "#2b2466", "lw": 1.1, "desk": "#3a2a6e" if l == "night" else "#8f7fe0", "seat": "#4a2f86" if l == "night" else "#7664cc", "metal": "#191230" if l == "night" else "#3a3280",
            "screen": ["#0fb6c9", "#3a3f78", "#171030"], "code": "#eaffff", "lamp": None,
            "looks": [("#23b8d6", "#2a1840", "#f0c29a"), ("#ff5fa8", "#f2e6ff", "#dca27a"), ("#ffb03a", "#1f1a2c", "#b9794e"), ("#3fd68c", "#7a2f5a", "#f3c9a5"), ("#8f88b8", "#d8d2ec", "#f0c6a4")]}


def deck(l, k):
    c, col, D = PAL[l], COLS[k], iso(k)
    a, b = MID[k]
    o = ['<ellipse cx="%d" cy="%d" rx="230" ry="96" fill="url(#nh-glow-%d)" fill-opacity="%s"/>' % (a, b + 34, k, c["glow"])]
    o += [D.left(0, DY, DX, -22, 22, shade(col, c["side"])), D.right(DX, 0, DY, -22, 22, shade(col, c["side"] * .75)), D.flat(0, 0, DX, DY, shade(col, c["deck"]))]
    line = 'fill="none" stroke="%s" stroke-linejoin="round"' % col
    o += [D.poly([(q, 0, 0), (q, DY, 0)], "none", 'stroke="%s" stroke-opacity=".22"' % col) for q in range(1, 8)] + [D.poly([(0, q, 0), (DX, q, 0)], "none", 'stroke="%s" stroke-opacity=".22"' % col) for q in (1, 2)]
    o += [D.left(0, DY, DX, -12, 3, col, 'fill-opacity=".85"'), D.right(DX, 0, DY, -12, 3, shade(col, .8), 'fill-opacity=".85"')]
    pts = [D.p(0, 0), D.p(DX, 0), D.p(DX, DY), D.p(0, DY)]
    d = "M" + "L".join("%s %s" % (n(u), n(v)) for u, v in pts) + "z"
    return "".join(o) + '<path d="%s" %s stroke-width="8" stroke-opacity=".25"/><path d="%s" %s stroke-width="2.6"/>' % (d, line, d, line)


def back(l):
    c = PAL[l]
    hx, hy = HUB
    o = ['<rect width="1360" height="700" fill="%s"/><rect width="1360" height="700" fill="url(#nh-bg-%s)"/>' % (c["bg1"], l)]
    grid = "".join("M%d 0L%d 700M%d 0L%d 700" % (x, x + 1400, x + 1400, x) for x in range(-1440, 1440, 80))
    o.append('<path d="%s" stroke="%s" stroke-opacity="%s" stroke-width="1" fill="none"/>' % (grid, c["grid"], c["grid_op"]))
    # the light roads, under the decks
    for k, (a, b) in enumerate(MID):
        o.append('<path d="M%d %dL%d %d" stroke="%s" stroke-width="16" stroke-opacity="%s"/><path d="M%d %dL%d %d" stroke="#ffffff" stroke-opacity=".75" stroke-width="2.5" stroke-dasharray="3 13" stroke-linecap="round"/>' % (
            a, b, hx, hy, shade(COLS[k], .5), c["road"], a, b, hx, hy))
    o += [deck(l, k) for k in (1, 0, 2, 3, 5, 4)]
    # the hub: three round steps with volume and a mast of light
    o.append('<ellipse cx="%d" cy="%d" rx="170" ry="84" fill="url(#nh-hub)"/>' % (hx, hy + 6))
    for r, z, h, col in ((104, 0, 14, "#ff4fa3"), (74, 14, 12, "#2fe0ff"), (44, 26, 12, "#ffc23d")):
        y = hy - z
        o.append('<path d="M%d %dv%da%d %d 0 0 0 %d 0v%dz" fill="%s"/>' % (hx - r, y - h, h, r, r // 2, 2 * r, -h, shade(col, .3)))
        o.append('<ellipse cx="%d" cy="%d" rx="%d" ry="%d" fill="%s" stroke="%s" stroke-width="2.6"/>' % (hx, y - h, r, r // 2, c["hub"], col))
    o.append('<path d="M%d %dl-7 -44h14z" fill="#ffc23d" fill-opacity=".35"/><path d="M%d %dv-44" stroke="#fff2c8" stroke-width="3"/>' % (hx, hy - 38, hx, hy - 38))
    return "".join(o)


def wing(l):
    c = PAL[l]
    grid = "".join("M%d 0L%d 700M%d 0L%d 700" % (x, x + 1400, x + 1400, x) for x in range(-1440, 400, 80))
    return '<rect width="1400" height="700" fill="%s"/><path d="%s" stroke="%s" stroke-opacity="%s" stroke-width="1" fill="none"/>' % (c["bg1"], grid, c["grid"], c["grid_op"])


def meter(l):
    return '<rect x="3" y="3" width="138" height="98" rx="8" fill="#120a26" stroke="#ff4fa3" stroke-width="3"/><rect x="9" y="9" width="126" height="86" rx="4" fill="none" stroke="#2fe0ff" stroke-opacity=".5"/>'


plots = []
for _k in range(6):
    _D = iso(_k)
    _x, _y = _D.p(DX / 2, DY, -22)
    plots.append({"label": {"x": round(_x) - 20, "y": round(_y) + 6}, "spots": [spot(_D, .2 + 1.78 * q, .12) for q in range(4)]})

SCENE = {
    "name": NAME, "title": "Neon hub 3D", "script": "neon_hub_3d_art.py", "blurb": "Floating 3D decks round a hub: a deck per unit, a console per agent.",
    "theme": theme, "plots": plots, "preview_light": "night", "lamp": (650, 262), "lamp_col": "#8f7fe0", "more": (1194, 142), "robot": "#ffc23d",
    "boxes": {"back": ((0, 0, 1360, 700), back), "wing": ((0, 0, 320, 700), wing), "meter": ((0, 0, 144, 104), meter)},
    "style": lambda l: style(("#120a26", "#2fe0ff", "#eaffff"), ("#120a26", "#ffffff"), ("#ffc23d", "#120a26"), {"x": 716, "y": 290}, board_meter(1194, 30, "#ff9fd0", "#ffffff", "#9fe9ff"), ("#120a26", "#ffc23d", "#fff2c8")),
    "texts": lambda l: [{"id": "title", "source": "scene_title", "words": "{title}", "x": 40, "y": 30, "w": 440, "h": 40, "px": 32, "col": "#ff7ad9" if l == "night" else "#ffffff", "align": "left"},
                        {"id": "subtitle", "source": "scene_title", "words": "every unit a deck, every agent a console", "x": 42, "y": 72, "w": 420, "h": 18, "px": 14, "col": "#c4b4ff" if l == "night" else "#e8e2ff", "align": "left"},
                        {"id": "legend", "source": "legend", "x": 40, "y": 672, "w": 560, "h": 18, "px": 12, "col": "#c4b4ff" if l == "night" else "#e8e2ff", "align": "left"}],
    "meter": {"x": 1194, "y": 30, "label": "HUB METER"},
    "nofar": {"y": 372, "x0": 474, "x1": 634, "step": 40, "lines": ["orbiting the hub", "can I help you?", "beep, beep", "mind the gap", "polishing the neon"]},
    "legend": "deck = unit, console = agent, cap colour = state, red beacon = something needs you",
    "artboard": agents(("GROUNDWORK", [(1, "working", "npm run verify"), (2, "idle", "idle, tea"), (3, "working", "builds the exe", 1)]), ("BURNMON", [(1, "needs_you", "merge or not?"), (4, "done", "report ready")]),
                       ("WEBSITE", [(2, "working", "cloud pull"), (3, "idle", "idle 1 h")]), ("SITEOFFICE", []), ("HOLDING", [(1, "working", "hub pass")])),
}

if __name__ == "__main__":
    sys.exit(run(os.path.join(SCENES, NAME), build(SCENE), png_x0=58))
