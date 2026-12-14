#!/usr/bin/env python3
"""pixel_station_art.py: the parts of the scene pixel-station (title "Pixel station"), drawn by script (a pixel-art space station).

A port of the shapes of the design drawing PixelStation.svg (hub design source, our own drawing, run WA), brought
to the stage engine as the plan C:\\ZND\\10_holding\\04_assets\\2026-12-14_world-views-2_plan.md says: a deck per
unit with its own dressing by floor place (cryo pods, hologram table, consoles, then a plain deck), an astronaut
per agent (the helmet band is the state colour, a mask), a warning lamp on the antenna as the needs-you lamp, a
hull console for the meter, thrusters under the ground deck, a docked pod for Holding. Every part uses
whole-pixel coordinates and crisp edges. Two sets: parts/night (the draft, a station among stars) and parts/day
(chosen by lane A, for the gate: the sunlit side, a blue sky, a bright hull), same names, same boxes, only the
paint changes. No part holds a text element: the title, the signs and every other word are live text of the
engine. The antenna stands on the hull spine at the right of the stack, a fixed place (the engine does not move a
signal with the top floor). Mask parts draw white only. Shared helpers come from cat_cafe_art.py. Standard library only.

  python -B pixel_station_art.py            write every file (parts, stage.json, scene.json, preview.svg)
  python -B pixel_station_art.py --check    exit 1 when a file on disk differs from the script
  python -B pixel_station_art.py --png      also draw preview.png (1280 by 720) with PyMuPDF, when it is installed
"""
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from cat_cafe_art import (FIGB, FLOORB, FRAMEB, GLOWB, GLOWNB, HUTB, NOFARB, SCENES, ST, W, at, base_stage, checker, demo_cast,  # noqa: E402
                          dumps, maskgrad, parts_rows, rad, run, scene_json, svg)

NAME = "pixel-station"
OUT = os.path.join(SCENES, NAME)
PAL = {
    "night": dict(sky="#0b1522", star="#cfe4ee", hull="#4e7c8e", hullhi="#9fc4d6", deck="#9fc4d6", deckhi="#cfe4ee", deckdot="#4e7c8e", wall="#1f4a5c", wall2="#235466",
                  strip="#14304a", ink="#0e2230", glass="#8fd4ff", pod="#cfe4ee", mint="#7ff5dc", screen="#2fd4b0", vacant="#2a2450", hold="#1f4a5c", amber="#ffb020",
                  suit="#f2f6f8", suit2="#cfe4ee", visor="#1c2a3a"),
    "day": dict(sky="#1c3a66", star="#9fb8d8", hull="#8fb4c4", hullhi="#eaf4f8", deck="#cfe4ee", deckhi="#ffffff", deckdot="#8fb4c4", wall="#2f6a80", wall2="#357488",
                strip="#1f4a5c", ink="#0e2230", glass="#8fd4ff", pod="#eaf4f8", mint="#7ff5dc", screen="#2fd4b0", vacant="#3a4a8a", hold="#2f6a80", amber="#ffb020",
                suit="#f2f6f8", suit2="#cfe4ee", visor="#1c2a3a"),
}
rad("ps-pool", [(0, "#7ff5dc", ".3"), (1, "#7ff5dc", 0)])
rad("ps-core", [(0, "#7ff5dc", ".7"), (1, "#7ff5dc", 0)])
LAMPB = (1096, 62, 24, 20)
BOX = {
    "back": (0, 0, 1360, 700), "wing": (0, 0, 320, 700), "spine": (1086, 84, 40, 516), "thrusters": (560, 600, 440, 56),
    "floor": FLOORB, "floor_ground": FLOORB, "floor_holo": FLOORB, "floor_console": FLOORB, "frame": FRAMEB, "roof": (504, 456, 578, 22), "hut": HUTB,
    "fig_work": FIGB, "fig_work_a": FIGB, "fig_work_b": FIGB, "fig_needs": FIGB, "fig_done": FIGB, "fig_idle": FIGB, "fig_empty": FIGB,
    "mask_band": FIGB, "mask_flag": FIGB, "mask_tick": FIGB, "glow_pool": GLOWB, "mask_glow_needs": GLOWNB,
    "lamp_off": LAMPB, "lamp_on": LAMPB, "mask_lamp_glow": (1036, 4, 144, 144), "mask_lamp_bulb": LAMPB,
    "meter": (1130, 420, 136, 184), "nofar_a": NOFARB, "nofar_b": NOFARB,
}
MASKS = ["mask_band", "mask_flag", "mask_tick", "mask_glow_needs", "mask_lamp_glow", "mask_lamp_bulb"]


