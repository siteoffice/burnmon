#!/usr/bin/env python3
"""site_art.py: the parts of the scene building-site-v2, drawn by script, day and night.

A port of the design script site_looks_gen.py (hub design source, our own drawing). Each part of
the plan C:\\ZND\\10_holding\\04_assets\\2026-12-07_dn_plan.md section 3 is one function per look
(a_ = day, c_ = night). One SVG per part and per set, with its own view box, goes to
herdr-app/scenes/building-site-v2/parts/day and parts/night under the same file names. A look that
lacks a part writes an SVG with no shape. No part holds a text element: every word of the scene is
live text drawn by the engine. The six mask parts draw white only, the engine tints them with a
state token. Standard library only. Run as: python -B site_art.py

  python -B site_art.py            write every file
  python -B site_art.py --check    exit 1 when a file on disk differs from the script
  python -B site_art.py --parts-json   print the parts table of stage.json

Geometry is the geometry of site_looks_gen.py. Parts that sit on a floor, a figure or a lane point
are drawn at one reference place (unit 0, feet at the origin, lane point at the origin); the stage
engine moves them. Drawn here, not copied from the script: the part split, the head cut at the brim
so a hat mask can lie under the figure, the masks, the night robot lowered by 4 so both looks share
one lane anchor.
"""
import argparse
import os
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
REPO = os.path.dirname(os.path.dirname(HERE))
OUT = os.path.join(REPO, "herdr-app", "scenes", "building-site-v2")
K = "#2b1b3d"
D = "#04080c"
R = "#ffb066"
W = "#FFFFFF"
ST = {"working": "#ffb020", "needs": "#ff5a4d", "done": "#4da3ff", "idle": "#aab4c8"}
T0 = 476  # floor top of unit 0, the reference for every floor part

# ---------------------------------------------------------------- gradients, by id
REG = {}


def lin(i, x1, y1, x2, y2, stops, units=""):
    s = "".join('<stop offset="%s" stop-color="%s"%s/>' % (o, c, (' stop-opacity="%s"' % a) if a is not None else "") for o, c, a in stops)
    REG[i] = '<linearGradient id="%s" x1="%s" y1="%s" x2="%s" y2="%s"%s>%s</linearGradient>' % (i, x1, y1, x2, y2, units, s)


def rad(i, stops, extra=""):
    s = "".join('<stop offset="%s" stop-color="%s"%s/>' % (o, c, (' stop-opacity="%s"' % a) if a is not None else "") for o, c, a in stops)
    REG[i] = '<radialGradient id="%s"%s>%s</radialGradient>' % (i, extra, s)


SKY = [(0, "#2b2a5c", None), (".42", "#8a3f7c", None), (".74", "#ff8a5c", None), (1, "#ffd98a", None)]
lin("a-sky", 0, 0, 0, 1, SKY)
lin("a-sky-w", 0, 0, 0, 700, SKY, ' gradientUnits="userSpaceOnUse"')
rad("a-sun", [(0, "#fffbe0", None), (".25", "#ffe08a", None), (1, "#ffb45c", 0)])
# The sun glow of the backdrop: the same colours, but the paint is gone at half the radius, so the glow
# ends 40 px inside the left edge and the backdrop edge never cuts it (DR.02, F1).
rad("a-sun-b", [(0, "#fffbe0", None), (".125", "#ffe08a", None), (".5", "#ffb45c", 0)])
# The cast shadow of the building fades out before the right edge (DR.02, F1).
lin("a-shade", 1200, 0, 1360, 0, [(0, "#1c1030", ".35"), (1, "#1c1030", 0)], ' gradientUnits="userSpaceOnUse"')
rad("a-red", [(0, "#ff6a5a", ".9"), (1, "#ff6a5a", 0)])
lin("a-room", 0, 0, 1, 0, [(0, "#ffe7b0", None), (".5", "#f7b98a", None), (1, "#c9779a", None)])
GND = [(0, "#5a3470", None), (1, "#2b1b3d", None)]
lin("a-gnd", 0, 0, 0, 1, GND)
lin("a-gnd-w", 0, 600, 0, 700, GND, ' gradientUnits="userSpaceOnUse"')
lin("a-ray", 0, 0, 1, 0, [(0, "#fff3c4", ".5"), (1, "#fff3c4", 0)])
CSKY = [(0, "#03090f", None), (".6", "#0a2a36", None), (1, "#1c5560", None)]
lin("c-sky", 0, 0, 0, 1, CSKY)
lin("c-sky-w", 0, 40, 0, 660, CSKY, ' gradientUnits="userSpaceOnUse"')
rad("c-back", [(0, "#ffd09a", None), (".18", "#ff9a4d", ".85"), (".55", "#ff7a2d", ".22"), (1, "#ff7a2d", 0)])
lin("c-shaft", 0, 1, 0, 0, [(0, "#ffc48a", ".5"), (1, "#ffc48a", 0)])
rad("c-pool", [(0, "#ffcf8a", ".7"), (1, "#ffcf8a", 0)])
rad("c-blue", [(0, "#e8fbff", None), (".25", "#7fd8ff", ".7"), (1, "#3fb0ff", 0)])
rad("c-vig", [(".55", "#000", 0), (1, "#000", ".85")], ' r=".75"')
lin("c-wet", 0, 0, 0, 1, [(0, "#ff9a4d", ".55"), (1, "#ff9a4d", 0)])
# A reflection fades to nothing on every side: a half ellipse hanging from the street edge (DR.02, F3).
rad("c-wet-r", [(0, "#ff9a4d", ".55"), (1, "#ff9a4d", 0)])
rad("c-wet-red", [(0, "#ff3a2a", ".3"), (1, "#ff3a2a", 0)])
# The night backlight behind the building (DR.02, F2): strong over 616 px, gone before the stage edge.
rad("c-glow", [(0, "#ffb06a", ".7"), (".7", "#ff8a3d", ".3"), (1, "#ff8a3d", 0)])
# A shape that starts at the backdrop edge fades in from nothing (DR.06, P1).
lin("p-fade", 0, 0, 1, 0, [(0, "#010305", 0), (1, "#010305", 1)])


