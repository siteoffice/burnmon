#!/usr/bin/env python3
"""orbit_art.py: the parts of the scene orbital-yard, drawn by script (one look, space).

A port of the shapes of the design drawing Orbit.svg (hub design source, our own drawing), changed as
the plan C:\\ZND\\10_holding\\04_assets\\2026-12-07_dn_orbit_plan.md sections 1, 2 and 4 say: modules of
100 with a gap of 10, an astronaut of 50 px with a large helmet, state colour as masks (helmet band and
chest stripe), one pose per state, glow kept inside the figure box, pods and shuttle, a short drone lane.
One SVG per part, with its own view box, goes to herdr-app/scenes/orbital-yard/parts. No part holds a
text element: every word of the scene is live text drawn by the engine. The seven mask parts draw white
only, the engine tints them with a state token. Standard library only. Run as: python -B orbit_art.py

  python -B orbit_art.py             write every file
  python -B orbit_art.py --check     exit 1 when a file on disk differs from the script
  python -B orbit_art.py --parts-json   print the parts table of stage.json

Reference places: a module sits at base 550 (the engine moves it up by 110 per unit), a figure has its
feet at local y 48 and its centre at local x 48, the drone lane point is the left of its box.
"""
import argparse
import os
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
REPO = os.path.dirname(os.path.dirname(HERE))
OUT = os.path.join(REPO, "herdr-app", "scenes", "orbital-yard")
W = "#FFFFFF"
ST = {"working": "#ffb020", "needs": "#ff5a4d", "done": "#4da3ff", "idle": "#aab4c8"}

# ---------------------------------------------------------------- gradients, by id
REG = {}


def stops(st):
    return "".join('<stop offset="%s" stop-color="%s"%s/>' % (o, c, (' stop-opacity="%s"' % a) if a is not None else "") for o, c, a in st)


def lin(i, x2, y2, st):
    REG[i] = '<linearGradient id="%s" x1="0" y1="0" x2="%s" y2="%s">%s</linearGradient>' % (i, x2, y2, stops(st))


def rad(i, st, extra=""):
    REG[i] = '<radialGradient id="%s"%s>%s</radialGradient>' % (i, extra, stops(st))


rad("d-neb1", [(0, "#7a3fd0", ".55"), (1, "#7a3fd0", 0)])
rad("d-neb2", [(0, "#1fb8c8", ".4"), (1, "#1fb8c8", 0)])
rad("d-sun", [(0, "#ffffff", None), (".12", "#fff3c4", None), (".4", "#ffd27a", ".35"), (1, "#ffd27a", 0)])
rad("d-planet", [(0, "#7fe0ff", None), (".25", "#2f8ee8", None), (".7", "#103a8a", None), (1, "#050f2e", None)], ' cx=".3" cy=".0" r="1"')
rad("d-atm", [(".955", "#8fe0ff", 0), (".975", "#8fe0ff", ".75"), (1, "#8fe0ff", 0)], ' cx=".5" cy=".5" r=".5"')
lin("d-hull", 1, 0, [(0, "#ffffff", None), (".35", "#d4dcf0", None), (1, "#5a688f", None)])
lin("d-hullv", 0, 1, [(0, "#fff", ".5"), (".5", "#fff", 0), (1, "#0a1030", ".45")])
# the long sun ray fades out, so with few modules it does not stop hard in the open
lin("d-ray", 1, 1, [(0, "#fff3c4", ".5"), (".55", "#fff3c4", ".25"), (1, "#fff3c4", 0)])
lin("d-cabin", 1, 1, [(0, "#3a4a8a", None), (1, "#141a3c", None)])
lin("d-panel", 1, 1, [(0, "#5fb4ff", None), (".5", "#1c4fb0", None), (1, "#0c2466", None)])
rad("d-visor", [(0, "#fff3c4", None), (".4", "#ffa63d", None), (1, "#3a1f5c", None)], ' cx=".3" cy=".3" r=".9"')
rad("d-warm", [(0, "#ffe6a8", ".7"), (1, "#ffe6a8", 0)])
rad("d-blue", [(0, "#ffffff", None), (".3", "#8fe0ff", ".7"), (1, "#8fe0ff", 0)])
rad("d-spark", [(0, "#ffffff", ".95"), (".35", "#fff3a0", ".6"), (1, "#ffd27a", 0)])
# white gradients for the masks, alpha only; the engine paints them with the state token
rad("m-red", [(0, W, ".9"), (1, W, 0)])


