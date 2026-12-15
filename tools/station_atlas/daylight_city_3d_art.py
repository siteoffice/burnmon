#!/usr/bin/env python3
"""daylight_city_3d_art.py: the scene daylight-city-3d (title "Daylight city 3D"), six city blocks on one slab of ground.

After our own design drawing W2-DayCity.svg (hub design source of 2026-12-07): a building per unit with a square in
front of it, where the agents of the unit work at tables. By night the windows of a unit with agents are lit.

  python -B daylight_city_3d_art.py [--check | --png]
"""
import os
import sys

from iso_art import SCENES, Iso, agents, board_meter, build, lin, run, shade, spot, style, walk

NAME = "daylight-city-3d"
X, Y = 14.6, 12.6
I = Iso(640, 128)
PAL = {
    "day": dict(sky0="#8fd3f4", sky1="#e8f7ff", grass="#7ccf6a", pave="#e4ded2", road="#59616e", mark="#f4f1e4", side="#8b6b4a", cloud="#ffffff", win_on="#eaf7ff", win_off="#9db4c6"),
    "night": dict(sky0="#0d1638", sky1="#33407a", grass="#2e6b4a", pave="#77799a", road="#23283a", mark="#b9b48c", side="#3c3040", cloud="#56639c", win_on="#ffe28a", win_off="#2a3350"),
}
COLS = ["#4f9fe0", "#e8694a", "#5cc27a", "#9a78dc", "#f0b23c", "#3fb8b0"]
H = [118, 148, 104, 44, 40, 48]
PX, PY = [.5, 5.35, 10.2], [.4, 6.5]
for _l, _p in PAL.items():
    lin("dc-sky-" + _l, [(0, _p["sky0"], None), (1, _p["sky1"], None)])


def theme(l):
    k = 1 if l == "day" else .72
    return {"ink": "#22303c", "desk": shade("#f2f4f6", k), "seat": shade("#e2574c", k), "metal": "#39424e", "screen": ["#234a78", "#34424f", "#222a33"], "code": "#a8e4ff", "lamp": None,
            "looks": [("#2f7fc0", "#3a2620", "#f0c29a"), ("#e06a3c", "#1f1a1c", "#b9794e"), ("#3c9a6a", "#c2542f", "#f3c9a5"), ("#7a56b8", "#5a3420", "#dca27a"), ("#8a929c", "#d8d2c4", "#f0c6a4")]}


def cloud(x, y, s, c):
    return '<g fill="%s" fill-opacity=".85"><ellipse cx="%s" cy="%s" rx="%s" ry="%s"/><ellipse cx="%s" cy="%s" rx="%s" ry="%s"/></g>' % (c, x, y, 58 * s, 15 * s, x + 12 * s, y - 12 * s, 30 * s, 17 * s)


def back(l):
    c = PAL[l]
    o = ['<rect width="1360" height="700" fill="url(#dc-sky-%s)"/>' % l]
    if l == "night":
        o.append('<path d="%s" stroke="#ffffff" stroke-opacity=".8" stroke-width="2" stroke-linecap="round"/>' % "".join("M%d %dh.1" % (37 * k * k % 1360, 53 * k % 330) for k in range(1, 46)))
        o.append('<path d="M334 90a30 30 0 1 0 26 42a26 26 0 0 1 -26 -42z" fill="#fff3c8"/>')
    else:
        o.append('<circle cx="330" cy="128" r="34" fill="#ffe27a"/><circle cx="330" cy="128" r="46" fill="#ffe27a" fill-opacity=".3"/>')
    o += [cloud(150, 190, 1, c["cloud"]), cloud(1225, 290, 1.1, c["cloud"]), cloud(96, 540, 1.2, c["cloud"]), cloud(1260, 560, .9, c["cloud"])]
    o += [I.left(0, Y, X, -26, 26, c["side"]), I.right(X, 0, Y, -26, 26, shade(c["side"], .75)), I.left(0, Y, X, -7, 7, shade(c["grass"], .75)), I.right(X, 0, Y, -7, 7, shade(c["grass"], .6)), I.flat(0, 0, X, Y, c["road"])]
    # the lane marks of the two streets and the cross street
    o += [I.flat(.2 + .9 * k, 5.98, .45, .1, c["mark"]) for k in range(16)]
    o += [I.flat(x + 4.36, .3 + .9 * k, .1, .45, c["mark"]) for x in PX[:2] for k in range(14)]
    for j, b in enumerate(PY):
        for i, a in enumerate(PX):
            o += [I.flat(a - .2, b - .15, 4.3, 5.45, shade(c["pave"], .86)), I.flat(a - .12, b - .07, 4.14, 5.29, c["grass"]), I.flat(a, b + 1.45, 3.9, 3.65, c["pave"])]
            o += [I.flat(a + k, b + 1.45, .03, 3.65, shade(c["pave"], .88)) for k in (1.3, 2.6)] + [I.flat(a, b + 1.45 + k, 3.9, .03, shade(c["pave"], .88)) for k in (1.2, 2.4)]
    return "".join(o)