def vig_alpha(y):
    """The opacity of the night vignette at the left or right edge of the backdrop, y in design pixels.
    The vignette is a radial gradient over the 1360 by 620 rect, r .75, stops .55 (0) and 1 (.85)."""
    dx = 0.5 / 0.75
    dy = (y - 350) / 620.0 / 0.75
    a = 0.85 * ((dx * dx + dy * dy) ** 0.5 - 0.55) / 0.45
    return round(max(0.0, min(0.85, a)), 3)


# The same darkness for the wing, so no lighter band stands beside the backdrop edge (DR.02, F1).
lin("w-vig", 0, 40, 0, 660, [(round(k / 10.0, 1), "#000", vig_alpha(40 + 62 * k)) for k in range(11)], ' gradientUnits="userSpaceOnUse"')
# white gradients for the masks, alpha only; the engine paints them with the state token
rad("m-a-red", [(0, W, ".9"), (1, W, 0)])
rad("m-c-red", [(0, W, None), (".3", W, ".6"), (1, W, 0)])


def tinted(col):
    """The two mask gradients in another colour, for the preview picture only."""
    h = col.lstrip("#").lower()
    rad("m-a-red-" + h, [(0, col, ".9"), (1, col, 0)])
    rad("m-c-red-" + h, [(0, col, None), (".3", col, ".6"), (1, col, 0)])
    return h


def mid(base, col):
    return base if col == W else base + "-" + tinted(col)


def defs_for(body):
    out = []
    pos = 0
    seen = set()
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
    x, y, w, h = box
    return '<svg xmlns="http://www.w3.org/2000/svg" viewBox="%d %d %d %d" width="%d" height="%d">%s%s</svg>\n' % (x, y, w, h, w, h, defs_for(body), body)


# ---------------------------------------------------------------- boxes, the union of both looks
FIG = (-66, -84, 132, 86)
BOX = {
    "back": (0, 0, 1360, 700), "back_glow": (340, 30, 880, 670), "wing_sky": (0, 0, 320, 600), "wing_street": (0, 600, 320, 100),
    "crane": (696, 0, 640, 604), "cones": (1270, 566, 62, 38), "truck": (26, 515, 278, 96),
    "girder_a": (732, 50, 136, 56), "girder_b": (732, 50, 136, 56),
    "floor": (498, 474, 584, 128), "floor_ground": (498, 474, 584, 128), "roof": (504, 456, 578, 22),
    "frame": (518, 476, 524, 110), "site_box": (546, 552, 50, 32), "bricks": (926, 546, 102, 40),
    "hut": (297, 494, 141, 124),
    "fig_work": FIG, "fig_weld_a": FIG, "fig_weld_b": FIG, "fig_needs": FIG, "fig_done": FIG,
    "fig_idle": FIG, "fig_empty": FIG, "mask_hat": FIG, "mask_flag": FIG, "mask_tick": FIG,
    "glow_pool": (-70, -116, 140, 140), "mask_glow_needs": (-23, -116, 124, 124),
    "glow_weld_a": (-142, -130, 380, 168), "glow_weld_b": (-142, -130, 380, 168),
    "lamp_off": (1096, 50, 48, 144), "lamp_on": (1096, 50, 48, 144),
    "mask_lamp_glow": (789, 42, 571, 260), "mask_lamp_bulb": (1096, 50, 48, 144),
    "meter": (1054, 384, 180, 216), "nofar_a": (-22, -8, 252, 84), "nofar_b": (-22, -8, 252, 84),
    "front_wet": (0, 600, 1360, 60), "front_rain": (0, 40, 1360, 620), "front_props": (0, 520, 1360, 140),
    "seam_street": (311, 600, 9, 100),
    "front_vignette": (0, 40, 1360, 620), "front_bars": (0, 0, 1360, 700),
}
# A part whose drawing changed gets a new file name: Herdr keeps a loaded picture until it restarts (rule Q4).
# The files of the old names (back.svg, wing_sky.svg, wing_street.svg, crane.svg, front_wet.svg,
# front_rain.svg) stay on disk, named by nothing; this script never deletes.
FILE = {"back": "back_r", "wing_sky": "wing_sky_r", "wing_street": "wing_street_r", "crane": "crane_r",
        "front_wet": "front_wet_f", "front_rain": "front_rain_r", "front_props": "front_props_e", "seam_street": "seam_street_o"}
MASKS = ["mask_hat", "mask_flag", "mask_tick", "mask_glow_needs", "mask_lamp_glow", "mask_lamp_bulb"]
NONE = ""


