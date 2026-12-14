#!/usr/bin/env python3
"""day_city_art.py: the parts of the scene day-city, drawn by script (a sunny toy city, one tower).

A port of the shapes of the design drawing DayCity.svg (hub design source, our own drawing, run WA), brought
to the stage engine as the plan C:\\ZND\\10_holding\\04_assets\\2026-12-14_world-views-1_plan.md says: a floor per
unit in a toy office tower with a roof garden, a city worker per agent (the cap is the state colour, a mask),
the beacon on the orange tower as the needs-you lamp, a billboard for the meter. Two sets: parts/day (blue sky)
and parts/night (dark sky, lit windows, street lamps), same names, same boxes, only the paint changes. No part
holds a text element: the park name, the signs and every other word are live text of the engine. The pond and
the left trees are layers of their own, so a Holding spot over the park can clear them. Mask parts draw white
only. Shared helpers come from cat_cafe_art.py. Standard library only.

  python -B day_city_art.py            write every file (parts, stage.json, scene.json, preview.svg)
  python -B day_city_art.py --check    exit 1 when a file on disk differs from the script
  python -B day_city_art.py --png      also draw preview.png (1280 by 720) with PyMuPDF, when it is installed
"""
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from cat_cafe_art import (FIGB, FLOORB, FRAMEB, GLOWB, GLOWNB, HUTB, NOFARB, SCENES, ST, W, at, base_stage, demo_cast,  # noqa: E402
                          dumps, lin, maskgrad, parts_rows, rad, run, scene_json, svg)

NAME = "day-city"
OUT = os.path.join(SCENES, NAME)
PAL = {
    "day": dict(sky=[(0, "#7cc4ec", None), (".7", "#bfe4f6", None), (1, "#e6f6fc", None)], cloud="#ffffff", far="#a8cce4", grass="#8fd06a", road="#5a6470",
                dash="#ffd23f", ink="#1c2a3a", room=[(0, "#f4fbff", None), (1, "#d0e6f6", None)], win="#bcdcf2", winb="#bcdcf2", side="#9ab8d0",
                top="#ece4fa", beam="#3fa06a", gbeam="#6a7a8a", tower="#ff8a5c", tside="#d86a40", ttop="#ffb08a", twin="#fff3d6", pond="#5ac0ec",
                leaf1="#52b878", leaf2="#3fa06a", trunk="#8a5a3a", wall="#fff6e8", hroof="#e8584a", door="#3fa06a", hwin="#bcdcf2",
                bill="#ffffff", billtxt="#3fa06a", lamp="#8a8f98", bulb="#cfd2d8", skin="#ffd9b0", skin2="#c98a5a", dark=1.0),
    "night": dict(sky=[(0, "#0b1230", None), (".7", "#1c2a52", None), (1, "#3a3f70", None)], cloud="#3a4a78", far="#1c2a4a", grass="#2a5a46", road="#2a3038",
                  dash="#c9a82a", ink="#0d1424", room=[(0, "#3a4a6a", None), (1, "#26324e", None)], win="#ffd98a", winb="#4a5a7a", side="#34445e",
                  top="#3a3458", beam="#2a6a4a", gbeam="#3a4654", tower="#b0583a", tside="#80402a", ttop="#c07050", twin="#ffd98a", pond="#2a5a8a",
                  leaf1="#2a6a4a", leaf2="#1f5238", trunk="#5a3a28", wall="#c9bfa8", hroof="#a03a30", door="#2a6a4a", hwin="#ffd98a",
                  bill="#26304a", billtxt="#ffb020", lamp="#5a6070", bulb="#ffe9a0", skin="#d9b890", skin2="#a06a42", dark=0.8),
}
LAMPB = (1235, 16, 42, 42)
BOX = {
    "back": (0, 0, 1360, 700), "wing": (0, 0, 320, 700), "pond": (46, 600, 148, 24), "trees_left": (20, 538, 274, 64),
    "floor": FLOORB, "floor_ground": FLOORB, "frame": FRAMEB, "roof": (504, 438, 578, 40), "hut": HUTB,
    "fig_work": FIGB, "fig_work_a": FIGB, "fig_work_b": FIGB, "fig_needs": FIGB, "fig_done": FIGB, "fig_idle": FIGB, "fig_empty": FIGB,
    "mask_hat": FIGB, "mask_flag": FIGB, "mask_tick": FIGB, "glow_pool": GLOWB, "mask_glow_needs": GLOWNB,
    "lamp_off": LAMPB, "lamp_on": LAMPB, "mask_lamp_glow": (1175, 0, 160, 116), "mask_lamp_bulb": LAMPB,
    "meter": (1070, 420, 136, 184), "nofar_a": NOFARB, "nofar_b": NOFARB,
}
MASKS = ["mask_hat", "mask_flag", "mask_tick", "mask_glow_needs", "mask_lamp_glow", "mask_lamp_bulb"]
for _l in ("day", "night"):
    lin("y-sky-" + _l[0], PAL[_l]["sky"])
    lin("y-room-" + _l[0], PAL[_l]["room"], 1, 0)