def tinted(col):
    """The mask gradient in another colour, for the preview picture only."""
    h = col.lstrip("#").lower()
    rad("m-red-" + h, [(0, col, ".9"), (1, col, 0)])
    return h


def mid(col):
    return "m-red" if col == W else "m-red-" + tinted(col)


def defs_for(body):
    out, pos, seen = [], 0, set()
    while True:
        at = body.find("url(#", pos)
        if at < 0:
            break
        end = body.find(")", at)
        i = body[at + 5:end]
        pos = end
        if i in seen:
            continue
        seen.add(i)
        if i not in REG:
            raise SystemExit("no gradient named %s" % i)
        out.append(REG[i])
    return "<defs>" + "".join(out) + "</defs>" if out else ""


def svg(box, body):
    w, h = box
    return '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="%d" height="%d">%s%s</svg>\n' % (w, h, w, h, defs_for(body), body)


def at(dx, dy, body):
    return '<g transform="translate(%s %s)">%s</g>' % (dx, dy, body)


BOX = {
    "back": (1360, 700), "wing_space": (320, 700), "mast": (276, 512), "shuttle": (236, 120),
    "module": (532, 110), "module_empty": (520, 100), "pod": (154, 128),
    "fig_tablet": (96, 50), "fig_torch_a": (96, 50), "fig_torch_b": (96, 50), "fig_flag": (96, 50),
    "fig_done": (96, 50), "fig_drink": (96, 50), "fig_empty": (96, 50),
    "mask_band": (96, 50), "mask_chest": (96, 50), "mask_flag": (96, 50), "mask_tick": (96, 50),
    "glow_pool": (96, 50), "mask_glow_needs": (96, 50), "glow_torch_a": (96, 50), "glow_torch_b": (96, 50),
    "beacon_off": (40, 40), "beacon_on": (40, 40), "mask_beacon_glow": (300, 240), "mask_beacon_bulb": (40, 40),
    "meter": (196, 96), "nofar_a": (240, 80), "nofar_b": (240, 80),
}
MASKS = ["mask_band", "mask_chest", "mask_flag", "mask_tick", "mask_glow_needs", "mask_beacon_glow", "mask_beacon_bulb"]
NONE = ""


# ---------------------------------------------------------------- space, mast, shuttle
def stars(pts, op=""):
    return '<g fill="#fff"%s>%s</g>' % (op, "".join('<circle cx="%s" cy="%s" r="%s"/>' % p for p in pts))


def p_back():
    s = [(60, 300, 1.5), (210, 60, 1), (330, 190, 1.5), (420, 70, 1), (470, 300, 1), (610, 40, 1.5), (760, 80, 1), (900, 30, 1.5),
         (1120, 60, 1), (1260, 120, 1.5), (1320, 260, 1), (1220, 270, 1), (150, 420, 1), (40, 120, 1), (1310, 420, 1.5), (700, 150, 1), (460, 420, 1.5)]
    return ('<rect width="1360" height="700" fill="#04060f"/>'
            '<circle cx="1000" cy="160" r="420" fill="url(#d-neb1)"/><circle cx="360" cy="330" r="360" fill="url(#d-neb2)"/>'
            + stars(s) +
            '<circle cx="110" cy="100" r="300" fill="url(#d-sun)"/><path d="M110 100 L520 150" stroke="url(#d-ray)" stroke-width="2" stroke-linecap="round"/>'
            '<g stroke="#fff3c4" stroke-linecap="round" opacity=".5">'
            '<path d="M110 100 L380 330" stroke-width="1.5"/><path d="M-60 100 H360" stroke-width="3"/><path d="M110 -20 V260" stroke-width="2"/></g>'
            '<circle cx="680" cy="1560" r="1050" fill="url(#d-atm)"/><circle cx="680" cy="1560" r="1000" fill="url(#d-planet)"/>'
            '<g fill="#fff" opacity=".28"><ellipse cx="300" cy="640" rx="170" ry="16" transform="rotate(-8 300 640)"/><ellipse cx="520" cy="610" rx="120" ry="10" transform="rotate(-4 520 610)"/>'
            '<ellipse cx="880" cy="604" rx="200" ry="12" transform="rotate(3 880 604)"/><ellipse cx="1130" cy="650" rx="150" ry="14" transform="rotate(9 1130 650)"/>'
            '<ellipse cx="700" cy="668" rx="260" ry="12"/></g>'
            '<g fill="#9aa8cc" opacity=".8"><rect x="330" y="310" width="6" height="6" transform="rotate(20 333 313)"/><rect x="352" y="296" width="4" height="4"/>'
            '<rect x="342" y="330" width="5" height="5" transform="rotate(40 344 332)"/><rect x="1180" y="604" width="5" height="5" transform="rotate(30 1182 606)"/>'
            '<rect x="90" y="402" width="4" height="4"/></g>')