# ---------------------------------------------------------------- look 1: cartoon, day
def a_back():
    return ('<rect width="1360" height="700" fill="url(#a-sky)"/>'
            '<g fill="#fff" opacity=".8"><circle cx="90" cy="60" r="2"/><circle cx="310" cy="38" r="1.5"/><circle cx="520" cy="84" r="2"/><circle cx="700" cy="20" r="1.5"/><circle cx="1010" cy="22" r="2"/><circle cx="1290" cy="96" r="1.5"/></g>'
            '<circle cx="170" cy="470" r="260" fill="url(#a-sun-b)"/><circle cx="170" cy="470" r="62" fill="#fff6cf"/>'
            '<g fill="#ffb0a0" opacity=".85"><ellipse cx="380" cy="150" rx="90" ry="20"/><ellipse cx="440" cy="134" rx="60" ry="20"/><ellipse cx="1150" cy="300" rx="110" ry="18"/><ellipse cx="1220" cy="284" rx="56" ry="18"/></g>'
            '<path d="M0 600 V500 h60 v-40 h50 v60 h70 v-90 h44 v70 h80 v-36 h60 v50 h90 v-70 h50 v40 h380 v-56 h60 v-44 h50 v80 h90 v-50 h70 v60 h80 v-80 h56 v106 H1360 V600 z" fill="#6a3f86"/>'
            '<g fill="#ffd98a" opacity=".9"><rect x="196" y="446" width="8" height="10"/><rect x="214" y="470" width="8" height="10"/><rect x="72" y="476" width="8" height="10"/><rect x="1118" y="436" width="8" height="10"/><rect x="1312" y="452" width="8" height="10"/><rect x="456" y="474" width="8" height="10"/></g>'
            '<rect y="600" width="1360" height="100" fill="url(#a-gnd)"/>'
            '<path d="M0 652 H1360" stroke="#ffd98a" stroke-width="4" stroke-dasharray="40 30" opacity=".5"/>'
            '<path d="M1040 600 L1360 640 V700 H760 L520 600 z" fill="url(#a-shade)"/>'
            '<path d="M170 470 L1360 200 V400 z" fill="url(#a-ray)" opacity=".35"/><path d="M170 470 L1360 520 V600 z" fill="url(#a-ray)" opacity=".25"/>')


def a_wing_sky():
    # The band is the skyline of the backdrop at its edge (500 high on both sides), same colour (F1).
    return ('<rect width="320" height="600" fill="url(#a-sky-w)"/>'
            '<g fill="#fff" opacity=".8"><circle cx="60" cy="64" r="2"/><circle cx="170" cy="34" r="1.5"/><circle cx="250" cy="104" r="2"/></g>'
            '<rect y="500" width="320" height="100" fill="#6a3f86"/>')


def a_wing_street():
    return ('<rect y="600" width="320" height="100" fill="url(#a-gnd-w)"/>'
            '<path d="M0 652 H320" stroke="#ffd98a" stroke-width="4" stroke-dasharray="40 30" opacity=".5"/>')


def a_crane():
    return ('<g stroke="%s" stroke-width="4" stroke-linejoin="round" stroke-linecap="round">'
            '<rect x="1230" y="76" width="44" height="524" fill="#ffc934"/><path d="M1230 600 L1274 542 L1230 484 L1274 426 L1230 368 L1274 310 L1230 252 L1274 194 L1230 136 L1274 82" fill="none" stroke-width="3"/>'
            '<rect x="700" y="40" width="630" height="16" rx="4" fill="#ffc934"/><path d="M1252 6 L760 40 M1252 6 L1320 40 M1252 6 V40" fill="none" stroke-width="3"/>'
            '<rect x="1218" y="56" width="68" height="42" rx="8" fill="#ffc934"/><rect x="1228" y="64" width="28" height="20" rx="4" fill="#bfeaff"/></g>') % K


def a_cone(x):
    return ('<g transform="translate(%d 600)" stroke="%s" stroke-width="3" stroke-linejoin="round"><path d="M-12 0 L-4 -30 L4 -30 L12 0 z" fill="#ff7a3d"/>'
            '<rect x="-16" y="-3" width="32" height="6" rx="2" fill="#ff7a3d"/><path d="M-8 -14 h16" stroke="#fff" stroke-width="5"/></g>') % (x, K)


def a_cones():
    return a_cone(1316) + a_cone(1290)


def a_truck():
    return ('<g stroke="%s" stroke-width="4" stroke-linejoin="round"><rect x="30" y="548" width="118" height="42" rx="6" fill="#3fbf6a"/><rect x="148" y="558" width="48" height="32" rx="6" fill="#fff6e8"/>'
            '<rect x="158" y="564" width="26" height="14" rx="3" fill="#8fd4ff"/><rect x="44" y="528" width="30" height="20" rx="3" fill="#d9a066"/><rect x="80" y="522" width="34" height="26" rx="3" fill="#c98a4b"/>'
            '<circle cx="64" cy="594" r="13" fill="%s"/><circle cx="130" cy="594" r="13" fill="%s"/><circle cx="178" cy="594" r="13" fill="%s"/></g>') % (K, K, K, K)


def a_girder(frame):
    x, y = 800, 56
    rot = ' transform="rotate(%d %d %d)"' % (-5 if frame else 0, x, y)
    return ('<g stroke="%s" stroke-width="3" stroke-linejoin="round" stroke-linecap="round"%s><path d="M%d %d v6 M%d %d L%d %d L%d %d" fill="none"/>'
            '<rect x="%d" y="%d" width="128" height="12" rx="4" fill="#ff9a3d"/></g>') % (K, rot, x, y, x - 22, y + 16, x, y + 6, x + 22, y + 16, x - 64, y + 16)


def a_floor(ground):
    T = T0
    beam = ('<rect x="500" y="%d" width="560" height="18" rx="6" fill="#8a6a9e"/>' % (T + 106)) if ground else ('<rect x="506" y="%d" width="548" height="18" rx="6" fill="#2fbf9b"/>' % (T + 106))
    rail = '<path d="M1074 %d V%d" fill="none"/>' % (T, T + 124) + ('' if ground else '<path d="M1040 %d h34" fill="none"/>' % (T + 114))
    ladder = '<path d="M1052 490 l20 108 M1054 580 h17 M1056 556 h14 M1058 532 h12 M1060 508 h10" fill="none" stroke-width="3"/>' if ground else ''
    return ('<g stroke="%s" stroke-width="4" stroke-linejoin="round" stroke-linecap="round">'
            '<rect x="520" y="%d" width="520" height="106" fill="url(#a-room)"/><path d="M693 %d V%d M866 %d V%d" fill="none" stroke-width="3" opacity=".3"/>%s'
            '<path d="M521 %d V%d" fill="none" stroke="#fff3c4" stroke-width="6" opacity=".75"/>%s%s</g>') % (K, T, T, T + 106, T, T + 106, beam, T + 4, T + 122, rail, ladder)


