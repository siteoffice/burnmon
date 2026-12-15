#!/usr/bin/env python3
"""metro_art.py: the parts of the scene metro (title "ZND lines"), drawn by script (a transit map and a station).

A port of the shapes of the design drawing Metro.svg (hub design source, our own drawing, run WA), brought to
the stage engine as the plan C:\\ZND\\10_holding\\04_assets\\2026-12-14_world-views-1_plan.md says: a station
cut open, a platform level per unit, a train per agent (the roof is the state colour, a mask), the signal
mast as the needs-you lamp, a departure board for the meter. The rail colour follows the floor place (green,
red, blue, then purple), not the unit: the engine paints a floor by its index. Trains stand and show speed
lines in two frames, they do not travel. Two sets: parts/day (cream map paper) and parts/night (navy map),
same names, same boxes, only the paint changes. No part holds a text element: the title, the signs and every
other word are live text of the engine. Hub Central is a layer of its own, so a Holding spot over it clears it.
Mask parts draw white only. Shared helpers come from cat_cafe_art.py. Standard library only.

  python -B metro_art.py            write every file (parts, stage.json, scene.json, preview.svg)
  python -B metro_art.py --check    exit 1 when a file on disk differs from the script
  python -B metro_art.py --png      also draw preview.png (1280 by 720) with PyMuPDF, when it is installed
"""
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from cat_cafe_art import (FIGB, FLOORB, FRAMEB, GLOWB, GLOWNB, HUTB, NOFARB, SCENES, ST, W, at, base_stage, demo_cast,  # noqa: E402
                          dumps, lin, maskgrad, parts_rows, rad, run, scene_json, svg)

NAME = "metro"
OUT = os.path.join(SCENES, NAME)
PAL = {
    "day": dict(paper="#F6F1E7", grid="#e9e1d0", ink="#1E2233", river="#CFE8F5", dots="#8fc0dc", shell="#cdbfa4", room=[(0, "#e6dcc8", None), (1, "#d9ccb2", None)],
                tile="#f7f1e4", edge="#ffd23f", green="#3FA34D", red="#E4572E", blue="#00A6D6", purple="#8E5BD9", navy="#274690", slab="#5a6070",
                lilac="#efe9f8", train="#fdfbf6", glass="#bcdcf2", platform="#8a8f9c", node="#F6F1E7", mast="#1E2233", off="#5a6070",
                board="#26304a", boardtxt="#ffb020", sub="#5a6070"),
    "night": dict(paper="#141a2e", grid="#1f2742", ink="#0a0e1c", river="#0f2442", dots="#5a8cc8", shell="#2a2c44", room=[(0, "#323650", None), (1, "#262a42", None)],
                  tile="#3a3f5c", edge="#c9a82a", green="#4fc060", red="#f06a40", blue="#20c0ee", purple="#a070e8", navy="#3a5ec0", slab="#3a4058",
                  lilac="#2a2848", train="#c9c4b8", glass="#ffe9a0", platform="#4a4f60", node="#d8d0bc", mast="#0a0e1c", off="#4a5068",
                  board="#0f1626", boardtxt="#ffb020", sub="#8a94b0"),
}
LAMPB = (1276, 84, 28, 28)
BOX = {
    "back": (0, 0, 1360, 700), "wing": (0, 0, 320, 700), "hub": (170, 574, 60, 60),
    "floor": FLOORB, "floor_ground": FLOORB, "floor_red": FLOORB, "floor_blue": FLOORB, "frame": FRAMEB, "roof": (504, 456, 578, 22), "hut": HUTB,
    "fig_work": FIGB, "fig_work_a": FIGB, "fig_work_b": FIGB, "fig_needs": FIGB, "fig_done": FIGB, "fig_idle": FIGB, "fig_empty": FIGB,
    "mask_hat": FIGB, "mask_flag": FIGB, "mask_tick": FIGB, "glow_pool": GLOWB, "mask_glow_needs": GLOWNB,
    "lamp_off": LAMPB, "lamp_on": LAMPB, "mask_lamp_glow": (1220, 28, 140, 140), "mask_lamp_bulb": LAMPB,
    "meter": (1090, 420, 136, 184), "nofar_a": NOFARB, "nofar_b": NOFARB,
}
MASKS = ["mask_hat", "mask_flag", "mask_tick", "mask_glow_needs", "mask_lamp_glow", "mask_lamp_bulb"]
for _l in ("day", "night"):
    lin("m-room-" + _l[0], PAL[_l]["room"])
