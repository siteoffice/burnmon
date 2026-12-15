#!/usr/bin/env python3
"""pixel_office_art.py: the parts of the scene pixel-office (title "Pixel office"), drawn by script (a pixel-art office block).

A port of the shapes of the design drawing PixelOffice.svg (hub design source, our own drawing, run WA), brought
to the stage engine as the plan C:\\ZND\\10_holding\\04_assets\\2026-12-14_world-views-2_plan.md says: a room per
unit with its own dressing by floor place (table tennis, bookcase, chart, then a plain room), a pixel worker per
agent (the cap is the state colour, a mask), a siren on the stair tower as the needs-you lamp, a wall screen for
the meter. Every part uses whole-pixel coordinates and crisp edges. Two sets: parts/day (the draft, cream rooms)
and parts/night (dark walls, lit windows, glowing monitors), same names, same boxes, only the paint changes. No
part holds a text element: the title, the signs and every other word are live text of the engine. The siren
stands on the stair tower at the right of the stack, a fixed place (the engine does not move a signal with the
top floor). Mask parts draw white only. Shared helpers come from cat_cafe_art.py. Standard library only.

  python -B pixel_office_art.py            write every file (parts, stage.json, scene.json, preview.svg)
  python -B pixel_office_art.py --check    exit 1 when a file on disk differs from the script
  python -B pixel_office_art.py --png      also draw preview.png (1280 by 720) with PyMuPDF, when it is installed
"""
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from cat_cafe_art import (FIGB, FLOORB, FRAMEB, GLOWB, GLOWNB, HUTB, NOFARB, SCENES, ST, W, at, base_stage, demo_cast,  # noqa: E402
                          dumps, maskgrad, parts_rows, rad, run, scene_json, svg)

NAME = "pixel-office"
OUT = os.path.join(SCENES, NAME)
PAL = {
    "day": dict(sky="#bfe3f5", ground="#8fb870", outer="#d9d4c4", wall="#f7f4ec", skirt="#d8d0bc", wood="#b58a5a", ink="#2b2a28", win="#9fd4ee", hall="#e8e2d2",
                mon="#3a6a8a", plant="#4c9a5a", pot="#b5653a", shelf="#8a5a3a", tower="#c9c2ae", slab="#8a8a94", off="#8a8a94", board="#2b2a28", boardtxt="#5ef0cf",
                skin="#f0c8a0", shirt="#4a7ad8", pants="#3a3a52"),
    "night": dict(sky="#141a30", ground="#1e2a24", outer="#2a2836", wall="#3c3a4a", skirt="#2c2a38", wood="#6a4a32", ink="#0c0b12", win="#ffd98a", hall="#2e2c3a",
                  mon="#5ef0cf", plant="#2e6a3a", pot="#7a4226", shelf="#5a3a28", tower="#34324a", slab="#4a4a5a", off="#4a4a5a", board="#0c0b12", boardtxt="#5ef0cf",
                  skin="#d8a880", shirt="#4a7ad8", pants="#2a2a3e"),
}
rad("po-pool", [(0, "#5ef0cf", ".3"), (1, "#5ef0cf", 0)])
LAMPB = (1096, 62, 24, 20)
BOX = {
    "back": (0, 0, 1360, 700), "wing": (0, 0, 320, 700), "tower": (1086, 84, 40, 516), "furniture": (1130, 290, 220, 310),
    "floor": FLOORB, "floor_ground": FLOORB, "floor_book": FLOORB, "floor_chart": FLOORB, "frame": FRAMEB, "roof": (504, 456, 578, 22), "hut": HUTB,
    "fig_work": FIGB, "fig_work_a": FIGB, "fig_work_b": FIGB, "fig_needs": FIGB, "fig_done": FIGB, "fig_idle": FIGB, "fig_empty": FIGB,
    "mask_hat": FIGB, "mask_flag": FIGB, "mask_tick": FIGB, "glow_pool": GLOWB, "mask_glow_needs": GLOWNB,
    "lamp_off": LAMPB, "lamp_on": LAMPB, "mask_lamp_glow": (1036, 4, 144, 144), "mask_lamp_bulb": LAMPB,
    "meter": (1130, 420, 136, 184), "nofar_a": NOFARB, "nofar_b": NOFARB,
}
MASKS = ["mask_hat", "mask_flag", "mask_tick", "mask_glow_needs", "mask_lamp_glow", "mask_lamp_bulb"]