def a_roof():
    T = T0
    return ('<g stroke="%s" stroke-width="4" stroke-linejoin="round" stroke-linecap="round"><rect x="506" y="%d" width="548" height="18" rx="6" fill="#2fbf9b"/>'
            '<path d="M1074 %d V%d" fill="none"/><path d="M1040 %d h34" fill="none"/></g>') % (K, T - 18, T - 18, T, T - 10)


def a_frame():
    T = T0
    return ('<path d="M524 %d V%d H1036 V%d M694 %d V%d M866 %d V%d M524 %d L694 %d M694 %d L866 %d M866 %d L1036 %d" fill="none" stroke="#7d8fc4" stroke-width="6" stroke-linejoin="round" stroke-linecap="round"/>'
            % (T + 106, T + 4, T + 106, T + 4, T + 106, T + 4, T + 106, T + 106, T + 4, T + 106, T + 4, T + 106, T + 4))


def a_site_box():
    return '<rect x="548" y="554" width="46" height="28" rx="5" fill="#4a5a94" stroke="%s" stroke-width="4" stroke-linejoin="round"/>' % K


def a_bricks():
    return ('<g stroke="%s" stroke-width="4" stroke-linejoin="round" fill="#e2603c"><rect x="930" y="566" width="30" height="16" rx="3"/><rect x="962" y="566" width="30" height="16" rx="3"/>'
            '<rect x="946" y="550" width="30" height="16" rx="3"/><rect x="994" y="566" width="30" height="16" rx="3"/></g>') % K


def a_hut():
    x = 330
    return ('<g stroke="%s" stroke-width="4" stroke-linejoin="round"><path d="M%d 532 L%d 496 L%d 532 z" fill="#c9779a"/><rect x="%d" y="530" width="96" height="68" fill="#ffe7b0"/>'
            '<rect x="%d" y="544" width="34" height="28" rx="5" fill="#fff6cf"/><path d="M%d 544 v28 M%d 558 h34" fill="none"/><rect x="%d" y="548" width="30" height="50" rx="4" fill="#5a3470"/></g>'
            % (K, x - 10, x + 48, x + 106, x, x + 10, x + 27, x + 10, x + 56))


def a_fig_head(eyes):
    return ('<rect x="-14" y="-10" width="11" height="10" rx="3" fill="%s"/><rect x="3" y="-10" width="11" height="10" rx="3" fill="%s"/>'
            '<rect x="-17" y="-48" width="34" height="40" rx="13" fill="#2fd4b0"/>'
            '<path d="M-15.87 -60 A16 16 0 0 0 15.87 -60 Z" fill="#ffd9b0"/>'
            '<path d="M-18 -64 a18 17 0 0 1 36 0 z" fill="none"/><rect x="-22" y="-66" width="44" height="6" rx="3" fill="none"/>%s') % (K, K, eyes)


A_EYES = '<circle cx="-6" cy="-58" r="2" fill="#2b1b3d" stroke="none"/><circle cx="6" cy="-58" r="2" fill="#2b1b3d" stroke="none"/><path d="M-5 -52 q5 5 10 0" fill="none"/>'
A_SLEEP = '<path d="M-9 -58 h6 M3 -58 h6" fill="none"/><path d="M-4 -52 h8" fill="none"/>'


def a_fig(state, frame=0):
    eyes, ex = A_EYES, ""
    if state == "working":
        ex = '<rect x="5" y="-40" width="24" height="17" rx="3" fill="#2b1b3d"/><rect x="8.5" y="-36.5" width="17" height="10" rx="1.5" fill="#5ef0cf" stroke="none"/>'
    elif state == "weld":
        rays = "l10 -12 M46 -46 l14 2 M46 -46 l6 14 M46 -46 l-4 -14" if frame == 0 else "l14 -6 M46 -46 l8 10 M46 -46 l-2 14 M46 -46 l4 -16"
        ex = '<path d="M14 -34 L36 -43" fill="none" stroke-width="7"/><path d="M46 -46 %s" fill="none" stroke="#fff3a0" stroke-width="4"/>' % rays
    elif state == "needs":
        ex = '<path d="M14 -36 L28 -44" fill="none" stroke-width="7"/><path d="M30 -28 V-68" fill="none"/><path d="M30 -68 h24 l-7 9 l7 9 h-24 z" fill="none"/>'
    elif state == "done":
        ex = '<path d="M14 -38 L25 -50" fill="none" stroke-width="7"/><rect x="21" y="-62" width="9" height="13" rx="4.5" fill="#ffd9b0"/><circle cx="36" cy="-58" r="10" fill="none"/><path d="M31 -58 l4 4 l7 -8" fill="none" stroke="#fff"/>'
    elif state == "idle":
        eyes = A_SLEEP
        ex = '<rect x="15" y="-38" width="13" height="13" rx="3" fill="#fff"/><path d="M19 -44 q4 -6 0 -12 M26 -44 q4 -6 0 -12" fill="none" stroke="#fff"/>'
    return '<g stroke="%s" stroke-width="3" stroke-linejoin="round" stroke-linecap="round">%s%s</g>' % (K, a_fig_head(eyes), ex)


def a_fig_empty():
    return ('<g stroke="%s" stroke-width="3" stroke-linejoin="round"><rect x="-19" y="-26" width="38" height="26" rx="4" fill="#c98a4b"/><path d="M-19 -13 h38" fill="none"/>'
            '<path d="M-16 -27 a16 15 0 0 1 32 0 z" fill="#e8ecf5"/><rect x="-20" y="-30" width="40" height="6" rx="3" fill="#e8ecf5"/></g>') % K


def a_mask_hat(col=W):
    return '<path d="M-18 -64 a18 17 0 0 1 36 0 z" fill="%s"/><rect x="-22" y="-66" width="44" height="6" rx="3" fill="%s"/>' % (col, col)