rad("m-pool", [(0, "#ffe9a0", ".4"), (1, "#ffe9a0", 0)])


def grid(x0, x1, y0, rows, pitch_x, pitch_y, w, h, fill, opacity=None):
    """A tile grid as one path of rectangles (no pattern element)."""
    d = ""
    x = x0
    while x + w <= x1:
        for r in range(rows):
            d += "M%s %sh%sv%sh-%sz" % (x, y0 + r * pitch_y, w, h, w)
        x += pitch_x
    return '<path d="%s" fill="%s"%s/>' % (d, fill, (' opacity="%s"' % opacity) if opacity else "")


def map_grid(c, w, h):
    d = "".join("M%d 0V%d" % (x, h) for x in range(0, w + 1, 40)) + "".join("M0 %dH%d" % (y, w) for y in range(0, h + 1, 40))
    return '<path d="%s" fill="none" stroke="%s" stroke-width="1"/>' % (d, c["grid"])


def river(c, x0, x1):
    d = "M%d 640 C160 618 320 664 520 650 S900 616 1100 648 S1300 662 %d 636 V680 C1250 700 1100 676 900 668 S560 696 360 690 S120 664 %d 682 Z" % (x0, x1, x0)
    return '<path d="%s" fill="%s"/>' % (d, c["river"])


def p_back(l):
    c = PAL[l]
    i = c["ink"]
    o = ['<rect width="1360" height="700" fill="%s"/>' % c["paper"], map_grid(c, 1360, 700), river(c, -20, 1400)]
    if l == "night":
        o.append('<path d="M180 662 h0 M300 676 h0 M470 668 h0 M640 684 h0 M820 660 h0 M980 676 h0 M1140 664 h0 M1260 682 h0" stroke="%s" stroke-width="5" stroke-linecap="round" fill="none"/>' % c["dots"])
    o += ['<rect x="506" y="86" width="548" height="514" fill="%s" stroke="%s" stroke-width="4" stroke-linejoin="round"/>' % (c["shell"], i),
          '<path d="M120 604 H490 V95" fill="none" stroke="%s" stroke-width="12" stroke-linecap="round" stroke-linejoin="round"/>' % c["navy"],
          '<g fill="%s" stroke="%s" stroke-width="4"><circle cx="490" cy="591" r="8"/><circle cx="490" cy="467" r="8"/><circle cx="490" cy="343" r="8"/><circle cx="490" cy="219" r="8"/></g>' % (c["node"], i),
          '<g stroke="%s" stroke-width="4" stroke-linejoin="round"><path d="M1290 600 V150" fill="none" stroke-width="6"/><rect x="1270" y="78" width="40" height="76" rx="10" fill="%s"/>'
          '<path d="M1276 604 h28" stroke-width="6"/><circle cx="1290" cy="132" r="9" fill="%s" stroke-width="3"/></g>' % (i, c["mast"], c["off"])]
    return "".join(o)


def p_wing(l):
    c = PAL[l]
    return ('<rect width="320" height="700" fill="%s"/>%s<path d="M0 646 C100 636 220 660 320 648 V700 H0 z" fill="%s"/>' % (c["paper"], map_grid(c, 320, 700), c["river"]))


def p_hub(l):
    c = PAL[l]
    return ('<circle cx="200" cy="604" r="22" fill="%s" stroke="%s" stroke-width="7"/><circle cx="200" cy="604" r="8" fill="%s"/>' % (c["node"], c["ink"], c["ink"]))


def room(l, line, ground=False):
    c = PAL[l]
    i = c["ink"]
    o = ['<g stroke="%s" stroke-width="4" stroke-linejoin="round"><rect x="520" y="476" width="520" height="106" fill="url(#m-room-%s)"/></g>' % (i, l[0]),
         grid(522, 1038, 479, 3, 26, 18, 24, 16, c["tile"], ".8"),
         '<path d="M524 576 H1036" stroke="%s" stroke-width="3" stroke-dasharray="14 10" fill="none"/>' % c["edge"],
         '<g stroke="%s" stroke-width="4" stroke-linejoin="round">' % i]
    if ground:
        o.append('<rect x="500" y="582" width="560" height="18" rx="6" fill="%s"/>' % c[line])
    else:
        o.append('<rect x="506" y="582" width="548" height="18" rx="6" fill="%s"/>' % c[line])
    o.append('</g><g fill="%s" stroke="%s" stroke-width="3"><circle cx="650" cy="591" r="5"/><circle cx="770" cy="591" r="5"/><circle cx="890" cy="591" r="5"/></g>' % (c["node"], i))
    return "".join(o)