def crisp(body):
    return '<g shape-rendering="crispEdges">%s</g>' % body


def r(x, y, w, h, fill, stroke=None):
    return '<rect x="%d" y="%d" width="%d" height="%d" fill="%s"%s/>' % (x, y, w, h, fill, (' stroke="%s" stroke-width="2"' % stroke) if stroke else "")


def p_back(l):
    c = PAL[l]
    o = [r(0, 0, 1360, 700, c["sky"]), r(0, 600, 1360, 100, c["ground"])]
    if l == "night":
        o += [r(x, y, 4, 4, "#e8e8ff") for x, y in ((80, 60), (240, 120), (400, 40), (700, 50), (880, 110), (1180, 60), (1300, 140))]
    else:
        o += [r(120, 80, 120, 24, "#ffffff"), r(150, 64, 70, 24, "#ffffff"), r(300, 160, 100, 22, "#ffffff")]
    o += [r(506, 86, 548, 514, c["outer"], c["ink"]), r(0, 598, 500, 4, c["ink"]), r(1060, 598, 300, 4, c["ink"])]
    return crisp("".join(o))


def p_wing(l):
    c = PAL[l]
    return crisp(r(0, 0, 320, 700, c["sky"]) + r(0, 600, 320, 100, c["ground"]) + r(0, 598, 320, 4, c["ink"]))


def p_tower(l):
    c = PAL[l]
    o = [r(1090, 104, 20, 496, c["tower"], c["ink"]), r(1086, 84, 28, 20, c["slab"], c["ink"]), r(1099, 62, 2, 22, c["ink"])]
    for y in range(124, 580, 124):
        o += [r(1094, y, 12, 36, c["win"]), r(1094, y + 36, 12, 4, c["ink"])]
    return crisp("".join(o))


def p_furniture(l):
    c = PAL[l]
    o = [r(1200, 290, 4, 130, c["ink"]), r(1130, 290, 170, 6, c["ink"]),
         r(1268, 520, 28, 80, c["slab"], c["ink"]), r(1272, 506, 20, 14, c["win"], c["ink"]), r(1300, 560, 30, 40, c["pot"], c["ink"]), r(1296, 520, 38, 40, c["plant"], c["ink"])]
    return crisp("".join(o))


def dressing(l, kind):
    c = PAL[l]
    if kind == "table":
        return [r(580, 548, 120, 8, c["plant"], c["ink"]), r(584, 556, 6, 22, c["ink"]), r(690, 556, 6, 22, c["ink"]), r(636, 536, 4, 12, "#ffffff"), r(960, 548, 30, 34, c["plant"], c["ink"]), r(970, 566, 10, 16, c["pot"])]
    if kind == "book":
        return [r(560, 486, 90, 96, c["shelf"], c["ink"]), r(566, 496, 78, 4, c["ink"]), r(566, 524, 78, 4, c["ink"]), r(566, 552, 78, 4, c["ink"]),
                r(572, 502, 8, 20, "#d85a4a"), r(584, 504, 8, 18, "#4a7ad8"), r(598, 530, 8, 20, "#e8b84a"), r(970, 548, 30, 34, c["plant"], c["ink"]), r(980, 566, 10, 16, c["pot"])]
    if kind == "chart":
        return [r(900, 496, 80, 56, "#ffffff", c["ink"]), r(910, 530, 10, 16, "#d85a4a"), r(926, 516, 10, 30, "#4a7ad8"), r(942, 506, 10, 40, "#e8b84a"),
                r(580, 540, 28, 42, c["slab"], c["ink"]), r(584, 528, 20, 12, c["win"], c["ink"])]
    return []


