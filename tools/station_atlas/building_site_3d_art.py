#!/usr/bin/env python3
"""building_site_3d_art.py: the scene building-site-3d (title "Building site 3D"), six buildings going up.

Own drawing on the toolkit of iso_art.py: a building with its scaffold per unit, builders at work tables in front of
it. A unit with agents has its floors up, a unit with none is a foundation with bars. A tower crane stands behind.

  python -B building_site_3d_art.py [--check | --png]
"""
import os
import sys

from iso_art import SCENES, Iso, artboard, board, board_meter, build, builder, cap_hard, grid_plots, house, lin, n, run, shade, sky, style, texts, walk

NAME = "building-site-3d"
X, Y = 14.6, 13.4
I = Iso(652, 116)
PAL = {
    "day": dict(sky0="#ffd9a0", sky1="#fff3dc", ground="#d9b27c", dark="#c79c64", side="#9a6f42", road="#8f8a86", conc="#d4d3cf", steel="#f2a93b", win="#a8dcf4", pad="#c2beb6", brick="#c8674a"),
    "night": dict(sky0="#1d1a3c", sky1="#4a3560", ground="#6e5848", dark="#5f4a3c", side="#3f2f28", road="#3f3d48", conc="#85858f", steel="#c98530", win="#ffd98a", pad="#5e5b64", brick="#7e4634"),
}
COLS = ["#e8694a", "#4f9fe0", "#5cb87a", "#f0b23c", "#9a78dc", "#3fb8b0"]
FLOORS = [4, 5, 3, 2, 2, 2]
PX, PY = [.6, 5.4, 10.2], [.5, 7.1]
for _l, _p in PAL.items():
    lin("bs3-sky-" + _l, [(0, _p["sky0"], None), (1, _p["sky1"], None)])


def place(S, T, l, pose):
    """A work table on trestles with plans and tools; the builder stands at it."""
    k = 1 if l == "day" else .72
    wood = shade("#d9a05a", k)
    o = [S.shadow(-.05, -.02, 1.85, .95), S.shadow(.2, 1.0, .7, .5)]
    for x in (.15, 1.3):
        o += [S.box(x, .1, .1, .1, 24, shade(wood, .7)), S.box(x, .6, .1, .1, 24, shade(wood, .7)), S.box(x, .1, .1, .6, 4, shade(wood, .8), 12)]
    o.append(S.box(0, 0, 1.7, .8, 5, wood, 24))
    if pose:
        o += [S.flat(.55, .14, .8, .52, "#2f78c4", 29.4), S.flat(.62, .2, .66, .4, "#4b93dc", 29.6), S.poly([(.7, .28, 29.8), (1.0, .28, 29.8), (1.0, .5, 29.8), (.7, .5, 29.8)], "none", 'stroke="#ffffff" stroke-width="1.3"')]
        o += [S.box(1.42, .12, .2, .5, 5, "#e0483c", 29), S.box(.1, .15, .3, .22, 9, "#f2c04a", 29)]
    else:
        o += [S.box(.3, .16, 1.1, .16, 5, shade(wood, .9), 29), S.box(.4, .4, 1.0, .16, 5, shade(wood, 1.05), 29)]
    if pose in ("a", "b"):
        # the hammer, up and down
        y = 44 if pose == "a" else 54
        o.append('<path d="M124 %dl6 -15" stroke="#8a5a34" stroke-width="3.4" stroke-linecap="round"/><path d="M122 %dl15 6l-3 7l-15 -6z" fill="#8c96a4"/>' % (y + 20, y - 4))
    if pose == "done":
        o.append(S.box(.75, .25, .42, .36, 11, "#e8694a", 30))
    if pose:
        # the legs, behind the vest
        o.append('<path d="M89 84v15M101 84v15" stroke="#34507c" stroke-width="8" stroke-linecap="round"/><path d="M86 102h8M98 102h8" stroke="#5a3a24" stroke-width="5" stroke-linecap="round"/>')
    return "".join(o), ""


