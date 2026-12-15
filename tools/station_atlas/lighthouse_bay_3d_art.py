#!/usr/bin/env python3
"""lighthouse_bay_3d_art.py: the scene lighthouse-bay-3d (title "Lighthouse bay 3D"), six islands in a bay.

After our own design drawing W2-Bay.svg (hub design source of 2026-12-07): an island with a house per unit, a small
sailing boat per agent, and the lighthouse whose light turns red when something needs you. By night an aurora.

  python -B lighthouse_bay_3d_art.py [--check | --png]
"""
import os
import sys

from iso_art import SCENES, Iso, artboard, board, board_meter, build, lin, n, person, rad, run, shade, style, texts

NAME = "lighthouse-bay-3d"
PAL = {
    "night": dict(sea0="#0c2a4a", sea1="#06162c", wave="#4f9ac8", wop=".3", sand="#a89468", grass="#2f6a50", rock="#3a4658", win="#ffdf8a", wall="#8d93ab", shallow="#1d6a84"),
    "day": dict(sea0="#4cc4e0", sea1="#1b86c0", wave="#ffffff", wop=".45", sand="#f3dea4", grass="#6cc768", rock="#8a97a6", win="#bfe9ff", wall="#fff8ec", shallow="#8fe6e4"),
}
ROOFS = ["#e2574c", "#f2a33c", "#4f86d8", "#9a6ad0", "#3fa88a", "#d8608f"]
# the middle of every island; the boats lie in front of it
MID = [(236, 226), (680, 190), (1096, 252), (236, 468), (680, 448), (1096, 486)]
BOATS = [(-118, 34), (2, 78), (122, 40)]
LIGHT = (458, 330)
for _l, _p in PAL.items():
    lin("lb-sea-" + _l, [(0, _p["sea0"], None), (1, _p["sea1"], None)])
rad("lb-beam", [(0, "#fff3b8", ".55"), (1, "#fff3b8", 0)])
lin("lb-aur", [(0, "#4fffc0", 0), (.5, "#4fffc0", ".28"), (1, "#8a6cff", 0)])


def place(S, T, l, pose):
    """A small boat: the hull, a mast with a sail behind the sailor and the near side of the hull in front."""
    k = 1 if l == "day" else .72
    hull, sail = shade(T["hull"], k), shade("#ffffff", k)
    deck = [(-.45, .8), (1.35, .8), (2.0, 1.22), (1.35, 1.66), (-.45, 1.66)]
    cx, cy = S.p(.7, 1.3)
    o = ['<ellipse cx="%s" cy="%s" rx="62" ry="25" fill="#ffffff" fill-opacity=".16"/><ellipse cx="%s" cy="%s" rx="54" ry="20" fill="#04203a" fill-opacity=".25"/>' % (n(cx), n(cy + 3), n(cx), n(cy + 2))]
    o += [S.poly([(a, b, 12) for a, b in deck], shade(hull, 1.25)), S.poly([(-.32, .9, 12), (1.25, .9, 12), (1.7, 1.22, 12), (1.25, 1.55, 12), (-.32, 1.55, 12)], shade("#9a6a40", k))]
    mx, my = S.p(1.22, 1.02, 12)
    o.append('<path d="M%s %sv-66" stroke="%s" stroke-width="3.4" stroke-linecap="round"/>' % (n(mx), n(my), shade("#7a5232", k)))
    if pose:
        o.append('<path d="M%s %sq26 24 24 50l-24 4z" fill="%s"/><path d="M%s %sl24 1" stroke="%s" stroke-width="5"/>' % (n(mx + 2), n(my - 64), sail, n(mx + 2), n(my - 22), hull))
        if pose in ("a", "b"):
            # the rod and its float
            o.append('<path d="M122 %dL150 %dq10 18 12 44" fill="none" stroke="#f4e2b8" stroke-width="1.8"/><circle cx="162" cy="%d" r="3" fill="#ff5a4d"/>' % ((66, 44, 90) if pose == "a" else (64, 38, 86)))
        if pose == "done":
            o.append('<path d="M112 92q10 -9 20 0q-10 9 -20 0zM132 92l7 -5v10z" fill="#8fd0ff"/>')
    else:
        o.append('<path d="M%s %sv-50" stroke="%s" stroke-width="7" stroke-linecap="round"/>' % (n(mx), n(my - 8), shade("#d9d2c2", k)))
    front = S.poly([(-.45, 1.66, 12), (1.35, 1.66, 12), (1.25, 1.6, 0), (-.35, 1.6, 0)], shade(hull, .92)) + S.poly([(1.35, 1.66, 12), (2.0, 1.22, 12), (1.8, 1.22, 0), (1.25, 1.6, 0)], shade(hull, .68))
    front += S.poly([(-.45, 1.66, 12), (1.35, 1.66, 12), (1.34, 1.655, 9), (-.44, 1.655, 9)], "#ffffff" if l == "day" else "#b4bccb")
    return "".join(o), front