def room(l, kind, ground=False):
    c = PAL[l]
    o = [r(520, 476, 520, 106, c["wall"], c["ink"]), r(522, 556, 516, 26, c["skirt"]), r(540, 490, 70, 34, c["win"], c["ink"]), r(950, 490, 70, 34, c["win"], c["ink"])]
    o += dressing(l, kind)
    o += [r(500 if ground else 506, 582, 560 if ground else 548, 18, c["wood"], c["ink"])]
    return crisp("".join(o))


def p_floor_ground(l):
    return room(l, "table", True)


def p_floor_book(l):
    return room(l, "book")


def p_floor_chart(l):
    return room(l, "chart")


def p_floor(l):
    return room(l, "")


def p_frame(l):
    c = PAL[l]
    return crisp(r(520, 476, 520, 106, c["hall"], c["ink"]) + r(600, 538, 62, 44, c["wood"], c["ink"]) + r(964, 496, 32, 86, c["slab"], c["ink"]) + r(970, 504, 20, 4, c["ink"]) + r(970, 524, 20, 4, c["ink"]) + r(970, 544, 20, 4, c["ink"]))


def p_roof(l):
    c = PAL[l]
    return crisp(r(506, 458, 548, 18, c["slab"], c["ink"]))


def p_hut(l):
    c = PAL[l]
    return crisp(r(300, 512, 138, 86, c["wall"], c["ink"]) + r(300, 500, 138, 12, c["slab"], c["ink"]) + r(312, 526, 40, 26, c["win"], c["ink"]) + r(392, 540, 34, 58, c["wood"], c["ink"]) + r(300, 596, 138, 4, c["ink"]))


# ---------------------------------------------------------------- the worker: one figure part per pose
def worker(l, arms="", extra=""):
    c = PAL[l]
    i = c["ink"]
    return crisp(r(-8, -44, 16, 28, c["shirt"], i) + r(-8, -60, 16, 16, c["skin"], i) + r(-10, -64, 20, 6, "none", i) + r(-8, -16, 6, 16, c["pants"], i) + r(2, -16, 6, 16, c["pants"], i)
                 + r(-4, -54, 3, 3, i) + r(2, -54, 3, 3, i) + arms + extra)


def laptop(l, dy=0):
    c = PAL[l]
    return r(10, -30 + dy, 22, 14, c["mon"], c["ink"]) + r(8, -16 + dy, 26, 3, c["ink"])


def p_fig_work(l):
    return worker(l, r(8, -38, 10, 4, PAL[l]["skin"]) + laptop(l))


def p_fig_work_a(l):
    return worker(l, r(8, -38, 10, 4, PAL[l]["skin"]) + laptop(l) + r(14, -24, 4, 4, "#ffffff"))


def p_fig_work_b(l):
    return worker(l, r(8, -36, 10, 4, PAL[l]["skin"]) + laptop(l) + r(20, -24, 4, 4, "#ffffff"))


def p_fig_needs(l):
    return worker(l, r(8, -64, 4, 24, PAL[l]["skin"], PAL[l]["ink"]), '<path d="M18 -78 h20 l-6 6 l6 6 h-20 z" fill="none" stroke="%s" stroke-width="2"/>' % PAL[l]["ink"])


def p_fig_done(l):
    return worker(l, r(8, -48, 8, 4, PAL[l]["skin"]), '<circle cx="34" cy="-58" r="10" fill="none" stroke="%s" stroke-width="2"/><path d="M29 -58 l4 4 l7 -8" fill="none" stroke="#ffffff" stroke-width="2"/>' % PAL[l]["ink"])


def p_fig_idle(l):
    return worker(l, r(-14, -36, 6, 4, PAL[l]["skin"]), '<path d="M14 -66 h6 l-6 7 h6 M23 -74 h4 l-4 5 h4" fill="none" stroke="%s" stroke-width="2"/>' % PAL[l]["ink"])


def p_fig_empty(l):
    c = PAL[l]
    return crisp(r(-14, -22, 28, 6, c["slab"], c["ink"]) + r(-2, -16, 4, 16, c["ink"]) + r(-12, -2, 24, 2, c["ink"]))