def p_wing_space():
    # the sun glow and its ray of `back` carry on into the left wing (the wing lies at back x -320 to 0, so
    # its x is back x + 320), so the left edge of `back` shows no seam; the right wing copy shows only its
    # first part, where this glow is empty
    return ('<rect width="320" height="700" fill="#04060f"/><circle cx="430" cy="100" r="300" fill="url(#d-sun)"/>'
            '<path d="M260 100 H680" stroke="#fff3c4" stroke-linecap="round" stroke-width="3" opacity=".5"/>') + stars([(40, 60, 1), (120, 210, 1.5), (230, 120, 1), (280, 330, 1), (60, 470, 1.5), (200, 560, 1), (290, 640, 1)])


def p_mast():
    body = ('<rect x="1052" y="96" width="26" height="470" rx="6" fill="url(#d-hull)"/>'
            '<path d="M1052 566 L1078 520 L1052 474 L1078 428 L1052 382 L1078 336 L1052 290 L1078 244 L1052 198 L1078 152 L1052 106" stroke="#0a1030" stroke-opacity=".5" stroke-width="2" fill="none"/>')
    for y, sh in ((268, 313), (378, 423)):
        x2 = 1200 if y == 268 else 1180
        body += ('<rect x="1078" y="%d" width="30" height="6" fill="#9aa8cc"/><rect x="1108" y="%d" width="216" height="90" rx="6" fill="url(#d-panel)"/>'
                 '<path d="M1162 %d v90 M1216 %d v90 M1270 %d v90 M1108 %d h216" stroke="#bfe6ff" stroke-opacity=".5" stroke-width="2"/>'
                 '<path d="M1108 %d L%d %d L%d %d L1108 %d z" fill="#fff" opacity=".18"/>') % (y + 42, y, y, y, y, sh, y, x2, y, x2 - 50, y + 90, y + 90)
    body += ('<g stroke="url(#d-hull)" stroke-width="12" stroke-linecap="round" fill="none"><path d="M1065 100 L1130 70 L1176 150"/></g>'
             '<circle cx="1065" cy="100" r="10" fill="#6f7ea8"/><circle cx="1130" cy="70" r="9" fill="#6f7ea8"/>')
    return at(-1050, -56, body)


def p_shuttle():
    return at(-16, -488, '<g transform="rotate(-12 140 560)"><path d="M70 560 L150 530 H220 L246 560 L220 580 H90 z" fill="url(#d-hull)"/>'
              '<path d="M150 530 H220 L246 560 H170 z" fill="#0a1030" opacity=".2"/><rect x="176" y="540" width="40" height="12" rx="5" fill="#8fe0ff"/>'
              '<rect x="100" y="544" width="24" height="18" rx="3" fill="#9aa8cc"/><rect x="128" y="548" width="20" height="14" rx="3" fill="#6f7ea8"/>'
              '<ellipse cx="50" cy="566" rx="28" ry="7" fill="url(#d-blue)"/></g>')