rad("y-pool", [(0, "#ffe9a0", ".4"), (1, "#ffe9a0", 0)])
rad("y-lamp", [(0, "#ffe9a0", ".5"), (1, "#ffe9a0", 0)])


def grid(x0, x1, y0, rows, pitch_x, pitch_y, w, h, fill, skip=None, opacity=None):
    """A window grid as one path of rectangles (no pattern element); skip(k, r) leaves a window dark."""
    d = ""
    x, k = x0, 0
    while x + w <= x1:
        for r in range(rows):
            if skip and skip(k, r):
                continue
            d += "M%s %sh%sv%sh-%sz" % (x, y0 + r * pitch_y, w, h, w)
        x += pitch_x
        k += 1
    return '<path d="%s" fill="%s"%s/>' % (d, fill, (' opacity="%s"' % opacity) if opacity else "")


def lit(l):
    return (lambda k, r: (k * 2 + r * 3) % 7 == 0) if l == "night" else None


def p_back(l):
    c = PAL[l]
    i = c["ink"]
    o = ['<rect width="1360" height="700" fill="url(#y-sky-%s)"/>' % l[0],
         '<g fill="%s"><ellipse cx="180" cy="110" rx="96" ry="20"/><ellipse cx="220" cy="96" rx="56" ry="20"/><ellipse cx="360" cy="220" rx="70" ry="14"/>'
         '<ellipse cx="1150" cy="300" rx="100" ry="18"/><ellipse cx="1190" cy="286" rx="54" ry="18"/></g>' % c["cloud"],
         '<path d="M0 600 V520 h50 v-40 h46 v70 h60 v-30 h40 v40 H300 V600 z M1060 600 V540 h40 v-30 h40 v90 z" fill="%s"/>' % c["far"],
         grid(8, 296, 490, 3, 24, 34, 10, 12, c["win"], lit(l)) if l == "night" else "",
         '<rect y="600" width="1360" height="26" fill="%s"/><rect y="626" width="1360" height="42" fill="%s"/>' % (c["grass"], c["road"]),
         '<path d="M0 647 H1360" stroke="%s" stroke-width="4" stroke-dasharray="30 24"/><rect y="668" width="1360" height="32" fill="%s"/>' % (c["dash"], c["grass"]),
         '<g stroke="%s" stroke-width="4" stroke-linejoin="round"><rect x="1212" y="96" width="86" height="504" fill="%s"/><path d="M1298 96 l18 -12 V588 l-18 12 z" fill="%s"/>'
         '<path d="M1212 96 l18 -12 h86 l-18 12 z" fill="%s"/></g>' % (i, c["tower"], c["tside"], c["ttop"]),
         grid(1217, 1298, 106, 19, 22, 26, 12, 14, c["twin"], lit(l)),
         '<path d="M1255 84 V50" stroke="%s" stroke-width="4"/>' % i,
         '<g stroke="%s" stroke-width="3" stroke-linejoin="round"><rect x="1172" y="576" width="8" height="24" fill="%s"/><circle cx="1176" cy="564" r="18" fill="%s"/></g>' % (i, c["trunk"], c["leaf2"])]
    # street lamps on the pavement edge, lit at night
    for x in (420, 760, 1120):
        o.append('<path d="M%d 626 V590" stroke="%s" stroke-width="4"/><circle cx="%d" cy="586" r="6" fill="%s" stroke="%s" stroke-width="3"/>' % (x, i, x, c["bulb"], i))
        if l == "night":
            o.append('<circle cx="%d" cy="590" r="46" fill="url(#y-lamp)"/>' % x)
    return "".join(o)