def theme(l):
    return {"ink": "#14202c", "actor": person, "place": place, "hull": "#d8503f",
            "looks": [("#2f6fb0", "#3a2620", "#f0c29a"), ("#f2b33c", "#c2542f", "#f3c9a5"), ("#3c9a7a", "#1f1a1c", "#b9794e"), ("#e8e2d4", "#5a3420", "#dca27a"), ("#7c8796", "#d8d2c4", "#f0c6a4")]}


def blob(x, y, rx, ry, fill, extra=""):
    """A soft uneven shore round x, y: two curves over the top and two under it."""
    pts = [(-1, 0), (-1, -.72), (-.45, -1.05), (.1, -.98), (.62, -.92), (1.04, -.62), (1, .04), (.96, .68), (.5, 1.04), (-.06, 1), (-.6, .96), (-1.02, .66), (-1, 0)]
    q = ["%s %s" % (n(x + a * rx), n(y + b * ry)) for a, b in pts]
    return '<path d="M%sC%s %s %sC%s %s %sC%s %s %sC%s %s %sz" fill="%s" %s/>' % (*q, fill, extra)


def waves(w, m):
    return "".join("M%d %dq9 -5 18 0t18 0" % (k * 197 % w, 60 + k * 83 % 620) for k in range(m))


def back(l):
    c = PAL[l]
    o = ['<rect width="1360" height="700" fill="url(#lb-sea-%s)"/>' % l]
    o.append('<path d="%s" fill="none" stroke="%s" stroke-opacity="%s" stroke-width="2" stroke-linecap="round"/>' % (waves(1324, 70), c["wave"], c["wop"]))
    if l == "night":
        for x, w in ((60, 190), (330, 120), (860, 170), (1080, 120)):
            o.append('<path d="M%d 0q40 90 0 190h%dq40 -100 0 -190z" fill="url(#lb-aur)"/>' % (x, w))
    # the lighthouse on its rock, with two beams over the water
    lx, ly = LIGHT
    if l == "night":
        o += ['<path d="M%d %dL%d %dL%d %dz" fill="url(#lb-beam)"/>' % (lx, ly - 136, lx + s * 420, ly - 230, lx + s * 420, ly - 100) for s in (1, -1)]
    o += [blob(lx, ly, 62, 26, c["shallow"], 'fill-opacity=".5"'), blob(lx, ly + 2, 50, 20, shade(c["rock"], .65)), blob(lx, ly - 8, 46, 17, c["rock"])]
    o.append('<path d="M%d %dl7 -96h28l7 96a21 9 0 0 1 -42 0z" fill="%s"/>' % (lx - 21, ly - 12, shade("#ffffff", 1 if l == "day" else .78)))
    for q in (0, 1, 2):
        y0, w0, w1 = ly - 26 - 32 * q, 20 - 2.3 * q, 18.8 - 2.3 * q
        o.append('<path d="M%s %sL%s %sa%s 6 0 0 0 %s 0L%s %sa%s 7 0 0 1 %s 0z" fill="#e0483c"/>' % (n(lx - w0), n(y0), n(lx - w1), n(y0 - 15), n(w1), n(2 * w1), n(lx + w0), n(y0), n(w0), n(-2 * w0)))
    o.append('<path d="M%d %dl-1 -96h8l7 96z" fill="#000000" fill-opacity=".16"/>' % (lx + 7, ly - 10))
    o.append('<ellipse cx="%d" cy="%d" rx="22" ry="8" fill="#2c3646"/><ellipse cx="%d" cy="%d" rx="22" ry="8" fill="#465468"/>' % (lx, ly - 105, lx, ly - 109))
    return "".join(o)


ORG = (150, 150)
IB = (0, 0, 300, 220)