# ---------------------------------------------------------------- module, pod, beacon, meter
def p_module():
    # the hull top is the top of the box; the two connectors hang under the hull, so the highest built module
    # has nothing that sticks up into empty space
    return at(-520, 0, '<rect x="520" y="0" width="520" height="100" rx="36" fill="url(#d-hull)"/><rect x="520" y="0" width="520" height="100" rx="36" fill="url(#d-hullv)"/>'
              '<rect x="556" y="6" width="448" height="74" rx="24" fill="#0a1030"/><rect x="560" y="8" width="440" height="70" rx="22" fill="url(#d-cabin)"/>'
              '<rect x="560" y="83" width="440" height="12" rx="6" fill="#0a1030" opacity=".12"/>'
              '<rect x="528" y="32" width="10" height="36" rx="5" fill="#8fe0ff"/>'
              '<path d="M534 30 v40 M1026 30 v40" stroke="#0a1030" stroke-opacity=".35" stroke-width="3" stroke-linecap="round"/>'
              '<g fill="#9aa8cc"><rect x="700" y="100" width="40" height="10"/><rect x="840" y="100" width="40" height="10"/><rect x="1040" y="40" width="12" height="20"/></g>')


def p_module_empty():
    return at(-520, 0, '<rect x="521.25" y="1.25" width="517.5" height="97.5" rx="35" fill="#8fe0ff" fill-opacity=".05" stroke="#8fe0ff" stroke-opacity=".7" stroke-width="2.5" stroke-dasharray="12 9"/>'
              '<g fill="none" stroke="#8fe0ff" stroke-opacity=".35" stroke-width="2"><ellipse cx="650" cy="50" rx="14" ry="48"/><ellipse cx="780" cy="50" rx="14" ry="48"/><ellipse cx="910" cy="50" rx="14" ry="48"/></g>')


def p_pod():
    return ('<circle cx="64" cy="64" r="60" fill="url(#d-hull)"/><circle cx="64" cy="64" r="60" fill="url(#d-hullv)"/>'
            '<circle cx="52" cy="58" r="30" fill="#0a1030"/><circle cx="52" cy="58" r="26" fill="url(#d-cabin)"/><circle cx="52" cy="58" r="34" fill="url(#d-warm)"/>'
            '<rect x="120" y="76" width="34" height="12" rx="4" fill="url(#d-hull)"/><path d="M130 76 v12 M142 76 v12" stroke="#0a1030" stroke-opacity=".3" stroke-width="2"/>')


def p_beacon_off():
    return ('<circle cx="20" cy="20" r="16" fill="#2a2438"/><circle cx="20" cy="20" r="15" fill="none" stroke="#6f7ea8" stroke-width="2"/>'
            '<circle cx="15" cy="14" r="4" fill="#5a5a78" opacity=".7"/>')


def p_beacon_on():
    return '<circle cx="15" cy="14" r="5" fill="#ffd0c8"/><circle cx="20" cy="20" r="16" fill="none" stroke="#ffd0c8" stroke-opacity=".5" stroke-width="1.5"/>'


def p_mask_beacon_glow():
    return '<circle cx="150" cy="120" r="120" fill="url(#m-red)"/><ellipse cx="150" cy="120" rx="148" ry="2" fill="%s" opacity=".7"/>' % W


def p_mask_beacon_bulb():
    return '<circle cx="20" cy="20" r="16" fill="%s"/>' % W


def p_meter():
    return at(-1078, -508, '<rect x="1078" y="548" width="46" height="6" fill="#9aa8cc"/><rect x="1125" y="509" width="148" height="94" rx="12" fill="#0a1030" stroke="#8fe0ff" stroke-width="2"/>'
              '<path d="M1125 509 L1190 509 L1150 603 L1125 603 z" fill="#8fe0ff" opacity=".07"/>')


# ---------------------------------------------------------------- the astronaut: 48 px, feet at y 48, centre x 48
HELMET = "M37 12 h3.5 a7.5 7.5 0 0 1 15 0 h3.5 a11 11 0 0 1 -22 0 z"
TORSO = ("M46 20 h4 a8 8 0 0 1 8 8 v5 a8 8 0 0 1 -8 8 h-4 a8 8 0 0 1 -8 -8 v-5 a8 8 0 0 1 8 -8 z "
         "M44 27 h8 a2 2 0 0 1 0 4 h-8 a2 2 0 0 1 0 -4 z")