def theme(l):
    return {"ink": "#22262e", "actor": builder, "place": place,
            "looks": [("#f08a2c", "#3a2620", "#f0c29a"), ("#f2b81f", "#c2542f", "#f3c9a5"), ("#f08a2c", "#1f1a1c", "#b9794e"), ("#8ac43c", "#5a3420", "#dca27a"), ("#f2b81f", "#d8d2c4", "#f0c6a4")]}


def back(l):
    c = PAL[l]
    o = ['<rect width="1360" height="700" fill="url(#bs3-sky-%s)"/>' % l]
    if l == "day":
        o.append('<circle cx="300" cy="190" r="40" fill="#ffffff" fill-opacity=".85"/><circle cx="300" cy="190" r="58" fill="#ffffff" fill-opacity=".3"/>')
    else:
        o.append('<path d="%s" stroke="#ffffff" stroke-opacity=".8" stroke-width="2" stroke-linecap="round"/><path d="M304 150a34 34 0 1 0 30 48a30 30 0 0 1 -30 -48z" fill="#fff3c8"/>' % "".join("M%d %dh.1" % (37 * k * k % 1360, 53 * k % 360) for k in range(1, 46)))
    o += [I.left(0, Y, X, -22, 22, c["side"]), I.right(X, 0, Y, -22, 22, shade(c["side"], .75)), I.left(0, Y, X, -9, 9, shade(c["ground"], .8)), I.right(X, 0, Y, -9, 9, shade(c["ground"], .65)), I.flat(0, 0, X, Y, c["ground"])]
    o += [I.disc(a, b, r, c["dark"]) for a, b, r in ((4.9, 1.6, .32), (9.7, 3.4, .36), (4.9, 9.2, .34), (9.7, 8.0, .3), (.35, 12.6, .3), (14.1, 12.4, .34))]
    o.append(I.flat(0, 6.2, X, .66, c["road"]))
    o += [I.flat(.3 + .9 * k, 6.49, .4, .08, "#f6efdc") for k in range(16)]
    for b in PY:
        for a in PX:
            o += [I.flat(a - .2, b - .12, 4.25, 5.65, shade(c["pad"], .85)), I.flat(a - .1, b - .02, 4.05, 5.45, c["pad"])]
            o += [I.flat(a - .1 + 1.35 * q, b + 1.7, .03, 3.73, shade(c["pad"], .88)) for q in (1, 2)] + [I.flat(a - .1, b + 1.7 + 1.05 * q, 4.05, .03, shade(c["pad"], .88)) for q in (1, 2, 3)]
    # striped barriers along the front edge
    for k in range(7):
        x = .6 + 2.05 * k
        o += [I.box(x + .1, 13.2, .08, .08, 8, "#6a6f78"), I.box(x + .9, 13.2, .08, .08, 8, "#6a6f78"), I.box(x, 13.2, 1.1, .08, 5, "#f4f0e8", 8)] + [I.left(x + .12 + .36 * q, 13.285, .18, 8, 5, "#e0483c") for q in range(3)]
    return "".join(o)


ORG = (70, 222)
HB = (0, 0, 250, 320)


def beside(B, k, c, l):
    """What lies beside a building: a container, a mixer or a pile of pipes."""
    if k % 3 == 0:
        col = "#3f7fc0" if l == "day" else "#2a527e"
        return B.box(3.05, .1, .75, 1.2, 26, col) + B.left(3.12, 1.305, .6, 3, 19, shade(col, 1.25))
    if k % 3 == 1:
        x, y = B.p(3.4, .75)
        return (B.disc(3.4, .8, .36, "#000000", 0, 'fill-opacity=".22"') + '<path d="M%s %sl-8 18M%s %sl8 18" stroke="#4a505a" stroke-width="4" stroke-linecap="round"/><ellipse cx="%s" cy="%s" rx="17" ry="15" fill="#f2a93b"/>' % (n(x - 4), n(y - 16), n(x + 4), n(y - 16), n(x - 2), n(y - 24))
                + '<path d="M%s %sl15 -9l5 15l-13 8z" fill="#c9832a"/><ellipse cx="%s" cy="%s" rx="5" ry="8.5" fill="#5a3f22"/>' % (n(x + 4), n(y - 33), n(x + 21), n(y - 34)))
    return "".join([B.box(3.0, .25 + .27 * q, .8, .22, 8, "#8c96a4") for q in range(3)] + [B.box(3.0, .39 + .27 * q, .8, .22, 8, "#a4aeba", 8) for q in range(2)])