def p_wing(l):
    c = PAL[l]
    return ('<rect width="320" height="700" fill="url(#y-sky-%s)"/><rect y="600" width="320" height="26" fill="%s"/><rect y="626" width="320" height="42" fill="%s"/>'
            '<path d="M0 647 H320" stroke="%s" stroke-width="4" stroke-dasharray="30 24"/><rect y="668" width="320" height="32" fill="%s"/>' % (l[0], c["grass"], c["road"], c["dash"], c["grass"]))


def p_pond(l):
    c = PAL[l]
    return '<ellipse cx="120" cy="612" rx="70" ry="9" fill="%s" stroke="%s" stroke-width="3"/>' % (c["pond"], c["ink"])


def tree(x, base, r, trunk_h, c, leaf):
    return ('<rect x="%d" y="%d" width="8" height="%d" fill="%s"/><circle cx="%d" cy="%d" r="%d" fill="%s"/>' % (x - 4, base - trunk_h, trunk_h, c["trunk"], x, base - trunk_h - 10, r, leaf))


def p_trees_left(l):
    c = PAL[l]
    return ('<g stroke="%s" stroke-width="3" stroke-linejoin="round">%s%s%s</g>'
            % (c["ink"], tree(221, 600, 20, 30, c, c["leaf2"]), tree(271, 600, 16, 24, c, c["leaf1"]), tree(44, 600, 17, 26, c, c["leaf1"])))


def room(l, ground, top=False):
    c = PAL[l]
    i = c["ink"]
    o = ['<g stroke="%s" stroke-width="4" stroke-linejoin="round" stroke-linecap="round">' % i,
         '<path d="M1040 476 l24 -14 V588 l-24 12 z" fill="%s"/>' % c["side"],
         '<rect x="520" y="476" width="520" height="106" fill="%s"/>' % (c["top"] if top else "url(#y-room-%s)" % l[0])]
    o.append('</g>')
    o.append(grid(528, 1036, 484, 3, 40, 34, 24, 18, c["win"], lit(l), ".7" if l == "day" else None))
    o.append('<g stroke="%s" stroke-width="4" stroke-linejoin="round">' % i)
    if ground:
        o.append('<rect x="500" y="582" width="560" height="18" rx="6" fill="%s"/>' % c["gbeam"])
    else:
        o.append('<rect x="506" y="582" width="548" height="18" rx="6" fill="%s"/>' % c["beam"])
    o.append('</g>')
    return "".join(o)


def p_floor(l):
    return room(l, False)


def p_floor_ground(l):
    return room(l, True)


def p_frame(l):
    c = PAL[l]
    return ('<rect x="520" y="476" width="520" height="106" fill="%s" stroke="%s" stroke-width="4" stroke-linejoin="round"/>%s'
            % (c["top"], c["ink"], grid(528, 1036, 484, 3, 40, 34, 24, 18, c["win"], lit(l), ".7" if l == "day" else None)))


def p_roof(l):
    c = PAL[l]
    i = c["ink"]
    return ('<g stroke="%s" stroke-width="3" stroke-linejoin="round"><circle cx="560" cy="452" r="12" fill="%s"/><circle cx="590" cy="448" r="14" fill="%s"/>'
            '<circle cx="980" cy="450" r="13" fill="%s"/><circle cx="1010" cy="454" r="10" fill="%s"/></g>'
            '<rect x="506" y="458" width="548" height="18" rx="6" fill="%s" stroke="%s" stroke-width="4" stroke-linejoin="round"/>' % (i, c["leaf1"], c["leaf2"], c["leaf1"], c["leaf2"], c["beam"], i))


def p_hut(l):
    c = PAL[l]
    return ('<g stroke="%s" stroke-width="4" stroke-linejoin="round"><path d="M320 532 L378 496 L436 532 z" fill="%s"/><rect x="330" y="530" width="96" height="68" fill="%s"/>'
            '<rect x="340" y="544" width="34" height="28" rx="5" fill="%s"/><path d="M357 544 v28 M340 558 h34" fill="none"/><rect x="386" y="548" width="30" height="50" rx="4" fill="%s"/></g>'
            % (c["ink"], c["hroof"], c["wall"], c["hwin"], c["door"]))