PACK = ("M39 18 h18 a5 5 0 0 1 5 5 v8 a5 5 0 0 1 -5 5 h-18 a5 5 0 0 1 -5 -5 v-8 a5 5 0 0 1 5 -5 z "
        "M44 27 h8 a2 2 0 0 1 0 4 h-8 a2 2 0 0 1 0 -4 z")
CHECK = "M70.5 12.5 L72.3 10.7 L74.8 13.2 L79.8 8 L81.6 9.8 L74.8 16.4 z"
LEG = '<rect x="39" y="36" width="8" height="10" rx="4" fill="#eef2fc"/><rect x="49" y="36" width="8" height="10" rx="4" fill="#eef2fc"/><rect x="38" y="44" width="10" height="4" rx="2" fill="#6f7ea8"/><rect x="49" y="44" width="10" height="4" rx="2" fill="#6f7ea8"/>'
LEG_BENT = ('<path d="M42 38 L37 43 L41 46 M54 38 L59 43 L55 46" stroke="#eef2fc" stroke-width="7" stroke-linecap="round" stroke-linejoin="round" fill="none"/>'
            '<rect x="38" y="44" width="8" height="4" rx="2" fill="#6f7ea8"/><rect x="52" y="44" width="8" height="4" rx="2" fill="#6f7ea8"/>')
ARM_L = '<rect x="31" y="22" width="7" height="16" rx="3.5" fill="#eef2fc"/>'
ARM_R = '<rect x="58" y="22" width="7" height="16" rx="3.5" fill="#eef2fc"/>'
LINE = ' stroke="#eef2fc" stroke-width="6" stroke-linecap="round" fill="none"'


def astro(legs=LEG, left=ARM_L, right=ARM_R, extra=""):
    # the pack behind the torso has the same stripe hole as the torso, so the state mask under the figure shows
    return ('<path d="%s" fill="#9aa8cc" fill-rule="evenodd"/>' % PACK + legs + left + right
            + '<path d="%s" fill="#fff" fill-rule="evenodd"/>' % TORSO + '<path d="%s" fill="#fff"/>' % HELMET
            + '<ellipse cx="49" cy="12.5" rx="7.5" ry="6" fill="url(#d-visor)"/><ellipse cx="46" cy="9" rx="3" ry="1.5" fill="#fff" opacity=".8"/>' + extra)


def p_fig_tablet():
    return astro(right="", extra='<path d="M58 25 L65 28"%s/><rect x="63" y="20" width="16" height="12" rx="2" fill="#0a1030" stroke="#8fe0ff" stroke-width="1.2"/>'
                 '<rect x="65" y="22" width="12" height="8" rx="1" fill="#8fe0ff" opacity=".85"/>' % LINE)


def p_fig_torch(frame):
    flame = "M83 27 l8 -3 l-3 4 l6 1 l-7 2 l-4 -2 z" if frame == 0 else "M83 27 l11 -2 l-5 4 l5 2 l-9 1 l-2 -1 z"
    return astro(right="", extra='<path d="M58 25 L72 27"%s/><rect x="70" y="24" width="11" height="6" rx="2" fill="#6f7ea8"/><rect x="80" y="25" width="3" height="4" fill="#3a4a8a"/>'
                 '<path d="%s" fill="#fff3a0"/>' % (LINE, flame))


def p_fig_flag():
    return astro(left="", extra='<path d="M36 25 L25 15"%s/><rect x="23" y="1" width="2" height="26" fill="#9aa8cc"/>'
                 '<path d="M23 2 h-15 l4.5 5 l-4.5 5 h15 z" fill="none" stroke="#0a1030" stroke-opacity=".6" stroke-width="1"/>' % LINE)


def p_fig_done():
    return astro(right="", extra='<path d="M58 26 L64 22"%s/><circle cx="64" cy="22" r="4" fill="#eef2fc"/><rect x="62" y="13" width="4.5" height="10" rx="2.2" fill="#eef2fc"/>'
                 '<path d="%s" fill="#fff"/>' % (LINE, CHECK))


