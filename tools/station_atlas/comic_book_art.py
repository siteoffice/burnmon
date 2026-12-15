#!/usr/bin/env python3
"""comic_book_art.py: the parts of the scene comic-book, drawn by script (one look, a comic page).

A port of the shapes of the design drawing ComicBook.svg (hub design source, our own drawing, run WA), brought
to the stage engine as the plan C:\\ZND\\10_holding\\04_assets\\2026-12-14_world-views-1_plan.md says: a panel
per unit (three paints by floor place), a robot per agent (the hard hat is the state colour, a mask), the red
burst as the needs-you lamp, a yellow panel for the meter. Two sets: parts/day (cream page) and parts/night
(deep blue page, cream ink line), same names, same boxes, only the paint changes. No part holds a text
element: the banner words, the caption and every other word are live text of the engine. Mask parts draw
white only. Halftone dots are zero-length strokes with round caps (no pattern element). Shared helpers come from
cat_cafe_art.py. Standard library only.

  python -B comic_book_art.py            write every file (parts, stage.json, scene.json, preview.svg)
  python -B comic_book_art.py --check    exit 1 when a file on disk differs from the script
  python -B comic_book_art.py --png      also draw preview.png (1280 by 720) with PyMuPDF, when it is installed
"""
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from cat_cafe_art import (FIGB, FLOORB, FRAMEB, GLOWB, GLOWNB, HUTB, NOFARB, SCENES, ST, W, at, base_stage, demo_cast,  # noqa: E402
                          dumps, lin, maskgrad, parts_rows, rad, run, scene_json, svg)

NAME = "comic-book"
OUT = os.path.join(SCENES, NAME)
PAL = {
    "day": dict(page="#efe3c8", ink="#16161a", rink="#16161a", banner="#f2643d", yellow="#ffd23f", paper="#fff8e6", dot=".16",
                green="#cfe8c0", blue="#6ac0e0", cream="#fff3d0", peach="#ffe3c8", dashed="#fffaf0", beam="#16161a",
                sky=[(0, "#3a4aa0", None), (".55", "#b05a8a", None), (1, "#ff9a4d", None)], moon="#fff3d6", city="#16161a", win="#ffd23f",
                body="#fff8e6", blue_robot="#4ab0d8", burst_off="#c8ccd6", bib="#f2643d", hut_wall="#fff8e6", hut_win="#6ac0e0", f=1.0),
    "night": dict(page="#1b2236", ink="#efe3c8", rink="#0d1220", banner="#b8452a", yellow="#c9962a", paper="#2a3350", dot=".12",
                  green="#2d4a3a", blue="#1f4a6a", cream="#5a4a36", peach="#5a3f36", dashed="#232b45", beam="#0d1220",
                  sky=[(0, "#0e1330", None), (".55", "#2a2058", None), (1, "#6a3a60", None)], moon="#efe3c8", city="#07091a", win="#ffd23f",
                  body="#c9bfa8", blue_robot="#2f7f9e", burst_off="#4a5068", bib="#b8452a", hut_wall="#c9bfa8", hut_win="#2f6f8a", f=1.0),
}
LAMPB = (1064, 92, 192, 154)
BOX = {
    "back": (0, 0, 1360, 700), "wing": (0, 0, 320, 700), "floor": FLOORB, "floor_ground": FLOORB, "floor_blue": FLOORB, "floor_cream": FLOORB,
    "frame": FRAMEB, "roof": (504, 456, 578, 22), "hut": HUTB,
    "fig_work": FIGB, "fig_work_a": FIGB, "fig_work_b": FIGB, "fig_needs": FIGB, "fig_done": FIGB, "fig_idle": FIGB, "fig_empty": FIGB,
    "mask_hat": FIGB, "mask_flag": FIGB, "mask_tick": FIGB, "glow_pool": GLOWB, "mask_glow_needs": GLOWNB,
    "lamp_off": LAMPB, "lamp_on": LAMPB, "mask_lamp_glow": (1056, 70, 282, 250), "mask_lamp_bulb": LAMPB,
    "meter": (1076, 318, 258, 268), "nofar_a": NOFARB, "nofar_b": NOFARB,
}
MASKS = ["mask_hat", "mask_flag", "mask_tick", "mask_glow_needs", "mask_lamp_glow", "mask_lamp_bulb"]
for _l in ("day", "night"):
    lin("k-dusk-" + _l[0], PAL[_l]["sky"])