# ---------------------------------------------------------------- the city worker: one figure part per pose
def worker(l, shirt, skin, eyes="dots", extra=""):
    c = PAL[l]
    i = c["ink"]
    e = ('<circle cx="-6" cy="-58" r="2" fill="%s" stroke="none"/><circle cx="6" cy="-58" r="2" fill="%s" stroke="none"/><path d="M-5 -52 q5 5 10 0" fill="none"/>' % (i, i) if eyes == "dots"
         else '<path d="M-9 -58 h6 M3 -58 h6" fill="none"/><path d="M-4 -52 h8" fill="none"/>')
    return ('<g stroke="%s" stroke-width="3" stroke-linejoin="round" stroke-linecap="round"><rect x="-14" y="-10" width="11" height="10" rx="3" fill="%s"/><rect x="3" y="-10" width="11" height="10" rx="3" fill="%s"/>'
            '<rect x="-17" y="-48" width="34" height="40" rx="13" fill="%s"/><circle cx="0" cy="-62" r="16" fill="%s"/>%s'
            '<path d="M-18 -64 a18 17 0 0 1 36 0 z" fill="none"/><rect x="-6" y="-66" width="30" height="6" rx="3" fill="none"/>%s</g>' % (i, i, i, shirt, skin, e, extra))


def arm(x1, y1, x2, y2, l):
    return '<path d="M%s %s L%s %s" stroke="%s" stroke-width="6" fill="none"/>' % (x1, y1, x2, y2, PAL[l]["ink"])


SHIRT = {"blue": "#2b6cb0", "green": "#3fa06a", "red": "#e8584a"}


def p_fig_work(l):
    c = PAL[l]
    return worker(l, SHIRT["blue"], c["skin"], extra='<rect x="5" y="-40" width="24" height="17" rx="3" fill="%s"/><rect x="8.5" y="-36.5" width="17" height="10" rx="1.5" fill="#5ef0cf" stroke="none"/>' % c["ink"])


def paper(l, fr):
    c = PAL[l]
    if fr == 0:
        return arm(14, -34, 30, -44, l) + '<path d="M30 -50 l8 -8 h10 v14 h-10 z" fill="#ffffff"/><path d="M38 -52 h8" fill="none" stroke-width="2"/>'
    return arm(14, -34, 30, -38, l) + '<path d="M30 -44 l8 -8 h10 v14 h-10 z" fill="#ffffff"/><path d="M38 -46 h8" fill="none" stroke-width="2"/>'


def p_fig_work_a(l):
    return worker(l, SHIRT["green"], PAL[l]["skin2"], extra=paper(l, 0))


def p_fig_work_b(l):
    return worker(l, SHIRT["green"], PAL[l]["skin2"], extra=paper(l, 1))


def p_fig_needs(l):
    return worker(l, SHIRT["blue"], PAL[l]["skin"], extra=arm(14, -36, 28, -44, l) + '<path d="M30 -28 V-68" fill="none"/><path d="M30 -68 h24 l-7 9 l7 9 h-24 z" fill="none"/>')


def p_fig_done(l):
    c = PAL[l]
    return worker(l, SHIRT["red"], c["skin"], extra=arm(14, -38, 25, -50, l) + '<circle cx="36" cy="-58" r="10" fill="none"/><path d="M31 -58 l4 4 l7 -8" fill="none" stroke="#ffffff"/>')


def p_fig_idle(l):
    c = PAL[l]
    return worker(l, SHIRT["green"], c["skin"], eyes="shut", extra='<rect x="15" y="-38" width="13" height="13" rx="3" fill="#ffffff"/><path d="M19 -44 q4 -6 0 -12 M26 -44 q4 -6 0 -12" fill="none" stroke="#ffffff"/>')


def p_fig_empty(l):
    c = PAL[l]
    return ('<g stroke="%s" stroke-width="3" stroke-linejoin="round"><path d="M-22 0 L-14 -30 H14 L22 0 z" fill="%s"/><path d="M-16 -16 H16" fill="none"/>'
            '<circle cx="0" cy="-36" r="6" fill="%s"/></g>' % (c["ink"], "#ff8a3a", "#ffd23f"))


def p_mask_hat(l):
    return '<path d="M-18 -64 a18 17 0 0 1 36 0 z" fill="%s"/><rect x="-6" y="-66" width="30" height="6" rx="3" fill="%s"/>' % (W, W)