def p_fig_drink():
    return astro(legs=LEG_BENT, right="", extra='<path d="M58 26 L62 26"%s/><rect x="60" y="15" width="10" height="14" rx="2.5" fill="#d8f4ff"/><rect x="60" y="20" width="10" height="3" fill="#6f7ea8"/>'
                 '<path d="M65 15 V9 H59.5" stroke="#fff" stroke-width="1.6" fill="none"/>' % LINE)


def p_fig_empty():
    return ('<circle cx="48" cy="1.5" r="2.2" fill="#9aa8cc"/><path d="M48 3 C42 12 56 21 48 31" stroke="#9aa8cc" stroke-width="2.2" fill="none" stroke-linecap="round"/>'
            '<rect x="44" y="31" width="8" height="6" rx="2" fill="#6f7ea8"/><path d="M46 37 v3 a3 3 0 0 0 6 0 v-1" stroke="#eef2fc" stroke-width="2" fill="none" stroke-linecap="round"/>')


def p_mask_band():
    return '<path d="M36.5 12 a11.5 11.5 0 0 1 23 0 h-4.5 a7 7 0 0 0 -14 0 z" fill="%s"/>' % W


def p_mask_chest():
    return '<path d="M43.5 26.5 h9 a2.5 2.5 0 0 1 0 5 h-9 a2.5 2.5 0 0 1 0 -5 z" fill="%s"/>' % W


def p_mask_flag():
    return '<path d="M23 2 h-15 l4.5 5 l-4.5 5 h15 z" fill="%s"/>' % W


def p_mask_tick():
    return '<path d="M85 12 a9 9 0 1 0 -18 0 a9 9 0 1 0 18 0 z %s" fill="%s" fill-rule="evenodd"/>' % (CHECK, W)


def p_glow_pool():
    return '<ellipse cx="48" cy="28" rx="46" ry="21" fill="url(#d-warm)"/>'


def p_mask_glow_needs():
    return '<ellipse cx="48" cy="26" rx="46" ry="23" fill="url(#m-red)"/>'


def p_glow_torch(frame):
    r = 10 if frame == 0 else 13
    return '<circle cx="82" cy="28" r="%d" fill="url(#d-spark)"/>' % r


# ---------------------------------------------------------------- No.Far, the drone with a brush
def p_nofar(frame):
    rx, ry = (16, 5) if frame == 0 else (11, 4)
    brush = "M290 296 l12 12 M296 292 l12 12 M302 290 l10 10" if frame == 0 else "M290 296 l9 15 M296 292 l9 15 M302 290 l6 14"
    return at(-194, -221, '<ellipse cx="214" cy="262" rx="%d" ry="%d" fill="url(#d-blue)"/><ellipse cx="290" cy="262" rx="%d" ry="%d" fill="url(#d-blue)"/>'
              '<rect x="230" y="238" width="44" height="30" rx="11" fill="#7ff5dc"/><rect x="236" y="268" width="32" height="20" rx="8" fill="#eef2fc"/>'
              '<circle cx="243" cy="252" r="3.5" fill="#0a1030"/><circle cx="261" cy="252" r="3.5" fill="#0a1030"/><path d="M252 238 v-10" stroke="#eef2fc" stroke-width="3"/>'
              '<circle cx="252" cy="225" r="4" fill="#ffd27a"/><path d="M268 280 L296 300" stroke="#eef2fc" stroke-width="4" stroke-linecap="round"/>'
              '<path d="%s" stroke="#ffd27a" stroke-width="2.5" stroke-linecap="round" fill="none"/>' % (rx, ry, rx, ry, brush))


# ---------------------------------------------------------------- the part table
def table():
    t = {
        "back": p_back, "wing_space": p_wing_space, "mast": p_mast, "shuttle": p_shuttle,
        "module": p_module, "module_empty": p_module_empty, "pod": p_pod,
        "fig_tablet": p_fig_tablet, "fig_torch_a": lambda: p_fig_torch(0), "fig_torch_b": lambda: p_fig_torch(1),
        "fig_flag": p_fig_flag, "fig_done": p_fig_done, "fig_drink": p_fig_drink, "fig_empty": p_fig_empty,
        "mask_band": p_mask_band, "mask_chest": p_mask_chest, "mask_flag": p_mask_flag, "mask_tick": p_mask_tick,
        "glow_pool": p_glow_pool, "mask_glow_needs": p_mask_glow_needs,
        "glow_torch_a": lambda: p_glow_torch(0), "glow_torch_b": lambda: p_glow_torch(1),
        "beacon_off": p_beacon_off, "beacon_on": p_beacon_on, "mask_beacon_glow": p_mask_beacon_glow, "mask_beacon_bulb": p_mask_beacon_bulb,
        "meter": p_meter, "nofar_a": lambda: p_nofar(0), "nofar_b": lambda: p_nofar(1),
    }
    if set(t) != set(BOX):
        raise SystemExit("the part table and the box table differ: %s" % sorted(set(t) ^ set(BOX)))
    return t