def building(i, lit):
    def draw(l):
        c, col, h = PAL[l], COLS[i] if l == "day" else shade(COLS[i], .62), H[i]
        B = Iso(*ORG)
        win = c["win_on"] if lit else c["win_off"]
        o = [B.shadow(-.05, -.05, 3.9, 1.5)]
        # a wide base with shop windows, then the tower (a low block has only its upper floor)
        o += [B.box(0, 0, 3.7, 1.25, 22, shade(col, 1.2) if h > 60 else col)]
        o += [B.left(.2 + .88 * k, 1.26, .66, 4, 13, win) for k in range(4)] + [B.right(3.71, .2, .85, 4, 13, shade(win, .85))]
        w, x0 = (2.3, .7) if h > 60 else (3.0, .35)
        o.append(B.box(x0, .12, w, 1.0, h - 22, col, 22))
        cols = int(w / .46)
        for r in range(int((h - 30) // 14)):
            z = 27 + 14 * r
            for k in range(cols):
                on = lit and (k * 5 + r * 3 + i) % 4 or l == "day" and lit
                o.append(B.left(x0 + .1 + k * .46, 1.13, .28, z, 8, win if on else c["win_off"]))
            o += [B.right(x0 + w + .01, .22 + .42 * k, .26, z, 8, shade(win if lit and (k + r) % 3 else c["win_off"], .85)) for k in range(2)]
        o.append(B.box(x0 + .15, .25, w - .3, .72, 4, shade(col, .85), h))
        if h > 60:
            o += [B.box(x0 + .3, .35, .6, .45, 12, "#cfd6dc" if l == "day" else "#6a7288", h + 4), B.box(x0 + 1.5, .4, .35, .35, 8, "#cfd6dc" if l == "day" else "#6a7288", h + 4)]
        else:
            o += [B.box(x0 + .4 + .9 * k, .38, .6, .4, 6, "#3f9a55" if l == "day" else "#2a6444", h + 4) for k in range(int(w // .95))]
        # the awning over the door
        o += [B.poly([(.2 + .44 * k, 1.25, 21), (.64 + .44 * k, 1.25, 21), (.64 + .44 * k, 1.55, 15), (.2 + .44 * k, 1.55, 15)], ("#ffffff" if l == "day" else "#a9adc4") if k % 2 else shade(col, .9)) for k in range(8)]
        return "".join(o)
    return draw


ORG = (70, 182)
BB = (0, 0, 230, 290)


def wing(l):
    return '<rect width="320" height="700" fill="url(#dc-sky-%s)"/>' % l


def meter(l):
    return '<rect x="2" y="2" width="140" height="100" rx="8" fill="#39424e"/><rect x="8" y="8" width="128" height="88" rx="4" fill="%s"/>' % ("#ffffff" if l == "day" else "#141c38")


plots, boxes = [], {"back": ((0, 0, 1360, 700), back), "wing": ((0, 0, 320, 700), wing), "meter": ((0, 0, 144, 104), meter)}
for _j, _b in enumerate(PY):
    for _i, _a in enumerate(PX):
        _k = _j * 3 + _i
        boxes["house_%d" % _k], boxes["house_%d_off" % _k] = (BB, building(_k, True)), (BB, building(_k, False))
        _x, _y = I.p(_a + .1, _b + .05)
        _d = I.p(_a + 3.8, _b + 1.3)[1]
        _lx, _ly = I.p(_a + .45, _b + 4.45)
        plots.append({"label": {"x": round(_lx), "y": round(_ly) - 9},
                      "objects": [{"part": "house_%d" % _k, "off": "house_%d_off" % _k, "x": round(_x) - ORG[0], "y": round(_y) - ORG[1], "w": BB[2], "h": BB[3], "depth": round(_d)}],
                      "spots": [spot(I, _a + dx, _b + dy) for dx, dy in ((.1, 1.6), (2.1, 1.6), (2.1, 3.45))]})

SCENE = {
    "name": NAME, "title": "Daylight city 3D", "script": "daylight_city_3d_art.py", "blurb": "A 3D city block: a building per unit, a table per agent.",
    "theme": theme, "plots": plots, "preview_light": "day", "lamp": (1236, 58), "lamp_col": "#5a6470", "more": (40, 100), "free": False, "robot": "#ffc94d",
    "boxes": boxes,
    "style": lambda l: style(("#ffffff", "#22303c", "#22303c"), ("#22303c", "#ffffff"), ("#ffd166", "#22303c"), {"x": 1100, "y": 84},
                             board_meter(1194, 120, "#5a6b7c" if l == "day" else "#9fb4e0", "#16222e" if l == "day" else "#ffe28a", "#5a6b7c" if l == "day" else "#9fb4e0"), ("#ffffff", "#22303c", "#22303c")),
    "texts": lambda l: [{"id": "title", "source": "scene_title", "words": "{title}", "x": 40, "y": 30, "w": 440, "h": 40, "px": 32, "col": "#16324a" if l == "day" else "#ffffff", "align": "left"},
                        {"id": "subtitle", "source": "scene_title", "words": "every unit a building, every agent a table", "x": 42, "y": 72, "w": 420, "h": 18, "px": 14, "col": "#34566e" if l == "day" else "#c4d0f0", "align": "left"},
                        {"id": "legend", "source": "legend", "x": 40, "y": 672, "w": 560, "h": 18, "px": 12, "col": "#34566e" if l == "day" else "#c4d0f0", "align": "left"}],
    "meter": {"x": 1194, "y": 120, "label": "CITY METER"},
    "nofar": dict(walk(I, 1.2, 13.6, 12.2, 12), **{"lines": ["sweeping the street", "can I help you?", "beep, beep", "mind the robot", "what a clean city"]}),
    "legend": "building = unit, table = agent, cap colour = state, red light = something needs you",
    "artboard": agents(("GROUNDWORK", [(1, "working", "npm run verify"), (2, "idle", "idle, tea"), (3, "working", "builds the exe", 1)]), ("BURNMON", [(1, "needs_you", "merge or not?"), (3, "done", "report ready")]),
                       ("WEBSITE", [(2, "working", "cloud pull"), (3, "idle", "idle 1 h")]), ("SITEOFFICE", []), ("HOLDING", [(1, "working", "hub pass")])),
}

if __name__ == "__main__":
    sys.exit(run(os.path.join(SCENES, NAME), build(SCENE), png_x0=58))