def island(k, lit):
    def draw(l):
        c, (ox, oy) = PAL[l], ORG
        h, roof = Iso(ox - 42, oy - 46), shade(ROOFS[k], 1 if l == "day" else .68)
        o = [blob(ox, oy + 6, 138, 52, c["shallow"], 'fill-opacity=".55"'), blob(ox, oy + 6, 122, 43, shade(c["sand"], .72)), blob(ox, oy, 122, 42, c["sand"]), blob(ox - 3, oy - 7, 100, 31, shade(c["grass"], .8)), blob(ox - 3, oy - 11, 99, 30, c["grass"])]
        win = c["win"] if lit else "#4a5568"
        # the house: walls, a pitched roof along x and a chimney
        o += [h.shadow(-.1, -.05, 2.3, 1.6), h.box(0, 0, 1.9, 1.2, 30, c["wall"])]
        o += [h.left(.2, 1.205, .36, 10, 13, win), h.left(1.34, 1.205, .36, 10, 13, win), h.left(.78, 1.205, .34, 0, 21, shade(roof, .7)), h.right(1.905, .4, .4, 10, 13, shade(win, .88))]
        o += [h.poly([(1.9, 0, 30), (1.9, 1.2, 30), (1.9, .6, 54)], shade(c["wall"], .68)), h.poly([(-.12, -.1, 28), (2.02, -.1, 28), (2.02, .6, 56), (-.12, .6, 56)], shade(roof, .75)),
              h.box(.35, .3, .24, .24, 22, shade(c["rock"], 1.1), 46), h.poly([(-.12, 1.36, 26), (2.02, 1.36, 26), (2.02, .6, 56), (-.12, .6, 56)], roof)]
        if lit:
            a, b = h.p(.47, .42, 72)
            o.append('<g fill="#ffffff" fill-opacity="%s"><circle cx="%s" cy="%s" r="5"/><circle cx="%s" cy="%s" r="7"/><circle cx="%s" cy="%s" r="8.5"/></g>' % (".6" if l == "day" else ".25", n(a + 1), n(b - 4), n(a + 8), n(b - 13), n(a + 18), n(b - 23)))
        t = Iso(ox, oy)
        leaf = "#3fa65a" if l == "day" else "#245c48"
        o += [t.tree(-1.75, .45, .95, None, leaf), t.tree(-1.2, .95, .7, None, leaf), t.tree(1.6, -.55, 1.05, None, leaf), t.tree(1.95, .1, .7, None, leaf)]
        # a jetty to the boats
        o.append(t.box(.75, 1.15, .4, 1.25, 4, shade("#b98a5a", 1 if l == "day" else .6), 2))
        return "".join(o)
    return draw


def wing(l):
    c = PAL[l]
    return '<rect width="320" height="700" fill="url(#lb-sea-%s)"/><path d="%s" fill="none" stroke="%s" stroke-opacity="%s" stroke-width="2" stroke-linecap="round"/>' % (l, waves(284, 16), c["wave"], c["wop"])


boxes = {"back": ((0, 0, 1360, 700), back), "wing": ((0, 0, 320, 700), wing), "meter": ((0, 0, 144, 104), board({"day": "#d8503f", "night": "#8a3a38"}, {"day": "#ffffff", "night": "#0a1c34"}))}
plots = []
for _k, (_a, _b) in enumerate(MID):
    boxes["isle_%d" % _k], boxes["isle_%d_off" % _k] = (IB, island(_k, True)), (IB, island(_k, False))
    plots.append({"label": {"x": _a, "y": _b + 92}, "spots": [{"x": _a + dx, "y": _b + dy + 18} for dx, dy in BOATS],
                  "objects": [{"part": "isle_%d" % _k, "off": "isle_%d_off" % _k, "x": _a - ORG[0], "y": _b - ORG[1], "w": IB[2], "h": IB[3], "depth": _b}]})

SCENE = {
    "name": NAME, "title": "Lighthouse bay 3D", "script": "lighthouse_bay_3d_art.py", "blurb": "A 3D bay: an island per unit, a sailing boat per agent.",
    "theme": theme, "preview_light": "day", "lamp": (LIGHT[0] - 30, LIGHT[1] - 170), "lamp_col": "#465468", "more": (1194, 142), "robot": "#ffc94d", "free": False,
    "robot_under": '<ellipse cx="126" cy="74" rx="46" ry="9" fill="#ffffff" fill-opacity=".25"/>',
    "robot_over": '<path d="M84 60h84l-12 18h-60z" fill="#2f8fd0"/><path d="M84 60h84l-3 5h-78z" fill="#ffffff"/>',
    "plots": plots, "boxes": boxes,
    "style": lambda l: style(("#ffffff", "#14304a", "#14304a"), ("#12304a", "#ffffff"), ("#ffd166", "#14304a"), {"x": LIGHT[0] - 62, "y": LIGHT[1] + 24},
                             board_meter(1194, 30, "#5a7c98" if l == "day" else "#8fd0f0", "#14304a" if l == "day" else "#ffffff", "#5a7c98" if l == "day" else "#8fd0f0"), ("#ffffff", "#14304a", "#14304a")),
    "texts": texts("every unit an island, every agent a boat", {"day": "#0c3a5a", "night": "#d8f4ff"}, {"day": "#0f4a70", "night": "#9fc8e0"}),
    "meter": {"x": 1194, "y": 30, "label": "BAY METER"},
    "nofar": {"y": 594, "x0": 330, "x1": 810, "step": 40, "lines": ["mopping the sea", "can I help you?", "beep, ahoy", "so much water", "man over bot?"]},
    "legend": "island = unit, boat = agent, cap colour = state, red lighthouse = something needs you", "artboard": artboard(),
}

if __name__ == "__main__":
    sys.exit(run(os.path.join(SCENES, NAME), build(SCENE), png_x0=58))