def p_mask_flag(l):
    return '<path d="M30 -68 h24 l-7 9 l7 9 h-24 z" fill="%s"/>' % W


def p_mask_tick(l):
    return ('<path fill-rule="evenodd" d="M26 -58 a10 10 0 1 0 20 0 a10 10 0 1 0 -20 0 Z M30.5 -57.5 L32.25 -59.25 L34.75 -56.75 L39.75 -62 L41.5 -60.25 L34.75 -53.25 Z" fill="%s"/>' % W)


def p_glow_pool(l):
    return '<circle cx="0" cy="-46" r="68" fill="url(#y-pool)"/>' if l == "night" else ""


def p_mask_glow_needs(l):
    return '<circle cx="38" cy="-54" r="40" fill="url(#%s)"/>' % maskgrad(W)


def p_lamp_off(l):
    c = PAL[l]
    return '<circle cx="1255" cy="36" r="14" fill="%s" stroke="%s" stroke-width="4"/>' % (c["bulb"] if l == "day" else c["lamp"], c["ink"])


def p_lamp_on(l):
    return ('<circle cx="1255" cy="36" r="14" fill="none" stroke="%s" stroke-width="4"/><path d="M1248 30 q5 -5 11 -2" fill="none" stroke="#ffd0c8" stroke-width="3" stroke-linecap="round"/>' % PAL[l]["ink"])


def p_mask_lamp_bulb(l):
    return '<circle cx="1255" cy="36" r="14" fill="%s"/>' % W


def p_mask_lamp_glow(l):
    return '<circle cx="1255" cy="36" r="80" fill="url(#%s)"/>' % maskgrad(W)


def p_meter(l):
    c = PAL[l]
    i = c["ink"]
    return ('<g stroke="%s" stroke-width="4" stroke-linejoin="round"><path d="M1098 520 V600 M1176 520 V600" fill="none"/><rect x="1076" y="424" width="124" height="100" rx="10" fill="%s"/>'
            '<rect x="1084" y="432" width="108" height="84" rx="6" fill="%s" stroke="%s" stroke-width="2"/></g>' % (i, i if l == "day" else "#0d1424", c["bill"], c["billtxt"]))


def nofar(l, fr):
    c = PAL[l]
    i = c["ink"]
    eye = "#ffe27a" if l == "night" else i
    brush = "M32 52 L50 70 M38 48 L56 66 M44 46 L62 64" if fr == 0 else "M32 52 L44 74 M38 48 L50 70 M44 46 L56 66"
    dust = ('<circle cx="72" cy="66" r="4" fill="%s" opacity=".5"/><circle cx="86" cy="62" r="3" fill="%s" opacity=".4"/>' % (c["road"], c["road"])) if fr == 0 else \
           ('<circle cx="70" cy="70" r="3" fill="%s" opacity=".5"/><circle cx="90" cy="68" r="4" fill="%s" opacity=".4"/>' % (c["road"], c["road"]))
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
        (1, 4, "done", "fig_done"), (2, 1, "working", "fig_work"), (2, 3, "idle", "fig_idle")]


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

    o = [part("back"), part("pond"), part("trees_left"), part("hut"), part("meter")]
    for i, n in enumerate(["floor_ground", "floor", "floor", "frame"]):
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
    return svg((0, 0, 1360, 700), "".join(x for x in o if x))