def p_floor_ground(l):
    return room(l, "green", True)


def p_floor_red(l):
    return room(l, "red")


def p_floor_blue(l):
    return room(l, "blue")


def p_floor(l):
    return room(l, "purple")


def p_frame(l):
    c = PAL[l]
    return ('<rect x="520" y="476" width="520" height="106" fill="%s" stroke="%s" stroke-width="4" stroke-linejoin="round"/>'
            '<path d="M524 579 H1036" stroke="%s" stroke-width="6" stroke-dasharray="10 8" fill="none"/>' % (c["lilac"], c["ink"], c["purple"]))


def p_roof(l):
    c = PAL[l]
    return '<rect x="506" y="458" width="548" height="18" rx="6" fill="%s" stroke="%s" stroke-width="4" stroke-linejoin="round"/>' % (c["slab"], c["ink"])


def p_hut(l):
    c = PAL[l]
    i = c["ink"]
    return ('<g stroke="%s" stroke-width="4" stroke-linejoin="round"><path d="M340 534 V598 M436 534 V598" fill="none"/><rect x="326" y="520" width="124" height="14" rx="5" fill="%s"/>'
            '<rect x="318" y="596" width="140" height="6" rx="2" fill="%s" stroke-width="3"/></g>' % (i, c["navy"], c["platform"]))


# ---------------------------------------------------------------- the train: one figure part per pose
def train(l, windows=None, extra="", lamp="#ffd23f", speed=""):
    c = PAL[l]
    i = c["ink"]
    g = windows or c["glass"]
    return ('<g stroke="%s" stroke-width="3" stroke-linejoin="round" stroke-linecap="round">%s<rect x="-30" y="-44" width="60" height="36" rx="10" fill="%s"/>'
            '<rect x="-22" y="-37" width="12" height="11" rx="2" fill="%s"/><rect x="-6" y="-37" width="12" height="11" rx="2" fill="%s"/><rect x="10" y="-37" width="12" height="11" rx="2" fill="%s"/>'
            '<path d="M-30 -18 H30" stroke="%s" stroke-width="5"/><circle cx="-16" cy="-5" r="5" fill="%s"/><circle cx="16" cy="-5" r="5" fill="%s"/>'
            '<circle cx="25" cy="-13" r="2.5" fill="%s" stroke="none"/><rect x="-26" y="-54" width="52" height="12" rx="6" fill="none"/>%s</g>'
            % (i, speed, c["train"], g, g, g, c["navy"], i, i, lamp, extra))


def p_fig_work(l):
    return train(l)


def speed(fr):
    return '<path d="M-40 -34 h-12 M-40 -26 h-18 M-40 -18 h-10" fill="none" stroke-width="2.5"/>' if fr == 0 else '<path d="M-40 -34 h-18 M-40 -26 h-10 M-40 -18 h-16" fill="none" stroke-width="2.5"/>'


def p_fig_work_a(l):
    return train(l, speed=speed(0))


def p_fig_work_b(l):
    return train(l, speed=speed(1))


def p_fig_needs(l):
    return train(l, lamp="#ff5a4d", extra='<path d="M18 -54 V-78" fill="none"/><path d="M18 -78 h20 l-6 6 l6 6 h-20 z" fill="none"/>')


def p_fig_done(l):
    return train(l, extra='<circle cx="34" cy="-58" r="10" fill="none"/><path d="M29 -58 l4 4 l7 -8" fill="none" stroke="#ffffff"/>')


def p_fig_idle(l):
    c = PAL[l]
    return train(l, windows="#8a96a8" if l == "day" else "#4a5068", lamp=c["off"], extra='<path d="M22 -64 h6 l-6 7 h6 M31 -72 h4 l-4 5 h4" fill="none" stroke-width="2"/>')


def p_fig_empty(l):
    c = PAL[l]
    return ('<g stroke="%s" stroke-width="3" stroke-linejoin="round"><rect x="-22" y="-14" width="44" height="14" rx="3" fill="%s"/><path d="M-16 -14 v-12 M16 -14 v-12" fill="none"/>'
            '<circle cx="-16" cy="-30" r="5" fill="#ff5a4d"/><circle cx="16" cy="-30" r="5" fill="#ff5a4d"/></g>' % (c["ink"], c["slab"]))