def building(k, lit):
    def draw(l):
        c, col = PAL[l], shade(COLS[k], 1 if l == "day" else .66)
        B = Iso(*ORG)
        w, d, fh = 2.7, 1.25, 25
        o = [B.shadow(-.05, -.05, 3.2, 1.6), B.box(-.05, -.05, w + .1, d + .1, 6, c["conc"])]
        posts = [(x, y) for y in (.05, d - .17) for x in (.05, w / 2 - .06, w - .17)]
        if not lit:
            # a foundation: short columns with bars, and a stack of blocks
            for x, y in posts:
                a, b = B.p(x + .06, y + .06, 18)
                o.append(B.box(x, y, .12, .12, 12, c["conc"], 6) + '<path d="M%s %sv-11M%s %sv-9M%s %sv-10" stroke="#9a5a3c" stroke-width="1.6"/>' % (n(a - 2.5), n(b), n(a), n(b + 1), n(a + 2.5), n(b)))
            o += [B.box(3.0, .3 + .42 * q, .5, .36, 10, c["brick"]) for q in range(2)] + [B.box(3.0, .5, .5, .36, 10, shade(c["brick"], 1.12), 10)]
            return "".join(o)
        top = FLOORS[k]
        for f in range(top):
            z = 6 + f * fh
            if f == top - 1:
                # the floor in work: columns and a half wall, open to the sky
                o += [B.box(x, y, .12, .12, fh - 5, c["conc"], z) for x, y in posts[:3]] + [B.box(.1, .3, 1.1, .12, 11, c["brick"], z)] + [B.box(x, y, .12, .12, fh - 5, c["conc"], z) for x, y in posts[3:]]
                continue
            o.append(B.box(.04, .04, w - .08, d - .08, fh - 5, col, z))
            o += [B.left(.2 + .64 * q, d - .035, .4, z + 4, 12, c["win"] if (q + f + k) % 4 else shade(c["win"], .6)) for q in range(4)]
            o += [B.right(w - .035, .18 + .52 * q, .34, z + 4, 12, shade(c["win"], .86)) for q in range(2)]
            o.append(B.box(-.04, -.04, w + .08, d + .08, 5, c["conc"], z + fh - 5))
        # the scaffold on the near side: boards, standards and braces
        h = 10 + top * fh
        o += [B.box(-.1, d + .06, w + .2, .2, 2.5, shade("#c98f4e", 1 if l == "day" else .65), 4 + f * fh) for f in range(1, top)]
        pts = [B.p(-.1 + (w + .2) * q / 3, d + .24) for q in range(4)]
        o.append('<path d="%s" stroke="%s" stroke-width="2.4" stroke-linecap="round"/>' % ("".join("M%s %sv%s" % (n(a), n(b), n(-h)) for a, b in pts), c["steel"]))
        a, b = pts[0], pts[1]
        o.append('<path d="%s" stroke="%s" stroke-width="1.5"/>' % ("".join("M%s %sL%s %s" % (n(a[0]), n(a[1] - 6 - fh * f), n(b[0]), n(b[1] - 4 - fh * (f + 1))) for f in range(top - 1)), c["steel"]))
        o.append(beside(B, k, c, l))
        return "".join(o)
    return draw


# the crane is drawn at 420 by 330 and shown at CK of that
CK = .68
CB = (0, 0, 286, 224)