def p_mask_hat(l):
    return crisp(r(-10, -64, 20, 6, W))


def p_mask_flag(l):
    return '<path d="M18 -78 h20 l-6 6 l6 6 h-20 z" fill="%s"/>' % W


def p_mask_tick(l):
    return ('<path fill-rule="evenodd" d="M24 -58 a10 10 0 1 0 20 0 a10 10 0 1 0 -20 0 Z M28.5 -57.5 L30.25 -59.25 L32.75 -56.75 L37.75 -62 L39.5 -60.25 L32.75 -53.25 Z" fill="%s"/>' % W)


def p_glow_pool(l):
    return '<circle cx="0" cy="-46" r="68" fill="url(#po-pool)"/>' if l == "night" else ""


def p_mask_glow_needs(l):
    return '<circle cx="38" cy="-54" r="40" fill="url(#%s)"/>' % maskgrad(W)


def p_lamp_off(l):
    c = PAL[l]
    return crisp(r(1098, 64, 20, 16, c["off"], c["ink"]))


def p_lamp_on(l):
    return crisp('<rect x="1098" y="64" width="20" height="16" fill="none" stroke="%s" stroke-width="2"/>' % PAL[l]["ink"])


def p_mask_lamp_bulb(l):
    return crisp(r(1098, 64, 20, 16, W))


def p_mask_lamp_glow(l):
    return '<circle cx="1108" cy="72" r="70" fill="url(#%s)"/>' % maskgrad(W)


def p_meter(l):
    c = PAL[l]
    return crisp(r(1148, 520, 4, 80, c["ink"]) + r(1224, 520, 4, 80, c["ink"]) + r(1136, 424, 124, 100, c["slab"], c["ink"]) + r(1144, 432, 108, 84, c["board"], c["boardtxt"]))


def nofar(l, fr):
    c = PAL[l]
    i = c["ink"]
    wheel = "M-20 66 h-4" if fr == 0 else "M-20 66 h-8"
    return crisp(r(-20, 12, 40, 28, "#5ef0cf", i) + r(-16, 42, 32, 24, "#e8eefc", i) + r(-14, 66, 10, 8, i) + r(4, 66, 10, 8, i) + r(-8, 22, 6, 6, i) + r(4, 22, 6, 6, i)
                 + r(-2, 2, 4, 10, i) + r(-4, -4, 8, 6, "#ffc934", i)) + '<path d="%s" stroke="%s" stroke-width="2" fill="none"/>' % (wheel, i)


def p_nofar_a(l):
    return nofar(l, 0)


def p_nofar_b(l):
    return nofar(l, 1)


def table():
    t = {n[2:]: f for n, f in globals().items() if n.startswith("p_") and n[2:] in BOX}
    if set(t) != set(BOX):
        raise SystemExit("the part table and the box table differ: %s" % sorted(set(t) ^ set(BOX)))
    return t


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

    o = [part("back"), part("tower"), part("furniture"), part("hut"), part("meter")]
    for i, n in enumerate(["floor_ground", "floor_book", "floor_chart", "frame"]):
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
    plate = c["ink"] if day else "#f7f4ec"
    ptxt = "#f7f4ec" if day else "#0c0b12"
    fill = "#ffffff" if day else "#2c2a38"
    line = c["ink"] if day else "#ffd98a"
    txt = c["ink"] if day else "#f7f4ec"
    sign = {"fill": fill, "line": line, "text": txt, "line_w": 2, "radius": 0, "h": 22, "px": 12.5 if day else 12, "per": 7.3 if day else 7.6,
            "pad": 20, "min_w": 50, "upper": False, "hang": "two", "hang_col": c["ink"] if day else "#ffd98a"}
    if not day:
        sign["line_needs_tok"] = "state_needs_you"
    return {"sign": sign,
            "label": {"plate": plate, "text": ptxt, "px": 12, "radius": 0, "per": 8.4, "upper": False},
            "label_empty": {"plate": plate, "text": ptxt, "px": 16, "radius": 0, "per": 9.4, "pad": 20, "upper": False},
            "chip": {"plate": plate, "text": ptxt, "px": 13, "radius": 0},
            "hut_label": {"plate": plate, "text": ptxt, "px": 12, "radius": 0, "per": 8.4, "y": 500},
            "lamp_text": {"x": 1030, "y": 52, "w": 124, "h": 28, "px": 15, "plate": True, "upper": False, "radius": 0},
            "meter": {"x": 1144, "w": 108, "board": {"x": 1144, "y": 432, "w": 108, "h": 84}, "label_y": 434, "label_px": 11, "label_col": c["boardtxt"], "value_y": 454, "value_px": 19,
                      "value_col": "#ffffff", "sub_y": 486, "sub_px": 10.5, "sub_col": c["boardtxt"]},
            "nofar_say": {"dx": 56, "dy": 24, "w": 150, "h": 30, "px": 13, "per": 7.3, "pad": 26, "box": True, "fill": fill, "line": line, "text": txt, "upper": False}}