def a_mask_flag(col=W):
    return '<path d="M30 -68 h24 l-7 9 l7 9 h-24 z" fill="%s"/>' % col


def a_mask_tick(col=W):
    return ('<path fill-rule="evenodd" d="M26 -58 a10 10 0 1 0 20 0 a10 10 0 1 0 -20 0 Z M30.5 -57.5 L32.25 -59.25 L34.75 -56.75 L39.75 -62 L41.5 -60.25 L34.75 -53.25 Z" fill="%s"/>' % col)


def a_glow_needs(col=W):
    return '<circle cx="38" cy="-54" r="40" fill="url(#%s)"/>' % mid("m-a-red", col)


def a_glow_weld(frame):
    return '<circle cx="46" cy="-46" r="%d" fill="url(#a-sun)" opacity=".85"/>' % (30 if frame == 0 else 38)


def a_lamp_cable():
    return '<path d="M1120 56 V124" fill="none" stroke="%s" stroke-width="3"/>' % K


def a_lamp_off():
    return a_lamp_cable() + ('<g stroke="%s" stroke-width="4" stroke-linejoin="round"><rect x="1108" y="120" width="24" height="12" rx="3" fill="#8a6a9e"/><circle cx="1120" cy="150" r="20" fill="#5a3470"/></g>' % K)


def a_lamp_on():
    return (a_lamp_cable() + ('<g stroke="%s" stroke-width="4" stroke-linejoin="round"><rect x="1108" y="120" width="24" height="12" rx="3" fill="#8a6a9e"/><circle cx="1120" cy="150" r="20" fill="none"/></g>' % K)
            + '<path d="M1110 142 q6 -8 14 -4" fill="none" stroke="#ffd0c8" stroke-width="3" stroke-linecap="round"/>')


def a_mask_lamp_glow(col=W):
    return '<circle cx="1120" cy="150" r="88" fill="url(#%s)"/>' % mid("m-a-red", col)


def a_mask_lamp_bulb(col=W):
    return '<circle cx="1120" cy="150" r="20" fill="%s"/>' % col


def a_meter():
    return ('<g stroke="%s" stroke-width="4" stroke-linejoin="round"><path d="M1108 520 V600 M1192 520 V600" fill="none"/><rect x="1086" y="424" width="128" height="100" rx="10" fill="%s"/>'
            '<rect x="1094" y="432" width="112" height="84" rx="6" fill="#3a2a5c" stroke="#ffc934" stroke-width="2"/></g>') % (K, K)


def a_nofar(frame):
    arm = '<path d="M20 44 l12 8" fill="none"/>' if frame == 0 else '<path d="M20 44 l14 -2" fill="none"/>'
    return ('<g stroke="%s" stroke-width="3" stroke-linejoin="round" stroke-linecap="round"><path d="M0 12 v-10" fill="none"/><circle cx="0" cy="0" r="4" fill="#ffc934"/>'
            '<rect x="-20" y="12" width="40" height="28" rx="8" fill="#5ef0cf"/><rect x="-16" y="42" width="32" height="24" rx="6" fill="#e8eefc"/>'
            '<rect x="-14" y="66" width="10" height="8" rx="2" fill="%s"/><rect x="%d" y="66" width="10" height="8" rx="2" fill="%s"/>'
            '<circle cx="-8" cy="25" r="3" fill="%s"/><circle cx="8" cy="25" r="3" fill="%s"/>%s</g>') % (K, K, 4 if frame == 0 else 8, K, K, K, arm)


# ---------------------------------------------------------------- look 3: cinema, night
def c_back():
    return ('<rect y="40" width="1360" height="620" fill="url(#c-sky)"/>'
            '<g fill="#cfe9ff"><circle cx="120" cy="100" r="1.4"/><circle cx="340" cy="76" r="1"/><circle cx="470" cy="150" r="1.4"/><circle cx="1180" cy="210" r="1"/><circle cx="1320" cy="170" r="1.4"/><circle cx="640" cy="62" r="1"/></g>'
            '<circle cx="780" cy="610" r="540" fill="url(#c-back)"/>'
            '<path d="M0 600 V520 h70 v-30 h50 v44 h90 v-70 h40 v56 h110 v-40 h70 v40 h700 v-52 h50 v-36 h60 v70 h60 v18 h60 V600 z" fill="#051219"/>'
            '<g fill="url(#c-shaft)"><path d="M700 610 L400 40 H500 z"/><path d="M740 610 L600 40 H680 z"/><path d="M780 610 L770 40 H850 z"/><path d="M820 610 L950 40 H1040 z"/><path d="M860 610 L1140 40 H1250 z"/><path d="M660 610 L220 40 H300 z" opacity=".6"/></g>')


def c_back_glow():
    return '<circle cx="780" cy="470" r="440" fill="url(#c-glow)"/>'


def c_wing_sky():
    # The skyline band (520 high at both edges of the backdrop) and the vignette of the edge (F1).
    return ('<rect y="40" width="320" height="560" fill="url(#c-sky-w)"/>'
            '<g fill="#cfe9ff"><circle cx="60" cy="100" r="1.4"/><circle cx="170" cy="76" r="1"/><circle cx="260" cy="150" r="1.4"/></g>'
            '<rect y="520" width="320" height="80" fill="#051219"/>'
            '<rect y="40" width="320" height="560" fill="url(#w-vig)"/>'
            '<rect width="320" height="40" fill="#000"/>')


def c_wing_street():
    return ('<rect y="600" width="320" height="60" fill="#030a0f"/><rect y="600" width="320" height="60" fill="url(#w-vig)"/>'
            '<rect y="660" width="320" height="40" fill="#000"/>')