def p_mask_hat(l):
    return '<rect x="-26" y="-54" width="52" height="12" rx="6" fill="%s"/>' % W


def p_mask_flag(l):
    return '<path d="M18 -78 h20 l-6 6 l6 6 h-20 z" fill="%s"/>' % W


def p_mask_tick(l):
    return ('<path fill-rule="evenodd" d="M24 -58 a10 10 0 1 0 20 0 a10 10 0 1 0 -20 0 Z M28.5 -57.5 L30.25 -59.25 L32.75 -56.75 L37.75 -62 L39.5 -60.25 L32.75 -53.25 Z" fill="%s"/>' % W)


def p_glow_pool(l):
    return '<circle cx="0" cy="-46" r="68" fill="url(#m-pool)"/>' if l == "night" else ""


def p_mask_glow_needs(l):
    return '<circle cx="38" cy="-54" r="40" fill="url(#%s)"/>' % maskgrad(W)


def p_lamp_off(l):
    c = PAL[l]
    return '<circle cx="1290" cy="98" r="11" fill="%s" stroke="%s" stroke-width="3"/>' % (c["off"], "#1E2233" if l == "day" else "#d8d0bc")


def p_lamp_on(l):
    return '<circle cx="1290" cy="98" r="11" fill="none" stroke="%s" stroke-width="3"/>' % ("#1E2233" if l == "day" else "#d8d0bc")


def p_mask_lamp_bulb(l):
    return '<circle cx="1290" cy="98" r="11" fill="%s"/>' % W


def p_mask_lamp_glow(l):
    return '<circle cx="1290" cy="98" r="70" fill="url(#%s)"/>' % maskgrad(W)


def p_meter(l):
    c = PAL[l]
    return ('<g stroke="%s" stroke-width="4" stroke-linejoin="round"><path d="M1120 520 V600 M1196 520 V600" fill="none"/><rect x="1096" y="424" width="124" height="100" rx="10" fill="%s"/>'
            '<rect x="1104" y="432" width="108" height="84" rx="6" fill="%s" stroke="%s" stroke-width="2"/></g>' % (c["ink"], c["ink"], c["board"], c["boardtxt"]))


def nofar(l, fr):
    c = PAL[l]
    i = c["ink"] if l == "day" else "#0a0e1c"
    eye = "#ffe27a" if l == "night" else i
    brush = "M32 52 L50 70 M38 48 L56 66 M44 46 L62 64" if fr == 0 else "M32 52 L44 74 M38 48 L50 70 M44 46 L56 66"
    dust = ('<circle cx="72" cy="66" r="4" fill="%s" opacity=".5"/><circle cx="86" cy="62" r="3" fill="%s" opacity=".4"/>' % (c["slab"], c["slab"])) if fr == 0 else \
           ('<circle cx="70" cy="70" r="3" fill="%s" opacity=".5"/><circle cx="90" cy="68" r="4" fill="%s" opacity=".4"/>' % (c["slab"], c["slab"]))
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

    o = [part("back"), part("hub"), part("hut"), part("meter")]
    for i, n in enumerate(["floor_ground", "floor_red", "floor_blue", "frame"]):
        o.append(at(0, -124 * i, part(n)))
    o.append(at(0, -2 * 124, part("roof")))
    feet = lambda i: 600 - 124 * i - 16
    cx = lambda slot: 498 + [32, 152, 272, 392][slot - 1] + 60
    for unit, slot, state, name in CAST:
        o.append(fig(cx(slot), feet(unit), state, name))
    o.append(fig(418, 598, "working", "fig_work"))
    o.append(part("mask_lamp_glow").replace("m-glow-ffffff", maskgrad(ST["needs"])).replace(W, ST["needs"]))
    o.append(part("mask_lamp_bulb").replace(W, ST["needs"]))
    o.append(part("lamp_on"))
    o.append(at(12, 598 - 8, part("nofar_a")))
    return svg((0, 0, 1360, 700), "".join(x for x in o if x))