def style_set(light):
    c = PAL[light]
    day = light == "day"
    plate = "#1c2a3a" if day else "#0d1424"
    fill = "#ffffff" if day else "#26304a"
    line = "#1c2a3a" if day else "#9ab8e0"
    txt = "#1c2a3a" if day else "#e8eefc"
    sign = {"fill": fill, "line": line, "text": txt, "line_w": 3 if day else 2, "radius": 10, "h": 22, "px": 12.5 if day else 12, "per": 7.3 if day else 7.6,
            "pad": 20, "min_w": 50, "upper": False, "hang": "two", "hang_col": line}
    if not day:
        sign["line_needs_tok"] = "state_needs_you"
    return {"sign": sign,
            "label": {"plate": plate, "text": "#ffffff", "px": 12, "radius": 6, "per": 8.4, "upper": False},
            "label_empty": {"plate": plate, "text": "#ffffff", "px": 16, "radius": 9, "per": 9.4, "pad": 20, "upper": False},
            "chip": {"plate": plate, "text": "#ffffff", "px": 13, "radius": 9, **({} if day else {"line": line, "line_w": 1})},
            "hut_label": {"plate": plate, "text": "#ffffff", "px": 12, "radius": 6, "per": 8.4, "y": 508},
            "lamp_text": {"x": 1070, "y": 22, "w": 124, "h": 28, "px": 15, "plate": True, "upper": False, "radius": 10},
            "meter": {"x": 1084, "w": 108, "board": {"x": 1084, "y": 432, "w": 108, "h": 84}, "label_y": 434, "label_px": 11, "label_col": c["billtxt"], "value_y": 454, "value_px": 19,
                      "value_col": "#1c2a3a" if day else "#ffffff", "sub_y": 486, "sub_px": 10.5, "sub_col": c["billtxt"]},
            "nofar_say": {"dx": 56, "dy": 24, "w": 150, "h": 30, "px": 13, "per": 7.3, "pad": 26, "box": True, "fill": fill, "line": line, "text": txt, "upper": False}}


def stage():
    s = base_stage(NAME, "Day city", parts_rows(BOX, MASKS))
    U = s["units"]
    U["roof"] = {"part": "roof", "dx": 6, "dy": -162, "w": 578, "h": 40}
    U["label_empty"]["words"] = "{name}, empty"
    s["layers"] += [{"id": "pond", "part": "pond", "x": 46, "y": 600, "w": 148, "h": 24}, {"id": "trees_left", "part": "trees_left", "x": 20, "y": 538, "w": 274, "h": 64}]
    for k in (1, 2):
        U["more"]["spots"][k]["clears"] = ["pond", "trees_left"]
    s["style"] = {"day": style_set("day"), "night": style_set("night")}
    s["texts"] = [{"id": "legend", "set": "day", "source": "legend", "x": 40, "y": 682, "w": 1280, "h": 18, "px": 13, "col": "#1c3a2a", "align": "center"},
                  {"id": "legend", "set": "night", "source": "legend", "x": 40, "y": 682, "w": 1280, "h": 18, "px": 13, "col": "#c8d4f0", "align": "center"}]
    s["signal"].update({"off": {"part": "lamp_off", "x": 1235, "y": 16},
                        "on": {"masks": [{"part": "mask_lamp_glow", "x": 1175, "y": 0, "tint": "state_needs_you"}, {"part": "mask_lamp_bulb", "x": 1235, "y": 16, "tint": "state_needs_you"}],
                               "over": {"part": "lamp_on", "x": 1235, "y": 16}}})
    s["meter"] = {"part": "meter", "x": 1070, "y": 420, "label": "CITY METER", "sub_words": "5 h and week: not measured", "window": "last 5 min", "sub_short": "last 5 min", "none": "not measured"}
    s["nofar"]["lines"] = ["please clean!!", "can I help you?", "mind the traffic", "watch your head", "nothing to sweep"]
    s["legend"]["text"] = "floor = one unit, city worker = one agent, the cap colour is the state, the beacon turns red when something needs you"
    mt = {"value": "EUR 8.21/h", "sub": "5h 49%, week 24%"}
    s["demo"] = demo_cast({"order": "as_listed", "meter": mt, "units": [
        {"name": "GROUNDWORK", "agents": [{"slot": 2, "state": "working", "variant": 0, "text": "npm run verify"}, {"slot": 3, "state": "idle", "text": "idle, coffee"},
                                          {"slot": 4, "state": "working", "variant": 1, "text": "builds the exe"}]},
        {"name": "BURNMON", "agents": [{"slot": 2, "state": "needs_you", "text": "merge or not?"}, {"slot": 4, "state": "done", "text": "report ready"}]},
        {"name": "WEBSITE", "agents": [{"slot": 1, "state": "working", "variant": 0, "text": "cloud pull"}, {"slot": 3, "state": "idle", "text": "idle 1 h"}]},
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
    out["scene.json"] = dumps(scene_json(NAME, "Day city", "A sunny toy tower: a floor per unit, a worker per agent.", "day_city_art.py")) + "\n"
    return out


if __name__ == "__main__":
    sys.exit(run(OUT, files()))