def crisp(body):
    return '<g shape-rendering="crispEdges">%s</g>' % body


def r(x, y, w, h, fill):
    return '<rect x="%d" y="%d" width="%d" height="%d" fill="%s"/>' % (x, y, w, h, fill)


def deck(c, x, w):
    """A deck slab, 18 high at y 582: a bright top line and a dotted pattern."""
    dots = "".join("M%d 590h3v3h-3z" % (x + 6 + 16 * k) for k in range(w // 16))
    return r(x, 582, w, 18, c["deck"]) + r(x, 582, w, 3, c["deckhi"]) + '<path d="%s" fill="%s"/>' % (dots, c["deckdot"])


def p_back(l):
    c = PAL[l]
    o = [r(0, 0, 1360, 700, c["sky"])]
    pts = ((60, 60), (330, 40), (120, 380), (1300, 80), (1320, 460), (700, 660)) if l == "night" else ((60, 60), (1300, 80), (700, 660))
    small = ((200, 140), (420, 220), (260, 300), (1110, 160), (1240, 260), (80, 620), (1180, 640)) if l == "night" else ((200, 140), (1240, 260))
    o += [r(x, y, 3, 3, c["star"]) for x, y in pts] + [r(x, y, 2, 2, c["star"]) for x, y in small]
    if l == "night":
        o += [r(160, 220, 3, 3, "#ffd98a"), r(1260, 380, 3, 3, "#ffd98a")]
    else:
        o += [r(1180, 520, 120, 6, "#2c5088"), r(120, 500, 90, 6, "#2c5088")]
    return crisp("".join(o))


def p_wing(l):
    c = PAL[l]
    o = [r(0, 0, 320, 700, c["sky"])]
    pts = ((60, 60), (120, 380), (200, 140), (260, 300), (80, 620)) if l == "night" else ((60, 60), (200, 140))
    o += [r(x, y, 3, 3, c["star"]) for x, y in pts]
    return crisp("".join(o))


def p_spine(l):
    c = PAL[l]
    o = [r(1090, 104, 20, 496, c["hull"]), r(1090, 104, 4, 496, c["hullhi"])]
    o += [r(1098, y, 10, 4, c["amber"]) for y in (160, 284, 408, 532)]
    o += [r(1096, 62, 8, 42, c["hullhi"]), r(1086, 74, 28, 4, c["hullhi"])]
    return crisp("".join(o))


def p_thrusters(l):
    c = PAL[l]
    return crisp(r(560, 600, 440, 24, c["hull"]) + r(600, 624, 60, 20, c["wall"]) + r(900, 624, 60, 20, c["wall"]) + r(610, 644, 40, 10, c["mint"]) + r(910, 644, 40, 10, c["mint"]))


def room(l, kind, ground=False):
    c = PAL[l]
    o = [checker(520, 476, 520, 106, 20, c["wall"], c["wall2"]), r(520, 476, 520, 6, c["wall"]), r(530, 484, 490, 10, c["strip"])]
    dots = ((560, "#7ff5dc"), (640, "#4da3ff"), (900, "#7ff5dc"), (980, "#ffb020"))
    o += [r(x, 487, 24, 4, col) for x, col in dots]
    o += dressing(l, kind)
    o += [deck(c, 500 if ground else 506, 560 if ground else 548)]
    if ground:
        o += [r(x, 594, 16, 6, c["amber"]) for x in range(660, 960, 40)]
    return crisp("".join(o))


def dressing(l, kind):
    c = PAL[l]
    i = c["ink"]
    if kind == "pods":
        o = []
        for x in (636, 756, 876):
            o += [r(x, 510, 36, 64, c["pod"]), r(x + 6, 516, 24, 44, c["glass"])]
        return o
    if kind == "holo":
        return [r(700, 544, 76, 30, i), r(706, 550, 64, 18, c["screen"]), r(718, 554, 40, 10, i), '<circle cx="738" cy="524" r="30" fill="url(#ps-core)"/>',
                r(734, 508, 4, 30, c["mint"]), r(726, 516, 4, 22, c["mint"]), r(742, 516, 4, 22, c["mint"])]
    if kind == "console":
        o = [r(560, 548, 70, 20, i), r(566, 553, 58, 10, c["screen"]), r(820, 544, 70, 24, i)]
        o += [r(826, 549, 10, 6, "#ff5a9e"), r(840, 549, 10, 6, c["mint"]), r(854, 549, 10, 6, c["amber"]), r(868, 549, 10, 6, c["mint"])]
        return o
    return []


def p_floor_ground(l):
    return room(l, "pods", True)


def p_floor_holo(l):
    return room(l, "holo")


def p_floor_console(l):
    return room(l, "console")


def p_floor(l):
    return room(l, "")


def p_frame(l):
    c = PAL[l]
    i = c["ink"]
    o = [r(520, 476, 520, 106, c["vacant"]), r(530, 484, 490, 10, c["strip"])]
    o += [r(870, 522, 130, 34, c["deckhi"]), r(900, 510, 50, 12, c["deck"]), r(980, 528, 20, 12, i), r(984, 531, 12, 6, c["glass"]), r(856, 530, 14, 18, "#ff5a9e"), r(846, 534, 10, 10, c["amber"]), r(900, 556, 50, 12, c["deck"])]
    o += [r(560, 512, 54, 22, "#d9a066"), r(572, 512, 4, 22, "#ff7a3d")]
    return crisp("".join(o))


def p_roof(l):
    c = PAL[l]
    return crisp(r(506, 458, 548, 18, c["deck"]) + r(506, 458, 548, 3, c["deckhi"]))


def p_hut(l):
    c = PAL[l]
    i = c["ink"]
    o = [r(356, 470, 144, 128, c["hull"]), r(364, 478, 128, 120, c["hold"]), r(374, 508, 30, 30, c["deck"]), r(378, 512, 22, 22, c["sky"]), r(384, 518, 3, 3, c["star"]),
         r(370, 560, 50, 22, i), r(375, 565, 40, 12, c["screen"]), r(476, 446, 4, 24, c["hullhi"]), r(470, 442, 16, 4, c["hullhi"])]
    o += [r(330, 598, 176, 12, c["deck"]), r(340, 610, 8, 8, c["hull"]), r(488, 610, 8, 8, c["hull"])]
    return crisp("".join(o))


# ---------------------------------------------------------------- the astronaut: one figure part per pose
def astro(l, arms="", extra=""):
    c = PAL[l]
    return crisp(r(-10, -12, 8, 12, c["suit2"]) + r(2, -12, 8, 12, c["suit2"]) + r(-14, -44, 28, 32, c["suit"]) + r(-4, -36, 8, 8, c["screen"])
                 + r(-13, -70, 26, 26, c["suit"]) + r(-9, -62, 18, 12, c["visor"]) + r(-6, -60, 4, 4, c["glass"]) + arms + extra)


def laptop(l):
    c = PAL[l]
    return r(8, -40, 22, 16, c["ink"]) + r(11, -37, 16, 10, c["mint"])


def p_fig_work(l):
    return astro(l, laptop(l))


def p_fig_work_a(l):
    c = PAL[l]
    return astro(l, r(14, -40, 16, 4, c["suit"]) + r(30, -52, 4, 16, c["hullhi"]) + r(26, -56, 12, 4, c["hullhi"]) + r(38, -62, 3, 3, c["mint"]) + r(44, -68, 3, 3, c["mint"]))


def p_fig_work_b(l):
    c = PAL[l]
    return astro(l, r(14, -40, 16, 4, c["suit"]) + r(30, -52, 4, 16, c["hullhi"]) + r(26, -56, 12, 4, c["hullhi"]) + r(42, -60, 3, 3, c["mint"]) + r(48, -66, 3, 3, c["mint"]))


def p_fig_needs(l):
    c = PAL[l]
    return astro(l, r(14, -44, 14, 4, c["suit"]) + r(28, -68, 4, 44, c["suit2"]) + r(32, -68, 22, 14, "#ffffff"))


def p_fig_done(l):
    c = PAL[l]
    return astro(l, r(14, -50, 4, 12, c["suit"]) + r(24, -68, 22, 20, "#ffffff") + r(28, -58, 4, 4, c["ink"]) + r(32, -54, 4, 4, c["ink"]) + r(36, -58, 4, 4, c["ink"]) + r(40, -62, 4, 4, c["ink"]))


def p_fig_idle(l):
    c = PAL[l]
    return astro(l, r(18, -60, 8, 2, c["suit2"]) + r(24, -58, 2, 4, c["suit2"]) + r(18, -54, 8, 2, c["suit2"]))


def p_fig_empty(l):
    c = PAL[l]
    return crisp(r(-18, -8, 36, 8, c["hull"]) + r(-18, -8, 36, 2, c["hullhi"]) + r(-6, -14, 12, 6, c["ink"]) + r(-3, -12, 6, 2, c["mint"]))


def p_mask_band(l):
    return crisp(r(-14, -76, 28, 8, W))


def p_mask_flag(l):
    return crisp(r(32, -68, 22, 14, W))


def p_mask_tick(l):
    return crisp(r(24, -68, 22, 20, W))


def p_glow_pool(l):
    return '<circle cx="0" cy="-46" r="68" fill="url(#ps-pool)"/>' if l == "night" else ""


def p_mask_glow_needs(l):
    return '<circle cx="38" cy="-54" r="40" fill="url(#%s)"/>' % maskgrad(W)


def p_lamp_off(l):
    c = PAL[l]
    return crisp(r(1098, 64, 20, 16, c["hull"]))


def p_lamp_on(l):
    c = PAL[l]
    return crisp(r(1098, 64, 20, 16, "none").replace('fill="none"', 'fill="none" stroke="%s" stroke-width="2"' % c["ink"]) + r(1102, 68, 5, 5, "#ffd0c8"))


def p_mask_lamp_bulb(l):
    return crisp(r(1098, 64, 20, 16, W))


def p_mask_lamp_glow(l):
    return '<circle cx="1108" cy="72" r="70" fill="url(#%s)"/>' % maskgrad(W)


def p_meter(l):
    c = PAL[l]
    return crisp(r(1136, 424, 124, 100, c["hull"]) + r(1144, 432, 108, 84, c["ink"]) + r(1130, 470, 8, 16, c["hull"]) + r(1148, 520, 4, 80, c["hull"]) + r(1224, 520, 4, 80, c["hull"]))


def nofar(l, fr):
    c = PAL[l]
    i = c["ink"]
    rotor = r(-22, 10, 44, 3, c["hullhi"]) if fr == 0 else r(-14, 10, 28, 3, c["hullhi"])
    return crisp(rotor + r(-2, 4, 4, 6, i) + r(-14, 14, 28, 16, c["suit"]) + r(-10, 18, 20, 8, i) + r(-6, 20, 4, 4, c["glass"]) + r(2, 20, 4, 4, c["glass"])
                 + r(-4, 30, 8, 6, c["amber"]) + r(-12, 30, 4, 4, i) + r(8, 30, 4, 4, i))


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


def preview(l="night"):
    T = table()

    def part(n):
        return T[n](l)

    def fig(cx, feet, state, name):
        col = ST[state]
        b = ""
        if state == "needs":
            b += part("mask_glow_needs").replace("m-glow-ffffff", maskgrad(col)).replace(W, col)
        b += part("mask_band").replace(W, col)
        if state == "needs":
            b += part("mask_flag").replace(W, col)
        if state == "done":
            b += part("mask_tick").replace(W, col)
        return at(cx, feet, b + part(name))

    o = [part("back"), part("thrusters"), part("spine"), part("hut"), part("meter")]
    for i, n in enumerate(["floor_ground", "floor_holo", "floor_console", "frame"]):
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
    o.append(at(12, 226, part("nofar_a")))
    return svg((0, 0, 1360, 700), "".join(x for x in o if x))


def style_set(light):
    c = PAL[light]
    day = light == "day"
    fill = "#eaf4f8" if day else "#0e2230"
    line = c["ink"] if day else "#cfe4ee"
    txt = c["ink"] if day else "#e8fbff"
    sign = {"fill": fill, "line": line, "text": txt, "line_w": 2, "radius": 0, "h": 22, "px": 12.5 if day else 12, "per": 7.3 if day else 7.6,
            "pad": 20, "min_w": 50, "upper": False, "hang": "two", "hang_col": "#cfe4ee"}
    if not day:
        sign["line_needs_tok"] = "state_needs_you"
    plate, ptxt = "#0e2230", "#7ff5dc"
    return {"sign": sign,
            "label": {"plate": plate, "text": ptxt, "px": 12, "radius": 0, "per": 8.4, "upper": False},
            "label_empty": {"plate": plate, "text": ptxt, "px": 16, "radius": 0, "per": 9.4, "pad": 20, "upper": False},
            "chip": {"plate": "#ffb020", "text": "#0b1522", "px": 13, "radius": 0},
            "hut_label": {"plate": plate, "text": ptxt, "px": 12, "radius": 0, "per": 8.4, "y": 500},
            "lamp_text": {"x": 1030, "y": 52, "w": 124, "h": 28, "px": 15, "plate": True, "upper": False, "radius": 0},
            "meter": {"x": 1144, "w": 108, "board": {"x": 1144, "y": 432, "w": 108, "h": 84}, "label_y": 434, "label_px": 11, "label_col": "#7ff5dc", "value_y": 454, "value_px": 19,
                      "value_col": "#e8fbff", "sub_y": 486, "sub_px": 10.5, "sub_col": "#7ff5dc"},
            "nofar_say": {"dx": 56, "dy": 24, "w": 150, "h": 30, "px": 13, "per": 7.3, "pad": 26, "box": True, "fill": fill, "line": line, "text": txt, "upper": False}}


def stage():
    s = base_stage(NAME, "Pixel station", parts_rows(BOX, MASKS))
    s["tints"][0] = {"part": "mask_band", "tint": "state_working"}
    s["figures"]["hat"] = "mask_band"
    U = s["units"]
    U["module_by_index"] = {"0": {"part": "floor_ground", "dx": 0, "dy": -126, "w": 584, "h": 128},
                            "1": {"part": "floor_holo", "dx": 0, "dy": -126, "w": 584, "h": 128},
                            "2": {"part": "floor_console", "dx": 0, "dy": -126, "w": 584, "h": 128}}
    U["roof"] = {"part": "roof", "dx": 6, "dy": -144, "w": 578, "h": 22}
    U["label_empty"]["words"] = "{name}, vacant"
    s["layers"] += [{"id": "thrusters", "part": "thrusters", "x": 560, "y": 600, "w": 440, "h": 56}, {"id": "spine", "part": "spine", "x": 1086, "y": 84, "w": 40, "h": 516}]
    s["style"] = {"day": style_set("day"), "night": style_set("night")}
    texts = []
    for light, col, scol, lcol in (("day", "#ffffff", "#cfe4ee", "#eaf4f8"), ("night", "#e8fbff", "#7ff5dc", "#7fa6b8")):
        texts += [{"id": "title", "set": light, "source": "scene_title", "words": "{title}", "x": 40, "y": 36, "w": 440, "h": 44, "px": 40, "col": col, "align": "left"},
                  {"id": "subtitle", "set": light, "source": "scene_title", "words": "every deck a unit, every astronaut an agent", "x": 42, "y": 86, "w": 420, "h": 18, "px": 15, "col": scol, "align": "left"},
                  {"id": "legend", "set": light, "source": "legend", "x": 40, "y": 682, "w": 1280, "h": 18, "px": 13, "col": lcol, "align": "center"}]
    s["texts"] = texts
    s["signal"].update({"off": {"part": "lamp_off", "x": 1096, "y": 62},
                        "on": {"masks": [{"part": "mask_lamp_glow", "x": 1036, "y": 4, "tint": "state_needs_you"}, {"part": "mask_lamp_bulb", "x": 1096, "y": 62, "tint": "state_needs_you"}],
                               "over": {"part": "lamp_on", "x": 1096, "y": 62}}})
    s["meter"] = {"part": "meter", "x": 1130, "y": 420, "label": "STATION METER", "sub_words": "5 h and week: not measured", "window": "last 5 min", "sub_short": "last 5 min", "none": "not measured"}
    s["nofar"].update({"y": 226, "x0": 12, "x1": 252, "lines": ["scanning the hull", "can I help you?", "beep, beep", "all quiet up here", "nothing to report"]})
    s["legend"]["text"] = "deck = one unit, astronaut = one agent, the helmet band colour is the state, the antenna lamp turns red when something needs you"
    mt = {"value": "EUR 8.21/h", "sub": "5h 49%, week 24%"}
    s["demo"] = demo_cast({"order": "as_listed", "meter": mt, "units": [
        {"name": "GROUNDWORK", "agents": [{"slot": 2, "state": "working", "variant": 0, "text": "npm run verify"}, {"slot": 3, "state": "idle", "text": "idle, floats"},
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
    out["scene.json"] = dumps(scene_json(NAME, "Pixel station", "A pixel-art space station: a deck per unit, an astronaut per agent.", "pixel_station_art.py")) + "\n"
    return out


if __name__ == "__main__":
    sys.exit(run(OUT, files()))