def crane(l):
    """The tower crane: a lattice mast, the arm with its counterweight, a cable and a beam."""
    s = PAL[l]["steel"]
    d = shade(s, .72)
    o = ['<path d="M128 322h44l-6 -14h-32z" fill="#8c8c92"/><path d="M142 310V70M158 310V70" stroke="%s" stroke-width="4"/>' % s]
    o.append('<path d="%s" fill="none" stroke="%s" stroke-width="2"/>' % ("".join("M142 %dL158 %dL142 %d" % (310 - 24 * k, 298 - 24 * k, 286 - 24 * k) for k in range(10)), d))
    lattice = "".join("M%s %sL%s %sL%s %s" % (n(40 + 20 * k), n(44 + 4.667 * k), n(50 + 20 * k), n(60.3 + 4.667 * k), n(60 + 20 * k), n(48.7 + 4.667 * k)) for k in range(18))
    o.append('<path d="M40 44L400 128M40 58L400 142" stroke="%s" stroke-width="4"/><path d="%s" fill="none" stroke="%s" stroke-width="1.8"/>' % (s, lattice, d))
    o.append('<path d="M150 66V18M150 18L60 49M150 18L330 112" stroke="%s" stroke-width="2.6" fill="none"/>' % d)
    o.append('<path d="M36 52h30v30h-30z" fill="#8c8c92"/><path d="M160 76h26v26h-26z" fill="%s"/><path d="M165 81h16v10h-16z" fill="#bfe9ff"/>' % s)
    o.append('<path d="M330 126V156M330 156L306 170M330 156L354 182" stroke="#4a505a" stroke-width="2"/><path d="M302 166L360 180v9L302 175z" fill="#d8503f"/>')
    return '<g transform="scale(%s)">%s</g>' % (CK, "".join(o))


boxes = {"back": ((0, 0, 1360, 700), back), "wing": ((0, 0, 320, 700), sky("bs3-sky")), "meter": ((0, 0, 144, 104), board({"day": "#3a3f48", "night": "#3a3f48"}, {"day": "#fff8ea", "night": "#1c1a2c"})), "crane": (CB, crane)}
for _k in range(6):
    boxes["house_%d" % _k], boxes["house_%d_off" % _k] = (HB, building(_k, True)), (HB, building(_k, False))
plots = grid_plots(I, PX, PY, ((.1, 2.7), (2.1, 2.7), (2.1, 4.15)), (.5, 4.95), lambda k, a, b: [house(I, "house_%d" % k, a + .1, b + .05, 3.8, 1.4, ORG, HB)])
# the crane stands at the back corner, behind the first two buildings
_x, _y = I.p(4.75, .1)
plots[0]["objects"].insert(0, {"part": "crane", "x": round(_x - 150 * CK), "y": round(_y - 314 * CK), "w": CB[2], "h": CB[3], "depth": 0})

SCENE = {
    "name": NAME, "title": "Building site 3D", "script": "building_site_3d_art.py", "blurb": "A 3D building site: a building per unit, a builder per agent.",
    "theme": theme, "cap": cap_hard, "preview_light": "day", "lamp": (1236, 58), "lamp_col": "#5a606a", "more": (40, 100), "robot": "#3fb8b0", "free": False,
    "plots": plots, "boxes": boxes,
    "style": lambda l: style(("#fffdf6", "#2a2e36", "#2a2e36"), ("#2a2e36", "#ffe9b8"), ("#f2a93b", "#2a2e36"), {"x": 1100, "y": 84},
                             board_meter(1194, 120, "#8a6a3c" if l == "day" else "#f2c04a", "#2a2e36" if l == "day" else "#ffffff", "#8a6a3c" if l == "day" else "#f2c04a"), ("#fffdf6", "#2a2e36", "#2a2e36")),
    "texts": texts("every unit a building, every agent a builder", {"day": "#4a3018", "night": "#ffe9b8"}, {"day": "#7a5630", "night": "#d4b8c8"}),
    "meter": {"x": 1194, "y": 120, "label": "SITE METER"},
    "nofar": dict(walk(I, 1.2, 13.6, 12.75, 12), **{"lines": ["who left this here?", "can I help you?", "hard hat area", "beep, beep", "dust, my old friend"]}),
    "legend": "building = unit, builder = agent, hard hat = state, red light = something needs you", "artboard": artboard(),
}

if __name__ == "__main__":
    sys.exit(run(os.path.join(SCENES, NAME), build(SCENE), png_x0=58))