def style_set(light):
    c = PAL[light]
    day = light == "day"
    plate = c["ink"] if day else "#d8d0bc"
    ptxt = "#ffffff" if day else "#141a2e"
    fill = "#ffffff" if day else "#1f2742"
    line = c["ink"] if day else "#d8d0bc"
    txt = c["ink"] if day else "#f0ecdf"
    sign = {"fill": fill, "line": line, "text": txt, "line_w": 3 if day else 2, "radius": 10, "h": 22, "px": 12.5 if day else 12, "per": 7.3 if day else 7.6,
            "pad": 20, "min_w": 50, "upper": False, "hang": "two", "hang_col": line}
    if not day:
        sign["line_needs_tok"] = "state_needs_you"
    return {"sign": sign,
            "label": {"plate": plate, "text": ptxt, "px": 12, "radius": 6, "per": 8.4, "upper": False},
            "label_empty": {"plate": plate, "text": ptxt, "px": 16, "radius": 9, "per": 9.4, "pad": 20, "upper": False},
            "chip": {"plate": plate, "text": ptxt, "px": 13, "radius": 9},
            "hut_label": {"plate": plate, "text": ptxt, "px": 12, "radius": 6, "per": 8.4, "y": 500},
            "lamp_text": {"x": 1228, "y": 22, "w": 124, "h": 28, "px": 15, "plate": True, "upper": False, "radius": 10},
            "meter": {"x": 1104, "w": 108, "board": {"x": 1104, "y": 432, "w": 108, "h": 84}, "label_y": 434, "label_px": 11, "label_col": c["boardtxt"], "value_y": 454, "value_px": 19,
                      "value_col": "#ffffff", "sub_y": 486, "sub_px": 10.5, "sub_col": c["boardtxt"]},
            "nofar_say": {"dx": 56, "dy": 24, "w": 150, "h": 30, "px": 13, "per": 7.3, "pad": 26, "box": True, "fill": fill, "line": line, "text": txt, "upper": False}}


def stage():
    s = base_stage(NAME, "ZND lines", parts_rows(BOX, MASKS))
    U = s["units"]
    U["module_by_index"] = {"0": {"part": "floor_ground", "dx": 0, "dy": -126, "w": 584, "h": 128},
                            "1": {"part": "floor_red", "dx": 0, "dy": -126, "w": 584, "h": 128},
                            "2": {"part": "floor_blue", "dx": 0, "dy": -126, "w": 584, "h": 128}}
    U["roof"] = {"part": "roof", "dx": 6, "dy": -144, "w": 578, "h": 22}
    U["label_empty"]["words"] = "{name}, no service yet"
    s["layers"] += [{"id": "hub", "part": "hub", "x": 170, "y": 574, "w": 60, "h": 60}]
    for k in (1, 2):
        U["more"]["spots"][k]["clears"] = ["hub"]
    s["style"] = {"day": style_set("day"), "night": style_set("night")}
    texts = []
    for light, col, scol, lcol in (("day", "#1E2233", "#5a6070", "#1E2233"), ("night", "#f0ecdf", "#8a94b0", "#d8d0bc")):
        texts += [{"id": "title", "set": light, "source": "scene_title", "words": "{title}", "x": 40, "y": 36, "w": 440, "h": 44, "px": 40, "col": col, "align": "left"},
                  {"id": "subtitle", "set": light, "source": "scene_title", "words": "every unit a line, every train an agent", "x": 42, "y": 86, "w": 420, "h": 18, "px": 15, "col": scol, "align": "left"},
                  {"id": "legend", "set": light, "source": "legend", "x": 40, "y": 682, "w": 1280, "h": 18, "px": 13, "col": lcol, "align": "center"}]
    s["texts"] = texts
    s["signal"].update({"off": {"part": "lamp_off", "x": 1276, "y": 84},
                        "on": {"masks": [{"part": "mask_lamp_glow", "x": 1220, "y": 28, "tint": "state_needs_you"}, {"part": "mask_lamp_bulb", "x": 1276, "y": 84, "tint": "state_needs_you"}],
                               "over": {"part": "lamp_on", "x": 1276, "y": 84}}})
    s["meter"] = {"part": "meter", "x": 1090, "y": 420, "label": "LINE METER", "sub_words": "5 h and week: not measured", "window": "last 5 min", "sub_short": "last 5 min", "none": "not measured"}
    s["nofar"]["lines"] = ["please clean!!", "can I help you?", "mind the gap", "next train soon", "nothing to sweep"]
    s["legend"]["text"] = "level = one unit, train = one agent, the roof colour is the state, the signal turns red when something needs you"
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
    out["scene.json"] = dumps(scene_json(NAME, "ZND lines", "A transit map: a platform level per unit, a train per agent.", "metro_art.py")) + "\n"
    return out


if __name__ == "__main__":
    sys.exit(run(OUT, files()))