def c_crane():
    return ('<g fill="%s"><rect x="1232" y="80" width="30" height="520"/><rect x="700" y="66" width="620" height="12"/><rect x="1222" y="78" width="52" height="34"/><path d="M1247 46 L760 68 M1247 46 L1316 68" fill="none" stroke="%s" stroke-width="3"/></g>'
            '<path d="M1232 600 L1262 548 L1232 496 L1262 444 L1232 392 L1262 340 L1232 288 L1262 236 L1232 184 L1262 132" stroke="#12303a" stroke-width="2" fill="none"/>'
            '<g fill="#ff3a2a"><circle cx="1247" cy="46" r="3"/><circle cx="702" cy="64" r="2.5"/><circle cx="1318" cy="64" r="2.5"/></g>'
            # The glow cannot reach the crane, so a thin amber rim shows its mast (the edge that faces the
            # building) and its jib (the top edge), as the beams of the floors have (DR.02, F2).
            '<path d="M1232 80 V600" fill="none" stroke="%s" stroke-width="1.4" opacity=".9"/>'
            '<path d="M700 66 H1320" fill="none" stroke="%s" stroke-width="1.4" opacity=".9"/>') % (D, D, R, R)


def c_truck():
    return ('<g fill="%s"><rect x="30" y="552" width="150" height="40"/><rect x="180" y="562" width="34" height="30"/><circle cx="66" cy="596" r="12"/><circle cx="150" cy="596" r="12"/></g>'
            '<rect x="30" y="566" width="5" height="12" fill="#ff3a2a"/><path d="M214 574 L300 562 V592 z" fill="#fff2d0" opacity=".22"/>') % D


def c_girder(frame):
    x, y = 800, 78
    rot = ' transform="rotate(%d %d %d)"' % (-5 if frame else 0, x, y)
    return ('<g fill="%s"%s><rect x="%d" y="%d" width="2" height="8"/><rect x="%d" y="%d" width="132" height="8"/><path d="M%d %d h132" fill="none" stroke="%s" stroke-width="1" opacity=".7"/></g>'
            % (D, rot, x - 1, y, x - 66, y + 8, x - 66, y + 8, R))


def c_floor():
    T = T0
    return ('<rect x="520" y="%d" width="520" height="124" fill="#061018" opacity=".86"/>'
            '<rect x="506" y="%d" width="548" height="18" fill="%s"/><path d="M506 %d H1054" fill="none" stroke="%s" stroke-width="1.6"/>'
            '<g fill="%s"><rect x="516" y="%d" width="8" height="124"/><rect x="689" y="%d" width="6" height="124"/><rect x="863" y="%d" width="6" height="124"/><rect x="1036" y="%d" width="8" height="124"/><rect x="1062" y="%d" width="6" height="124"/></g>'
            '<path d="M1044 %d V%d" fill="none" stroke="%s" stroke-width="1.4" opacity=".6"/>') % (T, T + 106, D, T + 106, R, D, T, T, T, T, T, T, T + 124, R)


def c_roof():
    T = T0
    return ('<rect x="506" y="%d" width="548" height="18" fill="%s"/><path d="M506 %d H1054" fill="none" stroke="%s" stroke-width="1.6"/><rect x="1062" y="%d" width="6" height="18" fill="%s"/>'
            % (T - 18, D, T - 18, R, T - 18, D))


def c_frame():
    T = T0
    return ('<g fill="none"><path d="M524 %d V%d H1036 V%d M694 %d V%d M866 %d V%d M524 %d L694 %d M694 %d L866 %d M866 %d L1036 %d" stroke="#0a1a22" stroke-width="7"/>'
            '<path d="M524 %d H1036 M694 %d V%d M866 %d V%d" stroke="%s" stroke-width="1.5" opacity=".9"/></g>'
            % (T + 106, T + 4, T + 106, T + 4, T + 106, T + 4, T + 106, T + 106, T + 4, T + 106, T + 4, T + 106, T + 4, T + 4, T + 4, T + 106, T + 4, T + 106, R))


def c_bricks():
    return '<g fill="%s" stroke="%s" stroke-width="1.4"><rect x="930" y="566" width="28" height="16"/><rect x="960" y="566" width="28" height="16"/><rect x="945" y="550" width="28" height="16"/></g>' % (D, R)


def c_hut():
    x = 330
    return ('<circle cx="%d" cy="558" r="60" fill="url(#c-pool)"/><g fill="%s"><path d="M%d 532 L%d 498 L%d 532 z"/><rect x="%d" y="530" width="96" height="70"/></g>'
            '<rect x="%d" y="544" width="34" height="28" fill="#ffd9a0"/><path d="M%d 544 v28" fill="none" stroke="%s" stroke-width="3"/>'
            % (x + 27, D, x - 10, x + 48, x + 106, x, x + 10, x + 27, D))


C_BASE = 'fill="%s" stroke="%s" stroke-width="1.6" stroke-linejoin="round" stroke-linecap="round"' % (D, R)