rad("k-pool", [(0, "#ffd23f", ".35"), (1, "#ffd23f", 0)])
BURST = ("M1250 170 L1216 181 L1238 206 L1201 201 L1205 232 L1175 212.5 L1160 242 L1145 212.5 L1115 232 L1119 201 L1082 206 L1104 181 "
         "L1070 170 L1104 159 L1082 134 L1119 139 L1115 108 L1145 127.5 L1160 98 L1175 127.5 L1205 108 L1201 139 L1238 134 L1216 159 z")


def dots(x, y, w, h, c, step=10):
    """Halftone: a zero-length stroke with a round cap is a dot, so one path of m steps holds the whole screen."""
    n, m = int((w - step // 2) // step), int((h - step // 2) // step)
    d = "M%s %sh0" % (x + step // 2 + 1, y + step // 2 + 1)
    for r in range(m):
        if r:
            d += "m-%s %sh0" % ((n - 1) * step, step)
        d += "m%s 0h0" % step * (n - 1)
    return '<path d="%s" stroke="%s" stroke-opacity="%s" stroke-width="3.4" stroke-linecap="round" fill="none"/>' % (d, c["ink"], c["dot"])


def panel(x, y, w, h, fill, c, sw=5):
    return '<rect x="%s" y="%s" width="%s" height="%s" fill="%s" stroke="%s" stroke-width="%s" stroke-linejoin="round"/>%s' % (x, y, w, h, fill, c["ink"], sw, dots(x, y, w, h, c))


def p_back(l):
    c = PAL[l]
    i = c["ink"]
    o = ['<rect width="1360" height="700" fill="%s"/>' % c["page"],
         '<rect x="34" y="20" width="1300" height="46" fill="%s"/><rect x="28" y="14" width="1300" height="46" fill="%s" stroke="%s" stroke-width="5"/>' % (i, c["banner"], i),
         '<path d="M28 80 H490 L478 470 H28 z" fill="url(#k-dusk-%s)" stroke="%s" stroke-width="5" stroke-linejoin="round"/>' % (l[0], i),
         '<circle cx="330" cy="200" r="58" fill="%s" opacity=".9"/>' % c["moon"],
         '<path d="M30 468 V380 h50 v-30 h40 v40 h30 v-90 h70 v120 h40 v-60 h50 v40 h60 v-110 h60 v150 h30 V468 z" fill="%s"/>' % c["city"],
         '<g fill="%s"><rect x="164" y="316" width="8" height="10"/><rect x="180" y="316" width="8" height="10"/><rect x="164" y="340" width="8" height="10"/><rect x="196" y="364" width="8" height="10"/>'
         '<rect x="384" y="296" width="8" height="10"/><rect x="400" y="320" width="8" height="10"/><rect x="384" y="368" width="8" height="10"/><rect x="290" y="372" width="8" height="10"/><rect x="58" y="398" width="8" height="10"/></g>' % c["win"],
         dots(28, 80, 462, 390, c),
         '<rect x="44" y="94" width="270" height="30" fill="%s" stroke="%s" stroke-width="4"/>' % (c["yellow"], i),
         panel(1080, 80, 250, 226, c["yellow"], c),
         '<path d="M28 600 H1330" stroke="%s" stroke-width="4"/>' % i]
    return "".join(o)


def p_wing(l):
    c = PAL[l]
    return '<rect width="320" height="700" fill="%s"/><path d="M0 600 H320" stroke="%s" stroke-width="4"/>' % (c["page"], c["ink"])


def room(l, fill, ground=False):
    c = PAL[l]
    i = c["ink"]
    beam = '<rect x="500" y="582" width="560" height="18" fill="%s" stroke="%s" stroke-width="4"/>' % (c["beam"], i) if ground else \
        '<rect x="506" y="582" width="548" height="18" fill="%s" stroke="%s" stroke-width="4"/>' % (c["beam"], i)
    return panel(520, 476, 520, 106, c[fill], c) + beam


def p_floor_ground(l):
    return room(l, "green", True)


def p_floor_blue(l):
    return room(l, "blue")


def p_floor_cream(l):
    return room(l, "cream")


def p_floor(l):
    return room(l, "peach")


def p_frame(l):
    c = PAL[l]
    return '<rect x="524" y="480" width="512" height="102" fill="%s" stroke="%s" stroke-width="4" stroke-dasharray="14 8"/>' % (c["dashed"], c["ink"])


def p_roof(l):
    c = PAL[l]
    return '<rect x="506" y="458" width="548" height="18" fill="%s" stroke="%s" stroke-width="4"/>' % (c["beam"], c["ink"])


def p_hut(l):
    c = PAL[l]
    return ('<g stroke="%s" stroke-width="5" stroke-linejoin="round"><path d="M320 532 L378 494 L436 532 z" fill="%s"/><rect x="330" y="530" width="96" height="68" fill="%s"/>'
            '<rect x="340" y="544" width="34" height="28" fill="%s"/><rect x="386" y="548" width="30" height="50" fill="%s"/></g>' % (c["ink"], c["banner"], c["hut_wall"], c["hut_win"], c["rink"]))


# ---------------------------------------------------------------- the robot: one figure part per pose
def robot(l, body_col=None, eyes="dots", extra=""):
    c = PAL[l]
    r = c["rink"]
    b = body_col or c["body"]
    e = ('<circle cx="-5" cy="-54.5" r="2.6" fill="#3fb8e8" stroke="none"/><circle cx="5" cy="-54.5" r="2.6" fill="#3fb8e8" stroke="none"/>' if eyes == "dots"
         else '<path d="M-8 -54.5 h5 M3 -54.5 h5" stroke="#3fb8e8" stroke-width="2" fill="none"/>')
    return ('<g stroke="%s" stroke-width="3" stroke-linejoin="round" stroke-linecap="round"><rect x="-13" y="-10" width="10" height="10" rx="2" fill="%s"/><rect x="3" y="-10" width="10" height="10" rx="2" fill="%s"/>'
            '<rect x="-15" y="-42" width="30" height="34" rx="6" fill="%s"/><path d="M-15 -40 h30 l-4 9 h-22 z" fill="%s"/><rect x="-16" y="-66" width="32" height="25" rx="7" fill="%s"/>'
            '<rect x="-11" y="-60" width="22" height="11" rx="5" fill="%s"/>%s<path d="M-17 -66 a17 13 0 0 1 34 0 z" fill="none"/><rect x="-21" y="-68" width="42" height="6" rx="3" fill="none"/>%s</g>'
            % (r, r, r, b, c["bib"], b, r, e, extra))


def arm(x1, y1, x2, y2, l):
    return '<path d="M%s %s L%s %s" stroke="%s" stroke-width="7" fill="none"/>' % (x1, y1, x2, y2, PAL[l]["rink"])


def p_fig_work(l):
    r = PAL[l]["rink"]
    return robot(l, extra='<rect x="5" y="-36" width="24" height="17" rx="3" fill="%s"/><rect x="8.5" y="-32.5" width="17" height="10" rx="1.5" fill="#5ef0cf" stroke="none"/>' % r)


def hammer(l, fr):
    c = PAL[l]
    if fr == 0:
        return arm(14, -32, 30, -52, l) + '<path d="M30 -52 L40 -34" stroke="%s" stroke-width="4" fill="none"/><rect x="33" y="-62" width="18" height="11" rx="2" fill="#9aa0a8"/>' % c["rink"]
    return (arm(14, -30, 36, -39, l) + '<path d="M36 -39 L48 -22" stroke="%s" stroke-width="4" fill="none"/><rect x="42" y="-28" width="18" height="11" rx="2" fill="#9aa0a8"/>' % c["rink"] +
            '<path d="M56 -14 l8 -10 M58 -10 l10 0 M56 -6 l8 8" stroke="%s" stroke-width="3" fill="none"/>' % c["banner"])


def p_fig_work_a(l):
    return robot(l, PAL[l]["blue_robot"], extra=hammer(l, 0))


def p_fig_work_b(l):
    return robot(l, PAL[l]["blue_robot"], extra=hammer(l, 1))


def p_fig_needs(l):
    return robot(l, extra=arm(14, -32, 28, -40, l) + '<path d="M30 -24 V-66" fill="none"/><path d="M30 -66 h24 l-7 9 l7 9 h-24 z" fill="none"/>')


def p_fig_done(l):
    return robot(l, extra=arm(14, -34, 25, -46, l) + '<circle cx="34" cy="-52" r="10" fill="none"/><path d="M29 -52 l4 4 l7 -8" fill="none" stroke="#ffffff"/>')


def p_fig_idle(l):
    c = PAL[l]
    return robot(l, c["blue_robot"], eyes="shut", extra='<rect x="15" y="-34" width="13" height="13" rx="3" fill="#ffffff"/><path d="M19 -40 q4 -6 0 -12 M26 -40 q4 -6 0 -12" fill="none" stroke-width="2"/>')


def p_fig_empty(l):
    c = PAL[l]
    return ('<g stroke="%s" stroke-width="3" stroke-linejoin="round"><rect x="-19" y="-26" width="38" height="26" rx="3" fill="%s"/><path d="M-19 -13 h38" fill="none"/>'
            '<rect x="-8" y="-20" width="16" height="5" fill="%s" stroke="none"/></g>' % (c["rink"], c["yellow"], c["rink"]))


def p_mask_hat(l):
    return '<path d="M-17 -66 a17 13 0 0 1 34 0 z" fill="%s"/><rect x="-21" y="-68" width="42" height="6" rx="3" fill="%s"/>' % (W, W)


def p_mask_flag(l):
    return '<path d="M30 -66 h24 l-7 9 l7 9 h-24 z" fill="%s"/>' % W


def p_mask_tick(l):
    return ('<path fill-rule="evenodd" d="M24 -52 a10 10 0 1 0 20 0 a10 10 0 1 0 -20 0 Z M28.5 -51.5 L30.25 -53.25 L32.75 -50.75 L37.75 -56 L39.5 -54.25 L32.75 -47.25 Z" fill="%s"/>' % W)


def p_glow_pool(l):
    return '<circle cx="0" cy="-46" r="68" fill="url(#k-pool)"/>' if l == "night" else ""


def p_mask_glow_needs(l):
    return '<circle cx="38" cy="-54" r="40" fill="url(#%s)"/>' % maskgrad(W)


def p_lamp_off(l):
    c = PAL[l]
    return '<path d="%s" fill="%s" stroke="%s" stroke-width="4" stroke-linejoin="round"/>' % (BURST, c["burst_off"], c["ink"])


def p_lamp_on(l):
    return '<path d="%s" fill="none" stroke="%s" stroke-width="4" stroke-linejoin="round"/>' % (BURST, PAL[l]["ink"])


def p_mask_lamp_bulb(l):
    return '<path d="%s" fill="%s"/>' % (BURST, W)


def p_mask_lamp_glow(l):
    return ('<g stroke="%s" stroke-width="10" stroke-opacity=".55" fill="none"><path d="M1160 170 L1084 84 M1160 170 L1326 84 M1160 170 L1084 300 M1160 170 L1326 300 M1160 170 L1326 190 M1160 170 L1084 190"/></g>'
            '<circle cx="1160" cy="170" r="100" fill="url(#%s)"/>' % (W, maskgrad(W)))


def p_meter(l):
    c = PAL[l]
    return (panel(1080, 322, 250, 260, c["yellow"], c) +
            '<rect x="1094" y="336" width="224" height="26" fill="%s" stroke="%s" stroke-width="3"/>' % (c["paper"], c["ink"]))


def nofar(l, fr):
    c = PAL[l]
    i = c["rink"]
    eye = "#ffe27a" if l == "night" else i
    brush = "M32 52 L50 70 M38 48 L56 66 M44 46 L62 64" if fr == 0 else "M32 52 L44 74 M38 48 L50 70 M44 46 L56 66"
    dust = ('<circle cx="72" cy="66" r="4" fill="%s" opacity=".5"/><circle cx="86" cy="62" r="3" fill="%s" opacity=".4"/>' % (c["ink"], c["ink"])) if fr == 0 else \
           ('<circle cx="70" cy="70" r="3" fill="%s" opacity=".5"/><circle cx="90" cy="68" r="4" fill="%s" opacity=".4"/>' % (c["ink"], c["ink"]))
    return ('<g stroke="%s" stroke-width="3" stroke-linejoin="round" stroke-linecap="round"><path d="M0 12 v-10" fill="none"/><circle cx="0" cy="0" r="4" fill="#ffc934"/>'
            '<rect x="-20" y="12" width="40" height="28" rx="8" fill="#5ef0cf"/><rect x="-16" y="42" width="32" height="24" rx="6" fill="#e8eefc"/><rect x="-14" y="66" width="10" height="8" rx="2" fill="%s"/>'
            '<rect x="4" y="66" width="10" height="8" rx="2" fill="%s"/><circle cx="-8" cy="25" r="3" fill="%s"/><circle cx="8" cy="25" r="3" fill="%s"/>'
            '<path d="M20 44 l12 8" fill="none"/><path d="%s" fill="none" stroke="#e0b060" stroke-width="3"/></g>%s' % (i, i, i, eye, eye, brush, dust))


def p_nofar_a(l):
    return nofar(l, 0)


def p_nofar_b(l):
    return nofar(l, 1)


def table():
    t = {n[2:]: f for n, f in globals().items() if n.startswith("p_") and n[2:] in BOX}
    if set(t) != set(BOX):
        raise SystemExit("the part table and the box table differ: %s" % sorted(set(t) ^ set(BOX)))
    return t


# the artboard cast: (unit, slot, state, figure part)
CAST = [(0, 2, "working", "fig_work"), (0, 3, "idle", "fig_idle"), (0, 4, "working", "fig_work_a"), (1, 2, "needs", "fig_needs"),
        (1, 4, "working", "fig_work"), (2, 1, "working", "fig_work"), (2, 3, "done", "fig_done")]


def preview(l="day"):
    T = table()

    def part(n):
        return T[n](l)

    def fig(cx, feet, state, name):
        col = ST[state]
        b = ""
        if state == "needs":
            b += part("mask_glow_needs").replace("m-glow-ffffff", maskgrad(col)).replace(W, col)
        b += part("mask_hat").replace(W, col)
        if state == "needs":
            b += part("mask_flag").replace(W, col)
        if state == "done":
            b += part("mask_tick").replace(W, col)
        return at(cx, feet, b + part(name))

    o = [part("back"), part("hut"), part("meter")]
    for i, n in enumerate(["floor_ground", "floor_blue", "floor_cream", "frame"]):
        o.append(at(0, -124 * i, part(n)))
    o.append(at(0, -2 * 124, part("roof")))
    feet = lambda i: 600 - 124 * i - 16
    cx = lambda slot: 498 + [32, 152, 272, 392][slot - 1] + 60
    for unit, slot, state, name in CAST:
        o.append(fig(cx(slot), feet(unit), state, name))
    o.append(fig(458, 598, "working", "fig_work"))
    o.append(part("mask_lamp_glow").replace("m-glow-ffffff", maskgrad(ST["needs"])).replace(W, ST["needs"]))
    o.append(part("mask_lamp_bulb").replace(W, ST["needs"]))
    o.append(part("lamp_on"))
    o.append(at(12, 598 - 8, part("nofar_a")))
    return svg((0, 0, 1360, 700), "".join(o))


def stage():
    s = base_stage(NAME, "Comic book", parts_rows(BOX, MASKS))
    U = s["units"]
    U["module"] = {"part": "floor", "dx": 0, "dy": -126, "w": 584, "h": 128}
    U["module_by_index"] = {"0": {"part": "floor_ground", "dx": 0, "dy": -126, "w": 584, "h": 128},
                            "1": {"part": "floor_blue", "dx": 0, "dy": -126, "w": 584, "h": 128},
                            "2": {"part": "floor_cream", "dx": 0, "dy": -126, "w": 584, "h": 128}}
    U["roof"] = {"part": "roof", "dx": 6, "dy": -144, "w": 578, "h": 22}
    U["label_empty"]["words"] = "{name}, next issue"
    U["more"]["slot"]["dx"] = 161
    s["figures"]["working"] = [{"frames": ["fig_work"]}, {"frames": ["fig_work_a", "fig_work_b"]}]
    ink, paper, yellow = "#16161a", "#fff8e6", "#ffd23f"
    s["style"] = {
        "day": {"sign": {"fill": paper, "line": ink, "text": ink, "line_w": 3, "radius": 11, "h": 22, "px": 12.5, "per": 7.3, "pad": 20, "min_w": 50, "upper": False, "hang": "two", "hang_col": ink},
                "label": {"plate": yellow, "text": ink, "px": 12, "radius": 0, "per": 8.4, "upper": False},
                "label_empty": {"plate": yellow, "line": ink, "line_w": 4, "text": ink, "px": 16, "radius": 0, "per": 9.4, "pad": 20, "upper": False},
                "chip": {"plate": ink, "text": yellow, "px": 13, "radius": 0},
                "hut_label": {"plate": yellow, "line": ink, "line_w": 4, "text": ink, "px": 12, "radius": 0, "per": 8.4, "y": 506},
                "lamp_text": {"x": 1100, "y": 158, "w": 120, "h": 24, "px": 16, "plate": True, "upper": False, "radius": 6},
                "meter": {"x": 1094, "w": 224, "board": {"x": 1094, "y": 330, "w": 224, "h": 190}, "label_y": 340, "label_px": 13, "label_col": ink, "value_y": 400, "value_px": 34, "value_col": ink, "sub_y": 470, "sub_px": 12, "sub_col": ink},
                "nofar_say": {"dx": 56, "dy": 24, "w": 150, "h": 30, "px": 13, "per": 7.3, "pad": 26, "box": True, "fill": paper, "line": ink, "text": ink, "upper": False}},
        "night": {"sign": {"fill": "#232b45", "line": "#efe3c8", "text": "#efe3c8", "line_w": 2, "line_needs_tok": "state_needs_you", "radius": 11, "h": 22, "px": 12, "per": 7.6, "pad": 20, "min_w": 50, "upper": False, "hang": "two", "hang_col": "#efe3c8"},
                  "label": {"plate": "#c9962a", "text": "#0d1220", "px": 12, "radius": 0, "per": 8.4, "upper": False},
                  "label_empty": {"plate": "#c9962a", "line": "#efe3c8", "line_w": 4, "text": "#0d1220", "px": 16, "radius": 0, "per": 9.4, "pad": 20, "upper": False},
                  "chip": {"plate": "#0d1220", "line": "#efe3c8", "line_w": 1, "text": "#ffd23f", "px": 13, "radius": 0},
                  "hut_label": {"plate": "#c9962a", "line": "#efe3c8", "line_w": 4, "text": "#0d1220", "px": 12, "radius": 0, "per": 8.4, "y": 506},
                  "lamp_text": {"x": 1100, "y": 158, "w": 120, "h": 24, "px": 16, "plate": True, "upper": False, "radius": 6},
                  "meter": {"x": 1094, "w": 224, "board": {"x": 1094, "y": 330, "w": 224, "h": 190}, "label_y": 340, "label_px": 13, "label_col": "#efe3c8", "value_y": 400, "value_px": 34, "value_col": "#0d1220", "sub_y": 470, "sub_px": 12, "sub_col": "#0d1220"},
                  "nofar_say": {"dx": 56, "dy": 24, "w": 150, "h": 30, "px": 13, "per": 7.3, "pad": 26, "box": True, "fill": "#232b45", "line": "#efe3c8", "text": "#efe3c8", "upper": False}}}
    banner = "TALES FROM THE WAITING GATE"
    cap = "MEANWHILE, ON THE SITE..."
    s["texts"] = []
    for light, tcol, ccol, lcol in (("day", paper, ink, "#16161a"), ("night", "#efe3c8", "#0d1220", "#efe3c8")):
        s["texts"] += [{"id": "title", "set": light, "source": "scene_title", "words": banner, "x": 52, "y": 14, "w": 1100, "h": 46, "px": 28, "col": tcol, "align": "left"},
                       {"id": "caption", "set": light, "source": "scene_title", "words": cap, "x": 56, "y": 94, "w": 250, "h": 30, "px": 14, "col": ccol, "align": "left"},
                       {"id": "legend", "set": light, "source": "legend", "x": 40, "y": 682, "w": 1280, "h": 18, "px": 13, "col": lcol, "align": "center"}]
    # the night picture of the meter panel is the yellow one, so the meter text stays dark on it
    s["signal"].update({"off": {"part": "lamp_off", "x": 1064, "y": 92},
                        "on": {"masks": [{"part": "mask_lamp_glow", "x": 1056, "y": 70, "tint": "state_needs_you"}, {"part": "mask_lamp_bulb", "x": 1064, "y": 92, "tint": "state_needs_you"}],
                               "over": {"part": "lamp_on", "x": 1064, "y": 92}}})
    s["meter"] = {"part": "meter", "x": 1076, "y": 318, "label": "THE METER", "sub_words": "5 h and week: not measured", "window": "last 5 min", "sub_short": "last 5 min", "none": "not measured"}
    s["nofar"]["lines"] = ["please clean!!", "can I help you?", "to be continued", "watch your head", "nothing to sweep"]
    s["legend"]["text"] = "panel = one unit, robot = one agent, the hat colour is the state, the burst turns red when something needs you"
    mt = {"value": "EUR 8.21/h", "sub": "5h 49%, week 24%"}
    s["demo"] = demo_cast({"order": "as_listed", "meter": mt, "units": [
        {"name": "GROUNDWORK", "agents": [{"slot": 2, "state": "working", "variant": 0, "text": "npm run verify"}, {"slot": 3, "state": "idle", "text": "all calm"},
                                          {"slot": 4, "state": "working", "variant": 1, "text": "builds the exe"}]},
        {"name": "BURNMON", "agents": [{"slot": 2, "state": "needs_you", "text": "ship PR 69?"}, {"slot": 4, "state": "working", "variant": 0, "text": "tests green"}]},
        {"name": "WEBSITE", "agents": [{"slot": 1, "state": "working", "variant": 0, "text": "building..."}, {"slot": 3, "state": "done", "text": "merged 288615a"}]},
        {"name": "SITEOFFICE", "agents": []},
        {"name": "HOLDING", "agents": [{"slot": 1, "state": "working", "variant": 0, "text": "hub pass"}]}]})
    return s


def files():
    out = {}
    for n, fn in table().items():
        for l in ("day", "night"):
            out["parts/%s/%s.svg" % (l, n)] = svg(BOX[n], fn(l))
    out["preview.svg"] = preview()
    out["stage.json"] = dumps(stage()) + "\n"
    out["scene.json"] = dumps(scene_json(NAME, "Comic book", "A comic page: a panel per unit, a robot per agent.", "comic_book_art.py")) + "\n"
    return out


if __name__ == "__main__":
    sys.exit(run(OUT, files(), png_x0=None))