def stage():
    s = base_stage(NAME, "Pixel office", parts_rows(BOX, MASKS))
    U = s["units"]
    U["module_by_index"] = {"0": {"part": "floor_ground", "dx": 0, "dy": -126, "w": 584, "h": 128},
                            "1": {"part": "floor_book", "dx": 0, "dy": -126, "w": 584, "h": 128},
                            "2": {"part": "floor_chart", "dx": 0, "dy": -126, "w": 584, "h": 128}}
    U["roof"] = {"part": "roof", "dx": 6, "dy": -144, "w": 578, "h": 22}
    U["label_empty"]["words"] = "{name}, empty"
    s["layers"] += [{"id": "tower", "part": "tower", "x": 1086, "y": 84, "w": 40, "h": 516}, {"id": "furniture", "part": "furniture", "x": 1130, "y": 290, "w": 220, "h": 310}]
    s["style"] = {"day": style_set("day"), "night": style_set("night")}
    texts = []
    for light, col, scol, lcol in (("day", "#2b2a28", "#4a4a52", "#2b2a28"), ("night", "#f7f4ec", "#ffd98a", "#ffd98a")):
        texts += [{"id": "title", "set": light, "source": "scene_title", "words": "{title}", "x": 40, "y": 36, "w": 440, "h": 44, "px": 40, "col": col, "align": "left"},
                  {"id": "subtitle", "set": light, "source": "scene_title", "words": "every unit a room, every worker an agent", "x": 42, "y": 86, "w": 420, "h": 18, "px": 15, "col": scol, "align": "left"},
                  {"id": "legend", "set": light, "source": "legend", "x": 40, "y": 682, "w": 1280, "h": 18, "px": 13, "col": lcol, "align": "center"}]
    s["texts"] = texts
    s["signal"].update({"off": {"part": "lamp_off", "x": 1096, "y": 62},
                        "on": {"masks": [{"part": "mask_lamp_glow", "x": 1036, "y": 4, "tint": "state_needs_you"}, {"part": "mask_lamp_bulb", "x": 1096, "y": 62, "tint": "state_needs_you"}],
                               "over": {"part": "lamp_on", "x": 1096, "y": 62}}})
    s["meter"] = {"part": "meter", "x": 1130, "y": 420, "label": "OFFICE METER", "sub_words": "5 h and week: not measured", "window": "last 5 min", "sub_short": "last 5 min", "none": "not measured"}
    s["nofar"]["lines"] = ["please clean!!", "can I help you?", "beep, beep", "the hall is mine", "nothing to sweep"]
    s["legend"]["text"] = "room = one unit, worker = one agent, the cap colour is the state, the siren turns red when something needs you"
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
    out["scene.json"] = dumps(scene_json(NAME, "Pixel office", "A pixel-art office block: a room per unit, a worker per agent.", "pixel_office_art.py")) + "\n"
    return out


if __name__ == "__main__":
    sys.exit(run(OUT, files()))