def c_fig(state, frame=0):
    pre, ex = "", ""
    if state == "working":
        pre = '<circle cx="16" cy="-34" r="30" fill="#7ff5dc" opacity=".14"/>'
        ex = '<rect x="5" y="-40" width="24" height="17" rx="2"/><rect x="8.5" y="-36.5" width="17" height="10" fill="#7ff5dc" stroke="none"/>'
    elif state == "weld":
        rays = "l14 -18 M48 -46 l20 6 M48 -46 l8 20 M48 -46 l-8 -20" if frame == 0 else "l20 -8 M48 -46 l12 16 M48 -46 l-4 20 M48 -46 l6 -22"
        ex = ('<path d="M14 -34 L40 -44" fill="none" stroke="%s" stroke-width="7"/><circle cx="48" cy="-46" r="5.5" fill="#fff" stroke="none"/>'
              '<path d="M48 -46 %s" stroke="#e8fbff" fill="none"/>') % (D, rays)
    elif state == "needs":
        ex = '<path d="M14 -36 L28 -44" fill="none" stroke="%s" stroke-width="7"/><path d="M30 -28 V-68" fill="none" stroke="#ff8a78"/>' % D
    elif state == "done":
        ex = '<path d="M14 -38 L25 -52" fill="none" stroke="%s" stroke-width="7"/><path d="M31 -58 l4 4 l7 -8" fill="none" stroke="#fff" stroke-width="2.2"/>' % D
    elif state == "idle":
        ex = '<rect x="15" y="-38" width="12" height="12" rx="2"/><path d="M19 -44 q4 -6 0 -12 M25 -44 q4 -6 0 -12" fill="none" stroke="#ffe6c4" stroke-width="1.3" opacity=".7"/>'
    return (pre + '<g %s><rect x="-13" y="-10" width="10" height="10" rx="2"/><rect x="3" y="-10" width="10" height="10" rx="2"/><rect x="-16" y="-48" width="32" height="40" rx="12"/>'
            '<path d="M-13.96 -61 A14 14 0 0 0 13.96 -61 Z"/>%s</g>') % (C_BASE, ex)


def c_fig_empty():
    return ('<g %s><rect x="-19" y="-26" width="38" height="26" rx="2"/><path d="M-19 -13 h38" fill="none"/><path d="M-16 -27 a16 15 0 0 1 32 0 z" fill="#5a6876" stroke="none"/>'
            '<rect x="-20" y="-30" width="40" height="5" rx="2" fill="#5a6876" stroke="none"/></g>') % C_BASE


def c_mask_hat(col=W):
    return '<path d="M-17 -64 a17 16 0 0 1 34 0 z" fill="%s"/><rect x="-21" y="-66" width="42" height="5" rx="2" fill="%s"/>' % (col, col)


def c_mask_flag(col=W):
    return a_mask_flag(col)


def c_mask_tick(col=W):
    return a_mask_tick(col)


def c_glow_pool():
    return '<circle cx="0" cy="-46" r="66" fill="url(#c-pool)"/>'


def c_glow_needs(col=W):
    return '<circle cx="40" cy="-54" r="61" fill="url(#%s)" opacity=".85"/>' % mid("m-c-red", col)


def c_glow_weld(frame):
    return ('<circle cx="48" cy="-46" r="%d" fill="url(#c-blue)"/><ellipse cx="48" cy="-46" rx="%d" ry="2.2" fill="#bfeeff" opacity=".8"/>'
            % (70 if frame == 0 else 84, 150 if frame == 0 else 190))


def c_lamp_off():
    return '<rect x="1118" y="78" width="2" height="80" fill="%s"/><circle cx="1119" cy="172" r="15" fill="#1a2a33" stroke="#3a4a55" stroke-width="1.5"/>' % D


def c_lamp_on():
    return '<rect x="1118" y="78" width="2" height="80" fill="%s"/><circle cx="1119" cy="172" r="15" fill="#ffd8d0"/>' % D


def c_mask_lamp_glow(col=W):
    return ('<circle cx="1119" cy="172" r="130" fill="url(#%s)"/><ellipse cx="1119" cy="172" rx="330" ry="3" fill="%s" opacity=".85"/>'
            '<ellipse cx="1119" cy="172" rx="120" ry="7" fill="%s" opacity=".5"/>') % (mid("m-c-red", col), col, col)


def c_meter():
    return ('<rect x="1082" y="430" width="124" height="88" fill="#04080c" stroke="#3fe0c8" stroke-width="1.5"/><path d="M1106 518 V600 M1182 518 V600" fill="none" stroke="#04080c" stroke-width="5"/>'
            '<circle cx="1144" cy="474" r="90" fill="#3fe0c8" opacity=".08"/>')


def c_nofar(frame):
    beam = '<path d="M12 8 L230 -4 V24 z" fill="#d8fff8" opacity="%s"/>' % (".18" if frame == 0 else ".26")
    return ('<g transform="translate(0 4)">%s<rect x="-12" y="0" width="24" height="16" rx="5" fill="%s" stroke="#7ff5dc" stroke-width="1.4"/>'
            '<rect x="-10" y="16" width="20" height="14" rx="4" fill="%s" stroke="#7ff5dc" stroke-width="1.4"/><circle cx="%d" cy="8" r="2.5" fill="#d8fff8"/></g>'
            % (beam, D, D, 6 if frame == 0 else 8))


def c_front_wet():
    # Each reflection is a half ellipse that hangs from the street edge and fades on every side (F3).
    return ('<rect y="600" width="1360" height="60" fill="#030a0f"/>'
            '<ellipse cx="590" cy="600" rx="46" ry="52" fill="url(#c-wet-r)"/><ellipse cx="745" cy="600" rx="66" ry="52" fill="url(#c-wet-r)"/>'
            '<ellipse cx="925" cy="600" rx="38" ry="52" fill="url(#c-wet-r)"/>'
            '<ellipse cx="1120" cy="600" rx="30" ry="44" fill="url(#c-wet-red)"/>')


def c_front_rain():
    return ('<g fill="#fff" opacity=".05"><ellipse cx="400" cy="588" rx="380" ry="16"/><ellipse cx="1040" cy="570" rx="300" ry="14"/></g>'
            '<g stroke="#bfe6ff" stroke-width="1" opacity=".1"><path d="M100 50 l-30 120 M260 90 l-30 120 M420 200 l-30 120 M560 60 l-30 120 M880 300 l-30 120 M1010 100 l-30 120 M1200 260 l-30 120 M1320 90 l-30 120 M180 330 l-30 120 M1120 420 l-30 120 M40 380 l-30 120" fill="none"/></g>')


def c_front_props():
    # The wedge at the left edge fades in from nothing at x 0, so the backdrop is as dark as its wing where
    # they meet (DR.06, P1).
    return ('<g fill="#010305"><rect x="1282" y="520" width="34" height="140" rx="6"/><rect x="1258" y="550" width="82" height="10"/>'
            '<path d="M0 660 V580 q40 10 60 80 z" fill="url(#p-fade)"/></g>')