# ---------------------------------------------------------------- preview: the cast artboard, no text
def preview():
    def fig(cx, feet, state, pose, frame=0):
        x, y = cx - 48, feet - 48
        col = ST[state]
        b = ""
        if state == "needs":
            b += p_mask_glow_needs().replace("m-red", mid(col))
        b += p_glow_pool() if state != "needs" else ""
        b += p_mask_band().replace(W, col) + p_mask_chest().replace(W, col)
        if state == "needs":
            b += p_mask_flag().replace(W, col)
        if state == "done":
            b += p_mask_tick().replace(W, col)
        if pose == "torch":
            b += p_glow_torch(frame)
        b += {"tablet": p_fig_tablet, "torch": lambda: p_fig_torch(frame), "flag": p_fig_flag, "drink": p_fig_drink, "done": p_fig_done}[pose]()
        return at(x, y, b)

    o = [p_back(), at(1050, 56, p_mast()), at(16, 488, p_shuttle())]
    mods = [550, 440, 330]
    for base in mods:
        o.append(at(520, base - 100, p_module()))
    o.append(at(520, 220 - 100, p_module_empty()))
    o.append(at(366, 436, p_pod()))
    # the cast: GROUNDWORK idle, BURNMON a wait and a welder (torch), WEBSITE a tablet, HOLDING in the pod
    o.append(fig(725, 550 - 24, "idle", "drink"))
    o.append(fig(725, 440 - 24, "needs", "flag"))
    o.append(fig(945, 440 - 24, "working", "torch"))
    o.append(fig(725, 330 - 24, "working", "tablet"))
    o.append(fig(430, 528, "working", "tablet"))
    o.append(at(1030, 46, p_mask_beacon_glow().replace("m-red", mid(ST["needs"])).replace(W, ST["needs"])))
    o.append(at(1160, 146, p_mask_beacon_bulb().replace(W, ST["needs"])))
    o.append(at(1160, 146, p_beacon_on()))
    o.append(at(1078, 508, p_meter()))
    o.append(at(12, 226, p_nofar(0)))
    return svg((1360, 700), "".join(o))


def files():
    out = {}
    for name, fn in table().items():
        out["parts/%s.svg" % name] = svg(BOX[name], fn())
    out["preview.svg"] = preview()
    return out


def parts_json():
    rows = []
    for name in BOX:
        w, h = BOX[name]
        rows.append('  "%s": { "file": "parts/%s.svg", "w": %d, "h": %d%s }' % (name, name, w, h, ', "mask": true' if name in MASKS else ""))
    return "{\n" + ",\n".join(rows) + "\n}"


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--check", action="store_true")
    ap.add_argument("--parts-json", action="store_true")
    a = ap.parse_args()
    if a.parts_json:
        print(parts_json())
        return 0
    want = files()
    bad = []
    for rel, text in sorted(want.items()):
        path = os.path.join(OUT, rel.replace("/", os.sep))
        data = text.encode("ascii")
        if a.check:
            if not os.path.exists(path) or open(path, "rb").read() != data:
                bad.append(rel)
            continue
        os.makedirs(os.path.dirname(path), exist_ok=True)
        with open(path, "wb") as f:
            f.write(data)
    if a.check:
        for rel in bad:
            print("differs: " + rel)
        print("%d files checked, %d differ" % (len(want), len(bad)))
        return 1 if bad else 0
    print("wrote %d files under %s" % (len(want), OUT))
    return 0


if __name__ == "__main__":
    sys.exit(main())