def c_front_vignette():
    return '<rect y="40" width="1360" height="620" fill="url(#c-vig)"/>'


def c_front_bars():
    return '<rect width="1360" height="40" fill="#000"/><rect y="660" width="1360" height="40" fill="#000"/>'


# ---------------------------------------------------------------- the part table: name -> (day, night)
def table():
    t = {
        "back": (a_back, c_back), "back_glow": (lambda: NONE, c_back_glow), "wing_sky": (a_wing_sky, c_wing_sky), "wing_street": (a_wing_street, c_wing_street),
        "crane": (a_crane, c_crane), "cones": (a_cones, lambda: NONE), "truck": (a_truck, c_truck),
        "girder_a": (lambda: a_girder(0), lambda: c_girder(0)), "girder_b": (lambda: a_girder(1), lambda: c_girder(1)),
        "floor": (lambda: a_floor(False), c_floor), "floor_ground": (lambda: a_floor(True), c_floor),
        "roof": (a_roof, c_roof), "frame": (a_frame, c_frame),
        "site_box": (a_site_box, lambda: NONE), "bricks": (a_bricks, c_bricks), "hut": (a_hut, c_hut),
        "fig_work": (lambda: a_fig("working"), lambda: c_fig("working")),
        "fig_weld_a": (lambda: a_fig("weld", 0), lambda: c_fig("weld", 0)),
        "fig_weld_b": (lambda: a_fig("weld", 1), lambda: c_fig("weld", 1)),
        "fig_needs": (lambda: a_fig("needs"), lambda: c_fig("needs")),
        "fig_done": (lambda: a_fig("done"), lambda: c_fig("done")),
        "fig_idle": (lambda: a_fig("idle"), lambda: c_fig("idle")),
        "fig_empty": (a_fig_empty, c_fig_empty),
        "mask_hat": (a_mask_hat, c_mask_hat), "mask_flag": (a_mask_flag, c_mask_flag), "mask_tick": (a_mask_tick, c_mask_tick),
        "glow_pool": (lambda: NONE, c_glow_pool), "mask_glow_needs": (a_glow_needs, c_glow_needs),
        "glow_weld_a": (lambda: a_glow_weld(0), lambda: c_glow_weld(0)), "glow_weld_b": (lambda: a_glow_weld(1), lambda: c_glow_weld(1)),
        "lamp_off": (a_lamp_off, c_lamp_off), "lamp_on": (a_lamp_on, c_lamp_on),
        "mask_lamp_glow": (a_mask_lamp_glow, c_mask_lamp_glow), "mask_lamp_bulb": (a_mask_lamp_bulb, lambda: NONE),
        "meter": (a_meter, c_meter),
        "nofar_a": (lambda: a_nofar(0), lambda: c_nofar(0)), "nofar_b": (lambda: a_nofar(1), lambda: c_nofar(1)),
        "front_wet": (lambda: NONE, c_front_wet), "front_rain": (lambda: NONE, c_front_rain),
        "front_props": (lambda: NONE, c_front_props), "seam_street": (a_wing_street, c_wing_street), "front_vignette": (lambda: NONE, c_front_vignette),
        "front_bars": (lambda: NONE, c_front_bars),
    }
    if set(t) != set(BOX):
        raise SystemExit("the part table and the box table differ: %s" % sorted(set(t) ^ set(BOX)))
    return t


# ---------------------------------------------------------------- preview: the day look, cast artboard
def preview():
    def at(dx, dy, body):
        return '<g transform="translate(%d %d)">%s</g>' % (dx, dy, body)

    slots = [590, 710, 830, 950]
    units = [("g", 1), ("b", 1), ("w", 1), ("s", 0)]
    agents = [(0, 1, "idle"), (1, 0, "needs"), (1, 2, "weld"), (2, 1, "working")]
    o = [a_back(), a_crane(), a_cones(), a_truck()]
    for i, (_, built) in enumerate(units):
        o.append(at(0, -124 * i, a_floor(i == 0) if built else a_frame()))
    o += [at(0, -124 * 2, a_roof()), a_site_box(), a_bricks(), a_hut(), a_girder(0)]
    o += [a_mask_lamp_glow("#ff5a4d"), a_mask_lamp_bulb("#ff5a4d"), a_lamp_on()]
    for i, s, st in agents:
        x, feet = slots[s], T0 - 124 * i + 106
        col = ST["working" if st in ("working", "weld") else st]
        if st == "needs":
            o.append(at(x, feet, a_glow_needs(col)))
        if st == "weld":
            o.append(at(x, feet, a_glow_weld(0)))
        o.append(at(x, feet, a_mask_hat(col)))
        if st == "needs":
            o.append(at(x, feet, a_mask_flag(col)))
        o.append(at(x, feet, a_fig(st, 0)))
    o.append(at(458, 598, a_mask_hat(ST["working"])))
    o.append(at(458, 598, a_fig("working")))
    o.append(a_meter())
    o.append(at(150, 606, a_nofar(0)))
    body = "".join(o)
    return svg((0, 0, 1360, 700), body)


def files():
    out = {}
    t = table()
    for name, (day, night) in t.items():
        out["parts/day/%s.svg" % FILE.get(name, name)] = svg(BOX[name], day())
        out["parts/night/%s.svg" % FILE.get(name, name)] = svg(BOX[name], night())
    out["preview.svg"] = preview()
    return out


def parts_json():
    rows = []
    for name in BOX:
        x, y, w, h = BOX[name]
        rows.append('  "%s": { "file": "%s.svg", "w": %d, "h": %d%s }' % (name, FILE.get(name, name), w, h, ', "mask": true' if name in MASKS else ""))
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
